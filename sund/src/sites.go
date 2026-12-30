package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Negative IDs are reserved for WebView2 sources. Prowlarr IDs are positive.
type siteDef struct {
	ID           int
	Name, Origin string
}

var sites = []siteDef{
	{-1, "Superbits", "https://superbits.org"},
	{-2, "TorrentLeech", "https://www.torrentleech.org"},
	{-3, "TorrentDay", "https://www.torrentday.com"},
}

func siteByID(id int) siteDef {
	for _, s := range sites {
		if s.ID == id {
			return s
		}
	}
	return siteDef{}
}

type siteTask struct {
	ID                               int
	Ref, Action, Query, Number, File string
}
type siteRow struct {
	Number, File, Title, Date, Kind string
	Size                            int64
	Seeders                         int
	Free                            bool
}
type siteResponse struct {
	Ref, Code, Data string
	Rows            []siteRow
}

var numberRE = regexp.MustCompile("^[1-9][0-9]{0,17}$")

func sitePath(t siteTask) string {
	if t.Action == "get" {
		if !numberRE.MatchString(t.Number) {
			return ""
		}
		switch t.ID {
		case -1:
			return "/api/v1/torrents/download/" + t.Number
		case -2:
			if t.File == "" || len(t.File) > 512 || strings.ContainsAny(t.File, "/\\\r\n\x00") || t.File == "." || t.File == ".." {
				return ""
			}
			return "/download/" + t.Number + "/" + url.PathEscape(t.File)
		case -3:
			return "/download.php/" + t.Number + "/" + t.Number + ".torrent"
		}
	}
	if t.Action != "query" || !validQuery(t.Query) {
		return ""
	}
	switch t.ID {
	case -1:
		v := url.Values{"searchText": {t.Query}, "index": {"0"}, "limit": {"100"}, "section": {"all"}, "page": {"search"}, "sort": {"d"}, "order": {"desc"}}
		for _, k := range strings.Fields("dkaudio dksub enaudio ensub extendedSearch fiaudio fisub freeleech noaudio nosub stereoscopic sweaudio swesub watchview") {
			v.Set(k, "false")
		}
		return "/api/v1/torrents?" + v.Encode()
	case -2:
		return "/torrents/browse/list/exact/1/query/" + strings.ReplaceAll(url.QueryEscape(t.Query), "+", "%20") + "/orderby/added/order/desc"
	case -3:
		return "/t.json?25;96;11;5;103;3;21;22;13;44;48;1;24;104;32;31;33;46;82;14;26;7;34;2;29;30;95;q=" + url.QueryEscape(t.Query)
	}
	return ""
}

var desktop = struct {
	sync.Mutex
	conn    *websocket.Conn
	waiting map[string]chan siteResponse
	status  map[int]string
	lastTL  time.Time
}{waiting: map[string]chan siteResponse{}, status: map[int]string{}}

func desktopConnected() bool { desktop.Lock(); defer desktop.Unlock(); return desktop.conn != nil }
func siteSocket(w http.ResponseWriter, r *http.Request, password string) {
	if r.Method != "GET" || r.Header.Get("Origin") != "" || r.Header.Get("X-Sund") != password {
		http.Error(w, "Nekad", 403)
		return
	}
	u := websocket.Upgrader{}
	c, e := u.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer c.Close()
	desktop.Lock()
	if desktop.conn != nil {
		desktop.Unlock()
		return
	}
	desktop.conn = c
	clear(desktop.status)
	desktop.Unlock()
	defer func() {
		desktop.Lock()
		desktop.conn = nil
		for id, ch := range desktop.waiting {
			ch <- siteResponse{Code: "offline"}
			delete(desktop.waiting, id)
		}
		desktop.Unlock()
	}()
	c.SetReadLimit(18 << 20)
	for {
		var reply siteResponse
		if c.ReadJSON(&reply) != nil {
			return
		}
		desktop.Lock()
		if ch := desktop.waiting[reply.Ref]; ch != nil {
			delete(desktop.waiting, reply.Ref)
			ch <- reply
		}
		desktop.Unlock()
	}
}
func siteDo(ctx context.Context, t siteTask) (siteResponse, error) {
	var empty siteResponse
	if siteByID(t.ID).ID == 0 {
		return empty, errBad
	}
	t.Ref = token()
	ch := make(chan siteResponse, 1)
	desktop.Lock()
	useConnect := linked(t.ID)
	if desktop.conn == nil && !useConnect {
		desktop.Unlock()
		return empty, errors.New("Öppna Sund.exe på serverns Windows-skrivbord.")
	}
	if t.ID == -2 && t.Action == "query" {
		if time.Since(desktop.lastTL) < 4200*time.Millisecond {
			desktop.Unlock()
			return empty, errors.New("Vänta fem sekunder mellan sökningarna.")
		}
		desktop.lastTL = time.Now()
	}
	if useConnect {
		desktop.Unlock()
		return connectRequest(ctx, t)
	}
	desktop.waiting[t.Ref] = ch
	desktop.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	err := desktop.conn.WriteJSON(t)
	desktop.Unlock()
	defer func() { desktop.Lock(); delete(desktop.waiting, t.Ref); desktop.Unlock() }()
	if err != nil {
		return empty, errors.New("Starta Sund.exe igen på servern.")
	}
	ctx, cancel := context.WithTimeout(ctx, 17*time.Second)
	defer cancel()
	var res siteResponse
	select {
	case res = <-ch:
	case <-ctx.Done():
		res.Code = "timeout"
	}
	return siteResult(t.ID, res)
}
func siteResult(id int, res siteResponse) (siteResponse, error) {
	var empty siteResponse
	label := map[string]string{"ok": "Ansluten", "open": "Logga in och välj Kontrollera", "auth": "Logga in igen", "format": "Okänt svar från sajten", "timeout": "Inget svar · kontrollera inloggningen", "offline": "Öppna Sund på servern", "origin": "Kontrollera sajtens adress", "busy": "Vänta på pågående sökning"}[res.Code]
	if label == "" {
		label = "Sajten svarade med ett fel"
	}
	desktop.Lock()
	desktop.status[id] = label
	desktop.Unlock()
	if res.Code != "ok" && res.Code != "open" {
		return empty, errors.New(label)
	}
	return res, nil
}

