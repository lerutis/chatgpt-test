package main

import (
	"context"
	"encoding/json"
	"fmt"
	dg "github.com/bwmarrin/discordgo"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func demoFilm(id, name string) Item {
	return Item{ID: id, Title: name, Kind: category(name), Link: "magnet:?xt=urn:btih:" + strings.Repeat("a", 40)}
}
func TestMovieIndex(t *testing.T) {
	old := d
	defer func() { d = old }()
	f := &Feed{}
	indexFeed(f, []Item{demoFilm("1", "Havet.2020.720p"), demoFilm("2", "Havet.S01E02.1080p"), demoFilm("3", "Havet.2020.2160p")})
	indexFeed(f, []Item{demoFilm("4", "Havet.2020.1080p"), demoFilm("1", "Havet.2020.720p"), demoFilm("5", "Havet https://example.invalid/?key=secret")})
	d.Feeds = []*Feed{f, {Paused: true, Items: []Item{demoFilm("6", "Havet.2026.2160p")}}, {Error: "401", Items: []Item{demoFilm("7", "Havet.2026.1080p")}}}
	hits := movies("havet 2020")
	if len(hits) != 3 || hits[0].ID != "3" {
		t.Fatal(hits)
	}
	if len(movies("havet")) != 4 || len(movies("hav")) != 4 {
		t.Fatal("filmer, serier och delord")
	}
	f.Paused = true
	if _, ok := movieByID("3"); ok {
		t.Fatal("paus")
	}
	for _, q := range []string{"https://example.org", "magnet:?xt=", "@everyone", "\n"} {
		if validQuery(q) {
			t.Error(q)
		}
	}
}
func TestDiscordOwnership(t *testing.T) {
	b := bot{cfg: DiscordSettings{Channel: "c"}, tickets: map[string]*ticket{}}
	put := func(until int64) { b.tickets["k"] = &ticket{"user", "guild", "msg", []MovieHit{{ID: "a"}}, until, -1} }
	put(now() + 300)
	for _, x := range [][]string{{"0", "other", "guild", "c", "msg"}, {"0", "user", "guild", "wrong", "msg"}, {"0", "user", "guild", "c", "wrong"}, {"0", "user", "other", "c", "msg"}, {"yes", "user", "guild", "c", "msg"}, {"9", "user", "guild", "c", "msg"}} {
		if _, ok := b.take("sund:k:"+x[0], x[1], x[2], x[3], x[4]); ok {
			t.Fatal(x)
		}
	}
	take := func(op string) bool { _, ok := b.take("sund:k:"+op, "user", "guild", "c", "msg"); return ok }
	if !take("0") || !take("yes") || take("yes") {
		t.Fatal("dubbelklick")
	}
	put(now() - 1)
	if take("0") {
		t.Fatal("utgången")
	}
	put(now() + 10)
	if !take("cancel") || take("0") {
		t.Fatal("avbruten")
	}
}

type botTransport func(*http.Request) (*http.Response, error)

func (f botTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestDiscordEndToEnd(t *testing.T) {
	t.Run("film", func(t *testing.T) { checkDelivery(t, "Fjorden.2026.1080p", "/film") })
	t.Run("tv", func(t *testing.T) { checkDelivery(t, "Fjorden.S02E04.1080p", "/series") })
}
func checkDelivery(t *testing.T, title, folder string) {
	t.Chdir(t.TempDir())
	saved, previous, prevBot, prevStatus := d, offline, activeBot, discordStatus
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		d = saved
		offline = previous
		activeBot = prevBot
		discordStatus = prevStatus
	}()
	var adds atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v struct {
			Method    string
			Arguments M
		}
		json.NewDecoder(r.Body).Decode(&v)
		if v.Method != "torrent-add" || v.Arguments["download-dir"] != folder || v.Arguments["filename"] == nil {
			t.Error(v)
		}
		adds.Add(1)
		fmt.Fprint(w, `{"result":"success","arguments":{}}`)
	}))
	defer mock.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := &bot{ctx: ctx, cfg: DiscordSettings{Channel: "channel"}, tickets: map[string]*ticket{}, last: map[string]int64{}}
	d = Data{Config: Config{Port: mock.Listener.Addr().(*net.TCPAddr).Port, Film: "/film", TV: "/series"}, Titles: map[string]string{}, History: map[string]string{}, Feeds: []*Feed{{Name: "private", URL: "https://example.invalid/?secret=hidden", Items: []Item{demoFilm("123", title)}}}}
	activeBot = b
	offline = ""
	s, _ := dg.New("Bot test")
	var bodies []string
	s.Client = &http.Client{Transport: botTransport(func(r *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(r.Body)
		body := string(data)
		bodies = append(bodies, body)
		if strings.Contains(body, "hidden") || strings.Contains(body, "magnet:") || strings.Contains(body, folder) {
			t.Error("läcka", body)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"id":"answer","channel_id":"channel"}`))}, nil
	})}
	msg := &dg.Message{Content: "!sök Fjodren", ChannelID: "channel", GuildID: "server", ID: "request", Author: &dg.User{ID: "owner", Bot: true}}
	b.message(s, &dg.MessageCreate{Message: msg})
	if len(bodies) != 0 {
		t.Fatal("bot")
	}
	msg.Author.Bot = false
	msg.Content = "Fjorden"
	b.message(s, &dg.MessageCreate{Message: msg})
	if len(bodies) != 0 || len(b.last) != 0 {
		t.Fatal("ordinary chat triggered a search")
	}
	msg.Content = "!sök Fjodren"
	b.message(s, &dg.MessageCreate{Message: msg})
	if len(b.tickets) != 1 || !strings.Contains(bodies[0], "Fjorden") {
		t.Fatal(bodies)
	}
	var k string
	for key := range b.tickets {
		k = key
	}
	click := func(actor, op string) {
		b.click(s, &dg.InteractionCreate{Interaction: &dg.Interaction{Type: dg.InteractionMessageComponent, ID: "i", Token: "t", AppID: "app", ChannelID: "channel", GuildID: "server", Message: &dg.Message{ID: "answer"}, Member: &dg.Member{User: &dg.User{ID: actor}}, Data: dg.MessageComponentInteractionData{CustomID: "sund:" + k + ":" + op}}})
	}
	click("owner", "0")
	click("other", "yes")
	if adds.Load() != 0 || !strings.Contains(strings.Join(bodies, " "), "Bekräfta hämtning") {
		t.Fatal(bodies)
	}
	click("owner", "yes")
	click("owner", "yes")
	if adds.Load() != 1 || !strings.Contains(strings.Join(bodies, " "), "Tillagd i Transmission") {
		t.Fatal(adds.Load(), bodies)
	}
}
func TestDiscordPrivateSettings(t *testing.T) {
	old := d
	defer func() { d = old }()
	d.ConnectKey = "secret-connect-key"
	d.Discord = DiscordSettings{Token: "secret-bot-token"}
	d.Feeds = []*Feed{{URL: "https://example.invalid/?secret=1", archiveRows: []Item{{Link: "secret-archive"}}, Index: []Item{{Link: "secret-feed"}}, Items: []Item{{Link: "secret-item"}}}}
	for _, action := range []string{"state", "preview"} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:9284/api", strings.NewReader(`{"Action":"`+action+`","Value":"Fjorden"}`))
		r.Header.Set("X-Sund", key)
		w := httptest.NewRecorder()
		handle(w, r, key, true)
		if w.Code != 200 || strings.Contains(w.Body.String(), "secret") {
			t.Fatal("secret", action)
		}
	}
}
