package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// A slow background scan must neither serialize live requests nor overwrite
// the last good snapshot when a transfer command intervenes.
func TestLiveOvertakesScan(t *testing.T) {
	old, session, prior, rev := d.Config, sid, torrents, revision
	defer func() { d.Config, sid, torrents, revision = old, session, prior, rev }()
	blocked, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Arguments struct{ Fields []string } }
		json.NewDecoder(r.Body).Decode(&q)
		path := "/new"
		if slices.Contains(q.Arguments.Fields, "files") {
			close(blocked)
			<-release
			path = "/old"
		} else if slices.Contains(q.Arguments.Fields, "fileStats") || !slices.Contains(q.Arguments.Fields, "downloadDir") {
			t.Error("unexpected live fields", q.Arguments.Fields)
		}
		json.NewEncoder(w).Encode(M{"result": "success", "arguments": M{"torrents": []M{{"hashString": "a", "downloadDir": path}}}})
	}))
	defer server.Close()
	d.Config.Port = server.Listener.Addr().(*net.TCPAddr).Port
	torrents = []Torrent{{HashString: "a", DownloadDir: "/cached"}}
	go func() { poll(); close(done) }()
	defer func() {
		close(release)
		<-done
		if torrents[0].DownloadDir != "/cached" {
			t.Error("obsolete scan published")
		}
	}()
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("scan not started")
	}
	if !mu.TryLock() {
		t.Fatal("scan held command lock")
	}
	revision++
	mu.Unlock()
	req := httptest.NewRequest("POST", "http://127.0.0.1:9284/api", strings.NewReader(`{"Action":"live"}`))
	req.Header.Set("X-Sund", key)
	w := httptest.NewRecorder()
	handle(w, req, key, true)
	var response struct{ Torrents []Torrent }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Torrents) != 1 || response.Torrents[0].DownloadDir != "/new" {
		t.Fatal(w.Body.String())
	}
}
