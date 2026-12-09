package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Jclaw-AI/ai-call-notes/internal/notes"
)

func newServer(t *testing.T, token string) *httptest.Server {
	t.Helper()
	svc, err := notes.New(t.TempDir(), notes.Config{Language: "ja"})
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Notes: svc, AccessToken: token, TmpDir: t.TempDir(), APIRouterURL: "https://apirouter.jp/register",
		Static: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestAuth(t *testing.T) {
	ts := newServer(t, "secret-token")
	res, _ := http.Get(ts.URL + "/api/notes")
	if res.StatusCode != 401 {
		t.Fatalf("no token: %d", res.StatusCode)
	}
	req, _ := http.NewRequest("GET", ts.URL+"/api/notes", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("bearer: %d", res.StatusCode)
	}
	res, _ = http.Post(ts.URL+"/api/session", "application/json", strings.NewReader(`{"token":"secret-token"}`))
	if res.StatusCode != 200 || len(res.Cookies()) != 1 || !res.Cookies()[0].HttpOnly {
		t.Fatalf("session: %d", res.StatusCode)
	}
	res, _ = http.Get(ts.URL + "/")
	if res.StatusCode != 200 {
		t.Fatalf("static page needs no token: %d", res.StatusCode)
	}
}

func TestConfigAndRoomsDisabled(t *testing.T) {
	ts := newServer(t, "")
	res, _ := http.Get(ts.URL + "/api/config")
	var c map[string]any
	_ = json.NewDecoder(res.Body).Decode(&c)
	if c["transcription_ready"] != false || c["llm_ready"] != false || c["rooms"] != false || c["language"] != "ja" {
		t.Fatalf("config = %v", c)
	}
	res, _ = http.Post(ts.URL+"/api/rooms", "application/json", strings.NewReader(`{"title":"x","language":"ja"}`))
	if res.StatusCode != 503 {
		t.Fatalf("rooms without LiveKit: %d", res.StatusCode)
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/ask", strings.NewReader(`{"question":"q"}`))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 403 {
		t.Fatalf("cross-site write: %d", res.StatusCode)
	}
}
