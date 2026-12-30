package main

import (
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type DiscordSettings struct {
	Enabled        bool
	Channel, Token string
}
type MovieHit struct {
	Ref, Source, Date     string
	Size                  int64
	Seeders               *int
	Pixels                int
	Free                  bool
	ID, Title, Note, Kind string
	Score                 int `json:"-"`
}

var forbiddenTitle = regexp.MustCompile("(?i)(://|www[.]|magnet:|passkey|rsskey|authkey|apikey|token=|[a-z0-9]{28,}|[?&][a-z]+=[^ ]+)")

func caption(s string) string {
	if forbiddenTitle.MatchString(s) {
		return ""
	}
	var out []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune(" .,-()[]+&'", c) {
			out = append(out, c)
		} else {
			out = append(out, ' ')
		}
		if len(out) == 145 {
			out = append(out, '…')
			break
		}
	}
	return strings.Join(strings.Fields(string(out)), " ")
}
func searchTerms(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}
func validQuery(s string) bool {
	n := len([]rune(searchTerms(s)))
	return n >= 1 && n <= 96 && len(s) <= 300 && !strings.ContainsAny(s, "\r\n<>@") && !forbiddenTitle.MatchString(s)
}
func indexFeed(f *Feed, items []Item) {
	seen := map[string]bool{}
	next := make([]Item, 0, len(items)+len(f.Index))
	for _, list := range [][]Item{items, f.Index, f.archiveRows} {
		for _, x := range list {
			if len(next) >= archiveLimit {
				break
			}
			if seen[x.ID] || x.ID == "" || caption(x.Title) == "" {
				continue
			}
			next = append(next, x)
			seen[x.ID] = true
		}
	}
	cut := min(recentLimit, len(next))
	f.Index = next[:cut:cut]
	f.archiveRows = next[cut:]
}
func movieLists(f *Feed) []Item {
	if f.Paused || f.Error != "" {
		return nil
	}
	// Visible rows may include older pending entries absent from the archive.
	seen := make(map[string]bool, len(f.Index))
	rows := make([]Item, 0, len(f.Index)+len(f.Items))
	for source, list := range [][]Item{f.Items, f.Index, f.archiveRows} {
		for _, x := range list {
			if x.ID == "" || seen[x.ID] {
				continue
			}
			seen[x.ID] = true
			if source >= 1 || caption(x.Title) != "" {
				rows = append(rows, x)
			}
		}
	}
	return rows
}
func movieByID(id string) (Item, bool) {
	for _, f := range d.Feeds {
		for _, x := range movieLists(f) {
			if x.ID == id && caption(x.Title) != "" {
				return x, true
			}
		}
	}
	return Item{}, false
}
func movieNote(x Item, known map[string]string) string {
	old := known[identity(x.Title)]
	if d.History[x.ID] == "Tillagd" || adding[x.ID] {
		return "Redan tillagd"
	}
	if old != "" {
		if quality(old) > 0 && quality(x.Title) > quality(old) {
			return "Högre upplösning än " + strconv.Itoa(quality(old)) + "p"
		}
		if plexTitles[identity(x.Title)] != "" {
			return "Finns i Plex"
		}
		return "Möjlig dubblett"
	}
	if x.Kind == "Standard" {
		return "Osäker typ · välj bara om det är film"
	}
	return ""
}
const resultLimit = 10

// A blocked duplicate or a zero-relevance site result must not get a 4K boost.
func prefer2160(h MovieHit) bool {
	return h.Pixels == 2160 && h.Score >= 10000 && !blockedNote(h.Note)
}

func movies(query string) []MovieHit {
	hits := rssHits(query)
	return hits[:min(len(hits), resultLimit)]
}
func rssHits(query string) []MovieHit {
	hits := []MovieHit{}
	if !validQuery(query) {
		return hits
	}
	q := wordsOf(query)
	known := knownTitles()
	seen := map[string]bool{}
	for _, f := range d.Feeds {
		for _, x := range movieLists(f) {
			if seen[x.ID] {
				continue
			}
			seen[x.ID] = true
			rank := relevance(q, x.Title)
			if rank == 0 {
				continue
			}
			name := caption(x.Title)
			if name == "" {
				continue
			}
			score := rank*10000 + quality(x.Title)
			note := movieNote(x, known)
			if note == "Redan tillagd" || note == "Finns i Plex" || note == "Möjlig dubblett" {
				score -= 50000
			}
			hits = append(hits, MovieHit{ID: x.ID, Title: name, Pixels: quality(x.Title), Note: note, Kind: x.Kind, Score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if prefer2160(hits[i]) != prefer2160(hits[j]) {
			return prefer2160(hits[i])
		}
		return hits[i].Score > hits[j].Score
	})

	return hits
}
func checkBot(c DiscordSettings) error {
	if !c.Enabled {
		return nil
	}
	if len(c.Channel) < 16 || len(c.Channel) > 20 {
		return errors.New("Ange kanalens numeriska ID")
	}
	if _, err := strconv.ParseUint(c.Channel, 10, 64); err != nil {
		return errors.New("Ogiltigt kanal-ID")
	}
	if len(c.Token) < 20 || strings.ContainsAny(c.Token, " \t\r\n") {
		return errors.New("Ange en bot-token utan prefix")
	}
	return nil
}
func allowedMovie(hit MovieHit) (Item, string) { return checkedItem(hit, "") }
func checkedItem(hit MovieHit, kind string) (Item, string) {
	var x Item
	ok := false
	if hit.Ref != "" {
		v, exists := choices[hit.Ref]
		if !exists || v.Until <= now() || v.Hit.ID != hit.ID {
			return x, "Valet har gått ut. Sök igen."
		}
		if v.Item.ID != "" {
			x = v.Item
			ok = true
		}
	}
	if !ok {
		x, ok = movieByID(hit.ID)
	}
	if !ok || caption(x.Title) != hit.Title || x.Kind != hit.Kind {
		return x, "Träffen har ändrats eller flödet är inte aktivt. Sök igen."
	}
	if offline != "" {
		return x, "Transmission är inte anslutet. Försök igen senare."
	}
	if d.Config.Plex && (plex.Last == 0 || plex.Error != "") {
		return x, "Plex-kontrollen är inte redo. Försök igen senare."
	}
	note := movieNote(x, knownTitles())
	if note == "Redan tillagd" || note == "Finns i Plex" || note == "Möjlig dubblett" {
		return x, note + ". Ingen ny hämtning. Kontrollera i Sund."
	}
	if note != hit.Note {
		return x, "Biblioteket har ändrats. Sök igen."
	}
	if kind != "" {
		x.Kind = kind
	} else if x.Kind != "TV" {
		x.Kind = "Film"
	}
	if kind == "Annan" {
		return x, ""
	}
	if _, err := destination(x.Kind); err != nil {
		return x, "Kontrollera målmappen för " + x.Kind + " i Sund först."
	}
	return x, ""
}
