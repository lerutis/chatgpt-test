package main

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// Old single-client profiles have no Network. Never widen them silently.
type LANConfig struct{ Server, Network string }

var lanServer *http.Server
var lanError string

func lanMatch(subnet netip.Prefix, peer netip.Addr) bool {
	if !subnet.IsValid() || !peer.Is4() || !peer.IsPrivate() || !subnet.Contains(peer) || subnet.Bits() > 30 {
		return false
	}
	network := subnet.Masked().Addr()
	last := network.As4()
	for bit := subnet.Bits(); bit < 32; bit++ {
		last[bit/8] |= byte(128 >> (bit % 8))
	}
	broadcast := netip.AddrFrom4(last)
	return network.IsPrivate() && broadcast.IsPrivate() && peer != network && peer != broadcast
}
func lanNetworks() []LANConfig {
	var out []LANConfig
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 || i.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		addresses, _ := i.Addrs()
		for _, a := range addresses {
			p, e := netip.ParsePrefix(a.String())
			if e == nil && lanMatch(p, p.Addr()) {
				out = append(out, LANConfig{p.Addr().String(), p.Masked().String()})
			}
		}
	}
	return out
}
func lanAllowed(c LANConfig, r *http.Request) bool {
	ip, e := netip.ParseAddrPort(r.RemoteAddr)
	prefix, err := netip.ParsePrefix(c.Network)
	local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if e != nil || err != nil || !ok || !lanMatch(prefix, ip.Addr().Unmap()) {
		return false
	}
	addr, err := netip.ParseAddrPort(local.String())
	if err != nil || addr.Addr().Unmap().String() != c.Server || addr.Port() < 9285 || addr.Port() > 9287 {
		return false
	}
	return r.Host == addr.String() && r.Method == "POST" && strings.TrimSuffix(r.URL.Path, "/") == mobilePath && !r.URL.IsAbs() &&
		r.Header.Get("Origin") == "" && r.Header.Get("Referer") == "" && r.Header.Get("Sec-Fetch-Site") == "" && r.Header.Get("Authorization") == "" && r.Header.Get("X-Sund") == ""
}

func lanRPC(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	mu.Lock()
	active := lanServer != nil && lanAllowed(d.LAN, r)
	cfg, base, inc := d.Config, d.Config.Base, incompleteDir
	if base == "" {
		base = defaultDir
	}
	mu.Unlock()
	if !active {
		http.NotFound(w, r)
		return
	}
	forwardRPC(w, r, cfg, base, inc)
}

func lanStart(c LANConfig) error {
	found := false
	for _, n := range lanNetworks() {
		if n == c {
			found = true
			break
		}
	}
	if !found {
		return errors.New("Nätet har ändrats. Aktivera LAN igen.")
	}
	l, e := net.Listen("tcp4", c.Server+":9287")
	if e != nil {
		return errors.New("Kan inte öppna LAN-port 9287 på servern.")
	}
	srv := &http.Server{Handler: http.HandlerFunc(lanRPC), ReadTimeout: 25 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384}
	lanServer = srv
	go srv.Serve(l)
	return nil
}
func lanToggle(enable bool, serverIP string) error {
	if !enable {
		if lanServer != nil {
			go lanServer.Close()
			lanServer = nil
		}
		d.LAN = LANConfig{}
		lanError = ""
		return nil
	}
	if lanServer != nil {
		return errors.New("Stäng av LAN innan du byter nät.")
	}
	for _, c := range lanNetworks() {
		if c.Server != serverIP {
			continue
		}
		if e := lanStart(c); e != nil {
			return e
		}
		d.LAN = c
		lanError = ""
		return nil
	}
	return errors.New("Välj serverns hemnät. Uppdatera sidan om nätet har ändrats.")
}
