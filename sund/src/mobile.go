package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// This endpoint has its own identity and cannot authenticate to the Sund API.
type MobileConfig struct {
	Password      string
	Cert, Private []byte
}

var mobileServer *http.Server
var mobileError string

const mobilePath = "/transmission/rpc"

var tailnet = netip.MustParsePrefix("100.64.0.0/10")

func privateClient(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLoopback() || tailnet.Contains(ip)
}
func mobileIPs() []net.IP {
	var result []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		prefix, e := netip.ParsePrefix(a.String())
		if e != nil {
			continue
		}
		ip := prefix.Addr().Unmap()
		if privateClient(ip) && !ip.IsLoopback() {
			result = append(result, net.IP(ip.AsSlice()))
		}
	}
	return result
}
func mobileIdentity() (MobileConfig, error) {
	priv, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return MobileConfig{}, e
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if e != nil {
		return MobileConfig{}, e
	}
	host, _ := os.Hostname()
	template := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "Sund Transmission RPC"}, NotBefore: time.Now().Add(-1 * time.Hour), NotAfter: time.Now().AddDate(2, 0, 0), DNSNames: []string{"localhost"}, IPAddresses: append(mobileIPs(), net.ParseIP("127.0.0.1"), net.ParseIP("::1")), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	if host != "" && !strings.ContainsFunc(host, func(c rune) bool { return c > 127 }) {
		template.DNSNames = append(template.DNSNames, host)
	}
	cert, e := x509.CreateCertificate(rand.Reader, template, template, priv.Public(), priv)
	if e != nil {
		return MobileConfig{}, e
	}
	key, e := x509.MarshalECPrivateKey(priv)
	return MobileConfig{Password: token()[:24], Cert: cert, Private: key}, e
}
func mobileListen(c MobileConfig) error {
	priv, e := x509.ParseECPrivateKey(c.Private)
	if e != nil || len(c.Password) < 20 {
		return errors.New("Skapa om mobilanslutningen")
	}
	cert, e := x509.ParseCertificate(c.Cert)
	if e != nil || !priv.PublicKey.Equal(cert.PublicKey) || time.Now().After(cert.NotAfter) {
		return errors.New("Förnya mobilcertifikatet genom att stänga av och aktivera igen")
	}
	l, e := rpcListen("tcp", ":9286", &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{c.Cert}, PrivateKey: priv}}})
	if e != nil {
		return fmt.Errorf("Kunde inte öppna TCP 9286 · %w", e)
	}
	srv := &http.Server{Handler: withLAN(mobileRPC), ReadTimeout: 25 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 45 * time.Second}
	mobileServer = srv
	go srv.Serve(l)
	return nil
}
func mobileToggle(on bool) error {
	if !on {
		if mobileServer != nil {
			go mobileServer.Close()
			mobileServer = nil
		}
		d.Mobile = MobileConfig{}
		mobileError = ""
		return nil
	}
	if mobileServer != nil {
		return nil
	}
	c, e := mobileIdentity()
	if e != nil {
		return e
	}
	if e = mobileListen(c); e != nil {
		return e
	}
	d.Mobile = c
	mobileError = ""
	return nil
}
func mobileInfo() M {
	info := M{"Enabled": mobileServer != nil, "Error": mobileError}
	if mobileServer != nil {
		info["IPs"] = mobileIPs()
		info["Certificate"] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: d.Mobile.Cert}))
	}
	return info
}
func mobileRequest(b []byte, base, incomplete string) ([]byte, bool) {
	var req map[string]json.RawMessage
	if json.Unmarshal(b, &req) != nil {
		return nil, false
	}
	var method string
	if json.Unmarshal(req["method"], &method) != nil {
		return nil, false
	}
	key, dir := "arguments", "download-dir"
	if _, ok := req["jsonrpc"]; ok {
		key, dir = "params", "download_dir"
	}
	var args map[string]json.RawMessage
	if v := req[key]; len(v) > 0 && json.Unmarshal(v, &args) != nil {
		return nil, false
	}
	switch strings.ReplaceAll(method, "_", "-") {
	case "session-get", "session-stats", "torrent-get", "torrent-start", "torrent-start-now", "torrent-stop", "torrent-verify", "torrent-reannounce", "torrent-remove", "torrent-set", "torrent-rename-path", "queue-move-top", "queue-move-up", "queue-move-down", "queue-move-bottom", "free-space", "port-test", "group-get", "group-set":
	case "session-set":
		for k := range args {
			switch strings.ReplaceAll(k, "_", "-") {
			case "speed-limit-up", "speed-limit-down", "speed-limit-up-enabled", "speed-limit-down-enabled", "alt-speed-enabled", "alt-speed-up", "alt-speed-down", "download-queue-enabled", "download-queue-size", "seed-queue-enabled", "seed-queue-size":
			default:
				return nil, false
			}
		}
	case "torrent-set-location", "torrent-add":
		k := dir
		if method == "torrent-set-location" || method == "torrent_set_location" {
			k = "location"
		} else {
			if servicePath(incomplete) {
				return nil, false
			}
			var name, metainfo string
			json.Unmarshal(args["filename"], &name)
			if raw, exists := args["metainfo"]; exists {
				if json.Unmarshal(raw, &metainfo) != nil {
					return nil, false
				}
				if metainfo != "" {
					if _, err := torrentBytes(metainfo); err != nil {
						return nil, false
					}
				}
			}
			if name != "" && !strings.HasPrefix(name, "magnet:?") && !strings.HasPrefix(name, "https://") {
				return nil, false
			}
			if name == "" && metainfo == "" {
				return nil, false
			}
		}
		var path string
		json.Unmarshal(args[k], &path)
		if path == "" && k == dir {
			path = base
		}
		if !filepath.IsAbs(path) || servicePath(path) || strings.HasPrefix(path, "\\\\") {
			return nil, false
		}
		args[k], _ = json.Marshal(path)
		req[key], _ = json.Marshal(args)
		b, _ = json.Marshal(req)
	default:
		return nil, false
	}
	return b, true
}

