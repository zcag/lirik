package server

import (
	"io/fs"
	"net/http"
	"strings"
)

var appTypes = map[string]string{
	"version.json": "application/json",
	"lirik.apk":    "application/vnd.android.package-archive",
	"ca.crt":       "application/x-x509-ca-cert",
}

// appRoutes offers the Android app. They are open: a phone reads ca.crt
// before it trusts the server with a token, and the build is of public code.
func (s *Server) appRoutes() {
	s.mux.HandleFunc("GET /app/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/app/")
		kind, ok := appTypes[name]
		if ok && s.App != nil {
			_, err := fs.Stat(s.App, name)
			ok = err == nil
		}
		if !ok || s.App == nil {
			writeErr(w, http.StatusNotFound, "this lirik has no Android app to offer")
			return
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, s.App, name)
	})
}
