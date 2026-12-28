package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/gorilla/websocket"
	"github.com/lxn/win"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

// Keep WebView2 in the interactive user's session even when the daemon runs
// as LocalService. No secret is placed in command line arguments.
func startSiteDesktop(secret string) {
	exe, err := os.Executable()
	if err != nil || len(secret) != 43 {
		return
	}
	cmd := exec.Command(exe, "--site-desktop")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdin = strings.NewReader(secret)
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
func siteDesktop(smoke bool) {
	if smoke {
		go func() { time.Sleep(40 * time.Second); os.Exit(8) }()
		go browserLoop(sites[0], nil, nil, true)
		select {}
	}
	b, e := io.ReadAll(io.LimitReader(os.Stdin, 44))
	if e != nil || len(b) != 43 {
		return
	}
	dial := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
	ws, _, err := dial.Dial("ws://127.0.0.1:9284/sites", http.Header{"X-Sund": []string{string(b)}})
	if err != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(8192)
	var lock sync.Mutex
	send := func(r siteResponse) {
		lock.Lock()
		defer lock.Unlock()
		ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if ws.WriteJSON(r) != nil {
			ws.Close()
		}
	}
	jobs := map[int]chan siteTask{}
	for {
		var t siteTask
		if ws.ReadJSON(&t) != nil {
			return
		}
		s := siteByID(t.ID)
		if s.ID == 0 || (t.Action != "open" && sitePath(t) == "") {
			continue
		}
		q := jobs[s.ID]
		if q == nil {
			q = make(chan siteTask, 4)
			jobs[s.ID] = q
			go browserLoop(s, q, send, false)
		}
		select {
		case q <- t:
		default:
			send(siteResponse{Ref: t.Ref, Code: "busy"})
		}
	}
}
func trustedPage(raw, origin string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.User == nil && u.Scheme == "https" && "https://"+u.Host == origin
}

func browserLoop(site siteDef, in <-chan siteTask, send func(siteResponse), smoke bool) {
	runtime.LockOSThread()
	{
		if e := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); e != nil {
			os.Exit(4)
		}
	}
	cache, e := os.UserCacheDir()
	if e != nil {
		os.Exit(3)
	}
	view := edge.NewChromium()
	// Login surfaces must also render on Windows Server and remote desktops.
	view.AdditionalBrowserArgs = []string{"--disable-gpu"}
	view.DataPath = filepath.Join(cache, "Sund", "Sites", site.Name)
	if smoke {
		view.DataPath = filepath.Join(cache, "Sund", "WebViewTest")
	}
	view.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	var ready, embedded, visible bool
	login := site.Origin + "/"
	if site.ID == -2 {
		login = site.Origin + "/user/account/login/"
	}
	show := func(h win.HWND) {
		visible = true
		win.ShowWindow(h, win.SW_RESTORE)
		win.ShowWindow(h, win.SW_SHOW)
		win.SetForegroundWindow(h)
		view.Resize()
		if err := view.Show(); err != nil {
			os.Exit(10)
		}
		view.Focus()
	}

	var waiting []siteTask
	var current string
	work := make(chan siteTask, 4)
	const wake = win.WM_APP + 11
	handle := func(t siteTask) {
		if t.Action == "open" {
			return
		}
		if !ready {
			if len(waiting) == 0 {
				view.Navigate(site.Origin + "/")
			}
			waiting = append(waiting, t)
			return
		}
		if current != "" {
			send(siteResponse{Ref: t.Ref, Code: "busy"})
			return
		}
		current = t.Ref
		params, _ := json.Marshal([]any{site.Origin, sitePath(t), site.ID, t.Ref, t.Action == "get"})
		view.Eval("(" + siteFetch + ")(..." + string(params) + ")")
	}
	pointer := func(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
	class := pointer("SundWindow" + site.Name)
	instance := win.GetModuleHandle(nil)
	proc := func(h win.HWND, msg uint32, wp, lp uintptr) uintptr {
		switch msg {
		case win.WM_SIZE:
			if embedded {
				if wp == 1 { // SIZE_MINIMIZED
					_ = view.Hide()
				} else if visible {
					_ = view.Show()
				}
				view.Resize()
			}
		case win.WM_CLOSE:
			visible = false
			_ = view.Hide()
			win.ShowWindow(h, win.SW_HIDE)
			return 0
		case win.WM_DESTROY:
			win.PostQuitMessage(0)
			return 0
		case wake:
			select {
			case task := <-work:
				if task.Action == "open" {
					show(h)
					ready = false
					view.Navigate(login)
					send(siteResponse{Ref: task.Ref, Code: "open"})
				} else if task.Action == "expire" {
					if current == task.Ref {
						current = ""
					}
					for i, t := range waiting {
						if t.Ref == task.Ref {
							waiting = append(waiting[:i], waiting[i+1:]...)
							break
						}
					}
				} else {
					handle(task)
				}
			default:
			}
			return 0
		}
		return win.DefWindowProc(h, msg, wp, lp)
	}
	wc := win.WNDCLASSEX{LpfnWndProc: windows.NewCallback(proc), HInstance: instance, LpszClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if win.RegisterClassEx(&wc) == 0 {
		os.Exit(5)
	}
	hwnd := win.CreateWindowEx(0, class, pointer("Sund · "+site.Origin+" · Stäng fönstret efter inloggning"), win.WS_OVERLAPPEDWINDOW|win.WS_CLIPCHILDREN, 65, 60, 1010, 735, 0, 0, instance, nil)
	if hwnd == 0 {
		os.Exit(6)
	}
	view.MessageCallback = func(msg string, _ *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		origin, err := args.GetSource()
		if smoke && msg == "sund-ready" {
			bounds, e := view.GetController().GetBounds()
			if e != nil || !win.IsWindowVisible(hwnd) || bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
				os.Exit(11)
			}
			os.Exit(0)
		}
		if err != nil || !trustedPage(origin, site.Origin) || current == "" || len(msg) > 18<<20 {
			return
		}
		var res siteResponse
		if json.Unmarshal([]byte(msg), &res) != nil || res.Ref != current {
			return
		}
		current = ""
		go send(res)
	}
	view.NavigationCompletedCallback = func(v *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) {
		if smoke {
			view.Eval("if(document.visibilityState==='visible' && innerWidth>0 && innerHeight>0 && document.querySelector('input')?.getBoundingClientRect().width>0)chrome.webview.postMessage('sund-ready')")
			return
		}
		raw, _ := v.GetSource()
		good := trustedPage(raw, site.Origin)
		title := "Sund · " + site.Origin + " · Stäng fönstret efter inloggning"
		if visible && good {
			_ = view.Show()
			view.Resize()
			view.Eval(`setTimeout(()=>{if(!document.body?.innerText.trim()&&!document.querySelector("input,iframe,canvas,video,svg,img,button")){let a=document.createElement("a");a.textContent="Sidan verkar tom. Klicka här för att ladda om.";a.href=location.href;a.style.cssText="position:fixed;inset:20px auto auto 20px;z-index:2147483647;padding:15px;color:#075b54;background:white;font:16px sans-serif";document.documentElement.append(a)}},6000)`)
		}
		if !good {
			title = "Sund · Annan adress – kontrollera inloggningen"
		}
		p := pointer(title)
		win.SendMessage(hwnd, win.WM_SETTEXT, 0, uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
		ready = good
		batch := waiting
		waiting = nil
		for _, t := range batch {
			if good {
				handle(t)
			} else {
				send(siteResponse{Ref: t.Ref, Code: "origin"})
			}
		}
	}
	if !view.Embed(uintptr(hwnd)) {
		os.Exit(7)
	}
	embedded = true
	view.Resize()
	if smoke {
		show(hwnd)
		win.SendMessage(hwnd, win.WM_CLOSE, 0, 0)
		show(hwnd)
		view.NavigateToString("<html><body style='background:teal'>Sund<input></body></html>")
	} else {
		go func() {
			push := func(t siteTask) { work <- t; win.PostMessage(hwnd, wake, 0, 0) }
			for task := range in {
				push(task)
				time.AfterFunc(16500*time.Millisecond, func() { push(siteTask{Ref: task.Ref, Action: "expire"}) })
			}
		}()
	}
	var msg win.MSG
	for win.GetMessage(&msg, 0, 0, 0) > 0 {
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
	runtime.KeepAlive(view)
}