var mobileClient = &http.Client{Timeout: 30 * time.Second, CheckRedirect: local.CheckRedirect}

func mobileRPC(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || !privateClient(addr.Addr()) || r.TLS == nil || r.Header.Get("Origin") != "" || strings.TrimSuffix(r.URL.Path, "/") != mobilePath {
		http.NotFound(w, r)
		return
	}
	mu.Lock()
	pwd, c, base, inc := d.Mobile.Password, d.Config, d.Config.Base, incompleteDir
	if base == "" {
		base = defaultDir
	}
	mu.Unlock()
	user, password, ok := r.BasicAuth()
	if !ok || pwd == "" || user != "sund" || subtle.ConstantTimeCompare([]byte(password), []byte(pwd)) != 1 {
		w.Header().Set("WWW-Authenticate", `Basic realm="Sund Transmission"`)
		http.Error(w, "Authentication required", 401)
		return
	}
	forwardRPC(w, r, c, base, inc)
}

func forwardRPC(w http.ResponseWriter, r *http.Request, c Config, base, inc string) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 18<<20))
	if e != nil {
		http.Error(w, "Request too large", 413)
		return
	}
	b, ok := mobileRequest(b, base, inc)
	if !ok || c.Port < 1 || c.Port > 65535 || c.Port >= 9284 && c.Port <= 9287 {
		http.Error(w, "Unsupported method or download directory", 403)
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), "POST", fmt.Sprintf("http://127.0.0.1:%d%s", c.Port, mobilePath), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Transmission-Session-Id", r.Header.Get("X-Transmission-Session-Id"))
	if c.User != "" {
		req.SetBasicAuth(c.User, c.Password)
	}
	resp, e := mobileClient.Do(req)
	if e != nil {
		http.Error(w, "Transmission unavailable", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode >= 300 && resp.StatusCode < 400 {
		http.Error(w, "Check local Transmission connection", 502)
		return
	}
	for _, k := range []string{"X-Transmission-Session-Id", "X-Transmission-Rpc-Version", "Content-Type"} {
		if v := resp.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
