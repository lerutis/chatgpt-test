package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page string

func token() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

var key = token()
var server *http.Server
var pairing, serverError string

func listen(enable bool) error {
	if server != nil {
		go server.Shutdown(context.Background())
		server = nil
	}
	d.Remote = false
	pairing = ""
	serverError = ""
	if !enable {
		d.Seed = nil
		d.Secret = nil
		d.Certificate = nil
		return nil
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0)}
	cert, e := x509.CreateCertificate(rand.Reader, tpl, tpl, pub, priv)
	if e != nil {
		return e
	}
	password := token()
	if len(d.Seed) == 32 && len(d.Secret) > 0 && len(d.Certificate) > 0 {
		priv = ed25519.NewKeyFromSeed(d.Seed)
		cert = d.Certificate
		password = string(d.Secret)
	} else {
		d.Seed = priv.Seed()
		d.Secret = []byte(password)
		d.Certificate = cert
	}
	pairing = hash(string(cert)) + "." + password
	l, e := rpcListen("tcp", ":9285", &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{cert}, PrivateKey: priv}}})
	if e != nil {
		pairing = ""
		return e
	}
	server = &http.Server{Handler: withLAN(func(w http.ResponseWriter, r *http.Request) { handle(w, r, password, false) }), ReadTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	d.Remote = true
	go server.Serve(l)
	return nil
}

type Request struct {
	Indexers                      []int
	Expected                      string
	Targets, Sources              map[string]string
	Discord                       DiscordSettings
	Profile                       string
	Kind                          string
	Routes                        map[string]string
	Action, ID, Value, Host, Code string
	IDs                           []string
	Config                        Config
	Feed                          Feed
	Enable                        bool
}

var peerPool struct {
	sync.Mutex
	pin    string
	client *http.Client
}

