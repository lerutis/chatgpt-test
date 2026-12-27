package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestSitePaths(t *testing.T) {
	for i, s := range sites {
		q := siteTask{Action: "query", ID: s.ID, Query: "Åre & Sol"}
		p := sitePath(q)
		if !strings.HasPrefix(p, []string{"/api/v1/torrents?", "/torrents/browse/list/", "/t.json?"}[i]) || !strings.Contains(p, "%26") {
			t.Fatal(p)
		}
		q.Action = "get"
		q.Number = "123"
		q.File = "Example 1.torrent"
		if !strings.HasPrefix(sitePath(q), []string{"/api/v1/torrents/download/123", "/download/123/Example%201.torrent", "/download.php/123/123.torrent"}[i]) {
			t.Fatal(sitePath(q))
		}
		q.Number = "../123"
		if sitePath(q) != "" {
			t.Fatal("invalid id")
		}
	}
	if sitePath(siteTask{Action: "get", ID: -2, Number: "1", File: "../private"}) != "" {
		t.Fatal("invalid file")
	}
}
func TestSiteSession(t *testing.T) {
	old, prev := d, choices
	defer func() { d, choices = old, prev }()
	choices = map[string]choice{}
	d = Data{Sites: map[int]bool{-1: true}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { siteSocket(w, r, "test-secret") }))
	defer srv.Close()
	address := "ws" + strings.TrimPrefix(srv.URL, "http")
	if c, _, e := websocket.DefaultDialer.Dial(address, http.Header{"Origin": []string{"https://example.invalid"}, "X-Sund": []string{"test-secret"}}); e == nil {
		c.Close()
		t.Fatal("browser connected")
	}
	c, _, e := websocket.DefaultDialer.Dial(address, http.Header{"X-Sund": []string{"test-secret"}})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	for i := 0; i < 100 && !desktopConnected(); i++ {
		time.Sleep(time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go func() {
		for {
			var task siteTask
			if c.ReadJSON(&task) != nil {
				return
			}
			answer := siteResponse{Ref: task.Ref, Code: "ok"}
			if task.Action == "query" {
				answer.Rows = []siteRow{{Number: "4321", Title: "Example.S02E03.1080p", Seeders: 5, Kind: "TV", Free: true}}
			}
			if task.Action == "get" && task.Number == "4321" {
				answer.Data = base64.StdEncoding.EncodeToString([]byte(exampleTorrent))
			}
			if c.WriteJSON(answer) != nil {
				return
			}
		}
	}()
	if result := lookup(ctx, "Example", []int{-3}, false, 10, ""); len(result.Hits) != 0 {
		t.Fatal("disabled site")
	}
	result := lookup(ctx, "Example", nil, true, 10, "TV")
	if len(result.Hits) != 1 || !result.Hits[0].Free || result.Hits[0].Source != "Superbits" {
		t.Fatal(result)
	}
	b, _ := json.Marshal(result)
	if strings.Contains(string(b), "4321") {
		t.Fatal("site request leaked")
	}
	if _, e = nativeGrab(choices[result.Hits[0].Ref].Item.Link); e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	handleSite(w, httptest.NewRequest("POST", "/", nil), Request{Kind: "login", ID: "-1"}, false)
	if w.Code != 403 {
		t.Fatal("remote login")
	}
}
