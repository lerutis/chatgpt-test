package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFeed(t *testing.T) {
	v, e := parse([]byte(`<rss><channel><item><title>Serie.S01E02.2025.1080p</title><enclosure url="https://example.org/a"/></item><item><title>Film.2024</title><link>https://example.org/b</link></item></channel></rss>`), "https://example.org/rss")
	if e != nil || len(v) != 2 || v[0].Kind != "TV" || v[1].Kind != "Film" || category("unknown") != "Standard" {
		t.Fatal(e, v)
	}
	f := &Feed{Include: "serie 1080p", Exclude: "sample"}
	if !match(f, v[0].Title) || match(f, v[0].Title+" sample") {
		t.Fatal("filter")
	}
}
func TestPlex(t *testing.T) {
	if len(inspect([]string{"Show/Season 02/Show.S01E01.mkv"})) != 1 || len(inspect([]string{"Show/Season 01/Show.S01E01.mkv"})) != 0 {
		t.Fatal("season")
	}
}
func TestZip(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"../bad.mkv", "good.mkv"} {
		f, _ := os.Create(filepath.Join(dir, "video.zip"))
		z := zip.NewWriter(f)
		w, _ := z.Create(name)
		w.Write([]byte("test"))
		z.Close()
		f.Close()
		dest, _, e := extract(Torrent{Name: "Video", DownloadDir: dir, HashString: hash(name)}, []string{"video.zip"}, filepath.Join(dir, "out"))
		if name == "good.mkv" {
			b, _ := os.ReadFile(filepath.Join(dest, name))
			if e != nil || string(b) != "test" {
				t.Fatal(e)
			}
		} else if e == nil {
			t.Fatal("directory escape")
		}
	}
}
func TestSessions(t *testing.T) {
	t.Chdir(t.TempDir())
	saved := d
	defer func() { d = saved }()
	var calls []M
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Transmission-Session-Id") != "test" {
			w.Header().Set("X-Transmission-Session-Id", "test")
			w.WriteHeader(409)
			return
		}
		var q M
		json.NewDecoder(r.Body).Decode(&q)
		calls = append(calls, q)
		w.Write([]byte(`{"result":"success","arguments":{}}`))
	}))
	defer mock.Close()
	d.Config.Port = mock.Listener.Addr().(*net.TCPAddr).Port
	d.Config.TV = "/tv"
	d.Config.Film = "/film"
	if e := listen(true); e != nil {
		t.Fatal(e)
	}
	defer listen(false)
	for _, remote := range []bool{false, true} {
		send := func(q Request) M {
			if remote {
				q.Host = "127.0.0.1"
				q.Code = pairing
			}
			b, _ := json.Marshal(q)
			r := httptest.NewRequest("POST", "http://127.0.0.1:9284/api", bytes.NewReader(b))
			r.Header.Set("X-Sund", key)
			w := httptest.NewRecorder()
			handle(w, r, key, true)
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var m M
			json.Unmarshal(w.Body.Bytes(), &m)
			return m
		}
		if send(Request{Action: "state"})["Here"] == remote {
			t.Fatal("session")
		}
		send(Request{Action: "folders", Value: t.TempDir()})
		send(Request{Action: "config", Config: d.Config})
		for _, kind := range []string{"TV", "Film"} {
			send(Request{Action: "link", Value: "magnet:?xt=urn:btih:" + strings.Repeat("a", 40), Kind: kind})
		}
		for _, a := range []string{"start", "stop", "verify", "remove"} {
			send(Request{Action: a, IDs: []string{"abc"}})
		}
		if remote {
			send(Request{Action: "remote", Enable: false})
		}
	}
	if len(calls) != 12 || !reflect.DeepEqual(calls[:6], calls[6:]) || calls[0]["arguments"].(map[string]any)["download-dir"] != "/tv" || calls[1]["arguments"].(map[string]any)["download-dir"] != "/film" || d.Remote {
		t.Fatal(calls)
	}
}
func TestBeside(t *testing.T) {
	dir := t.TempDir()
	var names []string
	for _, n := range []string{"a", "b"} {
		os.Mkdir(filepath.Join(dir, n), 0700)
		name := filepath.Join(n, "video.zip")
		names = append(names, name)
		f, _ := os.Create(filepath.Join(dir, name))
		z := zip.NewWriter(f)
		w, _ := z.Create("film.mkv")
		w.Write([]byte(n))
		z.Close()
		f.Close()
	}
	tr := Torrent{Name: "Video", DownloadDir: dir, HashString: hash("video")}
	_, _, e := extract(tr, names, "")
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{"a", "b"} {
		b, _ := os.ReadFile(filepath.Join(dir, n, "film.mkv"))
		if string(b) != n {
			t.Fatal(n)
		}
	}
	if _, _, e = extract(tr, names, ""); e == nil {
		t.Fatal("overwrite")
	}
}
func TestReview(t *testing.T) {
	t.Chdir(t.TempDir())
	saved := d
	defer func() { d = saved }()
	d.History = map[string]string{}
	f := &Feed{Auto: true, Include: "Test"}
	x := Item{ID: "new", Title: "Test.S01E02.2160p", Kind: "TV"}
	known := map[string]string{identity("Test 1x02 1080p"): "Test 1x02 1080p"}
	if !strings.Contains(duplicate(x, known), "Högre") || identity("Film (2024) HD") != identity("Film.2024.2160p") || identity("Test.S01E03") == identity(x.Title) {
		t.Fatal(known, identity(x.Title))
	}
	for _, v := range []Item{x, {ID: "unknown", Title: "Test", Kind: "Standard"}} {
		d.History[v.ID] = "Väntar"
		automatic(f, v, known)
		if d.History[v.ID] != review {
			t.Fatal(v)
		}
	}
}
