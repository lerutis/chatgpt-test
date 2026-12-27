package main

import "testing"

func TestVisibleReleases(t *testing.T) {
	old := d
	defer func() { d = old }()
	f := &Feed{Index: []Item{demoFilm("old", "Other.2024.720p")}}
	d.Feeds = []*Feed{f}
	f.Items = []Item{demoFilm("new", "There.Are.Gardens.2026.2160p"), demoFilm("other", "Fjällens.Hemlighet.2025.1080p")}
	for _, q := range []string{"There Are Gardens", "there are gardens 4K", "therearegardens", "Fjallens hemlighet"} {
		hits := movies(q)
		if len(hits) != 1 {
			t.Errorf("%s: %v", q, hits)
			continue
		}
		if _, ok := movieByID(hits[0].ID); !ok {
			t.Error("visible result unavailable")
		}
	}
	if len(movies("there are gardens 2024")) != 0 {
		t.Error("wrong year")
	}
}

func TestFreeSearch(t *testing.T) {
	old, wasOffline := d, offline
	defer func() { d = old; offline = wasOffline }()
	offline = ""
	f := &Feed{}
	d = Data{Config: Config{TV: t.TempDir()}, Feeds: []*Feed{f}}
	episode := demoFilm("tv", "There.Are.Gardens.S01E02.SWEDiSH.1080p")
	indexFeed(f, []Item{episode, demoFilm("noise", "There.Are.Other.Stories.2026.1080p"), demoFilm("bad", "There.Are.Gardens https://example.invalid/?token=test")})
	f.Items = []Item{episode}
	for _, q := range []string{"1. There Are Gardens", "gard", "gardens there", "gardns", "gardnes", "there are gardes", "therearegardens", "gardens s01", "there are gardens 1080"} {
		hits := movies(q)
		if len(hits) != 1 || hits[0].ID != "tv" {
			t.Errorf("%s: %v", q, hits)
			continue
		}
		x, reason := allowedMovie(hits[0])
		if reason != "" || x.Kind != "TV" {
			t.Fatal(x.Kind, reason)
		}
	}
	if len(movies("gardens s02")) != 0 {
		t.Fatal("season")
	}
	f.Error = "HTTP 401"
	if len(movies("gardens")) != 0 || noHits() == "" {
		t.Fatal("feed error")
	}
}
