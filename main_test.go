package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

const testKey = "private-magpie-test-key"
const testCookie = "magpie_web_54321"

func testProxy(t *testing.T, serve http.HandlerFunc) *upstream {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/magpie/_magpie/sign-in" {
			if r.Method != http.MethodPost || r.URL.RawQuery != "" || r.PostFormValue("key") != testKey {
				t.Error("bad upstream sign-in request")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: testCookie, Value: testKey, Path: "/", HttpOnly: true})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		serve(w, r)
	}))
	t.Cleanup(srv.Close)
	proxy, err := connect(context.Background(), srv.URL+"/magpie/", testKey)
	if err != nil {
		t.Fatal(err)
	}
	return proxy
}

func TestAnonymousOverview(t *testing.T) {
	const usageJSON = `{
		"period":"7d", "calls":2,"errors":1,"input":1800,"output":200,"cost":0.0321,"bucket":"day",
		"callerKeys":[{"id":"demo-key","name":"Team demo","calls":2,"input":1800,"output":200,"credits":4}],
		"providers":[{"id":"demo-provider","calls":2,"cost":0.0321}],
		"futureField":{"values":[1,2,3]}
	}`
	proxy := testProxy(t, func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(testCookie)
		if r.Method != http.MethodGet || err != nil || cookie.Value != testKey {
			t.Errorf("unexpected upstream request: %s %s", r.Method, r.URL.RequestURI())
		}
		if len(r.Cookies()) != 1 || r.Header.Get("Authorization") != "" || r.Header.Get("X-Forwarded-Host") != "" || r.Header.Get("Sec-Fetch-Site") != "" {
			t.Error("visitor headers reached the upstream")
		}
		http.SetCookie(w, &http.Cookie{Name: testCookie, Value: testKey, Path: "/"})
		switch r.URL.Path {
		case "/magpie/":
			if r.URL.Query().Get("view") != "usage" || r.URL.Query().Get("tab") != "usage" {
				t.Errorf("unexpected page query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, `<html><head><script src="boot.js?v=test"></script></head><body><script src="plugins/usage/native.js?v=abc"></script></body></html>`)
			return
		case "/magpie/plugins/usage/native.js":
			if r.URL.RawQuery != "v=abc" {
				t.Errorf("unexpected asset query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "text/javascript")
			io.WriteString(w, `nativeUsage()`)
			return
		case "/magpie/api/usage":
			if r.URL.RawQuery != "period=7d&tz=Asia%2FShanghai" {
				t.Errorf("unexpected summary query: %s", r.URL.RawQuery)
			}
		default:
			t.Errorf("unexpected upstream path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		io.WriteString(w, usageJSON)
	})
	pageRequest := httptest.NewRequest(http.MethodGet, "/?view=usage&tab=usage&period=7d", nil)
	page := httptest.NewRecorder()
	proxy.ServeHTTP(page, pageRequest)
	if page.Code != http.StatusOK {
		t.Fatalf("overview returned %d: %s", page.Code, page.Body.String())
	}
	for _, text := range []string{`boot.js?v=test`, `plugins/usage/native.js?v=abc`, readonlyPath, `<script src="` + readonlyScriptPath + `"></script>`} {
		if !strings.Contains(page.Body.String(), text) {
			t.Errorf("overview missing %q: %s", text, page.Body.String())
		}
	}
	if strings.Index(page.Body.String(), readonlyScriptPath) > strings.Index(page.Body.String(), `plugins/usage/native.js`) {
		t.Error("read-only script must load before the native Usage script")
	}
	if strings.Contains(page.Body.String(), loaderPath) {
		t.Error("optional loader was injected with no enhancement configured")
	}
	script := httptest.NewRecorder()
	proxy.ServeHTTP(script, httptest.NewRequest(http.MethodGet, readonlyScriptPath, nil))
	if script.Code != http.StatusOK || !strings.HasPrefix(script.Header().Get("Content-Type"), "text/javascript") || script.Body.Len() == 0 {
		t.Errorf("read-only script returned status %d and content type %q", script.Code, script.Header().Get("Content-Type"))
	}
	proxy.enhancement = []byte(`throw new Error("broken appearance");`)
	enhanced := httptest.NewRecorder()
	proxy.ServeHTTP(enhanced, pageRequest)
	if enhanced.Code != http.StatusOK || !strings.Contains(enhanced.Body.String(), `async src="`+loaderPath+`"`) || strings.Contains(enhanced.Body.String(), "broken appearance") {
		t.Errorf("unexpected enhancement markup: %s", enhanced.Body.String())
	}
	asset := httptest.NewRecorder()
	proxy.ServeHTTP(asset, httptest.NewRequest(http.MethodGet, "/plugins/usage/native.js?v=abc", nil))
	if asset.Code != http.StatusOK || asset.Body.String() != `nativeUsage()` {
		t.Errorf("unexpected asset response: %d %s", asset.Code, asset.Body.String())
	}
	request := httptest.NewRequest(http.MethodGet, "/api/usage?period=7d&tz=Asia%2FShanghai", nil)
	request.Header.Set("Cookie", testCookie+"=visitor; another=visitor")
	request.Header.Set("Authorization", "Bearer visitor")
	request.Header.Set("X-Forwarded-Host", "visitor")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	api := httptest.NewRecorder()
	proxy.ServeHTTP(api, request)
	if api.Code != http.StatusOK || api.Body.String() != usageJSON {
		t.Errorf("unexpected API response: %d %s", api.Code, api.Body.String())
	}
	for _, response := range []*httptest.ResponseRecorder{page, api} {
		if response.Header().Get("Set-Cookie") != "" || strings.Contains(response.Body.String(), testKey) {
			t.Error("response contained the upstream credential")
		}
	}
}

func TestOnlyUsageIsPublic(t *testing.T) {
	var forwarded atomic.Int32
	proxy := testProxy(t, func(w http.ResponseWriter, r *http.Request) {
		forwarded.Add(1)
		http.NotFound(w, r)
	})
	proxy.forwardQuotas = true
	for _, tc := range []struct {
		method, target string
		status         int
	}{
		{"GET", "/", 302},
		{"GET", "/?view=usage", 302},
		{"GET", readonlyPath, 200},
		{"GET", loaderPath, 404},
		{"GET", "/?view=settings", 404},
		{"GET", "/?view=usage&view=settings", 404},
		{"GET", "/?view=usage&k=visitor", 400},
		{"GET", "/?view=usage&tab=requests", 400},
		{"GET", "/api/usage?period=7d&period=all", 400},
		{"GET", "/api/usage?period=last:721h", 400},
		{"GET", "/api/usage?k=visitor", 400},
		{"GET", "/api/usage/requests/content", 404},
		{"GET", "/api/usage/requests.csv", 404},
		{"GET", "/api/state", 200},
		{"GET", "/api/sessions", 404},
		{"GET", "/api/sessions/private.js", 404},
		{"GET", "/dev.js", 404},
		{"GET", "/v1/models", 404},
		{"GET", "/api/%75sage", 404},
		{"GET", "/api//usage", 404},
		{"GET", "http://visitor.example/api/usage", 404},
		{"POST", "/api/usage", 405},
		{"POST", "/api/usage/quotas/refresh?provider=demo", 405},
		{"GET", "/api/providers", 404},
		{"POST", "/_magpie/sign-in", 405},
	} {
		t.Run(tc.method+" "+tc.target, func(t *testing.T) {
			w := httptest.NewRecorder()
			proxy.ServeHTTP(w, httptest.NewRequest(tc.method, tc.target, nil))
			if w.Code != tc.status {
				t.Errorf("got status %d, want %d", w.Code, tc.status)
			}
			if tc.target == "/" && w.Header().Get("Location") != "/?view=usage" {
				t.Errorf("wrong redirect: %q", w.Header().Get("Location"))
			}
		})
	}
	if n := forwarded.Load(); n != 0 {
		t.Fatalf("local routes sent %d requests upstream", n)
	}
}

func TestUpstreamFailuresStayPrivate(t *testing.T) {
	proxy := testProxy(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", testCookie+"="+testKey)
		switch r.URL.Query().Get("period") {
		case "today":
			http.Redirect(w, r, "/private-status?k="+testKey, http.StatusSeeOther)
		case "7d":
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, `<html>private sign-in page</html>`)
		case "30d":
			http.Error(w, testKey, http.StatusUnauthorized)
		case "all":
			io.WriteString(w, `{"bucket":"week","calls":0,"series":null}`)
		}
	})
	for _, period := range []string{"today", "7d", "30d"} {
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/usage?period="+period, nil))
		if w.Code != http.StatusBadGateway || w.Header().Get("Location") != "" || w.Header().Get("Set-Cookie") != "" || strings.Contains(w.Body.String(), testKey) {
			t.Errorf("unsafe response for period %q: status %d, body %s", period, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	proxy.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/api/usage?period=all", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" || w.Body.Len() != 0 {
		t.Errorf("unexpected HEAD response: %d %s", w.Code, w.Body.String())
	}
}

func TestDefaultQuotaReads(t *testing.T) {
	t.Setenv("USAGE_PROXY_QUOTAS", "")
	if err := os.Unsetenv("USAGE_PROXY_QUOTAS"); err != nil {
		t.Fatal(err)
	}
	const quotaJSON = `[{"provider":"codex","user":"example@example.test","windows":[{"name":"5 hours","used":25}]}]`
	const historyJSON = `[{"provider":"codex","user":"example@example.test","lines":[{"name":"5 hours","points":[{"at":"2026-11-01T00:00:00Z","left":75}]}]}]`
	proxy := testProxy(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/magpie/api/usage/quotas":
			if r.URL.RawQuery != "" {
				t.Errorf("forwarded quota refresh query: %s", r.URL.RawQuery)
			}
			w.Header().Set("X-Magpie-Reading", "1")
			io.WriteString(w, quotaJSON)
		case "/magpie/api/usage/quotas/history":
			if r.URL.RawQuery != "days=45" {
				t.Errorf("unexpected quota history query: %s", r.URL.RawQuery)
			}
			io.WriteString(w, historyJSON)
		default:
			t.Errorf("unexpected upstream path: %s", r.URL.Path)
		}
	})
	proxy.forwardQuotas = quotaReadsEnabled()
	for _, tc := range []struct{ path, body, reading string }{
		{"/api/usage/quotas?asked=1&all=1", quotaJSON, "1"},
		{"/api/usage/quotas/history?days=45&extra=1", historyJSON, ""},
	} {
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != http.StatusOK || w.Body.String() != tc.body || w.Header().Get("X-Magpie-Reading") != tc.reading {
			t.Errorf("quota read %s: %d %s, reading %q", tc.path, w.Code, w.Body.String(), w.Header().Get("X-Magpie-Reading"))
		}
	}
}

func TestQuotaReadsDisabled(t *testing.T) {
	t.Setenv("USAGE_PROXY_QUOTAS", "0")
	proxy := testProxy(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("disabled quota read reached upstream: %s", r.URL.Path)
	})
	proxy.forwardQuotas = quotaReadsEnabled()
	for _, path := range []string{"/api/usage/quotas", "/api/usage/quotas/history?days=45"} {
		w := httptest.NewRecorder()
		proxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || w.Body.String() != "[]" {
			t.Errorf("disabled quota read %s: %d %s", path, w.Code, w.Body.String())
		}
	}
}
