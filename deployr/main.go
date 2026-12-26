package main

import (
	"bufio"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed build.ps1 finish.ps1 client.ps1 export.ps1 setup.ps1 patches.ps1 progress.ps1 index.html
var files embed.FS
var lock sync.Mutex
var history []string
var busy, online bool
var jobError string
var started time.Time
var token = func() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}()

type Profile struct {
	IP, ISO                                                                                       string
	Index                                                                                         int
	Apps, Patches                                                                                 []string
	Offline, ThisPC, Hidden, Compact, NoSearch, NoWidgets, NoAds, NoTips, NoGameCapture, FullPath bool
	Dark, Extensions, Left, Updates, BootEx                                                       bool
}

var profile = Profile{Index: 1, Offline: true, Extensions: true, BootEx: true, Apps: []string{"7zip.7zip", "VideoLAN.VLC"}}

// Console output is best effort. A paused console must never block the
// PowerShell pipe or the HTTP state lock. The full log lives in Data.
var consoleLines = make(chan string, 64)

func report(s string) {
	lock.Lock()
	defer lock.Unlock()
	if busy {
		progress.update(s)
		if strings.HasPrefix(s, "PROGRESS ") {
			return
		}
	}
	history = append(history, time.Now().Format("15:04:05")+"  "+s)
	if len(history) > 80 {
		history = history[1:]
	}
	select {
	case consoleLines <- s:
	default:
	}
}
func networks() map[string]*net.IPNet {
	m := map[string]*net.IPNet{}
	a, _ := net.InterfaceAddrs()
	for _, v := range a {
		if n, ok := v.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			m[n.IP.String()] = n
		}
	}
	return m
}

var patchName = regexp.MustCompile("(?i)^[a-z0-9][a-z0-9._ -]*[.]msu$")

