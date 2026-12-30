package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type M map[string]any
type Config struct {
	Base                                   string
	Plex, CheckDisk, Schedule, StreamLimit bool
	PlexToken, From, To                    string
	Down, Up, Reserve                      int
	TV, Film                               string
	Since                                  int64
	Port                                   int
	User, Password, Output                 string
	Delay, Interval                        int
	Unpack                                 bool
}
type Feed struct {
	archiveRows                            []Item
	archiveError                           bool
	Index                                  []Item `json:",omitempty"`
	Rules                                  []Rule
	ID, Name, URL, Include, Exclude, Error string
	Auto, Paused, Ready                    bool
	Checked                                int64
	Items                                  []Item
}
type Item struct{ ID, Title, Link, Status, Kind, Warning string }
type File struct {
	Name                   string
	Length, BytesCompleted int64
}
type Torrent struct {
	LeftUntilDone                              int64
	DoneDate                                   int64
	HashString, Name, DownloadDir, ErrorString string
	Status, RateDownload, RateUpload           int
	PercentDone                                float64
	TotalSize                                  int64
	Files                                      []File
	FileStats                                  []struct{ Wanted bool }
}
type Job struct {
	Name, State, Note string
	Due               int64
	Issues            []string
}
type Data struct {
	ConnectKey                string `json:",omitempty"`
	LAN                       LANConfig
	EngineKey                 string
	Mobile                    MobileConfig
	Sites                     map[int]bool
	Catalog                   CatalogConfig
	Discord                   DiscordSettings
	Events                    []Event
	Profiles                  map[string]Profile
	Last                      string
	Previous                  M
	Metadata                  map[string]bool
	Seed, Secret, Certificate []byte
	Titles                    map[string]string
	Config                    Config
	Feeds                     []*Feed
	History                   map[string]string
	Jobs                      map[string]*Job
	Remote                    bool
}

var d = Data{Titles: map[string]string{}, Config: Config{Reserve: 5, Down: 4000, Up: 500, From: "18:00", To: "23:00", Port: 9091, Delay: 30, Interval: 15}, History: map[string]string{}, Jobs: map[string]*Job{}}
var mu sync.Mutex
var torrents []Torrent
var offline = "Ansluter till Transmission…"
var sid string
var errBad = errors.New("Ogiltigt val")

func now() int64           { return time.Now().Unix() }
func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func save() error {
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	b, e = protect(b, true)
	if e != nil {
		return e
	}
	if e = os.WriteFile("state.tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename("state.tmp", "state.bin")
}

var local = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func rpc(method string, args M) (M, error) {
	var result M
	err := callRPC(d.Config, &sid, method, args, &result)
	return result, err
}

func callRPC(c Config, session *string, method string, args M, out any) error {
	b, _ := json.Marshal(M{"method": method, "arguments": args})
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/transmission/rpc", c.Port), bytes.NewReader(b))
		req.Header.Set("X-Transmission-Session-Id", *session)
		req.Header.Set("Content-Type", "application/json")
		if c.User != "" {
			req.SetBasicAuth(c.User, c.Password)
		}
		r, e := local.Do(req)
		if e != nil {
			return errors.New("Ingen kontakt med Sunds motor. Starta om Sund på servern.")
		}
		defer r.Body.Close()
		if r.StatusCode == 409 {
			*session = r.Header.Get("X-Transmission-Session-Id")
			continue
		}
		if r.StatusCode != 200 {
			return fmt.Errorf("Transmission svarade %s", r.Status)
		}
		var v struct {
			Result    string
			Arguments any
		}
		v.Arguments = out
		if json.NewDecoder(r.Body).Decode(&v) != nil || v.Result != "success" {
			return fmt.Errorf("Transmission avvisade anropet (%s)", v.Result)
		}
		return nil
	}
	return errors.New("RPC-sessionen kunde inte startas")
}

// Read directly into typed rows. Live requests never transfer file lists.
func readRows(c Config, session *string, full bool) ([]Torrent, error) {
	fields := "hashString name status rateDownload rateUpload totalSize percentDone downloadDir errorString"
	if full {
		fields += " files leftUntilDone doneDate fileStats metadataPercentComplete"
	}
	var reply struct{ Torrents []Torrent }
	err := callRPC(c, session, "torrent-get", M{"fields": strings.Fields(fields)}, &reply)
	if err == nil && reply.Torrents == nil {
		err = errors.New("Okänt RPC-format")
	}
	return reply.Torrents, err
}

// Discard an in-flight background snapshot if a command overtook it.
var revision uint64

func poll() {
	mu.Lock()
	c, session, rev := d.Config, sid, revision
	mu.Unlock()
	list, e := readRows(c, &session, true)
	mu.Lock()
	defer mu.Unlock()
	if rev != revision || c != d.Config {
		return
	}
	sid = session
	if e != nil {
		offline = e.Error()
		return
	}
	torrents = list
	offline = ""
	schedule()
}

func public(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !(ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1]&192 == 64)
}

var web = &http.Client{Timeout: 25 * time.Second, Transport: &http.Transport{DialContext: safeDial}, CheckRedirect: func(r *http.Request, prev []*http.Request) error {
	if len(prev) > 5 || r.URL.Scheme != "https" || r.URL.User != nil {
		return errBad
	}
	r.Header.Del("Referer")
	return nil
}}

func fetch(s string, limit int64) ([]byte, error) {
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "https" || u.User != nil {
		return nil, errors.New("Ange en publik HTTPS-adress")
	}
	r, e := web.Get(s)
	if e != nil {
		return nil, errors.New("Hämtningen misslyckades. Kontrollera URL och åtkomst.")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if e != nil || int64(len(b)) > limit {
		return nil, errors.New("För stort eller ofullständigt svar")
	}
	return b, nil
}

type Entry struct {
	Title string `xml:"title"`
	Links []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
		Text string `xml:",chardata"`
	} `xml:"link"`
	Enclosure struct {
		URL string `xml:"url,attr"`
	} `xml:"enclosure"`
	Magnet string `xml:"magnetURI"`
}

