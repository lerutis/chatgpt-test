package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRSSArchiveRoundTrip(t *testing.T) {
	t.Chdir(t.TempDir())
	old := d
	defer func() { d = old }()
	f := &Feed{ID: "archive", URL: "https://example.invalid/rss"}
	d = Data{Feeds: []*Feed{f}}
	rows := []Item{{ID: "old", Title: "Skargarden.2001.720p"}}
	indexFeed(f, rows)
	rows = nil
	for i := 0; i < recentLimit; i++ {
		rows = append(rows, Item{ID: fmt.Sprint(i), Title: "Other.2024"})
	}
	indexFeed(f, rows)
	if len(f.archiveRows) != 1 {
		t.Fatal(len(f.archiveRows))
	}
	saveArchive(f)
	f.archiveRows = nil
	loadArchive(f)
	if hits := lookupArchive("skargarden"); len(hits) != 1 || hits[0].ID != "old" {
		t.Fatal(hits)
	}
	if _, ok := movieByID("old"); !ok {
		t.Fatal("missing")
	}
	f.Paused = true
	if len(lookupArchive("skargarden")) != 0 {
		t.Fatal("paused")
	}
	forgetArchive(f)
	loadArchive(f)
	if len(f.archiveRows) != 0 {
		t.Fatal("stale")
	}
}

func TestConnectSession(t *testing.T) {
	old := d
	defer func() { mu.Lock(); d = old; mu.Unlock() }()
	d = Data{ConnectKey: token()}
	srv := httptest.NewServer(http.HandlerFunc(connectSocket))
	defer srv.Close()
	address := "ws" + strings.TrimPrefix(srv.URL, "http")
	if c, _, e := websocket.DefaultDialer.Dial(address, http.Header{"Origin": []string{"https://example.invalid"}}); e == nil {
		c.Close()
		t.Fatal("untrusted")
	}
	for _, ok := range []bool{false, true} {
		c, _, err := websocket.DefaultDialer.Dial(address, http.Header{"Origin": []string{"chrome-extension://" + strings.Repeat("a", 32)}})
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.SetReadDeadline(time.Now().Add(4 * time.Second))
		var msg map[string]string
		if c.ReadJSON(&msg) != nil {
			t.Fatal("challenge")
		}
		n := token()
		value := msg["Challenge"] + "." + n + ".[-1]"
		secret := d.ConnectKey
		if !ok {
			secret = token()
		}
		c.WriteJSON(M{"IDs": []int{-1}, "Nonce": n, "Proof": proof(secret, "client."+value)})
		var answer struct {
			Denied bool
			Proof  string
		}
		if c.ReadJSON(&answer) != nil || answer.Denied == ok {
			t.Fatal("authentication")
		}
		if !ok {
			continue
		}
		if answer.Proof != proof(secret, "server."+value) || !linked(-1) || linked(-2) {
			t.Fatal("scope")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { _, e := siteDo(ctx, siteTask{Action: "query", ID: -1, Query: "Skargarden"}); done <- e }()
		var task struct{ Ref, Path string }
		if c.ReadJSON(&task) != nil || !strings.Contains(task.Path, "searchText=Skargarden") {
			t.Fatal("query")
		}
		c.WriteJSON(siteResponse{Ref: task.Ref, Code: "ok"})
		if e := <-done; e != nil {
			t.Fatal(e)
		}
		c.Close()
		for i := 0; i < 100 && linked(-1); i++ {
			time.Sleep(time.Millisecond)
		}
		if linked(-1) {
			t.Fatal("disconnect")
		}
	}
}

func TestCatalogTerms(t *testing.T) {
	if catalogTerms("Åland.S02E01.4K.HDR") != "Åland S02E01" || catalogTerms("4k") != "4k" {
		t.Fatal("edition")
	}
}
