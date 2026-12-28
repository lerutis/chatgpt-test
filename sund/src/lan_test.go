package main

import (
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestLANScope(t *testing.T) {
	subnet := netip.MustParsePrefix("192.168.1.10/24")
	for addr, want := range map[string]bool{"192.168.1.30": true, "192.168.2.30": false, "192.168.1.10": false, "127.0.0.1": false, "8.8.8.8": false, "::1": false} {
		if lanMatch(subnet, netip.MustParseAddr(addr)) != want {
			t.Fatal(addr)
		}
	}
	cfg := LANConfig{"192.168.1.10", "192.168.1.30"}
	r := httptest.NewRequest("POST", mobilePath, nil)
	r.Host = cfg.Server + ":9287"
	r.RemoteAddr = cfg.Client + ":12345"
	if !lanAllowed(cfg, r) {
		t.Fatal("client denied")
	}
	r.Header.Set("Origin", "https://example.org")
	if lanAllowed(cfg, r) {
		t.Fatal("browser allowed")
	}
	r.Header.Del("Origin")
	r.RemoteAddr = "192.168.1.31:12345"
	if lanAllowed(cfg, r) {
		t.Fatal("other client allowed")
	}
	r.RemoteAddr = cfg.Client + ":12345"
	r.Host = "example.org"
	if lanAllowed(cfg, r) {
		t.Fatal("wrong host allowed")
	}
	r.Host = cfg.Server + ":9287"
	r.URL.Path = "/api"
	if lanAllowed(cfg, r) {
		t.Fatal("admin API allowed")
	}
}
