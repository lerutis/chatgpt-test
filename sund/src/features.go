package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	At         int64
	Area, Text string
}

func logEvent(area, msg string) {
	d.Events = append([]Event{{now(), area, msg}}, d.Events...)
	if len(d.Events) > 500 {
		d.Events = d.Events[:500]
	}
}

type Rule struct {
	Title, Require, Exclude string
	Pixels                  int
	HEVC, HDR, NoDV         bool
}

func (r Rule) fits(s string) bool {
	n := " " + nonWord.ReplaceAllString(strings.ToLower(s), " ") + " "
	title := strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(r.Title), " "))
	if title == "" || !strings.Contains(n, " "+title+" ") {
		return false
	}
	for _, k := range strings.Fields(strings.ToLower(r.Require)) {
		if !strings.Contains(strings.ToLower(s), k) {
			return false
		}
	}
	for _, k := range strings.Fields(strings.ToLower(r.Exclude)) {
		if strings.Contains(strings.ToLower(s), k) {
			return false
		}
	}
	has := func(keys ...string) bool {
		for _, k := range keys {
			if strings.Contains(n, " "+k+" ") {
				return true
			}
		}
		return false
	}
	return (r.Pixels == 0 || quality(s) == r.Pixels) && (!r.HEVC || has("h265", "h 265", "x265", "hevc")) && (!r.HDR || has("hdr", "hdr10", "hdr10plus")) && (!r.NoDV || !has("dv", "dovi", "dolby vision", "dolbyvision"))
}

type Profile struct{ Host, Code string }

func profiles(w http.ResponseWriter, q Request) {
	mu.Lock()
	defer mu.Unlock()
	switch q.Action {
	case "profiles":
		names := []string{}
		for k := range d.Profiles {
			names = append(names, k)
		}
		json.NewEncoder(w).Encode(M{"Names": names, "Last": d.Last})
		return
	case "remember":
		if d.Profiles == nil {
			d.Profiles = map[string]Profile{}
		}
		if q.ID == "" || q.Host == "" || len(q.Code) != 108 {
			http.Error(w, "Kontrollera profil", 400)
			return
		}
		d.Profiles[q.ID] = Profile{q.Host, q.Code}
		if q.Enable {
			d.Last = q.ID
		} else if d.Last == q.ID {
			d.Last = ""
		}
	case "forget":
		delete(d.Profiles, q.ID)
		if d.Last == q.ID {
			d.Last = ""
		}
	case "last":
		d.Last = q.ID
	}
	if e := save(); e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	ioWrite(w)
}
func ioWrite(w http.ResponseWriter) { w.Write([]byte("{}")) }
func readData() error {
	b, e := os.ReadFile("state.bin")
	if e == nil {
		b, e = protect(b, false)
	} else if os.IsNotExist(e) {
		b, e = os.ReadFile("state.json")
		if os.IsNotExist(e) {
			return nil
		}
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, &d)
}

var asService bool

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--engine-smoke" {
		if err := engineSmoke(); err != nil {
			panic(err)
		}
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "--site-desktop" || os.Args[1] == "--site-smoke") {
		siteDesktop(os.Args[1] == "--site-smoke")
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "--register-open" || os.Args[1] == "--remove-open") {
		if e := registerOpen(os.Args[1] == "--remove-open"); e != nil {
			reportOpenError(e)
			os.Exit(1)
		}
		return
	}
	asService = len(os.Args) > 1 && os.Args[1] == "--service"
	if asService {
		serviceStart()
		return
	}
	startup = commandFiles(os.Args[1:])
	dir, e := os.UserConfigDir()
	if e != nil {
		panic(e)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() { <-stop; finish(); os.Exit(0) }()
	runApp(filepath.Join(dir, "Sund"), nil)
}
func finish() { mu.Lock(); defer mu.Unlock(); restoreLimit(); save(); engineClose(true) }

type Volume struct {
	Path  string
	Free  uint64
	Error string
}

func volume(p string) Volume {
	v := Volume{Path: p}
	if !filepath.IsAbs(p) {
		v.Error = "Mapp saknas"
		return v
	}
	for {
		n, e := freeBytes(p)
		if e == nil {
			v.Free = n
			return v
		}
		if !os.IsNotExist(e) || filepath.Dir(p) == p {
			v.Error = "Kan inte läsa disk"
			return v
		}
		p = filepath.Dir(p)
	}
}
func disks() map[string]Volume {
	m := map[string]Volume{}
	for k, p := range map[string]string{"Gemensam": d.Config.Base, "Film": d.Config.Film, "TV": d.Config.TV, "Uppackning": d.Config.Output, "Standard": defaultDir} {
		if p != "" {
			m[k] = volume(p)
		}
	}
	return m
}

var defaultDir string

const gib = 1 << 30

