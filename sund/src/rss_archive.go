package main

import (
	"encoding/json"
	"os"
)

const recentLimit = 2000
const archiveLimit = 20000

func archivePath(f *Feed) string { return "rss-" + hash(f.ID+"\x00"+f.URL) + ".bin" }
func forgetArchive(f *Feed) {
	f.archiveRows = nil
	f.archiveError = false
	if err := os.Remove(archivePath(f)); err != nil && !os.IsNotExist(err) {
		logEvent("RSS", "Kunde inte radera lokalt arkiv")
	}
}
func loadArchive(f *Feed) {
	b, e := os.ReadFile(archivePath(f))
	if os.IsNotExist(e) {
		return
	}
	if e == nil {
		b, e = protect(b, false)
	}
	var rows []Item
	if e != nil || json.Unmarshal(b, &rows) != nil || len(rows) > archiveLimit {
		f.archiveError = true
		return
	}
	f.archiveRows = rows
}
func saveArchive(f *Feed) {
	if len(f.archiveRows) == 0 || f.archiveError {
		return
	}
	path := archivePath(f)
	b, e := json.Marshal(f.archiveRows)
	if e == nil {
		b, e = protect(b, true)
	}
	if e == nil {
		e = os.WriteFile(path+".tmp", b, 0600)
	}
	if e == nil {
		e = os.Rename(path+".tmp", path)
	}
	if e != nil {
		os.Remove(path + ".tmp")
		f.archiveError = true
		logEvent("RSS", "Kunde inte spara lokalt arkiv")
	}
}
func archiveCount() int {
	n := 0
	for _, f := range d.Feeds {
		if !f.Paused && f.Error == "" {
			n += len(f.Index) + len(f.archiveRows)
		}
	}
	return n
}
func archiveWarning() bool {
	for _, f := range d.Feeds {
		if f.archiveError {
			return true
		}
	}
	return false
}

// Archive slices are replaced, never edited. Avoid holding mu while fuzzy matching.
func lookupArchive(query string) []MovieHit {
	mu.Lock()
	var sets [][]Item
	for _, f := range d.Feeds {
		if f.Paused || f.Error != "" {
			continue
		}
		sets = append(sets, append([]Item(nil), f.Items...), f.Index, f.archiveRows)
	}
	mu.Unlock()
	terms := wordsOf(query)
	seen := map[string]bool{}
	var hits []MovieHit
	for _, rows := range sets {
		for _, x := range rows {
			if x.ID == "" || seen[x.ID] {
				continue
			}
			seen[x.ID] = true
			rank := relevance(terms, x.Title)
			if rank == 0 {
				continue
			}
			title := caption(x.Title)
			if title == "" {
				continue
			}
			hits = append(hits, MovieHit{ID: x.ID, Title: title, Kind: x.Kind, Source: "RSS", Pixels: quality(title), Score: rank*10000 + quality(title)})
		}
	}
	mu.Lock()
	defer mu.Unlock()
	known := knownTitles()
	for i, h := range hits {
		note := movieNote(Item{ID: h.ID, Title: h.Title, Kind: h.Kind}, known)
		hits[i].Note = note
		if blockedNote(note) {
			hits[i].Score -= 50000
		}
	}
	return hits
}
