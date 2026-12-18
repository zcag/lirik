package server

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/zcag/lirik/hub"
	"github.com/zcag/lirik/store"
)

func embedTest(t *testing.T, origins ...string) (*httptest.Server, string) {
	d := t.TempDir()
	st, err := store.Open(filepath.Join(d, "lirik.db"), filepath.Join(d, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h := &hub.Hub{Store: st}
	if err := h.Start(ctx); err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{"index.html": {Data: []byte("app")}, "embed.html": {Data: []byte("card")}}
	srv := httptest.NewServer((&Server{Hub: h, Web: fs.FS(web), EmbedOrigins: origins}).Handler())
	t.Cleanup(func() { srv.Close(); cancel(); st.Close() })
	tok, err := st.NewToken(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	return srv, tok
}

func TestEmbedMayBeFramedOnlyByItsOrigins(t *testing.T) {
	srv, _ := embedTest(t, "https://home.example.com", "http://guests.example")
	for _, path := range []string{"/embed?theme=dark", "/nowplaying/embed", "/embed.html"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if got := res.Header.Get("Content-Security-Policy"); got != "frame-ancestors 'self' https://home.example.com http://guests.example" || string(body) != "card" {
			t.Errorf("%s: CSP %q, body %q", path, got, body)
		}
	}
	res, _ := http.Get(srv.URL + "/")
	res.Body.Close()
	if got := res.Header.Get("Content-Security-Policy"); got != "" {
		t.Errorf("the app has a CSP %q; only the embed should", got)
	}

	open, _ := embedTest(t)
	res, _ = http.Get(open.URL + "/embed")
	res.Body.Close()
	if got := res.Header.Get("Content-Security-Policy"); got != "" {
		t.Errorf("without origins any page may frame it, got CSP %q", got)
	}
}

func TestSignInCookieReachesFramesOverHTTPSOnly(t *testing.T) {
	srv, tok := embedTest(t)
	login := func(proto string) *http.Cookie {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/login", strings.NewReader(`{"token":"`+tok+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if proto != "" {
			req.Header.Set("X-Forwarded-Proto", proto)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.Cookies()[0]
	}
	if c := login("https"); c.SameSite != http.SameSiteNoneMode || !c.Secure {
		t.Errorf("over HTTPS the cookie is SameSite=%v Secure=%v, want None and Secure", c.SameSite, c.Secure)
	}
	if c := login(""); c.SameSite != http.SameSiteLaxMode || c.Secure {
		t.Errorf("over HTTP the cookie is SameSite=%v Secure=%v, want Lax", c.SameSite, c.Secure)
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/me", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.AddCookie(&http.Cookie{Name: cookie, Value: tok})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if cs := res.Cookies(); len(cs) != 1 || cs[0].SameSite != http.SameSiteNoneMode {
		t.Errorf("a signed in browser asking who it is gets its cookie renewed as SameSite=None, got %v", cs)
	}
}

func TestOtherSitesCannotChangeThingsWithTheCookie(t *testing.T) {
	srv, tok := embedTest(t)
	post := func(site string, auth func(*http.Request)) int {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/player/refresh", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Sec-Fetch-Site", site)
		auth(req)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	byCookie := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: cookie, Value: tok}) }
	byToken := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
	if code := post("cross-site", byCookie); code != http.StatusForbidden {
		t.Errorf("another site posting with the cookie got %d, want 403", code)
	}
	if code := post("same-origin", byCookie); code != http.StatusNoContent {
		t.Errorf("lirik's own page (the embed included) posting with the cookie got %d, want 204", code)
	}
	if code := post("cross-site", byToken); code != http.StatusNoContent {
		t.Errorf("a token from anywhere got %d, want 204", code)
	}
}

func TestTheOwnerGetsALinkKeyForThePublicControls(t *testing.T) {
	srv, tok := embedTest(t)
	call := func(method, path, body string, out any) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	var share hub.ShareInfo
	call(http.MethodPut, "/api/v1/share", `{"passcode":"","controlPasscode":"2468"}`, &share)
	if share.ControlKey == "" || share.ControlKey == "2468" {
		t.Fatalf("control key %q", share.ControlKey)
	}
	var keys hub.Keys
	call(http.MethodPost, "/nowplaying/unlock", `{"passcode":"2468"}`, &keys)
	if keys.Control != share.ControlKey {
		t.Errorf("unlocking gives %q, the owner was shown %q", keys.Control, share.ControlKey)
	}
	var page struct{ Controls string }
	call(http.MethodGet, "/nowplaying/state?c="+share.ControlKey, "", &page)
	if page.Controls != "on" {
		t.Errorf("a page with the key in its address has controls %q, want on", page.Controls)
	}
}
