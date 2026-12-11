package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zcag/lirik/hub"
	"github.com/zcag/lirik/store"
)

func mcpTest(t *testing.T) (*httptest.Server, *store.Store) {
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
	srv := httptest.NewServer((&Server{Hub: h}).Handler())
	t.Cleanup(func() { srv.Close(); cancel(); st.Close() })
	return srv, st
}

func rpc(t *testing.T, url, token, session string, msg map[string]any) (*http.Response, string) {
	t.Helper()
	msg["jsonrpc"] = "2.0"
	b, _ := json.Marshal(msg)
	req, _ := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
		req.Header.Set("Mcp-Protocol-Version", "2025-06-18")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	body.ReadFrom(res.Body)
	res.Body.Close()
	return res, body.String()
}

func mcpSession(t *testing.T, url, token string) string {
	t.Helper()
	res, _ := rpc(t, url, token, "", map[string]any{"id": 1, "method": "initialize", "params": map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}}})
	id := res.Header.Get("Mcp-Session-Id")
	if res.StatusCode != http.StatusOK || id == "" {
		t.Fatalf("initialize: %s", res.Status)
	}
	rpc(t, url, token, id, map[string]any{"method": "notifications/initialized"})
	return id
}

func TestMCPSessionsLeftOpenAreDroppedOnceIdle(t *testing.T) {
	defer func(d time.Duration) { mcpIdle = d }(mcpIdle)
	mcpIdle = 200 * time.Millisecond
	srv, st := mcpTest(t)
	tok, _ := st.NewToken(context.Background(), "agent")
	id := mcpSession(t, srv.URL, tok)
	if res, _ := rpc(t, srv.URL, tok, id, map[string]any{"id": 2, "method": "tools/list"}); res.StatusCode != http.StatusOK {
		t.Fatalf("a fresh session: %s", res.Status)
	}
	time.Sleep(4 * mcpIdle)
	if res, _ := rpc(t, srv.URL, tok, id, map[string]any{"id": 3, "method": "tools/list"}); res.StatusCode != http.StatusNotFound {
		t.Fatalf("a session left idle is still served: %s", res.Status)
	}
}

func TestMCPSessionsOfClientsThatAreGoneAreDroppedOnceUnpinged(t *testing.T) {
	defer func(d time.Duration) { mcpPing = d }(mcpPing)
	mcpPing = 100 * time.Millisecond
	srv, st := mcpTest(t)
	tok, _ := st.NewToken(context.Background(), "agent")
	id := mcpSession(t, srv.URL, tok)
	time.Sleep(10 * mcpPing)
	if res, _ := rpc(t, srv.URL, tok, id, map[string]any{"id": 2, "method": "tools/list"}); res.StatusCode != http.StatusNotFound {
		t.Fatalf("a session nobody answers pings for is still served: %s", res.Status)
	}
}

func TestMCPToolCallsAreByTheTokenThatMadeThem(t *testing.T) {
	srv, st := mcpTest(t)
	for _, name := range []string{"first", "second"} {
		tok, _ := st.NewToken(context.Background(), name)
		id := mcpSession(t, srv.URL, tok)
		res, body := rpc(t, srv.URL, tok, id, map[string]any{"id": 2, "method": "tools/call", "params": map[string]any{
			"name": "flag_lyrics", "arguments": map[string]any{"title": "Song of " + name, "artist": "Someone", "problem": "missing",
				"session": "", "album": "", "durationMs": 0, "audioMs": 0, "note": "", "atMs": nil}}})
		if res.StatusCode != http.StatusOK || !strings.Contains(body, `\"by\":\"`+name+`\"`) {
			t.Fatalf("flag by %s: %s %s", name, res.Status, body)
		}
	}
}
