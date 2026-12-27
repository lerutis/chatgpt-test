package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxTorrent = 12 << 20

type attachment struct{ Name, Value, Problem string }

var inbox struct {
	sync.Mutex
	items []attachment
	bytes int
	last  time.Time
}
var inboxKey = token()
var startup []attachment

func torrentBytes(v string) ([]byte, error) {
	if len(v) > base64.StdEncoding.EncodedLen(maxTorrent) {
		return nil, errors.New("Filen är större än 12 MiB")
	}
	b, e := base64.StdEncoding.DecodeString(v)
	if e != nil || len(b) < 10 || b[0] != 'd' || !bytes.Contains(b, []byte("4:infod")) || b[len(b)-1] != 'e' {
		return nil, errors.New("Ogiltig torrentfil. Välj en .torrent-fil med metadata.")
	}
	return b, nil
}
func readAttachment(path string) attachment {
	a := attachment{Name: filepath.Base(path)}
	if !strings.EqualFold(filepath.Ext(path), ".torrent") {
		a.Problem = "Välj en fil med ändelsen .torrent"
		return a
	}
	f, e := os.Open(path)
	if e != nil {
		a.Problem = "Kan inte öppna filen"
		return a
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		a.Problem = "Välj en vanlig fil"
		return a
	}
	if st.Size() > maxTorrent {
		a.Problem = "Filen är större än 12 MiB"
		return a
	}
	data, e := io.ReadAll(io.LimitReader(f, maxTorrent+1))
	if e != nil {
		a.Problem = "Kan inte läsa filen"
		return a
	}
	a.Value = base64.StdEncoding.EncodeToString(data)
	if _, e = torrentBytes(a.Value); e != nil {
		a.Problem = e.Error()
		a.Value = ""
	}
	return a
}
func commandFiles(args []string) []attachment {
	var list []attachment
	total := 0
	for _, p := range args {
		if len(list) >= 24 || total >= 48<<20 {
			list = append(list, attachment{Problem: "För många filer. Öppna resten i en ny omgång."})
			break
		}
		a := readAttachment(p)
		total += len(a.Value)
		list = append(list, a)
	}
	return list
}
func pushAttachment(a attachment) (bool, error) {
	inbox.Lock()
	defer inbox.Unlock()
	if len(inbox.items) >= 64 || inbox.bytes+len(a.Value) > 80<<20 {
		return false, errors.New("Importkön är full")
	}
	inbox.items = append(inbox.items, a)
	inbox.bytes += len(a.Value)
	return time.Since(inbox.last) < 2500*time.Millisecond, nil
}

// Only the local, authenticated UI receives command-line files. No filesystem
// path from a request is ever opened by the server or its service account.
func pickup(w http.ResponseWriter, q Request) {
	inbox.Lock()
	defer inbox.Unlock()
	if q.Enable {
		inbox.last = time.Now()
	}
	if !q.Enable || len(inbox.items) == 0 {
		ioWrite(w)
		return
	}
	a := inbox.items[0]
	if e := json.NewEncoder(w).Encode(a); e == nil {
		inbox.bytes -= len(a.Value)
		inbox.items[0] = attachment{}
		inbox.items = inbox.items[1:]
	}
}
func receive(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		io.WriteString(w, hash(inboxKey))
		return
	}
	if r.Method != "POST" || r.Header.Get("X-Sund-Import") != inboxKey {
		http.Error(w, "Nekad", 403)
		return
	}
	var a attachment
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 18<<20)).Decode(&a) != nil || len(a.Name) > 1024 || len(a.Problem) > 512 {
		http.Error(w, "Fel format", 400)
		return
	}
	if a.Problem == "" {
		if _, e := torrentBytes(a.Value); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
	}
	active, e := pushAttachment(a)
	if e != nil {
		http.Error(w, e.Error(), 409)
		return
	}
	if active {
		w.WriteHeader(204)
	} else {
		w.WriteHeader(201)
	}
}
func sendAttachments(endpoint string, dirs []string, files []attachment) (bool, error) {
	var secret string
	for i := 0; i < 30 && secret == ""; i++ {
		r, e := local.Get(endpoint)
		if e == nil {
			data, _ := io.ReadAll(io.LimitReader(r.Body, 65))
			r.Body.Close()
			if r.StatusCode == 200 {
				for _, dir := range dirs {
					b, e := os.ReadFile(filepath.Join(dir, "import.key"))
					if e == nil && len(b) == 43 && hash(string(b)) == string(data) {
						secret = string(b)
						break
					}
				}
			}
		}
		if secret == "" {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if secret == "" {
		return false, errors.New("Kunde inte nå Sund 0.5. Stäng äldre versioner och kontrollera port 9284.")
	}
	active := true
	for _, a := range files {
		data, _ := json.Marshal(a)
		req, e := http.NewRequest("POST", endpoint, bytes.NewReader(data))
		if e != nil {
			return false, e
		}
		req.Header.Set("X-Sund-Import", secret)
		r, e := local.Do(req)
		if e != nil {
			return false, e
		}
		r.Body.Close()
		if r.StatusCode != 204 && r.StatusCode != 201 {
			return false, fmt.Errorf("Sund kunde inte ta emot filen (%d)", r.StatusCode)
		}
		if r.StatusCode == 201 {
			active = false
		}
	}
	return active, nil
}
