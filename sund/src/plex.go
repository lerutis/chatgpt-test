package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type PlexStatus struct {
	Count, Playing       int
	Last, LastPlay       int64
	Error, PlaybackError string
	Busy                 bool
}

var plex PlexStatus
var plexTitles = map[string]string{}
var plexBase = "http://127.0.0.1:32400"
var plexGeneration int
var nextScan, nextPlay int64

type plexResponse struct {
	MediaContainer struct {
		Size      int
		TotalSize int
		Directory []struct{ Key, Type string }
		Metadata  []struct {
			Title, GrandparentTitle, Type string
			Year, ParentIndex, Index      int
			Player                        struct{ State string }
			Media                         []struct {
				VideoResolution string
				Height          int
			}
		}
	}
}

func plexRead(path, token string) (plexResponse, error) {
	var out plexResponse
	req, e := http.NewRequest("GET", plexBase+path, nil)
	if e != nil {
		return out, e
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Plex-Token", token)
	req.Header.Set("X-Plex-Client-Identifier", "Sund-Windows")
	r, e := local.Do(req)
	if e != nil {
		return out, errors.New("Plex svarar inte på 127.0.0.1:32400")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return out, fmt.Errorf("Plex HTTP %d", r.StatusCode)
	}
	if e = json.NewDecoder(io.LimitReader(r.Body, 40<<20)).Decode(&out); e != nil {
		return out, errors.New("Ogiltigt svar från Plex")
	}
	return out, nil
}
func library(token string) (map[string]string, error) {
	sections, e := plexRead("/library/sections", token)
	if e != nil {
		return nil, e
	}
	titles := map[string]string{}
	for _, s := range sections.MediaContainer.Directory {
		typ := "1"
		if s.Type == "show" {
			typ = "4"
		} else if s.Type != "movie" {
			continue
		}
		if _, e := strconv.Atoi(s.Key); e != nil {
			return nil, errBad
		}
		for start := 0; start < 1000000; {
			r, e := plexRead(fmt.Sprintf("/library/sections/%s/all?type=%s&X-Plex-Container-Start=%d&X-Plex-Container-Size=300", s.Key, typ, start), token)
			if e != nil {
				return nil, e
			}
			m := r.MediaContainer
			for _, item := range m.Metadata {
				name := item.Title
				if typ == "4" {
					name = fmt.Sprintf("%s S%02dE%02d", item.GrandparentTitle, item.ParentIndex, item.Index)
				} else if item.Year > 0 {
					name += fmt.Sprintf(" (%d)", item.Year)
				}
				best := 0
				for _, v := range item.Media {
					px, _ := strconv.Atoi(v.VideoResolution)
					if strings.EqualFold(v.VideoResolution, "4k") {
						px = 2160
					}
					if px == 0 {
						px = v.Height
					}
					if px > best {
						best = px
					}
				}
				if best > 0 {
					name += fmt.Sprintf(" %dp", best)
				}
				k := identity(name)
				if k != "" && (titles[k] == "" || best > quality(titles[k])) {
					titles[k] = name + " · Plex"
				}
			}
			start += len(m.Metadata)
			if start >= m.TotalSize || len(m.Metadata) == 0 {
				break
			}
		}
	}
	return titles, nil
}
func resetPlex() {
	plexGeneration++
	plex = PlexStatus{}
	nextScan = 0
	nextPlay = 0
	plexTitles = map[string]string{}
}
func plexTick() {
	if !d.Config.Plex {
		return
	}
	token, g := d.Config.PlexToken, plexGeneration
	if now() >= nextPlay {
		nextPlay = now() + 15
		go func() {
			r, e := plexRead("/status/sessions", token)
			mu.Lock()
			defer mu.Unlock()
			if g != plexGeneration {
				return
			}
			if e != nil {
				plex.PlaybackError = e.Error()
				return
			}
			plex.PlaybackError = ""
			plex.LastPlay = now()
			plex.Playing = 0
			for _, v := range r.MediaContainer.Metadata {
				if v.Player.State == "playing" || v.Player.State == "buffering" {
					plex.Playing++
				}
			}
		}()
	}
	if plex.Busy || now() < nextScan {
		return
	}
	plex.Busy = true
	go func() {
		titles, e := library(token)
		mu.Lock()
		defer mu.Unlock()
		if g != plexGeneration {
			return
		}
		plex.Busy = false
		if e != nil {
			nextScan = now() + 120
			if plex.Error != e.Error() {
				logEvent("Plex", e.Error())
				save()
			}
			plex.Error = e.Error()
			return
		}
		plexTitles = titles
		plex.Last = now()
		plex.Error = ""
		plex.Count = len(titles)
		nextScan = now() + 1800
		logEvent("Plex", fmt.Sprintf("%d filmer och avsnitt indexerade", len(titles)))
		save()
	}()
}
func validate(c Config) error {
	if c.Reserve < 0 || c.Reserve > 100000 {
		return errBad
	}
	if c.Plex && strings.TrimSpace(c.PlexToken) == "" {
		return errors.New("Ange en Plex-token")
	}
	if c.StreamLimit && !c.Plex {
		return errors.New("Aktivera Plex för uppspelningsstyrning")
	}
	if c.Schedule && (!validClock(c.From) || !validClock(c.To) || c.From == c.To) {
		return errors.New("Kontrollera schemats start- och sluttid")
	}
	if (c.Schedule || c.StreamLimit) && (c.Down < 1 || c.Up < 1) {
		return errors.New("Ange positiva hastigheter i kB/s")
	}
	return nil
}
func refreshUpgrades() {
	if len(plexTitles) == 0 && len(torrents) == 0 && len(d.Titles) == 0 {
		return
	}
	known := knownTitles()
	changed := false
	for _, f := range d.Feeds {
		if f.Paused {
			continue
		}
		for _, x := range f.Items {
			if d.History[x.ID] != "" || !match(f, x.Title) {
				continue
			}
			old := known[identity(x.Title)]
			if quality(old) > 0 && quality(x.Title) > quality(old) {
				d.History[x.ID] = review
				logEvent("Uppgradering", x.Title+" · "+old)
				changed = true
			}
		}
	}
	if changed {
		save()
	}
}