func patches() []string {
	names := []string{}
	entries, _ := os.ReadDir("Patches")
	for _, e := range entries {
		if e.Type().IsRegular() && patchName.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names
}
func validSelection(names []string) bool {
	available := patches()
	for i, n := range names {
		pos := sort.SearchStrings(available, n)
		if pos >= len(available) || available[pos] != n || i > 0 && n <= names[i-1] {
			return false
		}
	}
	return true
}
func main() {
	go func() {
		for line := range consoleLines {
			log.Print(line)
		}
	}()
	exe, _ := os.Executable()
	if e := os.Chdir(filepath.Dir(exe)); e != nil {
		log.Fatal(e)
	}
	for _, d := range []string{"ISO", "Drivers/WinPE", "Drivers/Common", "Patches", "Boot", "Data"} {
		if e := os.MkdirAll(d, 0700); e != nil {
			log.Fatal(e)
		}
	}
	if b, e := os.ReadFile("profile.json"); e == nil {
		json.Unmarshal(b, &profile)
	}
	for _, p := range []string{"build.ps1", "client.ps1", "finish.ps1", "export.ps1", "setup.ps1", "patches.ps1", "progress.ps1"} {
		b, _ := files.ReadFile(p)
		if e := os.WriteFile(p, b, 0600); e != nil {
			log.Fatal(e)
		}
	}
	l, e := net.Listen("tcp", "127.0.0.1:8787")
	if e != nil {
		log.Fatal(e)
	}
	url := "http://127.0.0.1:8787/"
	fmt.Println("Deployr 0.3.2 |", url, "| Ctrl+C stops all services")
	if runtime.GOOS == "windows" {
		exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
	}
	log.Fatal(http.Serve(l, http.HandlerFunc(admin)))
}
func admin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	if r.Host != "127.0.0.1:8787" {
		http.Error(w, "Host", 403)
		return
	}
	if r.URL.Path == "/" {
		b, _ := files.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.ReplaceAll(string(b), "__TOKEN__", token))
		return
	}
	if r.Header.Get("X-Deployr") != token {
		http.Error(w, "Token", 403)
		return
	}
	lock.Lock()
	defer lock.Unlock()
	if r.URL.Path == "/state" {
		var ips, isos []string
		for k := range networks() {
			ips = append(ips, k)
		}
		sort.Strings(ips)
		list, _ := os.ReadDir("ISO")
		for _, f := range list {
			if !f.IsDir() && strings.HasSuffix(strings.ToLower(f.Name()), ".iso") {
				isos = append(isos, f.Name())
			}
		}
		b, _ := os.ReadFile("Data/ready.json")
		var saved Profile
		valid := json.Unmarshal(b, &saved) == nil && artifactsReady()
		json.NewEncoder(w).Encode(map[string]any{"profile": profile, "patches": patches(), "saved": saved, "ips": ips, "isos": isos, "events": history, "busy": busy, "online": online, "ready": valid, "jobError": jobError, "progress": progress.snapshot(), "elapsed": int(time.Since(started).Seconds()), "folder": mustDir()})
		return
	}
	if r.Method != "POST" || busy || online {
		http.Error(w, "Stoppa servern med Ctrl+C innan du byter profil.", 409)
		return
	}
	if r.URL.Path == "/start" {
		var saved Profile
		b, e := os.ReadFile("Data/ready.json")
		if e != nil || json.Unmarshal(b, &saved) != nil || networks()[saved.IP] == nil || !artifactsReady() {
			http.Error(w, "Bygg om med ett aktivt LAN.", 400)
			return
		}
		if e := start(saved.IP); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		online = true
		return
	}
	if r.URL.Path != "/build" && r.URL.Path != "/inspect" {
		http.NotFound(w, r)
		return
	}
	var p Profile
	if json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&p) != nil || networks()[p.IP] == nil || filepath.Base(p.ISO) != p.ISO || !strings.HasSuffix(strings.ToLower(p.ISO), ".iso") || p.Index < 1 || p.Index > 100 {
		http.Error(w, "Välj nätverkskort, ISO och index.", 400)
		return
	}
	if !validSelection(p.Patches) {
		http.Error(w, "Kontrollera valda MSU-filer och ordningen i Patches.", 400)
		return
	}
	b, _ := json.Marshal(p)
	if e := os.WriteFile("profile.json", b, 0600); e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	if r.URL.Path == "/build" {
		if err := os.Remove("Data/ready.json"); err != nil && !errors.Is(err, os.ErrNotExist) {
			http.Error(w, err.Error(), 500)
			return
		}
	}
	jobError = ""
	started = time.Now()
	progress.begin("Start")
	profile = p
	busy = true
	go func(inspect bool) {
		defer func() { lock.Lock(); busy = false; lock.Unlock() }()
		if err := runScript(inspect); err != nil {
			if !inspect {
				os.Remove("Data/ready.json")
			}
			report("Avbrutet: " + err.Error())
			lock.Lock()
			jobError = "Misslyckades. Läs första felet i händelserna eller Data/Deployr.log. " + err.Error()
			lock.Unlock()
		} else if inspect {
			report("ISO analyserad. Välj rätt index ovan.")
		} else {
			report("Startmiljön är klar.")
		}
	}(r.URL.Path == "/inspect")
}
func mustDir() string { s, _ := os.Getwd(); return s }

func artifactsReady() bool {
	for _, file := range []string{"Data/boot.wim", "Data/install.wim", "Data/drivers.zip", "Data/wimboot", "Data/Deployr.iso", "Boot/snponly.efi", "Boot/snponly-shim.efi", "Boot/autoexec.ipxe", "Data/build-v3.ok"} {
		if i, e := os.Stat(file); e != nil || !i.Mode().IsRegular() || i.Size() == 0 {
			return false
		}
	}
	return true
}

func runScript(inspect bool) error {
	f, e := os.OpenFile("Data/Deployr.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	fmt.Fprintln(f, time.Now().Format(time.RFC3339), "Deployr 0.3.2 Inspect =", inspect)
	args := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(mustDir(), "build.ps1")}
	if inspect {
		args = append(args, "-Inspect")
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), args...)
	pipe, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	cmd.Stderr = cmd.Stdout
	if e = cmd.Start(); e != nil {
		return e
	}
	scan := bufio.NewScanner(io.TeeReader(pipe, f))
	scan.Buffer(make([]byte, 65536), 4<<20)
	for scan.Scan() {
		if line := strings.TrimSpace(scan.Text()); line != "" {
			report(line)
		}
	}
	if scan.Err() != nil {
		io.Copy(io.Discard, pipe)
	}
	err := cmd.Wait()
	if scan.Err() != nil {
		return scan.Err()
	}
	if err != nil {
		return err
	}
	if !inspect && !artifactsReady() {
		return errors.New("Bygget saknar startfiler")
	}
	return nil
}