// Caller holds mu. Never forward a browser session to paired clients.
func siteState() []M {
	desktop.Lock()
	defer desktop.Unlock()
	out := []M{}
	for _, s := range sites {
		state := desktop.status[s.ID]
		if state == "" {
			state = "Ej kontrollerad"
		}
		if linked(s.ID) {
			state = "Sund Connect · " + state
		} else if desktop.conn == nil {
			state = "Öppna Sund.exe på serverns skrivbord"
		}
		out = append(out, M{"ID": s.ID, "Name": s.Name, "Origin": s.Origin, "State": state, "Enabled": d.Sites[s.ID]})
	}
	return out
}
func activeSources() []Source {
	out := append([]Source{}, d.Catalog.Sources...)
	for _, s := range sites {
		if d.Sites[s.ID] {
			out = append(out, Source{ID: s.ID, Name: s.Name, Enabled: true})
		}
	}
	return out
}
func handleSite(w http.ResponseWriter, r *http.Request, q Request, here bool) {
	id, _ := strconv.Atoi(q.ID)
	if siteByID(id).ID == 0 {
		http.Error(w, "Okänd sajt", 400)
		return
	}
	switch q.Kind {
	case "login", "test":
		if q.Kind == "login" && !here {
			http.Error(w, "Öppna inloggningsfönstret på servern.", 403)
			return
		}
		t := siteTask{Action: "open", ID: id}
		if q.Kind == "test" {
			t.Action = "query"
			t.Query = "film"
		}
		if here && !linked(id) && !asService && !desktopConnected() {
			startSiteDesktop(key)
			for i := 0; i < 20 && !desktopConnected(); i++ {
				time.Sleep(100 * time.Millisecond)
			}
		}
		if _, e := siteDo(r.Context(), t); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
	case "enable":
		mu.Lock()
		defer mu.Unlock()
		if d.Sites == nil {
			d.Sites = map[int]bool{}
		}
		old := d.Sites[id]
		d.Sites[id] = q.Enable
		if save() != nil {
			d.Sites[id] = old
			http.Error(w, "Kunde inte spara", 500)
			return
		}
		catalogVersion++
		clear(choices)
	default:
		http.Error(w, "Okänt val", 400)
		return
	}
	ioWrite(w)
}
func nativeSearch(ctx context.Context, s Source, q string) sourceResult {
	res, e := siteDo(ctx, siteTask{ID: s.ID, Action: "query", Query: catalogTerms(q)})
	if e != nil {
		return sourceResult{status: s.Name + " · " + e.Error()}
	}
	out := sourceResult{}
	terms := wordsOf(q)
	for _, r := range res.Rows {
		if len(out.rows) >= 100 {
			break
		}
		title := caption(r.Title)
		task := siteTask{ID: s.ID, Action: "get", Number: r.Number, File: r.File}
		if title == "" || sitePath(task) == "" || len(r.Title) > 600 {
			continue
		}
		kind := category(r.Title)
		if r.Kind == "TV" || r.Kind == "Film" && kind == "Standard" {
			kind = r.Kind
		}
		id := "site-" + hash(s.Name+"/"+r.Number)
		data, _ := json.Marshal(task)
		date := ""
		if len(r.Date) >= 10 {
			if dt, e := time.Parse("2006-01-02", r.Date[:10]); e == nil {
				date = dt.Format("2006-01-02")
			}
		}
		h := MovieHit{ID: id, Title: title, Source: s.Name, Kind: kind, Pixels: quality(title), Seeders: &r.Seeders, Size: r.Size, Free: r.Free, Date: date, Score: relevance(terms, title)*10000 + quality(title)}
		out.rows = append(out.rows, found{h, Item{ID: id, Title: r.Title, Link: string(data), Kind: kind}})
	}
	out.status = fmt.Sprintf("%s · %d träffar", s.Name, len(out.rows))
	return out
}
func nativeGrab(raw string) (string, error) {
	var t siteTask
	if json.Unmarshal([]byte(raw), &t) != nil || t.Action != "get" || sitePath(t) == "" {
		return "", errBad
	}
	v, e := siteDo(context.Background(), t)
	if e != nil {
		return "", e
	}
	if _, e = torrentBytes(v.Data); e != nil {
		return "", e
	}
	return v.Data, nil
}
