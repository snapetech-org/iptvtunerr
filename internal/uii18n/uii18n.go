// Package uii18n serves the browser translator used by the server-rendered and
// legacy deck pages.
package uii18n

import (
	"embed"
	"net/http"
	"path"
	"strings"
)

//go:embed translate.js locales/*.json
var files embed.FS

// Handler serves <prefix>i18n.js and <prefix>i18n/<language>.json.
func Handler(prefix string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name, contentType := "", "application/json; charset=utf-8"
		switch rest := strings.TrimPrefix(r.URL.Path, prefix); {
		case rest == "i18n.js":
			name, contentType = "translate.js", "application/javascript; charset=utf-8"
		case strings.HasPrefix(rest, "i18n/") && strings.HasSuffix(rest, ".json"):
			name = path.Join("locales", path.Base(rest))
		}
		body, err := files.ReadFile(name)
		if name == "" || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(body)
	})
}
