package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// The extension has its own credential. It cannot call the administration API.
var bridge = struct {
	sync.Mutex
	conn    *websocket.Conn
	allowed map[int]bool
	pending map[string]chan siteResponse
	code    string
	expiry  int64
}{pending: make(map[string]chan siteResponse)}

var extensionOrigin = regexp.MustCompile("^chrome-extension://[a-p]{32}$")

func proof(key, value string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

// Caller holds mu. Pairing is deliberately local to the server.
func connectSettings(w http.ResponseWriter, q Request, here bool) {
	if !here {
		http.Error(w, "Öppna Sund på servern", 403)
		return
	}
	bridge.Lock()
	defer bridge.Unlock()
	switch q.Kind {
	case "pair":
		bridge.code = token()
		bridge.expiry = now() + 180
		json.NewEncoder(w).Encode(M{"Code": bridge.code})
	case "remove":
		old := d.ConnectKey
		d.ConnectKey = ""
		if save() != nil {
			d.ConnectKey = old
			http.Error(w, "Kunde inte spara", 500)
			return
		}
		bridge.code = ""
		if bridge.conn != nil {
			bridge.conn.Close()
		}
		clear(choices)
		catalogVersion++
		ioWrite(w)
	default:
		http.Error(w, "Okänt val", 400)
	}
}

func connectSocket(w http.ResponseWriter, r *http.Request) {
	u := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return extensionOrigin.MatchString(r.Header.Get("Origin")) }}
	c, err := u.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(2048)
	c.SetReadDeadline(time.Now().Add(8 * time.Second))
	nonce := token()
	if c.WriteJSON(M{"Challenge": nonce}) != nil {
		return
	}
	var hello struct {
		Nonce, Proof string
		IDs          []int
	}
	if c.ReadJSON(&hello) != nil || len(hello.Nonce) != 43 || len(hello.IDs) > 3 {
		return
	}
	ids := map[int]bool{}
	for _, id := range hello.IDs {
		if siteByID(id).ID == 0 {
			return
		}
		ids[id] = true
	}
	scope, _ := json.Marshal(hello.IDs)
	challenge := nonce + "." + hello.Nonce + "." + string(scope)
	mu.Lock()
	bridge.Lock()
	secret := d.ConnectKey
	valid := func(k string) bool {
		return k != "" && hmac.Equal([]byte(hello.Proof), []byte(proof(k, "client."+challenge)))
	}
	if !valid(secret) && now() < bridge.expiry && valid(bridge.code) {
		d.ConnectKey = bridge.code
		if save() != nil {
			d.ConnectKey = secret
		} else {
			secret = bridge.code
			bridge.code = ""
		}
	}
	if !valid(secret) {
		bridge.Unlock()
		mu.Unlock()
		c.WriteJSON(M{"Denied": true})
		return
	}
	if bridge.conn != nil {
		bridge.conn.Close()
	}
	for ref, ch := range bridge.pending {
		delete(bridge.pending, ref)
		ch <- siteResponse{Code: "offline"}
	}
	bridge.conn = c
	bridge.allowed = ids
	err = c.WriteJSON(M{"Proof": proof(secret, "server."+challenge)})
	bridge.Unlock()
	mu.Unlock()
	defer func() {
		bridge.Lock()
		defer bridge.Unlock()
		if bridge.conn == c {
			bridge.conn = nil
			for ref, ch := range bridge.pending {
				delete(bridge.pending, ref)
				ch <- siteResponse{Code: "offline"}
			}
		}
	}()
	if err != nil {
		return
	}
	c.SetReadLimit(18 << 20)
	for {
		c.SetReadDeadline(time.Now().Add(55 * time.Second))
		var reply siteResponse
		if c.ReadJSON(&reply) != nil {
			return
		}
		bridge.Lock()
		if c == bridge.conn {
			if ch := bridge.pending[reply.Ref]; ch != nil {
				delete(bridge.pending, reply.Ref)
				ch <- reply
			}
		}
		bridge.Unlock()
	}
}

func linked(id int) bool {
	bridge.Lock()
	defer bridge.Unlock()
	return bridge.conn != nil && (id == 0 || bridge.allowed[id])
}
func connectRequest(ctx context.Context, t siteTask) (siteResponse, error) {
	var empty siteResponse
	path := sitePath(t)
	if path == "" && t.Action != "open" {
		return empty, errBad
	}
	ch := make(chan siteResponse, 1)
	bridge.Lock()
	if bridge.conn == nil || !bridge.allowed[t.ID] {
		bridge.Unlock()
		return empty, errors.New("Anslut Sund Connect igen")
	}
	bridge.pending[t.Ref] = ch
	bridge.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	err := bridge.conn.WriteJSON(M{"ID": t.ID, "Ref": t.Ref, "Action": t.Action, "Path": path})
	bridge.Unlock()
	defer func() { bridge.Lock(); delete(bridge.pending, t.Ref); bridge.Unlock() }()
	if err != nil {
		return empty, errors.New("Kontrollera Sund Connect")
	}
	ctx, cancel := context.WithTimeout(ctx, 17*time.Second)
	defer cancel()
	select {
	case res := <-ch:
		return siteResult(t.ID, res)
	case <-ctx.Done():
		return siteResult(t.ID, siteResponse{Code: "timeout"})
	}
}

// Keep edition qualifiers for local ranking, even when the site uses exact phrases.
var editionTerm = regexp.MustCompile("(?i)^(4k|uhd|fullhd|720p?|1080p?|2160p?|hdr10?|hdr|web-dl|bluray)$")

func catalogTerms(q string) string {
	var words []string
	for _, word := range strings.Fields(strings.NewReplacer(".", " ", "_", " ").Replace(q)) {
		if !editionTerm.MatchString(word) {
			words = append(words, word)
		}
	}
	if len(words) == 0 {
		return q
	}
	return strings.Join(words, " ")
}
