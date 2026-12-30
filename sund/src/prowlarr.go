package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Fixed local origin: neither remote clients nor search results choose the
// destination for the API key. Never follow redirects with credentials.
const catalogOrigin = "http://127.0.0.1:9696"

var catalogHTTP = &http.Client{Transport: &http.Transport{IdleConnTimeout: 30 * time.Second}, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type Source struct {
	ID               int
	Name             string
	Enabled, Blocked bool
}
type CatalogConfig struct {
	Key     string
	Sources []Source
}
type searchReply struct {
	Hits   []MovieHit
	Reason string
	Status []string
}
type choice struct {
	Hit   MovieHit
	Item  Item
	Until int64
}

var choices = map[string]choice{}
var catalogVersion uint64
var searchSlots = make(chan struct{}, 4)

func getLocal(ctx context.Context, key, path string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", catalogOrigin+path, nil)
	if err != nil {
		return nil, errBad
	}
	req.Header.Set("X-Api-Key", key)
	res, err := catalogHTTP.Do(req)
	if err != nil {
		return nil, errors.New("Prowlarr svarar inte på servern (127.0.0.1:9696)")
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return nil, errors.New("Prowlarr nekade åtkomst. Kontrollera API Key.")
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Prowlarr svarade HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New("Ofullständigt eller för stort svar från Prowlarr")
	}
	return b, nil
}
func apiRead(ctx context.Context, key, path string, out any) error {
	b, e := getLocal(ctx, key, "/api/v1/"+path, 12<<20)
	if e != nil {
		return e
	}
	if json.Unmarshal(b, out) != nil {
		return errors.New("Okänt svar från Prowlarr. Kontrollera API och URL Base.")
	}
	return nil
}
func probe(ctx context.Context, key string) ([]Source, error) {
	if len(key) < 16 || len(key) > 160 || strings.ContainsAny(key, " \n\r\t") {
		return nil, errors.New("Ange API Key från Prowlarr → Settings → General")
	}
	var list []struct {
		ID             int
		Name, Protocol string
		Enable         bool
	}
	if e := apiRead(ctx, key, "indexer", &list); e != nil {
		return nil, e
	}
	var blocked []struct{ IndexerID int }
	if e := apiRead(ctx, key, "indexerstatus", &blocked); e != nil {
		return nil, e
	}
	result := []Source{}
	for _, v := range list {
		if v.ID <= 0 || !strings.EqualFold(v.Protocol, "torrent") {
			continue
		}
		name := caption(v.Name)
		if name == "" {
			name = fmt.Sprintf("Källa %d", v.ID)
		}
		src := Source{ID: v.ID, Name: name, Enabled: v.Enable}
		for _, b := range blocked {
			if b.IndexerID == v.ID {
				src.Blocked = true
			}
		}
		result = append(result, src)
	}
	return result, nil
}

type release struct {
	Title, DownloadURL, MagnetURL, Protocol, Guid, PublishDate string
	IndexerID                                                  int
	Size                                                       int64
	Seeders                                                    *int
	IndexerFlags                                               []string
	Categories                                                 []struct{ ID int }
}

func proxyPath(raw string, id int) string {
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Scheme != "http" || u.Host != "127.0.0.1:9696" || u.Path != "/"+strconv.Itoa(id)+"/download" || u.Query().Get("link") == "" {
		return ""
	}
	q := u.Query()
	q.Del("apikey")
	return u.Path + "?" + q.Encode()
}
func grabLocal(key, path string) (string, error) {
	// Reconstitute only Prowlarr's own signed proxy URL, on loopback.
	b, e := getLocal(context.Background(), key, path+"&apikey="+url.QueryEscape(key), maxTorrent)
	if e != nil {
		return "", e
	}
	encoded := base64.StdEncoding.EncodeToString(b)
	if _, e = torrentBytes(encoded); e != nil {
		return "", errors.New("Ingen torrentfil från Prowlarr. Kontrollera inloggning och stäng av Redirect för källan.")
	}
	return encoded, nil
}

type found struct {
	hit  MovieHit
	item Item
}
type sourceResult struct {
	rows   []found
	status string
}

func searchOne(ctx context.Context, key string, s Source, q string) sourceResult {
	values := url.Values{"type": {"search"}, "query": {q}, "indexerIds": {strconv.Itoa(s.ID)}, "categories": {"2000", "5000"}, "limit": {"100"}}
	var releases []release
	result := sourceResult{}
	if e := apiRead(ctx, key, "search?"+values.Encode(), &releases); e != nil {
		result.status = s.Name + " · " + e.Error()
		return result
	}
	terms := wordsOf(q)
	for _, r := range releases {
		if r.IndexerID != s.ID || !strings.EqualFold(r.Protocol, "torrent") {
			continue
		}
		title := caption(r.Title)
		if title == "" {
			continue
		}
		link := proxyPath(r.DownloadURL, s.ID)
		if link == "" {
			link = proxyPath(r.MagnetURL, s.ID)
		}
		if link == "" {
			continue
		}
		kind := category(r.Title)
		for _, c := range r.Categories {
			if c.ID/1000 == 5 {
				kind = "TV"
				break
			}
			if c.ID/1000 == 2 && kind == "Standard" {
				kind = "Film"
			}
		}
		free := false
		for _, f := range r.IndexerFlags {
			if strings.EqualFold(f, "freeleech") {
				free = true
			}
		}
		stable := r.Guid
		if stable == "" {
			stable = title + strconv.FormatInt(r.Size, 10)
		}
		id := "p-" + hash(strconv.Itoa(s.ID)+"-"+stable)
		item := Item{ID: id, Title: r.Title, Link: link, Kind: kind}
		hit := MovieHit{ID: id, Title: title, Kind: kind, Source: s.Name, Size: r.Size, Seeders: r.Seeders, Date: r.PublishDate, Free: free, Pixels: quality(title), Score: relevance(terms, title)*10000 + quality(title)}
		result.rows = append(result.rows, found{hit, item})
		if len(result.rows) >= 100 {
			break
		}
	}
	result.status = fmt.Sprintf("%s · %d träffar", s.Name, len(result.rows))
	if len(releases) > 0 && len(result.rows) == 0 {
		result.status = s.Name + " · inga användbara nedladdningslänkar. Kontrollera Redirect."
	}
	return result
}

// Run network requests outside the application mutex. Only opaque selection
// tokens travel to clients. Saved sources also define the bot's allowed list.
func lookup(ctx context.Context, q string, ids []int, rss bool, limit int, kind string) searchReply {
	reply := searchReply{Hits: []MovieHit{}, Status: []string{}}
	if !validQuery(q) {
		reply.Reason = "Ange en kort titel utan länkar."
		return reply
	}
	mu.Lock()
	cfg, rev := d.Catalog, catalogVersion
	cfg.Sources = activeSources()
	mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	ch := make(chan sourceResult, len(cfg.Sources))
	n := 0
	for _, s := range cfg.Sources {
		if ids != nil && !slices.Contains(ids, s.ID) {
			continue
		}
		n++
		go func() {
			select {
			case searchSlots <- struct{}{}:
				defer func() { <-searchSlots }()
			case <-ctx.Done():
				ch <- sourceResult{status: s.Name + " · tidsgräns"}
				return
			}
			if s.ID < 0 {
				ch <- nativeSearch(ctx, s, q)
			} else {
				ch <- searchOne(ctx, cfg.Key, s, q)
			}
		}()
	}
	var all []found
	if rss {
		for _, h := range lookupArchive(q) {
			h.Source = "RSS"
			h.Pixels = quality(h.Title)
			all = append(all, found{hit: h})
		}
		reply.Status = append(reply.Status, fmt.Sprintf("RSS · %d träffar", len(all)))
	}
	for i := 0; i < n; i++ {
		batch := <-ch
		reply.Status = append(reply.Status, batch.status)
		all = append(all, batch.rows...)
	}
	mu.Lock()
	defer mu.Unlock()
	if rev != catalogVersion {
		reply.Reason = "Källorna ändrades. Sök igen."
		return reply
	}
	for k, c := range choices {
		if c.Until <= now() {
			delete(choices, k)
		}
	}
	known := knownTitles()
	for i := range all {
		f := &all[i]
		if f.item.ID != "" {
			f.hit.Note = movieNote(f.item, known)
			if blockedNote(f.hit.Note) {
				f.hit.Score -= 50000
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i].hit, all[j].hit
		if prefer2160(a) != prefer2160(b) {
			return prefer2160(a)
		}
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Free != b.Free {
			return a.Free
		}
		if a.Seeders != nil && b.Seeders != nil {
			return *a.Seeders > *b.Seeders
		}
		return a.Seeders != nil && b.Seeders == nil
	})
	seen := map[string]bool{}
	for _, f := range all {
		h := f.hit
		if kind == "TV" && h.Kind != "TV" || kind == "Film" && h.Kind == "TV" {
			continue
		}
		if seen[h.ID] {
			continue
		}
		seen[h.ID] = true
		if len(choices) >= 12000 {
			reply.Reason = "Många aktiva sökningar. Försök igen om en stund."
			break
		}
		h.Ref = token()
		choices[h.Ref] = choice{h, f.item, now() + 360}
		reply.Hits = append(reply.Hits, h)
		if len(reply.Hits) >= limit {
			break
		}
	}
	if len(reply.Hits) == 0 && reply.Reason == "" {
		if n == 0 {
			reply.Reason = noHits()
		} else {
			reply.Reason = "Inga träffar. Prova en kortare titel eller kontrollera källorna i Sund."
		}
	}
	return reply
}
func blockedNote(note string) bool {
	return note == "Redan tillagd" || note == "Finns i Plex" || note == "Möjlig dubblett"
}

// Called with mu held after local/paired authorization. Always releases it.
func catalogRequest(w http.ResponseWriter, r *http.Request, q Request) {
	c, rev := d.Catalog, catalogVersion
	mu.Unlock()
	fail := func(msg string) { http.Error(w, msg, 400) }
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	switch q.Action {
	case "lookup", "preview":
		ids := q.Indexers
		if q.Action == "lookup" && ids == nil {
			ids = []int{}
		}
		limit := 400 // Apply client filters before displaying the best ten.
		if q.Action == "preview" {
			limit = resultLimit
		}
		send(lookup(r.Context(), q.Value, ids, q.Enable || q.Action == "preview", limit, ""))
	case "probe", "catalog":
		key := strings.TrimSpace(q.Value)
		if key == "" {
			key = c.Key
		}
		var sources []Source
		next := CatalogConfig{}
		if q.Action == "probe" || q.Enable {
			var err error
			sources, err = probe(r.Context(), key)
			if err != nil {
				fail(err.Error())
				return
			}
			if q.Action == "probe" {
				send(M{"Sources": sources})
				return
			}
			next.Key = key
			for _, s := range sources {
				if s.Enabled && slices.Contains(q.Indexers, s.ID) {
					next.Sources = append(next.Sources, s)
				}
			}
			if len(next.Sources) == 0 || len(next.Sources) > 8 {
				fail("Välj 1–8 aktiva torrentkällor.")
				return
			}
		}
		mu.Lock()
		if catalogVersion != rev {
			mu.Unlock()
			fail("Inställningarna ändrades. Försök igen.")
			return
		}
		d.Catalog = next
		if save() != nil {
			d.Catalog = c
			mu.Unlock()
			fail("Kunde inte spara inställningarna.")
			return
		}
		catalogVersion++
		clear(choices)
		mu.Unlock()
		send(M{})
	case "order":
		mu.Lock()
		v, ok := choices[q.ID]
		if !ok || v.Until <= now() {
			mu.Unlock()
			fail("Valet har gått ut. Sök igen.")
			return
		}
		x, reason := checkedItem(v.Hit, q.Kind)
		if reason != "" {
			mu.Unlock()
			fail(reason)
			return
		}
		dest, e := requestedDestination(x.Kind, q.Expected)
		if e != nil || q.Expected == "" || !sameDir(dest, q.Expected) {
			mu.Unlock()
			fail("Kontrollera målmappen och försök igen.")
			return
		}
		delete(choices, q.ID)
		result := make(chan error, 1)
		enqueueTarget(x, result, dest)
		mu.Unlock()
		if e := <-result; e != nil {
			fail(e.Error())
			return
		}
		send(M{})
	}
}
