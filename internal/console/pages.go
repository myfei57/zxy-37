package console

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed pages/*.html
var pagesFS embed.FS

var pages = map[string]string{
	"devices":  "pages/devices.html",
	"features": "pages/features.html",
	"models":   "pages/models.html",
	"alerts":   "pages/alerts.html",
}

// handlePage serves one embedded control page.
func (s *Server) handlePage(name string) http.HandlerFunc {
	path := pages[name]
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(pagesFS, path)
		if err != nil {
			writeError(w, http.StatusNotFound, "page not found")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
