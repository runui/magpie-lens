package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type upstream struct {
	base          *url.URL
	client        *http.Client
	cookie        *http.Cookie
	enhancement   []byte
	forwardQuotas bool
}

func main() {
	base, key, listen := os.Getenv("MAGPIE_UPSTREAM_URL"), os.Getenv("MAGPIE_WEB_KEY"), os.Getenv("LISTEN_ADDR")
	if listen == "" {
		listen = "127.0.0.1:8093"
	}
	magpie, err := connect(context.Background(), base, key)
	if err != nil {
		log.Fatal(err)
	}
	magpie.forwardQuotas = quotaReadsEnabled()
	if file := os.Getenv("USAGE_ENHANCEMENT_JS"); file != "" {
		if magpie.enhancement, err = readEnhancement(file); err != nil {
			log.Printf("Usage appearance script skipped: %v", err)
		}
	}
	server := &http.Server{
		Addr:              listen,
		Handler:           magpie,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Serving anonymous Usage on http://%s", listen)
	log.Fatal(server.ListenAndServe())
}

func quotaReadsEnabled() bool {
	value, set := os.LookupEnv("USAGE_PROXY_QUOTAS")
	return !set || value == "1"
}

func readEnhancement(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	const limit = 128 << 10
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a regular JavaScript file of up to 128 KiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBody(f, limit)
}

func connect(ctx context.Context, address, key string) (*upstream, error) {
	base, err := url.Parse(address)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, errors.New("MAGPIE_UPSTREAM_URL must be an http(s) URL without credentials, query or fragment")
	}
	if len(key) < 16 || strings.Trim(key, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~") != "" {
		return nil, errors.New("MAGPIE_WEB_KEY must be a Magpie web sign-in key")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := &http.Client{
		Timeout:   12 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	form := url.Values{"key": {key}, "back": {"/"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base.JoinPath("_magpie/sign-in").String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, errors.New("Could not create Magpie sign-in request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach Magpie web for sign-in")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		return nil, fmt.Errorf("Magpie web sign-in returned HTTP %d", res.StatusCode)
	}
	for _, cookie := range res.Cookies() {
		if strings.HasPrefix(cookie.Name, "magpie_web_") && cookie.Value == key {
			return &upstream{base: base, client: client, cookie: cookie}, nil
		}
	}
	return nil, errors.New("Magpie web did not return its sign-in cookie")
}
