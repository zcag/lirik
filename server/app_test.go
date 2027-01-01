package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/zcag/lirik/hub"
)

func TestAppIsOfferedOnlyWhenThere(t *testing.T) {
	web := fstest.MapFS{"index.html": {Data: []byte("web page")}}
	app := fstest.MapFS{"version.json": {Data: []byte(`{"versionCode":9}`)}, "notes.txt": {Data: []byte("mine")}}
	get := func(s *Server, path string) (int, string, string) {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Header().Get("Content-Type"), w.Body.String()
	}
	with := &Server{Hub: &hub.Hub{}, Web: web, App: app}
	if code, kind, body := get(with, "/app/version.json"); code != http.StatusOK || kind != "application/json" || body != `{"versionCode":9}` {
		t.Fatalf("version.json: %d %s %s", code, kind, body)
	}
	for _, path := range []string{"/app/lirik.apk", "/app/notes.txt", "/app/"} {
		if code, _, _ := get(with, path); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", path, code)
		}
	}
	if code, _, _ := get(&Server{Hub: &hub.Hub{}, Web: web}, "/app/version.json"); code != http.StatusNotFound {
		t.Errorf("without an app: %d, want 404", code)
	}
}
