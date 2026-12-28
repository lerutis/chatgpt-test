package main

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

type LANConfig struct{ Server, Client string }

var lanServer *http.Server
var lanError string

func lanMatch(subnet netip.Prefix, peer netip.Addr) bool {
	local := subnet.Addr()
	return local.Is4() && local.IsPrivate() && peer.Is4() && peer.IsPrivate() && peer != local && subnet.Contains(peer) && subnet.Bits() >= 8 && subnet.Bits() <= 30 && peer != subnet.Masked().Addr()
}
func lanAddress(client string) (LANConfig, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(client))
	if err == nil {
		interfaces, _ := net.Interfaces()
		for _, i := range interfaces {
			if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 || i.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
				continue
			}
			addresses, _ := i.Addrs()
			for _, a := range addresses {
				p, e := netip.ParsePrefix(a.String())
				if e == nil && lanMatch(p, ip) {
					return LANConfig{p.Addr().String(), ip.String()}, nil
				}
			}
		}
	}
	return LANConfig{}, errors.New("Ange enhetens privata IPv4-adress på samma nät som servern.")
}

func lanAllowed(c LANConfig, r *http.Request) bool {
	ip, err := netip.ParseAddrPort(r.RemoteAddr)
	return err == nil && ip.Addr().String() == c.Client && r.Host == c.Server+":9287" &&
		r.Method == "POST" && strings.TrimSuffix(r.URL.Path, "/") == mobilePath && !r.URL.IsAbs() &&
		r.Header.Get("Origin") == "" && r.Header.Get("Referer") == "" && r.Header.Get("Sec-Fetch-Site") == "" && r.Header.Get("Authorization") == ""
}
func lanStart(c LANConfig) error {
	current, e := lanAddress(c.Client)
	if e != nil || current != c {
		return errors.New("Nätet har ändrats. Aktivera LAN igen.")
	}
	l, e := net.Listen("tcp4", c.Server+":9287")
	if e != nil {
		return errors.New("Kan inte öppna LAN-port 9287 på servern.")
	}
	srv := &http.Server{ReadTimeout: 25 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !lanAllowed(c, r) {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		active := lanServer == srv && d.LAN == c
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
	})
	lanServer = srv
	go srv.Serve(l)
	return nil
}
func lanToggle(enable bool, client string) error {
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
		return errors.New("Stäng av LAN innan du byter enhet.")
	}
	c, e := lanAddress(client)
	if e != nil {
		return e
	}
	if e = lanStart(c); e != nil {
		return e
	}
	d.LAN = c
	lanError = ""
	return nil
}
