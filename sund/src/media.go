package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var episode = regexp.MustCompile("(?i)s([0-9]{1,3})e[0-9]{1,4}")
var season = regexp.MustCompile("(?i)(?:season|säsong)[ ._-]*([0-9]{1,3})$")
var media = regexp.MustCompile("(?i)[.](mkv|mp4|mov|avi|m4v|ts|m2ts|webm|mpg|mpeg|wmv)$")
var allowed = regexp.MustCompile("(?i)[.](srt|vtt|ass|sub|idx|ssa|flac|mp3|m4a|wav|ogg)$")
var part = regexp.MustCompile("(?i)[.]part([0-9]+)[.]rar$")
var archive = regexp.MustCompile("(?i)[.](zip|rar|7z|7z.001|zip.001)$")
var split = regexp.MustCompile("(?i)[.](r[0-9]{2}|7z[.][0-9]{3}|zip[.][0-9]{3})$")

func inspect(names []string) []string {
	var issues []string
	video := false
	packed := false
	for _, n := range names {
		if archive.MatchString(n) || split.MatchString(n) {
			packed = true
		}
		if strings.HasSuffix(strings.ToLower(n), ".iso") {
			issues = append(issues, "Skivavbild · "+n)
		}
		if !media.MatchString(n) {
			continue
		}
		video = true
		base := filepath.Base(n)
		ep := episode.FindStringSubmatch(base)
		s := season.FindStringSubmatch(filepath.Base(filepath.Dir(n)))
		if len(s) > 0 {
			if len(ep) == 0 {
				issues = append(issues, "Saknar SxxExx i säsongsmapp · "+n)
			} else {
				a, _ := strconv.Atoi(s[1])
				b, _ := strconv.Atoi(ep[1])
				if a != b {
					issues = append(issues, "Olika säsong i mapp och fil · "+n)
				}
			}
		}
		if strings.EqualFold(strings.TrimSuffix(base, filepath.Ext(base)), "sample") {
			issues = append(issues, "Kontrollera provklipp · "+n)
		}
	}
	if packed && !video {
		issues = append(issues, "Arkiv utan synlig videofil. Plex behöver uppackade filer.")
	}
	return issues
}

var running string

