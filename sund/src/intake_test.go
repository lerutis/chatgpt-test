package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const exampleTorrent = "d4:infod6:lengthi1e4:name4:test12:piece lengthi16384e6:pieces20:12345678901234567890ee"

func TestIntake(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "Blå fågel 2026.TORRENT")
	if e := os.WriteFile(file, []byte(exampleTorrent), 0600); e != nil {
		t.Fatal(e)
	}
	a := readAttachment(file)
	if a.Name != filepath.Base(file) || a.Problem != "" {
		t.Fatal(a)
	}
	if readAttachment("fel.txt").Problem == "" {
		t.Fatal("extension")
	}
	if _, e := torrentBytes(base64.StdEncoding.EncodeToString([]byte("not a torrent"))); e == nil {
		t.Fatal("type")
	}
	if _, e := torrentBytes(strings.Repeat("x", maxTorrent*4/3+1)); e == nil {
		t.Fatal("size")
	}
	if e := os.WriteFile(filepath.Join(dir, "import.key"), []byte(inboxKey), 0600); e != nil {
		t.Fatal(e)
	}
	sv := httptest.NewServer(http.HandlerFunc(receive))
	defer sv.Close()
	r, e := http.Post(sv.URL, "application/json", strings.NewReader("{}"))
	if e != nil {
		t.Fatal(e)
	}
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal(r.StatusCode)
	}
	inbox.last = time.Now()
	active, e := sendAttachments(sv.URL, []string{dir}, []attachment{a})
	if e != nil || !active {
		t.Fatal(e)
	}
	take := func() attachment {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "http://127.0.0.1:9284/api", strings.NewReader(`{"Action":"pickup","Enable":true}`))
		req.Header.Set("X-Sund", key)
		handle(rr, req, key, true)
		var item attachment
		if json.Unmarshal(rr.Body.Bytes(), &item) != nil {
			t.Fatal(rr.Body.String())
		}
		return item
	}
	if take() != a || take().Value != "" {
		t.Fatal("pickup")
	}
}
func TestLocations(t *testing.T) {
	old, def, tmp := d, defaultDir, incompleteDir
	defer func() { d = old; defaultDir = def; incompleteDir = tmp }()
	d.Config = Config{}
	defaultDir = `C:\Windows\ServiceProfiles\LocalService\Downloads`
	for _, k := range []string{"Film", "TV", "Standard"} {
		if _, e := destination(k); e == nil {
			t.Error(k)
		}
	}
	d.Config.Base = t.TempDir()
	d.Config.TV = t.TempDir()
	if p, _ := destination("TV"); p != d.Config.TV {
		t.Fatal(p)
	}
	if p, _ := destination("Film"); p != d.Config.Base {
		t.Fatal(p)
	}
	incompleteDir = defaultDir
	if e := addRouted(M{}, "Film", d.Config.Base); e == nil || !strings.Contains(e.Error(), "ofullständiga") {
		t.Fatal(e)
	}
}
func TestMoveAndFile(t *testing.T) {
	saved, tmp := d, incompleteDir
	defer func() { d = saved; incompleteDir = tmp }()
	dest, src := t.TempDir(), t.TempDir()
	d.Config = Config{TV: dest}
	incompleteDir = ""
	var called = make(chan M, 5)
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v struct {
			Method    string
			Arguments M
		}
		json.NewDecoder(r.Body).Decode(&v)
		var a = M{}
		if v.Method == "torrent-get" {
			a = M{"torrents": []Torrent{{HashString: "a", DownloadDir: src, Files: []File{{Name: "serie.mkv"}}}}}
		} else {
			called <- v.Arguments
		}
		json.NewEncoder(w).Encode(M{"result": "success", "arguments": a})
	}))
	defer mock.Close()
	d.Config.Port = mock.Listener.Addr().(*net.TCPAddr).Port
	q := Request{Action: "move", IDs: []string{"a"}, Sources: map[string]string{"a": src}, Targets: map[string]string{"a": dest}, Routes: map[string]string{"a": "TV"}}
	if e := action(q); e != nil {
		t.Fatal(e)
	}
	a := <-called
	if a["move"] != true || a["location"] != dest {
		t.Fatal(a)
	}
	os.WriteFile(filepath.Join(dest, "serie.mkv"), []byte("existing"), 0600)
	if e := action(q); e == nil {
		t.Fatal("collision")
	}
	raw := base64.StdEncoding.EncodeToString([]byte(exampleTorrent))
	if e := action(Request{Action: "file", Kind: "TV", Expected: dest, Value: raw}); e != nil {
		t.Fatal(e)
	}
	a = <-called
	if a["download-dir"] != dest || a["metainfo"] != raw {
		t.Fatal(a)
	}
}
func TestIntakeRemoteDenied(t *testing.T) {
	rr := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "https://example.invalid/open", bytes.NewBufferString("{}"))
	r.Header.Set("X-Sund-Import", inboxKey)
	handle(rr, r, key, false)
	io.Copy(io.Discard, rr.Body)
	if rr.Code != 403 {
		t.Fatal(rr.Code)
	}
}