func enough(dir string, need uint64, reserve int) error {
	v := volume(dir)
	if v.Error != "" {
		return errors.New(v.Error + " · " + dir)
	}
	if need > v.Free || uint64(reserve)*gib > v.Free-need {
		return fmt.Errorf("Otillräckligt utrymme i %s · %.1f GiB ledigt, %.1f GiB behövs inklusive reserv", dir, float64(v.Free)/gib, float64(need)/gib+float64(reserve))
	}
	return nil
}
func capacity(t Torrent, c Config) error {
	if !c.CheckDisk {
		return nil
	}
	n := t.LeftUntilDone
	if n <= 0 && t.PercentDone < 1 {
		n = t.TotalSize
	}
	if n < 0 {
		return errBad
	}
	if e := enough(t.DownloadDir, uint64(n), c.Reserve); e != nil {
		return e
	}
	if !c.Unpack {
		return nil
	}
	packed := false
	for _, f := range t.Files {
		if archive.MatchString(f.Name) {
			packed = true
			break
		}
	}
	if !packed {
		return nil
	}
	dest := c.Output
	if dest == "" {
		dest = t.DownloadDir
	}
	size := uint64(t.TotalSize)
	if strings.EqualFold(filepath.VolumeName(dest), filepath.VolumeName(t.DownloadDir)) {
		size += uint64(n)
	}
	return enough(dest, size, c.Reserve)
}
func checkStart(ids []string) error {
	if !d.Config.CheckDisk {
		return nil
	}
	r, e := rpc("torrent-get", M{"ids": ids, "fields": strings.Fields("hashString downloadDir files totalSize leftUntilDone percentDone")})
	if e != nil {
		return e
	}
	var ts []Torrent
	b, _ := json.Marshal(r["torrents"])
	if json.Unmarshal(b, &ts) != nil || len(ts) == 0 {
		return errors.New("Kunde inte läsa storlek, kontrollera pausade överföringar")
	}
	for _, t := range ts {
		if e := capacity(t, d.Config); e != nil {
			return e
		}
		if t.TotalSize == 0 {
			if d.Metadata == nil {
				d.Metadata = map[string]bool{}
			}
			d.Metadata[t.HashString] = true
		}
	}
	return nil
}
func addChecked(a M) error {
	if d.Config.CheckDisk {
		a["paused"] = true
	}
	r, e := rpc("torrent-add", a)
	if e != nil {
		return e
	}
	if r["torrent-duplicate"] != nil {
		return errors.New("Finns redan i Transmission")
	}
	if !d.Config.CheckDisk {
		return nil
	}
	t, ok := r["torrent-added"].(map[string]any)
	id, _ := t["hashString"].(string)
	if !ok || id == "" {
		return errors.New("Kontrollera tillagd torrent i Transmission")
	}
	ids := []string{id}
	if e = checkStart(ids); e != nil {
		logEvent("Disk", "Pausad · "+e.Error())
		return fmt.Errorf("Tillagd pausad · %w", e)
	}
	_, e = rpc("torrent-start", M{"ids": ids})
	return e
}
func metadataCheck() {
	for _, t := range torrents {
		if !d.Metadata[t.HashString] || t.TotalSize == 0 {
			continue
		}
		if e := capacity(t, d.Config); e != nil {
			if _, err := rpc("torrent-stop", M{"ids": []string{t.HashString}}); err != nil {
				continue
			}
			logEvent("Disk", t.Name+" · pausad · "+e.Error())
		}
		delete(d.Metadata, t.HashString)
		save()
	}
}
func window(start, end, at string) bool {
	if start == "" || end == "" || start == end {
		return false
	}
	if start < end {
		return at >= start && at < end
	}
	return at >= start || at < end
}
func validClock(s string) bool { _, e := time.Parse("15:04", s); return e == nil && len(s) == 5 }
func restoreLimit() error {
	if d.Previous == nil {
		return nil
	}
	if _, e := rpc("session-set", d.Previous); e != nil {
		return e
	}
	d.Previous = nil
	logEvent("Hastighet", "Tidigare gränser återställda")
	return save()
}

var speedError string

func speedTick() {
	c := d.Config
	active := c.Schedule && window(c.From, c.To, time.Now().Format("15:04")) || c.StreamLimit && plex.Playing > 0 && now()-plex.LastPlay < 90
	if offline != "" {
		return
	}
	speedError = ""
	if !active && d.Previous != nil {
		if e := restoreLimit(); e != nil {
			speedError = e.Error()
		}
		return
	}
	if active && d.Previous != nil {
		return
	}
	if !active && defaultDir != "" && now()-sessionSeen < 30 {
		return
	}
	r, e := rpc("session-get", M{})
	if e != nil {
		speedError = e.Error()
		return
	}
	sessionPaths(r)
	if !active {
		return
	}
	if r["alt-speed-enabled"] == true {
		speedError = "Transmission använder alternativ hastighet"
		return
	}
	prev := M{}
	next := M{}
	for dir, v := range map[string]int{"down": c.Down, "up": c.Up} {
		k := "speed-limit-" + dir
		if r[k] == nil || r[k+"-enabled"] == nil {
			speedError = "Saknar RPC-stöd för gränser"
			return
		}
		prev[k] = r[k]
		prev[k+"-enabled"] = r[k+"-enabled"]
		if old, ok := r[k].(float64); ok && r[k+"-enabled"] == true && int(old) < v {
			v = int(old)
		}
		next[k] = v
		next[k+"-enabled"] = true
	}
	d.Previous = prev
	if e = save(); e != nil {
		d.Previous = nil
		speedError = e.Error()
		return
	}
	if _, e = rpc("session-set", next); e != nil {
		speedError = e.Error()
		d.Previous = nil
		save()
		return
	}
	logEvent("Hastighet", "Begränsning aktiverad · "+strconv.Itoa(c.Down)+" / "+strconv.Itoa(c.Up)+" kB/s")
	save()
}
