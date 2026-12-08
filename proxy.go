package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

//go:embed readonly.css
var readonlyCSS []byte

//go:embed readonly.js
var readonlyJS []byte

//go:embed appearance-loader.js
var appearanceLoader []byte

//go:embed appearance-worker.js
var appearanceWorker []byte

const readonlyPath = "/_usage/readonly.css"
const readonlyScriptPath = "/_usage/readonly.js"
const loaderPath = "/_usage/appearance-loader.js"
const workerPath = "/_usage/appearance-worker.js"
const enhancementPath = "/_usage/appearance.js"

var assetPath = regexp.MustCompile(`^/(?:[A-Za-z0-9_-][A-Za-z0-9_.-]*/)*[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)

func (m *upstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Read-only endpoint", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.IsAbs() || r.URL.EscapedPath() != r.URL.Path || path.Clean(r.URL.Path) != r.URL.Path {
		http.NotFound(w, r)
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		http.Error(w, "Invalid query", http.StatusBadRequest)
		return
	}
	switch name := r.URL.Path; name {
	case "/":
		m.page(w, r, q)
	case "/api/usage":
		if !validUsageQuery(q) {
			http.Error(w, "Invalid Usage query", http.StatusBadRequest)
			return
		}
		m.forwardJSON(w, r, q)
	case "/api/state":
		// The shell calls this on start and focus. Keep local preferences in the
		// browser and provide only the empty collections the shell reads.
		writeBytes(w, r, "application/json", []byte(`{"settings":{},"agents":[],"profiles":[]}`))
	case "/api/usage/quotas":
		if m.forwardQuotas {
			// Only forward the ordinary read, even when the browser asks to
			// force a provider refresh.
			m.forwardJSON(w, r, nil)
			return
		}
		writeBytes(w, r, "application/json", []byte(`[]`))
	case "/api/usage/quotas/history":
		if m.forwardQuotas {
			m.forwardJSON(w, r, url.Values{"days": {q.Get("days")}})
			return
		}
		writeBytes(w, r, "application/json", []byte(`[]`))
	case "/api/usage/checkins/off":
		writeBytes(w, r, "application/json", []byte(`[]`))
	case "/boot.js":
		// Magpie generates this file from settings, including private gateway and
		// plugin configuration. The version comes from the current upstream HTML.
		if !validAssetQuery(q) {
			http.Error(w, "Invalid asset query", http.StatusBadRequest)
			return
		}
		version, _ := json.Marshal(q.Get("v"))
		writeBytes(w, r, "text/javascript; charset=utf-8", []byte(`window.bootPrefs = {web:true,version:`+string(version)+`};`))
	case readonlyPath:
		writeBytes(w, r, "text/css; charset=utf-8", readonlyCSS)
	case readonlyScriptPath:
		writeBytes(w, r, "text/javascript; charset=utf-8", readonlyJS)
	case loaderPath, workerPath, enhancementPath:
		if len(m.enhancement) == 0 {
			http.NotFound(w, r)
			return
		}
		script := m.enhancement
		switch name {
		case loaderPath:
			script = appearanceLoader
		case workerPath:
			script = appearanceWorker
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'")
		}
		writeBytes(w, r, "text/javascript; charset=utf-8", script)
	default:
		m.asset(w, r, name, q)
	}
}

func (m *upstream) forwardJSON(w http.ResponseWriter, r *http.Request, q url.Values) {
	res, err := m.get(r.Context(), r.Method, r.URL.Path, q, "")
	if err != nil {
		upstreamError(w)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || responseType(res) != "application/json" {
		upstreamError(w)
		return
	}
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	if res.Header.Get("X-Magpie-Reading") == "1" {
		w.Header().Set("X-Magpie-Reading", "1")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		io.Copy(w, res.Body)
	}
}

func (m *upstream) page(w http.ResponseWriter, r *http.Request, q url.Values) {
	if len(q) == 0 {
		http.Redirect(w, r, "/?view=usage", http.StatusFound)
		return
	}
	if len(q["view"]) != 1 || q.Get("view") != "usage" {
		http.NotFound(w, r)
		return
	}
	for key, values := range q {
		if len(values) != 1 || (key != "view" && key != "tab" && key != "period") ||
			(key == "tab" && values[0] != "usage") || (key == "period" && !validPeriod(values[0])) {
			http.Error(w, "Invalid Usage page query", http.StatusBadRequest)
			return
		}
	}
	if !q.Has("tab") {
		// The native page honors an explicit tab over its stored preference.
		q.Del("view")
		q.Set("tab", "usage")
		http.Redirect(w, r, "/?view=usage&"+q.Encode(), http.StatusFound)
		return
	}
	res, err := m.get(r.Context(), http.MethodGet, "/", q, "")
	if err != nil {
		upstreamError(w)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || responseType(res) != "text/html" {
		upstreamError(w)
		return
	}
	body, err := readBody(res.Body, 4<<20)
	if err != nil {
		upstreamError(w)
		return
	}
	if csp := res.Header.Get("Content-Security-Policy"); csp != "" {
		w.Header().Set("Content-Security-Policy", csp)
	}
	body = insertBefore(body, "</head>", `<link rel="stylesheet" href="`+readonlyPath+`"><script src="`+readonlyScriptPath+`"></script>`)
	if len(m.enhancement) > 0 {
		body = insertBefore(body, "</body>", `<script type="module" async src="`+loaderPath+`"></script>`)
	}
	writeBytes(w, r, "text/html; charset=utf-8", body)
}

func insertBefore(body []byte, closing, markup string) []byte {
	i := bytes.LastIndex(bytes.ToLower(body), []byte(closing))
	if i < 0 {
		return body
	}
	return bytes.Join([][]byte{body[:i], []byte(markup), body[i:]}, nil)
}

func (m *upstream) asset(w http.ResponseWriter, r *http.Request, name string, q url.Values) {
	if !allowedAsset(name) {
		http.NotFound(w, r)
		return
	}
	if !validAssetQuery(q) {
		http.Error(w, "Invalid asset query", http.StatusBadRequest)
		return
	}
	res, err := m.get(r.Context(), r.Method, name, q, r.Header.Get("If-None-Match"))
	if err != nil {
		upstreamError(w)
		return
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		http.NotFound(w, r)
		return
	}
	if kind := responseType(res); res.StatusCode != http.StatusNotModified && (res.StatusCode != http.StatusOK || kind == "" || !assetTypeMatches(name, kind)) {
		upstreamError(w)
		return
	}
	for _, key := range []string{"Content-Type", "Cache-Control", "ETag", "Last-Modified", "Content-Security-Policy"} {
		if value := res.Header.Get(key); value != "" {
			w.Header().Set(key, value)
		}
	}
	if path.Ext(name) == ".svg" {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	w.WriteHeader(res.StatusCode)
	if r.Method == http.MethodGet && res.StatusCode == http.StatusOK {
		io.Copy(w, res.Body)
	}
}

func validAssetQuery(q url.Values) bool {
	return len(q) == 0 || (len(q) == 1 && len(q["v"]) == 1 && len(q.Get("v")) <= 128)
}

// Magpie serves embedded assets at the root and in these static directories.
// Reserve its management namespaces, dynamic boot script and developer routes.
func allowedAsset(name string) bool {
	if !assetPath.MatchString(name) || name == "/dev.js" {
		return false
	}
	rel := strings.TrimPrefix(name, "/")
	dir, _, nested := strings.Cut(rel, "/")
	switch dir {
	case "plugins", "icons", "fonts":
		return nested && assetTypeMatches(name, "")
	}
	return !nested && assetTypeMatches(name, "")
}

func assetTypeMatches(name, received string) bool {
	var want string
	switch path.Ext(name) {
	case ".js", ".mjs":
		return received == "" || received == "text/javascript" || received == "application/javascript"
	case ".css":
		want = "text/css"
	case ".svg":
		want = "image/svg+xml"
	case ".jpg", ".jpeg":
		want = "image/jpeg"
	case ".png", ".gif", ".webp":
		want = "image/" + path.Ext(name)[1:]
	case ".ico":
		want = "image/x-icon"
	case ".woff", ".woff2", ".ttf":
		want = "font/" + path.Ext(name)[1:]
	case ".webm", ".mp4":
		want = "video/" + path.Ext(name)[1:]
	default:
		if name != "/manifest.json" {
			return false
		}
		return received == "" || received == "application/json" || received == "application/manifest+json"
	}
	return received == "" || received == want
}

func (m *upstream) get(ctx context.Context, method, name string, q url.Values, etag string) (*http.Response, error) {
	u := m.base.JoinPath(name)
	if name == "/" && !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	req.AddCookie(m.cookie)
	return m.client.Do(req)
}

func responseType(res *http.Response) string {
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	return kind
}

func readBody(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errors.New("response too large")
	}
	return body, nil
}

func writeBytes(w http.ResponseWriter, r *http.Request, kind string, body []byte) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method == http.MethodGet {
		w.Write(body)
	}
}

func upstreamError(w http.ResponseWriter) {
	http.Error(w, "Magpie Usage is unavailable", http.StatusBadGateway)
}
