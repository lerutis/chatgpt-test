package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var incompleteDir string
var sessionSeen int64

func sessionPaths(m M) {
	defaultDir, _ = m["download-dir"].(string)
	incompleteDir = ""
	if m["incomplete-dir-enabled"] == true {
		incompleteDir, _ = m["incomplete-dir"].(string)
	}
	sessionSeen = now()
}
func servicePath(path string) bool {
	p := strings.ToLower(strings.ReplaceAll(filepath.Clean(path), "\\", "/")) + "/"
	return strings.Contains(p, "/windows/serviceprofiles/") || strings.Contains(p, "/windows/system32/config/systemprofile/")
}
func destination(kind string) (string, error) {
	var p string
	switch kind {
	case "TV":
		p = d.Config.TV
	case "Film":
		p = d.Config.Film
	case "Standard", "":
	default:
		return "", errBad
	}
	if p == "" {
		p = d.Config.Base
	}
	if p == "" {
		if kind == "TV" || kind == "Film" {
			return "", fmt.Errorf("Mapp för %s saknas. Välj den eller en gemensam mapp i Inställningar.", kind)
		}
		p = defaultDir
	}
	if servicePath(p) {
		return "", errors.New("Sund stoppar hämtning till Windows tjänsteprofil. Välj en annan mapp i Inställningar.")
	}
	if !filepath.IsAbs(p) {
		return "", errors.New("Välj en nedladdningsmapp under Inställningar")
	}
	return filepath.Clean(p), nil
}
func addRouted(a M, kind, expected string) error {
	if raw, ok := a["metainfo"].(string); ok {
		if _, err := torrentBytes(raw); err != nil {
			return err
		}
	}
	p, e := requestedDestination(kind, expected)
	if e != nil {
		return e
	}
	if expected != "" && !strings.EqualFold(filepath.Clean(expected), p) {
		return errors.New("Målmappen ändrades. Öppna dialogen igen.")
	}
	if servicePath(incompleteDir) {
		return errors.New("Ändra mappen för ofullständiga hämtningar i Transmission först. Den pekar på en Windows-tjänsteprofil.")
	}
	a["download-dir"] = p
	return addChecked(a)
}
func sameDir(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
func moveSelected(q Request) error {
	if len(q.IDs) == 0 {
		return errBad
	}
	r, e := rpc("torrent-get", M{"ids": q.IDs, "fields": strings.Fields("hashString name status downloadDir files percentDone")})
	if e != nil {
		return e
	}
	var ts []Torrent
	b, _ := json.Marshal(r["torrents"])
	if json.Unmarshal(b, &ts) != nil || len(ts) != len(q.IDs) {
		return errors.New("Urvalet har ändrats. Markera på nytt.")
	}
	plan := map[string][]string{}
	seen := map[string]bool{}
	for _, t := range ts {
		id := t.HashString
		if t.Status != 0 {
			return errors.New("Pausa först samtliga valda överföringar och vänta tills de visar Pausad.")
		}
		if id == "" || q.Routes[id] == "" {
			return errBad
		}
		if running == id || (d.Jobs[id] != nil && d.Jobs[id].State == "Väntar") {
			return errors.New("Vänta tills uppackningen är klar.")
		}
		dest, e := requestedDestination(q.Routes[id], q.Targets[id])
		if e != nil {
			return e
		}
		if !sameDir(dest, q.Targets[id]) || !sameDir(t.DownloadDir, q.Sources[id]) {
			return errors.New("En sökväg har ändrats, öppna flyttdialogen igen.")
		}
		if sameDir(dest, t.DownloadDir) {
			continue
		}
		st, e := os.Stat(dest)
		if e != nil || !st.IsDir() {
			return fmt.Errorf("Mappen behöver finnas på servern och vara åtkomlig för Sund · %s", dest)
		}
		if len(t.Files) == 0 {
			return fmt.Errorf("Filinformation saknas för %s", t.Name)
		}
		for _, f := range t.Files {
			n := filepath.FromSlash(f.Name)
			if !filepath.IsLocal(n) {
				return errBad
			}
			for _, suffix := range []string{"", ".part"} {
				name := filepath.Join(dest, n+suffix)
				key := strings.ToLower(name)
				if seen[key] {
					return fmt.Errorf("Flera filer har samma mål · %s", name)
				}
				seen[key] = true
				if _, e := os.Lstat(name); !os.IsNotExist(e) {
					return fmt.Errorf("Målfilen finns redan eller kan inte kontrolleras · %s", name)
				}
			}
		}
		plan[dest] = append(plan[dest], id)
	}
	if len(plan) == 0 {
		return errors.New("Alla markerade överföringar har redan rätt mål.")
	}
	sent := 0
	for dest, ids := range plan {
		if _, e = rpc("torrent-set-location", M{"ids": ids, "location": dest, "move": true}); e != nil {
			return fmt.Errorf("%d flyttbeställningar skickade. Kontrollera återstående mål i Transmission · %w", sent, e)
		}
		sent += len(ids)
		logEvent("Flytt", fmt.Sprintf("%d begärda till %s", len(ids), dest))
	}
	return nil
}
