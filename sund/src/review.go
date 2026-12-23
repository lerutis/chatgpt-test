package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var nonWord = regexp.MustCompile(`[^\pL\pN]+`)
var epKey = regexp.MustCompile(`(?:^| )(?:s0*([0-9]+)e0*([0-9]+)|0*([0-9]+)x0*([0-9]+))(?: |$)`)
var yearKey = regexp.MustCompile(` (?:19|20)[0-9]{2}(?: |$)`)
var resolution = regexp.MustCompile(`(?i)(?:^|[^0-9])(480|576|720|1080|1440|2160|4320)p|(?i)\b(4k|uhd)\b`)

func quality(s string) int {
	m := resolution.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	if m[2] != "" {
		return 2160
	}
	n, _ := strconv.Atoi(m[1])
	return n
}
func identity(title string) string {
	t := strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(title), " "))
	if m := epKey.FindStringSubmatch(t); m != nil {
		name := strings.TrimSpace(strings.SplitN(t, m[0], 2)[0])
		name = yearKey.ReplaceAllString(name, "")
		if name == "" {
			return ""
		}
		a, _ := strconv.Atoi(m[1] + m[3])
		b, _ := strconv.Atoi(m[2] + m[4])
		return fmt.Sprintf("%s s%de%d", name, a, b)
	}
	if loc := yearKey.FindStringIndex(t); loc != nil {
		return strings.TrimSpace(t[:loc[1]])
	}
	if category(title) == "TV" {
		return ""
	}
	if loc := resolution.FindStringIndex(t); loc != nil {
		return strings.TrimSpace(t[:loc[0]])
	}
	return t
}

var pending = map[string]string{}

func knownTitles() map[string]string {
	m := map[string]string{}
	collect := func(title string) {
		k := identity(title)
		if k != "" && (m[k] == "" || quality(title) > quality(m[k])) {
			m[k] = title
		}
	}
	for k, v := range plexTitles {
		m[k] = v
	}
	for _, title := range d.Titles {
		collect(title)
	}
	for _, j := range d.Jobs {
		collect(j.Name)
	}
	for _, t := range torrents {
		collect(t.Name)
	}
	for _, title := range pending {
		collect(title)
	}
	return m
}
func duplicate(x Item, known map[string]string) string {
	old := known[identity(x.Title)]
	if old == "" {
		return ""
	}
	msg := "Möjlig dubblett"
	a, b := quality(old), quality(x.Title)
	if a > 0 && b > a {
		msg = fmt.Sprintf("Högre upplösning · %dp → %dp", a, b)
	}
	return msg + " · " + old
}

const review = "Granska"

func automatic(f *Feed, x Item, known map[string]string) {
	if d.History[x.ID] != "Väntar" || !f.Auto || f.Paused || !match(f, x.Title) {
		return
	}
	if d.Config.Plex && (plex.Last == 0 || plex.Error != "") {
		return
	}
	if x.Kind == "Standard" || duplicate(x, known) != "" {
		reason := duplicate(x, known)
		if reason == "" {
			reason = "Osäker typ"
		}
		logEvent("Granskning", x.Title+" · "+reason)
		d.History[x.ID] = review
		save()
		return
	}
	if offline != "" {
		return
	}
	queue(x)
	if k := identity(x.Title); k != "" {
		known[k] = x.Title
	}
}
