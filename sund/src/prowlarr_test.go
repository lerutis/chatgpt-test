package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf16"

	dg "github.com/bwmarrin/discordgo"
)

func TestPrefixOnly(t *testing.T) {
	for _, s := range []string{"Hej, hur mår du?", "Fjorden", "!film", "!filmstrul abc", "jag såg !tv Fjorden", "!sök https://example.invalid", "!tv hej\nabc"} {
		if q, _ := botQuery(s); q != "" {
			t.Error("unexpected query", s)
		}
	}
	for s, want := range map[string]string{"!film Fjorden": "Film", "!TV Fjorden": "TV", "!sök Fjorden": "", "!sok Fjorden": ""} {
		if q, k := botQuery(s); q != "Fjorden" || k != want {
			t.Error(s, q, k)
		}
	}
}
func TestCatalog(t *testing.T) {
	old, client, prior := d, catalogHTTP, choices
	defer func() { d, catalogHTTP, choices = old, client, prior }()
	choices = map[string]choice{}
	const secret = "private-key-for-test-only"
	d = Data{Catalog: CatalogConfig{Key: secret, Sources: []Source{{ID: 3, Name: "Example", Enabled: true}}}, Feeds: []*Feed{{Items: []Item{demoFilm("rss", "Fjorden.2020.720p")}}}}
	catalogHTTP = &http.Client{Transport: botTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "127.0.0.1:9696" || r.Header.Get("X-Api-Key") != secret {
			t.Error("wrong origin or header")
		}
		resp := ""
		switch r.URL.Path {
		case "/api/v1/indexer":
			resp = `[{"id":3,"name":"Example","protocol":"torrent","enable":true,"fields":[{"value":"secret-cookie"}]},{"id":4,"protocol":"usenet"}]`
		case "/api/v1/indexerstatus":
			resp = `[{"indexerId":3}]`
		case "/api/v1/search":
			if r.URL.Query().Get("indexerIds") != "3" || r.URL.Query().Get("query") != "Fjorden" {
				t.Error("wrong filter")
			}
			resp = `[{"indexerId":3,"title":"Fjorden.S02E01.1080p","protocol":"torrent","downloadUrl":"http://127.0.0.1:9696/3/download?apikey=private-key-for-test-only&link=hidden-link","indexerFlags":["freeleech"],"seeders":14,"size":5000000},{"indexerId":3,"title":"Fjorden.bad","protocol":"torrent","downloadUrl":"https://example.invalid/3/download?link=hidden-link"}]`
		case "/3/download":
			resp = exampleTorrent
		default:
			t.Error("unexpected path", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(resp))}, nil
	})}
	ctx := context.Background()
	src, e := probe(ctx, secret)
	if e != nil || len(src) != 1 || !src[0].Blocked {
		t.Fatal(src, e)
	}
	for _, a := range []string{"state", "probe", "preview"} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:9284/api", strings.NewReader(`{"Action":"`+a+`","Value":"`+map[string]string{"preview": "Fjorden"}[a]+`"}`))
		r.Header.Set("X-Sund", key)
		w := httptest.NewRecorder()
		handle(w, r, key, true)
		s := w.Body.String()
		if w.Code != 200 || strings.Contains(s, secret) || strings.Contains(s, "hidden-link") || strings.Contains(s, "secret-cookie") {
			t.Fatal("secret or status", a, w.Code)
		}
		if a == "preview" {
			var v searchReply
			if json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v.Hits) != 2 {
				t.Fatal("combined results")
			}
		}
	}
	if got := lookup(ctx, "Fjorden", []int{4}, false, 10, ""); len(got.Hits) != 0 {
		t.Fatal("unapproved source")
	}
	tv := lookup(ctx, "Fjorden", nil, true, 10, "TV")
	if len(tv.Hits) != 1 || !tv.Hits[0].Free || *tv.Hits[0].Seeders != 14 {
		t.Fatal(tv)
	}
	if _, e := grabLocal(secret, choices[tv.Hits[0].Ref].Item.Link); e != nil {
		t.Fatal(e)
	}
	if got := lookup(ctx, "Fjorden", nil, true, 10, "Film"); len(got.Hits) != 1 || got.Hits[0].Source != "RSS" {
		t.Fatal(got)
	}
}
func TestTenChoices(t *testing.T) {
	hits := make([]MovieHit, 10)
	for i := range hits {
		hits[i] = MovieHit{Title: strings.Repeat("𐐀", 146), Source: strings.Repeat("s", 120), Pixels: 2160}
	}
	text, parts := suggestions(hits, "key", "")
	if len(utf16.Encode([]rune(text))) > 2000 || !strings.Contains(text, "**10.**") || len(parts) != 3 {
		t.Fatal(text)
	}
	for i, n := range []int{5, 5, 1} {
		if len(parts[i].(dg.ActionsRow).Components) != n {
			t.Fatal("wrong number of buttons")
		}
	}
	id := parts[1].(dg.ActionsRow).Components[4].(dg.Button).CustomID
	b := bot{cfg: DiscordSettings{Channel: "c"}, tickets: map[string]*ticket{"key": {Owner: "a", Guild: "g", Message: "m", Hits: hits, Until: now() + 120, Choice: -1}}}
	if _, ok := b.take(id, "b", "g", "c", "m"); ok {
		t.Fatal("not owner")
	}
	if _, ok := b.take(id, "a", "g", "c", "m"); !ok || b.tickets["key"].Choice != 9 {
		t.Fatal("last selection failed")
	}
}

func TestPrefer2160BeforeLimit(t *testing.T) {
	old, prev := d, choices
	defer func() { d, choices = old, prev }()
	choices = map[string]choice{}
	f := &Feed{}
	d = Data{Feeds: []*Feed{f}}
	for _, id := range strings.Split("abcdefghijk", "") {
		f.Items = append(f.Items, demoFilm(id, "Fjorden.2026.1080p."+id))
	}
	run := func() []MovieHit {
		return lookup(context.Background(), "Fjorden", nil, true, resultLimit, "").Hits
	}
	if hits := run(); len(hits) != 10 || hits[0].ID != "a" || hits[9].ID != "j" {
		t.Fatal(hits)
	}
	for _, label := range []string{"2160p", "4K", "UHD"} {
		f.Items = append(f.Items[:11], demoFilm("top", "Nya.Fjorden.2026."+label))
		if hits := run(); len(hits) != 10 || hits[0].ID != "top" || hits[1].ID != "a" {
			t.Fatal(label, hits)
		}
	}
	if prefer2160(MovieHit{Pixels: 2160, Score: 100000, Note: "Redan tillagd"}) {
		t.Fatal("duplicate promoted")
	}
}
