package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWithStaticServesAssetsAndFallsBackToApp(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "_nuxt"), 0o755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("app-shell"), 0o644); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(dir, "_nuxt", "app.js"), []byte("asset"), 0o644); err != nil { t.Fatal(err) }
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted); _, _ = w.Write([]byte("api")) })
	handler := WithStatic(api, dir)
	tests := []struct { path string; status int; body string }{
		{path: "/", status: http.StatusOK, body: "app-shell"},
		{path: "/devices", status: http.StatusOK, body: "app-shell"},
		{path: "/_nuxt/app.js", status: http.StatusOK, body: "asset"},
		{path: "/_nuxt/missing.js", status: http.StatusNotFound},
		{path: "/api/v1/health", status: http.StatusAccepted, body: "api"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.status { t.Fatalf("status = %d, want %d", recorder.Code, test.status) }
			if test.body != "" && recorder.Body.String() != test.body { t.Fatalf("body = %q, want %q", recorder.Body.String(), test.body) }
		})
	}
}
