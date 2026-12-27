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
	ID, Title, Note string
	Score           int `json:"-"`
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
	for _, list := range [][]Item{items, f.Index} {
		for _, x := range list {
			if len(next) >= 2000 {
				break
			}
			if seen[x.ID] || x.Kind == "TV" || caption(x.Title) == "" {
				continue
			}
			next = append(next, x)
			seen[x.ID] = true
		}
	}
	f.Index = next
}
func movieLists(f *Feed) []Item {
	if f.Paused || f.Error != "" {
		return nil
	}
	if len(f.Index) > 0 {
		return f.Index
	}
	return f.Items
}
func movieByID(id string) (Item, bool) {
	for _, f := range d.Feeds {
		for _, x := range movieLists(f) {
			if x.ID == id && x.Kind != "TV" && caption(x.Title) != "" {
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
func movies(query string) []MovieHit {
	hits := []MovieHit{}
	if !validQuery(query) {
		return hits
	}
	q := searchTerms(query)
	known := knownTitles()
	seen := map[string]bool{}
	for _, f := range d.Feeds {
		for _, x := range movieLists(f) {
			if seen[x.ID] || x.Kind == "TV" || x.ID == "" {
				continue
			}
			seen[x.ID] = true
			t := " " + searchTerms(x.Title) + " "
			ok := true
			for _, w := range strings.Fields(q) {
				if !strings.Contains(t, " "+w+" ") {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			name := caption(x.Title)
			if name == "" {
				continue
			}
			score := quality(x.Title)
			if strings.HasPrefix(t, " "+q+" ") {
				score += 20000
			}
			if x.Kind == "Film" {
				score += 10000
			}
			note := movieNote(x, known)
			if note == "Redan tillagd" || note == "Finns i Plex" || note == "Möjlig dubblett" {
				score -= 50000
			}
			hits = append(hits, MovieHit{x.ID, name, note, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > 4 {
		hits = hits[:4]
	}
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
func allowedMovie(hit MovieHit) (Item, string) {
	x, ok := movieByID(hit.ID)
	if !ok || caption(x.Title) != hit.Title {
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
	if _, err := destination("Film"); err != nil {
		return x, "Kontrollera filmmappen i Sund först."
	}
	x.Kind = "Film"
	return x, ""
}