func selected(t Torrent) []string {
	var names []string
	for i, f := range t.Files {
		if i < len(t.FileStats) && !t.FileStats[i].Wanted {
			continue
		}
		if f.BytesCompleted != f.Length {
			return nil
		}
		names = append(names, filepath.FromSlash(f.Name))
	}
	return names
}
func schedule() {
	changed := false
	for _, t := range torrents {
		id := t.HashString
		j := d.Jobs[id]
		if t.PercentDone < 1 || t.Status == 1 || t.Status == 2 || len(t.Files) == 0 || t.ErrorString != "" {
			if j != nil && j.State == "Väntar" {
				delete(d.Jobs, id)
				changed = true
			}
			continue
		}
		if j != nil && j.State != "Väntar" {
			continue
		}
		names := selected(t)
		if len(names) == 0 {
			continue
		}
		if j == nil {
			j = &Job{Name: t.Name, State: "Granskad", Issues: inspect(names)}
			d.Jobs[id] = j
			changed = true
			for _, n := range names {
				if archive.MatchString(n) && d.Config.Unpack && t.DoneDate >= d.Config.Since {
					j.State = "Väntar"
					j.Due = now() + int64(d.Config.Delay)
					break
				}
			}
		}
		if j.State == "Väntar" && running == "" && now() >= j.Due {
			j.State = "Packar upp"
			running = id
			changed = true
			go process(t, names, d.Config.Output, j)
		}
	}
	if changed {
		save()
	}
}
func process(t Torrent, names []string, out string, j *Job) {
	path, list, e := extract(t, names, out)
	mu.Lock()
	defer mu.Unlock()
	running = ""
	if e != nil {
		j.State = "Fel"
		j.Note = e.Error()
	} else {
		j.State = "Uppackad"
		j.Note = path
		j.Issues = inspect(append(names, list...))
	}
	logEvent("Arkiv", t.Name+" · "+j.State+" "+j.Note)
	save()
}
func seven() string {
	for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if dir := os.Getenv(key); dir != "" {
			p := filepath.Join(dir, "7-Zip", "7z.exe")
			if _, e := os.Stat(p); e == nil {
				return p
			}
		}
	}
	for _, n := range []string{"7z", "7zz"} {
		if p, e := exec.LookPath(n); e == nil {
			return p
		}
	}
	return ""
}
func extract(t Torrent, names []string, out string) (string, []string, error) {
	beside := out == ""
	if beside {
		out = t.DownloadDir
	}
	if !filepath.IsAbs(out) || !filepath.IsAbs(t.DownloadDir) || len(t.HashString) < 10 {
		return "", nil, errors.New("Välj en absolut målmapp på servern")
	}
	if e := os.MkdirAll(out, 0700); e != nil {
		return "", nil, e
	}
	temp, e := os.MkdirTemp(out, ".sund-")
	if e != nil {
		return "", nil, e
	}
	defer os.RemoveAll(temp)
	root, e := os.OpenRoot(temp)
	if e != nil {
		return "", nil, e
	}
	defer root.Close()
	prefix := ""
	var files []string
	left := int64(100 << 30)
	put := func(n string, size int64, r io.Reader) error {
		n = filepath.FromSlash(strings.ReplaceAll(n, "\\", "/"))
		if !filepath.IsLocal(n) || strings.ContainsAny(n, ":*?\r\n") || size < 0 || size > left || len(files) >= 2000 {
			return errors.New("Otillåtet namn eller arkivgräns överskriden")
		}
		n = filepath.Join(prefix, n)
		if e := enough(temp, uint64(size), 0); e != nil {
			return e
		}
		if e := root.MkdirAll(filepath.Dir(n), 0700); e != nil {
			return e
		}
		w, e := root.OpenFile(n, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		count, e := io.Copy(w, io.LimitReader(r, size+1))
		closeErr := w.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
		if count != size {
			return errors.New("Ofullständig arkivfil")
		}
		files = append(files, n)
		left -= size
		return nil
	}
	for _, n := range names {
		if !archive.MatchString(n) {
			continue
		}
		if m := part.FindStringSubmatch(n); m != nil {
			v, _ := strconv.Atoi(m[1])
			if v != 1 {
				continue
			}
		}
		if !filepath.IsLocal(n) {
			return "", nil, errBad
		}
		if beside {
			prefix = filepath.Dir(n)
		}
		src := filepath.Join(t.DownloadDir, n)
		if strings.HasSuffix(strings.ToLower(n), ".zip") {
			z, e := zip.OpenReader(src)
			if e != nil {
				return "", nil, e
			}
			for _, f := range z.File {
				if !f.Mode().IsRegular() || (!media.MatchString(f.Name) && !allowed.MatchString(f.Name)) {
					continue
				}
				r, e := f.Open()
				if e == nil {
					e = put(f.Name, int64(f.UncompressedSize64), r)
					r.Close()
				}
				if e != nil {
					z.Close()
					return "", nil, e
				}
			}
			z.Close()
		} else {
			bin := seven()
			if bin == "" {
				return "", nil, errors.New("Installera 7-Zip på servern för RAR och 7z")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, "l", "-slt", "-ba", "-sccUTF-8", "-p-", "--", src)
			pipe, _ := cmd.StdoutPipe()
			if e := cmd.Start(); e != nil {
				return "", nil, e
			}
			b, e := io.ReadAll(io.LimitReader(pipe, 8<<20))
			pipe.Close()
			if cmd.Wait() != nil || e != nil || len(b) >= 8<<20 {
				return "", nil, errors.New("Kan inte läsa arkivet. Kontrollera delar och lösenord.")
			}
			for _, block := range strings.Split(string(bytes.ReplaceAll(b, []byte("\r"), nil)), "\n\n") {
				m := map[string]string{}
				for _, line := range strings.Split(block, "\n") {
					k, v, _ := strings.Cut(line, " = ")
					m[k] = v
				}
				file := m["Path"]
				if !media.MatchString(file) && !allowed.MatchString(file) {
					continue
				}
				size, e := strconv.ParseInt(m["Size"], 10, 64)
				if e != nil {
					return "", nil, e
				}
				cmd = exec.CommandContext(ctx, bin, "x", "-so", "-spd", "-p-", "-bsp0", "--", src, file)
				p, _ := cmd.StdoutPipe()
				if e = cmd.Start(); e != nil {
					return "", nil, e
				}
				e = put(file, size, p)
				p.Close()
				if cmd.Wait() != nil || e != nil {
					return "", nil, fmt.Errorf("Kunde inte packa upp %s · %v", file, e)
				}
			}
		}
	}
	if len(files) == 0 {
		return "", nil, errors.New("Ingen stödd media eller första arkivdel hittades")
	}
	root.Close()
	if beside {
		target, e := os.OpenRoot(out)
		if e != nil {
			return "", nil, e
		}
		defer target.Close()
		for _, file := range files {
			if _, e = target.Lstat(file); !os.IsNotExist(e) {
				return "", nil, fmt.Errorf("Målet finns redan eller är otillgängligt: %s. Inget skrevs över.", file)
			}
			if e = target.MkdirAll(filepath.Dir(file), 0700); e != nil {
				return "", nil, e
			}
		}
		for _, file := range files {
			tmp := filepath.Join(filepath.Base(temp), file)
			if err := target.Link(tmp, file); err != nil {
				if err = copyExclusive(target, tmp, file); err != nil {
					return "", nil, err
				}
			}
		}
		return filepath.Join(out, filepath.Dir(files[0])), files, nil
	}
	name := regexp.MustCompile("[^a-zA-Z0-9 åäöÅÄÖ._()-]").ReplaceAllString(t.Name, "_")
	runes := []rune(name)
	if len(runes) > 80 {
		name = string(runes[:80])
	}
	dest := filepath.Join(out, strings.Trim(name, " .")+" ["+hash(t.HashString)[:10]+"]")
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return "", nil, errors.New("Målmappen finns redan. Inget skrevs över.")
	}
	return dest, files, os.Rename(temp, dest)
}

var tv = regexp.MustCompile("(?i)(^|[^a-z0-9])(s[0-9]{1,3}(e[0-9]{1,4})?|[0-9]{1,2}x[0-9]{2}|season[ ._-]*[0-9]+|säsong[ ._-]*[0-9]+)([^a-z0-9]|$)")
var movie = regexp.MustCompile("(?i)(^|[^0-9])(19[0-9]{2}|20[0-9]{2})([^0-9]|$)")

func category(title string) string {
	if tv.MatchString(title) {
		return "TV"
	}
	if movie.MatchString(title) {
		return "Film"
	}
	return "Standard"
}
func route(a M, kind string) M {
	p := map[string]string{"TV": d.Config.TV, "Film": d.Config.Film}[kind]
	if p != "" {
		a["download-dir"] = p
	}
	return a
}

func copyExclusive(root *os.Root, src, dest string) error {
	in, e := root.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := root.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	closeErr := out.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		root.Remove(dest)
	}
	return e
}
