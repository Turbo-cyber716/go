package httpapi

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// WithStatic serves the Nuxt-generated site from the same process as the API.
func WithStatic(api http.Handler, directory string) http.Handler {
	files := http.FileServer(http.Dir(directory))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		candidate := filepath.Join(directory, filepath.FromSlash(clean))
		if info, err := os.Stat(candidate); err == nil {
			if info.IsDir() {
				if _, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil {
					files.ServeHTTP(w, r)
					return
				}
			} else {
				files.ServeHTTP(w, r)
				return
			}
		}
		if path.Ext(r.URL.Path) != "" || strings.HasPrefix(r.URL.Path, "/_nuxt/") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(directory, "index.html"))
	})
}
