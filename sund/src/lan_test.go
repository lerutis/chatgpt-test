package main

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestLANScope(t *testing.T) {
	subnet := netip.MustParsePrefix("10.0.0.0/23")
	for addr, want := range map[string]bool{"10.0.0.136": true, "10.0.0.7": true, "10.0.1.12": true, "10.0.2.1": false, "127.0.0.1": false, "8.8.8.8": false, "::1": false, "10.0.0.0": false, "10.0.1.255": false} {
		if lanMatch(subnet, netip.MustParseAddr(addr)) != want {
			t.Fatal(addr)
		}
	}
	cfg := LANConfig{"10.0.0.10", "10.0.0.0/23"}
	for _, port := range []string{"9285", "9286", "9287"} {
		r := httptest.NewRequest("POST", mobilePath, nil)
		r.Host = cfg.Server + ":" + port
		local, _ := net.ResolveTCPAddr("tcp", r.Host)
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, local))
		for _, ip := range []string{"10.0.0.136", "10.0.1.4"} {
			r.RemoteAddr = ip + ":12345"
			if !lanAllowed(cfg, r) {
				t.Fatal("LAN client denied", ip, port)
			}
		}
		for _, key := range []string{"Origin", "Referer", "Sec-Fetch-Site", "Authorization", "X-Sund"} {
			r.Header.Set(key, "test")
			if lanAllowed(cfg, r) {
				t.Fatal("allowed", key)
			}
			r.Header.Del(key)
		}
		r.RemoteAddr = "10.0.2.31:12345"
		if lanAllowed(cfg, r) {
			t.Fatal("foreign network allowed")
		}
		r.RemoteAddr = "10.0.0.31:12345"
		r.Host = "example.org"
		if lanAllowed(cfg, r) {
			t.Fatal("wrong host allowed")
		}
		r.Host = cfg.Server + ":" + port
		r.URL.Path = "/api"
		if lanAllowed(cfg, r) {
			t.Fatal("admin API allowed")
		}
	}
}
func TestHTTPTransmission(t *testing.T) {
	networks := lanNetworks()
	if len(networks) == 0 {
		t.Skip("no private IPv4 interface")
	}
	cfg := networks[0]
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Transmission-Session-Id") != "session" {
			w.Header().Set("X-Transmission-Session-Id", "session")
			w.WriteHeader(409)
			return
		}
		w.Write([]byte(`{"result":"success"}`))
	}))
	defer backend.Close()
	mu.Lock()
	old := d
	d = Data{}
	d.Config.Port = backend.Listener.Addr().(*net.TCPAddr).Port
	defer func() {
		mu.Lock()
		lanToggle(false, "")
		mobileToggle(false)
		listen(false)
		d = old
		mu.Unlock()
	}()
	err := listen(true)
	if err == nil {
		err = mobileToggle(true)
	}
	if err == nil {
		err = lanToggle(true, cfg.Server)
	}
	mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	c := http.Client{Transport: &http.Transport{}, Timeout: 4 * time.Second}
	defer c.CloseIdleConnections()
	send := func(port, path, id string, want int) {
		req, _ := http.NewRequest("POST", "http://"+cfg.Server+":"+port+path, strings.NewReader(`{"method":"session-get"}`))
		req.Header.Set("X-Transmission-Session-Id", id)
		res, e := c.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != want || want == 409 && res.Header.Get("X-Transmission-Session-Id") != "session" {
			t.Fatalf("port %s status %d want %d", port, res.StatusCode, want)
		}
	}
	for _, port := range []string{"9287", "9286", "9285"} {
		send(port, mobilePath, "", 409)
		send(port, mobilePath, "session", 200)
		send(port, "/api", "session", 404)
	}
	mu.Lock()
	lanToggle(false, "")
	mu.Unlock()
	send("9286", mobilePath, "session", 404)
	send("9285", mobilePath, "session", 404)
}

// Exercise the real protocol switch even on hosts without a LAN adapter.
// Only the two TCP endpoints are simulated, at the test handler boundary.
func TestPlainOnTLSListener(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != mobilePath {
			t.Error("wrong endpoint")
		}
		w.WriteHeader(200)
	}))
	defer backend.Close()
	l, e := rpcListen("tcp4", "127.0.0.1:0", &tls.Config{})
	if e != nil {
		t.Fatal(e)
	}
	old := d
	defer func() { mu.Lock(); lanServer = nil; d = old; mu.Unlock() }()
	d.LAN = LANConfig{"10.0.0.10", "10.0.0.0/24"}
	d.Config.Port = backend.Listener.Addr().(*net.TCPAddr).Port
	lanServer = &http.Server{}
	secure := withLAN(func(w http.ResponseWriter, r *http.Request) { t.Error("HTTP reached admin handler") })
	local, _ := net.ResolveTCPAddr("tcp4", "10.0.0.10:9285")
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "10.0.0.136:52185"
		secure(w, r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, local)))
	})}
	go srv.Serve(l)
	defer srv.Close()
	c := &http.Client{Timeout: 4 * time.Second}
	for path, want := range map[string]int{mobilePath: 200, "/api": 404} {
		req, _ := http.NewRequest("POST", "http://"+l.Addr().String()+path, strings.NewReader(`{"method":"session-get"}`))
		req.Host = local.String()
		res, e := c.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s got %d", path, res.StatusCode)
		}
	}
}