func pinnedClient(pin string) *http.Client {
	peerPool.Lock()
	defer peerPool.Unlock()
	if peerPool.pin == pin && peerPool.client != nil {
		return peerPool.client
	}
	if peerPool.client != nil {
		peerPool.client.CloseIdleConnections()
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) != 1 || hash(string(cs.PeerCertificates[0].Raw)) != pin {
			return errors.New("Ny parkopplingskod behövs")
		}
		return nil
	}}
	client := &http.Client{Timeout: 35 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg, IdleConnTimeout: 45 * time.Second, MaxIdleConns: 4}, CheckRedirect: local.CheckRedirect}

	peerPool.pin, peerPool.client = pin, client
	return client
}
func forward(w http.ResponseWriter, b []byte, host, code string) error {
	pin, secret, ok := strings.Cut(code, ".")
	if !ok || len(pin) != 64 || strings.ContainsAny(host, " /?#@") {
		return errBad
	}
	client := pinnedClient(pin)
	req, e := http.NewRequest("POST", "https://"+net.JoinHostPort(host, "9285")+"/api", bytes.NewReader(b))
	if e != nil {
		return errBad
	}
	req.Header.Set("X-Sund", secret)
	res, e := client.Do(req)
	if e != nil {
		return fmt.Errorf("Fjärrsession · %w", e)
	}
	defer res.Body.Close()
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
	return nil
}
func handle(w http.ResponseWriter, r *http.Request, password string, here bool) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	if here && r.Host != "127.0.0.1:9284" {
		http.Error(w, "Host", 403)
		return
	}
	if here && r.URL.Path == "/connect" {
		connectSocket(w, r)
		return
	}
	if here && r.URL.Path == "/sites" {
		siteSocket(w, r, password)
		return
	}
	if here && r.URL.Path == "/open" {
		receive(w, r)
		return
	}
	if here && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if asService {
			w.Header().Set("Referrer-Policy", "no-referrer")
			io.WriteString(w, strings.Replace(page, "'__KEY__'", "window.sundKey", 1))
		} else {
			io.WriteString(w, strings.Replace(page, "__KEY__", key, 1))
		}
		return
	}
	if r.Method != "POST" || r.URL.Path != "/api" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Sund")), []byte(password)) != 1 {
		http.Error(w, "Åtkomst nekad", 403)
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 18<<20))
	var q Request
	if e != nil || json.Unmarshal(b, &q) != nil {
		http.Error(w, "Ogiltig begäran", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if here {
		switch q.Action {
		case "pickup":
			pickup(w, q)
			return
		case "profiles", "remember", "forget", "last":
			profiles(w, q)
			return
		}
		if q.Profile != "" {
			mu.Lock()
			p, ok := d.Profiles[q.Profile]
			mu.Unlock()
			if !ok {
				http.Error(w, "Profilen saknas", 400)
				return
			}
			q.Host = p.Host
			q.Code = p.Code
			q.Profile = ""
		}
	}
	if here && q.Host != "" {
		host, code := q.Host, q.Code
		q.Host = ""
		q.Code = ""
		b, _ = json.Marshal(q)
		if e = forward(w, b, host, code); e != nil {
			http.Error(w, e.Error(), 502)
		}
		return
	}
	mu.Lock()
	if !here && (!d.Remote || !strings.HasSuffix(pairing, "."+password)) {
		mu.Unlock()
		http.Error(w, "Session avslutad", 403)
		return
	}
	switch q.Action {
	case "connect":
		defer mu.Unlock()
		connectSettings(w, q, here)
		return
	case "site":
		mu.Unlock()
		handleSite(w, r, q, here)
		return
	case "lookup", "preview", "order", "probe", "catalog":
		catalogRequest(w, r, q)
		return
	}
	if q.Action == "live" {
		c, session := d.Config, sid
		mu.Unlock()

		rows, err := readRows(c, &session, false)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		json.NewEncoder(w).Encode(M{"Torrents": rows})
		return
	}
	if q.Action == "folders" {
		defer mu.Unlock()
		v, err := folders(q.Value)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		json.NewEncoder(w).Encode(v)
		return
	}
	if q.Action == "state" {
		c := d.Config
		c.Password = ""
		c.PlexToken = ""
		host, _ := os.Hostname()
		feeds := []Feed{}
		known := knownTitles()
		for _, f := range d.Feeds {
			v := *f
			v.URL = ""
			v.Index = nil
			v.Items = append([]Item{}, f.Items...)
			for i := range v.Items {
				x := &v.Items[i]
				x.Link = ""
				x.Status = d.History[x.ID]
				if x.Status != "Tillagd" && x.Status != "Hämtar" && x.Status != "Ignorerad" {
					x.Warning = duplicate(*x, known)
					if x.Kind == "Standard" && x.Status == review && x.Warning == "" {
						x.Warning = "Osäker typ · välj mål före hämtning"
					}
				}
			}
			feeds = append(feeds, v)
		}
		total, active := 0, 0
		for _, f := range d.Feeds {
			if !f.Paused && f.Error == "" {
				active++
				total += len(f.Index) + len(f.archiveRows)
				if len(f.Index) == 0 {
					total += len(f.Items)
				}
			}
		}
		payload := M{"Live": true, "DefaultDir": defaultDir, "IncompleteDir": incompleteDir, "Discord": M{"Enabled": d.Discord.Enabled, "Channel": d.Discord.Channel, "HasToken": d.Discord.Token != "", "Status": discordStatus, "Count": total, "Sources": active}, "Events": d.Events, "Volumes": disks(), "Service": asService, "Plex": plex, "Limited": d.Previous != nil, "LimitError": speedError, "Host": host, "Config": c, "Feeds": feeds, "Jobs": d.Jobs, "Torrents": torrents, "Error": offline, "Seven": seven() != "", "Here": here, "Remote": d.Remote}
		{
			payload["Catalog"] = M{"Enabled": d.Catalog.Key != "", "Sources": activeSources()}
			payload["Sites"] = siteState()
			payload["Connect"] = M{"Online": linked(0), "Paired": d.ConnectKey != "", "Archive": archiveCount(), "Warning": archiveWarning()}
			payload["Mobile"] = mobileInfo()
			payload["LAN"] = M{"Server": d.LAN.Server, "Network": d.LAN.Network, "Options": lanNetworks(), "Enabled": lanServer != nil, "Error": lanError}
			payload["Pair"] = pairing
			payload["ServerError"] = serverError
		}
		data, err := json.Marshal(payload)
		mu.Unlock()
		if err != nil {
			http.Error(w, "Kunde inte läsa status", 500)
			return
		}
		w.Write(data)
		return
	}
	defer mu.Unlock()
	if q.Action == "mobile-password" {
		if mobileServer == nil {
			http.Error(w, "Mobilanslutningen är avstängd", 400)
			return
		}
		json.NewEncoder(w).Encode(M{"Password": d.Mobile.Password})
		return
	}
	revision++
	oldLAN := lanServer
	oldBot := d.Discord
	oldMobile := d.Mobile
	e = action(q)
	if e == nil {
		logEvent("Klient", map[string]string{"lan": "LAN-inställningar ändrade", "mobile": "Inställningar för Transmission-klienter ändrade", "move": "Flytt begärd i Transmission", "discord": "Discord-inställningar sparade", "config": "Inställningar sparade", "select": "RSS-val skickat", "feed": "Flöde sparat", "delete": "Flöde borttaget", "refresh": "Uppdatering begärd", "remote": "Fjärråtkomst ändrad", "ignore": "Träff ignorerad", "start": "Start begärd", "stop": "Paus begärd", "verify": "Verifiering begärd", "remove": "Borttagen från kön", "link": "Länk tillagd", "file": "Torrentfil tillagd", "unpack": "Uppackning beställd", "plex": "Plex-synk begärd"}[q.Action])
	} else {
		logEvent("Fel", e.Error())
		save()
	}
	if e == nil {
		e = save()
	}
	if q.Action == "lan" && e != nil && q.Enable && oldLAN == nil && lanServer != nil {
		lanToggle(false, "")
	}
	if q.Action == "mobile" && e != nil && oldMobile.Password == "" && mobileServer != nil {
		mobileToggle(false)
	}
	if q.Action == "discord" {
		if e == nil {
			syncBot()
		} else {
			d.Discord = oldBot
		}
	}
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	io.WriteString(w, "{}")
}
func action(q Request) error {
	switch q.Action {
	case "discord":
		c := q.Discord
		if c.Token == "" && !q.Enable {
			c.Token = d.Discord.Token
		}
		if e := checkBot(c); e != nil {
			return e
		}
		d.Discord = c
	case "lan":
		return lanToggle(q.Enable, q.Value)
	case "mobile":
		return mobileToggle(q.Enable)
	case "remote":
		if d.Remote == q.Enable {
			return nil
		}
		return listen(q.Enable)
	case "plex":
		if !d.Config.Plex {
			return errors.New("Aktivera och spara Plex först")
		}
		nextScan = 0
		plexTick()
	case "config":
		c := q.Config
		if d.EngineKey != "" {
			c.Port, c.User, c.Password = d.Config.Port, d.Config.User, d.EngineKey
		}
		if c.PlexToken == "" {
			c.PlexToken = d.Config.PlexToken
		}
		if e := validate(c); e != nil {
			return e
		}
		for _, p := range []string{c.TV, c.Film, c.Output, c.Base} {
			if p != "" && servicePath(p) {
				return errors.New("Välj en mapp utanför Windows tjänsteprofil")
			}
			if p != "" && !filepath.IsAbs(p) {
				return errors.New("Ange absoluta sökvägar på servern")
			}
		}
		if c.Port < 1 || c.Port > 65535 || c.Interval < 1 || c.Interval > 1440 || c.Delay < 0 || c.Delay > 86400 {
			return errBad
		}
		if c.Unpack && c.Output != "" && !filepath.IsAbs(c.Output) {
			return errors.New("Ange en absolut mapp för uppackning")
		}
		if c.Password == "" && c.User == d.Config.User {
			c.Password = d.Config.Password
		}
		c.Since = d.Config.Since
		if !d.Config.Unpack && c.Unpack {
			c.Since = now()
		}
		if !c.Unpack {
			for _, j := range d.Jobs {
				if j.State == "Väntar" {
					j.State = "Granskad"
				}
			}
		}
		if e := restoreLimit(); e != nil {
			return e
		}
		if c.PlexToken != d.Config.PlexToken || c.Plex != d.Config.Plex {
			resetPlex()
		}
		sessionSeen = 0
		incompleteDir = ""
		defaultDir = ""
		d.Config = c
		sid = ""
	case "feed":
		f := q.Feed
		if strings.TrimSpace(f.Name) == "" || f.Auto && len(strings.Fields(f.Include)) == 0 && len(f.Rules) == 0 {
			return errors.New("Namn och sökord för aktiva regler krävs")
		}
		for _, r := range f.Rules {
			if strings.TrimSpace(r.Title) == "" {
				return errors.New("Ge varje serieregel en titel")
			}
		}
		old := find(f.ID)
		if old == nil {
			old = &Feed{ID: token()}
			if !strings.HasPrefix(f.URL, "https://") {
				return errBad
			}
			d.Feeds = append(d.Feeds, old)
		}
		if f.URL != "" && old.URL != f.URL {
			if !strings.HasPrefix(f.URL, "https://") || refreshing[old.ID] {
				return errBad
			}
			forgetArchive(old)
			old.URL = f.URL
			old.Items = nil
			old.Index = nil
			old.Ready = false
		}
		old.Rules = f.Rules
		old.Name = f.Name
		old.Auto = f.Auto
		old.Include = f.Include
		old.Exclude = f.Exclude
		old.Paused = f.Paused
		if !old.Paused {
			refresh(old)
		}
	case "delete":
		for i, f := range d.Feeds {
			if f.ID == q.ID {
				forgetArchive(f)
				d.Feeds = append(d.Feeds[:i], d.Feeds[i+1:]...)
				break
			}
		}
	case "refresh":
		for _, f := range d.Feeds {
			if !f.Paused && (q.ID == "" || q.ID == f.ID) {
				refresh(f)
			}
		}
	case "ignore":
		if _, ok := d.History[q.ID]; ok && !adding[q.ID] && d.History[q.ID] != "Tillagd" {
			d.History[q.ID] = "Ignorerad"
		}
	case "select":
		var batch []Item
		for _, f := range d.Feeds {
			for _, x := range f.Items {
				for _, id := range q.IDs {
					if x.ID == id {
						if d.History[id] == review && x.Kind == "Standard" && q.Routes[id] == "" {
							return errors.New("Välj mapp för " + x.Title)
						}
						if k := q.Routes[id]; k != "" {
							x.Kind = k
						}
						if x.Kind == "Annan" {
							if _, err := requestedDestination(x.Kind, q.Targets[id]); err != nil {
								return err
							}
						}
						batch = append(batch, x)
					}
				}
			}
		}
		for _, x := range batch {
			if x.Kind == "Annan" {
				enqueueTarget(x, nil, q.Targets[x.ID])
			} else {
				queue(x)
			}
		}
	case "move":
		return moveSelected(q)
	case "file":
		e := addRouted(M{"metainfo": q.Value}, q.Kind, q.Expected)
		return e
	case "link":
		if !strings.HasPrefix(q.Value, "magnet:?") && !strings.HasPrefix(q.Value, "https://") {
			return errBad
		}
		a := M{"filename": q.Value}
		if strings.HasPrefix(q.Value, "https://") {
			b, e := fetch(q.Value, 12<<20)
			if e != nil {
				return e
			}
			a = M{"metainfo": base64.StdEncoding.EncodeToString(b)}
		}
		e := addRouted(a, q.Kind, q.Expected)
		return e
	case "start", "stop", "verify", "remove":
		if len(q.IDs) == 0 {
			return errBad
		}
		if q.Action == "start" {
			if e := checkStart(q.IDs); e != nil {
				return e
			}
		}
		_, e := rpc("torrent-"+q.Action, M{"ids": q.IDs})
		return e
	case "unpack":
		if running == q.ID {
			return errors.New("Kontrollera målmapp och pågående jobb")
		}
		for _, t := range torrents {
			if t.HashString == q.ID && t.PercentDone == 1 {
				d.Jobs[q.ID] = &Job{Name: t.Name, State: "Väntar", Due: now()}
				return nil
			}
		}
		return errBad
	default:
		return errBad
	}
	return nil
}
func runApp(dir string, ready chan bool) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		panic(e)
	}
	if e := os.Chdir(dir); e != nil {
		panic(e)
	}
	l, e := net.Listen("tcp", "127.0.0.1:9284")
	if e != nil {
		if !asService && len(startup) > 0 {
			dirs := []string{dir}
			if root := os.Getenv("ProgramData"); root != "" {
				dirs = append(dirs, filepath.Join(root, "SundService"))
			}
			active, err := sendAttachments("http://127.0.0.1:9284/open", dirs, startup)
			if err != nil {
				reportOpenError(err)
				return
			}
			if active {
				return
			}
		}
		if runtime.GOOS == "windows" && !asService {
			launch()
		}
		return
	}
	if e = os.WriteFile("import.key", []byte(inboxKey), 0600); e != nil {
		panic(e)
	}
	for _, a := range startup {
		pushAttachment(a)
	}
	startup = nil
	if e = readData(); e != nil {
		panic(e)
	}
	for _, f := range d.Feeds {
		loadArchive(f)
	}
	for _, j := range d.Jobs {
		if j.State == "Packar upp" {
			j.State = "Fel"
			j.Note = "Avbröts vid avslut. Försök igen."
		}
	}
	for k, s := range d.History {
		if s == "Hämtar" {
			d.History[k] = "Fel · avbruten"
		}
	}
	if e = engineStart(); e != nil {
		if !asService {
			reportOpenError(e)
		}
		fmt.Println(e)
		l.Close()
		return
	}
	defer engineClose(true)
	if d.LAN.Network != "" {
		if err := lanStart(d.LAN); err != nil {
			lanError = err.Error()
		}
	}
	if d.Mobile.Password != "" {
		if err := mobileListen(d.Mobile); err != nil {
			mobileError = err.Error()
		}
	}
	if d.Remote {
		if e = listen(true); e != nil {
			serverError = e.Error()
		}
	}
	logEvent("System", "Sund 0.15 startad")
	if e = save(); e != nil {
		panic(e)
	}
	mu.Lock()
	syncBot()
	mu.Unlock()
	if ready != nil {
		if e = os.WriteFile("access.key", []byte(key), 0600); e != nil {
			panic(e)
		}
		ready <- true
	}
	go func() {
		for {
			poll()
			mu.Lock()
			plexTick()
			speedTick()
			metadataCheck()
			refreshUpgrades()
			known := knownTitles()
			for _, f := range d.Feeds {
				if !f.Paused {
					if now()-f.Checked >= int64(d.Config.Interval)*60 {
						refresh(f)
					}
					for _, x := range f.Items {
						automatic(f, x, known)
					}
				}
			}
			mu.Unlock()
			time.Sleep(4 * time.Second)
		}
	}()
	fmt.Println("Sund · http://127.0.0.1:9284/   Låt detta fönster vara öppet.")
	if runtime.GOOS == "windows" && !asService {
		startSiteDesktop(key)
		go launch()
	}
	http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handle(w, r, key, true) }))
}
func launch() {
	url := "http://127.0.0.1:9284/"
	if b, e := os.ReadFile(filepath.Join(os.Getenv("ProgramData"), "SundService", "access.key")); e == nil && len(b) == 43 {
		url += "#" + string(b)
		startSiteDesktop(string(b))
	}
	for _, k := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		p := filepath.Join(os.Getenv(k), "Microsoft", "Edge", "Application", "msedge.exe")
		if filepath.IsAbs(p) && exec.Command(p, "--app="+url).Start() == nil {
			return
		}
	}
	exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}