func parse(b []byte, base string) ([]Item, error) {
	var doc struct {
		XMLName xml.Name
		RSS     []Entry `xml:"channel>item"`
		Atom    []Entry `xml:"entry"`
	}
	if xml.Unmarshal(b, &doc) != nil || (doc.XMLName.Local != "rss" && doc.XMLName.Local != "feed") {
		return nil, errors.New("Väntade RSS eller Atom")
	}
	root, _ := url.Parse(base)
	items := []Item{}
	seen := map[string]bool{}
	for _, x := range append(doc.RSS, doc.Atom...) {
		s := x.Enclosure.URL
		for _, l := range x.Links {
			if l.Rel == "enclosure" {
				s = l.Href
				break
			}
			if s == "" {
				s = l.Href
				if s == "" {
					s = l.Text
				}
			}
		}
		if x.Magnet != "" {
			s = x.Magnet
		}
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		u, e := root.Parse(s)
		if e != nil || (u.Scheme != "https" && u.Scheme != "magnet") {
			continue
		}
		s = u.String()
		id := hash(s)
		if seen[id] {
			continue
		}
		seen[id] = true
		items = append(items, Item{id, strings.TrimSpace(x.Title), s, "", category(x.Title), ""})
		if len(items) >= 250 {
			break
		}
	}
	return items, nil
}
func match(f *Feed, title string) bool {
	for _, r := range f.Rules {
		if r.fits(title) {
			return true
		}
	}
	t := strings.ToLower(title)
	words := strings.Fields(strings.ToLower(f.Include))
	if len(words) == 0 {
		return false
	}
	for _, w := range words {
		if !strings.Contains(t, w) {
			return false
		}
	}
	for _, w := range strings.Fields(strings.ToLower(f.Exclude)) {
		if strings.Contains(t, w) {
			return false
		}
	}
	return true
}

var refreshing = map[string]bool{}

func refresh(f *Feed) {
	if refreshing[f.ID] {
		return
	}
	refreshing[f.ID] = true
	s, id := f.URL, f.ID
	go func() {
		b, e := fetch(s, 5<<20)
		var items []Item
		if e == nil {
			items, e = parse(b, s)
		}
		mu.Lock()
		defer mu.Unlock()
		defer delete(refreshing, id)
		if find(id) != f {
			return
		}
		f.Checked = now()
		f.Error = ""
		if e != nil {
			f.Error = e.Error()
			logEvent("RSS", f.Name+" · "+f.Error)
		} else {
			previous := f.archiveRows
			indexFeed(f, items)
			if !slices.Equal(previous, f.archiveRows) {
				saveArchive(f)
			}
			seen := map[string]bool{}
			for _, x := range items {
				seen[x.ID] = true
			}
			for _, x := range f.Items {
				if !seen[x.ID] && (d.History[x.ID] == review || d.History[x.ID] == "Väntar") {
					items = append(items, x)
				}
			}
			f.Items = items
			for i := range f.Items {
				x := &f.Items[i]
				status, known := d.History[x.ID]
				if !known && f.Ready && f.Auto && !f.Paused && match(f, x.Title) {
					status = "Väntar"
					logEvent("RSS", "Regelträff · "+x.Title)
				}
				if !known && f.Ready && status == "" {
					logEvent("RSS", "Ingen aktiv regelträff · "+x.Title)
				}
				d.History[x.ID] = status
			}
			f.Ready = true
		}
		if e := save(); e != nil {
			f.Error = e.Error()
		}
	}()
}
func find(id string) *Feed {
	for _, f := range d.Feeds {
		if f.ID == id {
			return f
		}
	}
	return nil
}

var adding = map[string]bool{}

func queue(x Item)                      { enqueue(x, nil) }
func enqueue(x Item, result chan error) { enqueueTarget(x, result, "") }
func enqueueTarget(x Item, result chan error, expected string) {
	key, version := d.Catalog.Key, catalogVersion
	native := strings.HasPrefix(x.ID, "site-")
	direct := native || strings.HasPrefix(x.ID, "p-")
	if adding[x.ID] || d.History[x.ID] == "Tillagd" {
		if result != nil {
			result <- errBad
		}
		return
	}
	adding[x.ID] = true
	pending[x.ID] = x.Title
	d.History[x.ID] = "Hämtar"
	go func() {
		var e error
		a := M{}
		if direct {
			var encoded string
			if native {
				encoded, e = nativeGrab(x.Link)
			} else {
				encoded, e = grabLocal(key, x.Link)
			}
			a["metainfo"] = encoded
		} else if strings.HasPrefix(x.Link, "magnet:?") {
			a["filename"] = x.Link
		} else {
			var b []byte
			b, e = fetch(x.Link, 12<<20)
			a["metainfo"] = base64.StdEncoding.EncodeToString(b)
		}
		mu.Lock()
		defer mu.Unlock()
		delete(adding, x.ID)
		delete(pending, x.ID)
		if e == nil {
			if direct && version != catalogVersion {
				e = errors.New("Källorna ändrades. Sök igen.")
			} else {
				e = addRouted(a, x.Kind, expected)
			}
		}
		if e != nil {
			d.History[x.ID] = "Fel · " + e.Error()
		} else {
			d.History[x.ID] = "Tillagd"
			d.Titles[x.ID] = x.Title
		}
		if result != nil {
			result <- e
		}
		logEvent("RSS", x.Title+" · "+d.History[x.ID])
		save()
	}()
}
