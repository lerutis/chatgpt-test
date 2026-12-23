package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	f := Feed{Rules: []Rule{{Title: "Kust och Hav", Pixels: 2160, HEVC: true, HDR: true, NoDV: true}, {Title: "Skog", Pixels: 1080, Exclude: "cam"}}}
	for title, want := range map[string]bool{"Kust.och.Hav.S01E01.2160p.HEVC.HDR10": true, "Kust.och.Hav.S01E01.2160p.HEVC.HDR10.DV": false, "Skog.S01E01.1080p": true, "Skog.S01E01.1080p.cam": false, "Skogen.1080p": false, "Kust och Hav 1080p hevc hdr": false} {
		if match(&f, title) != want {
			t.Fatal(title)
		}
	}
}
func TestPlexAPI(t *testing.T) {
	t.Chdir(t.TempDir())
	old := plexBase
	oldD := d
	defer func() { plexBase = old; d = oldD; resetPlex() }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Plex-Token") != "valid" {
			http.Error(w, "denied", 401)
			return
		}
		var v string
		switch r.URL.Path {
		case "/library/sections":
			v = `"Directory":[{"key":"1","type":"movie"},{"key":"2","type":"show"}]`
		case "/library/sections/1/all":
			v = `"Metadata":[{"title":"Test","year":2024,"Media":[{"videoResolution":"1080"}]}]`
		case "/library/sections/2/all":
			if r.URL.Query().Get("type") != "4" {
				http.Error(w, "type", 400)
				return
			}
			n := 1
			if r.URL.Query().Get("X-Plex-Container-Start") == "1" {
				n = 2
			}
			v = fmt.Sprintf(`"totalSize":2,"Metadata":[{"grandparentTitle":"Hav","parentIndex":1,"index":%d,"Media":[{"videoResolution":"4k"}]}]`, n)
		case "/status/sessions":
			v = `"Metadata":[{"Player":{"state":"playing"}},{"Player":{"state":"paused"}}]`
		default:
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"MediaContainer":{`+v+`}}`)
	}))
	defer srv.Close()
	plexBase = srv.URL
	if _, e := library("bad"); e == nil {
		t.Fatal("auth")
	}
	d.Config.Plex = true
	d.Config.PlexToken = "valid"
	mu.Lock()
	plexTick()
	mu.Unlock()
	for i := 0; i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		ok := plex.Playing == 1 && plex.Count == 3
		mu.Unlock()
		if ok {
			break
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if plex.Playing != 1 || plex.Count != 3 || !strings.Contains(plexTitles["hav s1e2"], "2160p") {
		t.Fatal(plex, plexTitles)
	}
	x := Item{Title: "Test.2024.2160p", ID: "test", Kind: "Film"}
	if !strings.Contains(duplicate(x, knownTitles()), "Högre") {
		t.Fatal(plexTitles)
	}
	d.History = map[string]string{}
	d.Feeds = []*Feed{{Include: "Test", Items: []Item{x}}}
	refreshUpgrades()
	if d.History[x.ID] != review {
		t.Fatal("quality")
	}
}
func TestSpeedRestore(t *testing.T) {
	if !window("23:00", "03:00", "00:45") || window("23:00", "03:00", "03:00") || !window("09:00", "10:00", "09:00") {
		t.Fatal("schedule")
	}
	t.Chdir(t.TempDir())
	saved, old := d, offline
	defer func() { d = saved; offline = old; defaultDir = ""; resetPlex() }()
	var lock sync.Mutex
	orig := M{"speed-limit-down": float64(9000), "speed-limit-down-enabled": false, "speed-limit-up": float64(100), "speed-limit-up-enabled": true}
	var sets []M
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v struct {
			Method    string
			Arguments M
		}
		json.NewDecoder(r.Body).Decode(&v)
		lock.Lock()
		defer lock.Unlock()
		if v.Method == "session-set" {
			sets = append(sets, v.Arguments)
		}
		json.NewEncoder(w).Encode(M{"result": "success", "arguments": orig})
	}))
	defer srv.Close()
	d.Config.Port = srv.Listener.Addr().(*net.TCPAddr).Port
	offline = ""
	d.Config.StreamLimit = true
	plex.Playing = 1
	plex.LastPlay = now()
	speedTick()
	speedTick()
	plex.Playing = 0
	speedTick()
	lock.Lock()
	defer lock.Unlock()
	if len(sets) != 2 || sets[0]["speed-limit-up"] != float64(100) || !reflect.DeepEqual(sets[1], orig) || d.Previous != nil {
		t.Fatal(sets)
	}
}
func TestDisk(t *testing.T) {
	dir := t.TempDir()
	v := volume(dir)
	if v.Error != "" || v.Free == 0 {
		t.Fatal(v)
	}
	tr := Torrent{TotalSize: int64(v.Free * 6 / 10), DownloadDir: dir, Files: []File{{Name: "film.rar"}}}
	c := Config{CheckDisk: true}
	if capacity(tr, c) != nil {
		t.Fatal("single")
	}
	c.Unpack = true
	if capacity(tr, c) == nil {
		t.Fatal("double")
	}
}
func TestRestart(t *testing.T) {
	t.Chdir(t.TempDir())
	saved := d
	defer func() { listen(false); d = saved }()
	if e := listen(true); e != nil {
		t.Fatal(e)
	}
	code := pairing
	d.Profiles = map[string]Profile{"hem": {"localhost", code}}
	d.Last = "hem"
	if e := save(); e != nil {
		t.Fatal(e)
	}
	listen(false)
	time.Sleep(50 * time.Millisecond)
	d = Data{}
	if e := readData(); e != nil {
		t.Fatal(e)
	}
	if e := listen(true); e != nil || pairing != code || d.Profiles[d.Last].Code != code {
		t.Fatal("reconnect", e)
	}
	if _, e := os.Stat("state.bin"); e != nil {
		t.Fatal(e)
	}
}
func TestSeven(t *testing.T) {
	if seven() == "" {
		t.Skip("7-Zip saknas")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	os.WriteFile("Kust.mkv", []byte("video"), 0600)
	os.WriteFile("Kust.srt", []byte("text"), 0600)
	cmd := exec.Command(seven(), "a", "serie.7z", "Kust.mkv", "Kust.srt")
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
	os.Remove("Kust.mkv")
	os.Remove("Kust.srt")
	_, list, e := extract(Torrent{Name: "Kust", HashString: hash("7z"), DownloadDir: dir}, []string{"serie.7z"}, "")
	if e != nil || len(list) != 2 {
		t.Fatal(e, list)
	}
	b, _ := os.ReadFile("Kust.mkv")
	if string(b) != "video" {
		t.Fatal("fil")
	}
}
func TestSpaceBeforeStart(t *testing.T) {
	dir := t.TempDir()
	saved := d
	defer func() { d = saved }()
	var lock sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v struct {
			Method    string
			Arguments M
		}
		json.NewDecoder(r.Body).Decode(&v)
		lock.Lock()
		defer lock.Unlock()
		calls = append(calls, v.Method)
		if v.Method == "torrent-add" && v.Arguments["paused"] != true {
			t.Error("not paused")
		}
		json.NewEncoder(w).Encode(M{"result": "success", "arguments": M{"torrent-added": M{"hashString": "id"}, "torrents": []M{{"hashString": "id", "totalSize": 100, "downloadDir": dir}}}})
	}))
	defer srv.Close()
	d.Config.Port = srv.Listener.Addr().(*net.TCPAddr).Port
	d.Config.CheckDisk = true
	d.Config.Reserve = int(volume(dir).Free/gib) + 1
	if e := addChecked(M{}); e == nil {
		t.Fatal("disk")
	}
	d.Config.Reserve = 0
	if e := addChecked(M{}); e != nil {
		t.Fatal(e)
	}
	lock.Lock()
	defer lock.Unlock()
	if strings.Join(calls, ",") != "torrent-add,torrent-get,torrent-add,torrent-get,torrent-start" {
		t.Fatal(calls)
	}
}
