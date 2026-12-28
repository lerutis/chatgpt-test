package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOtherFolder(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "relative", file, filepath.Join(dir, "missing")} {
		if _, e := requestedDestination("Annan", bad); e == nil {
			t.Fatal(bad)
		}
	}
	if got, e := requestedDestination("Annan", dir); e != nil || got != dir {
		t.Fatal(got, e)
	}
	if _, ok := mobileRequest([]byte(`{"method":"torrent-add","arguments":{"filename":"magnet:?xt=a"}}`), dir, ""); !ok {
		t.Fatal("base folder")
	}
}

func TestPhoneProxy(t *testing.T) {
	const session = "X-Transmission-Session-Id"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if u != "local" || p != "upstream" || r.URL.Path != mobilePath {
			t.Error("wrong upstream request")
		}
		if r.Header.Get(session) != "session-id" {
			w.Header().Set(session, "session-id")
			w.WriteHeader(409)
			return
		}
		w.Write([]byte(`{"result":"success"}`))
	}))
	defer upstream.Close()
	old := d
	d.Config.Port = upstream.Listener.Addr().(*net.TCPAddr).Port
	d.Config.User = "local"
	d.Config.Password = "upstream"
	defer func() { mu.Lock(); mobileToggle(false); d = old; mu.Unlock() }()
	if e := mobileToggle(true); e != nil {
		t.Fatal(e)
	}
	info := mobileInfo()
	raw, _ := json.Marshal(info)
	if strings.Contains(string(raw), d.Mobile.Password) || strings.Contains(string(raw), "PRIVATE KEY") {
		t.Fatal("secret in state")
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(info["Certificate"].(string))) {
		t.Fatal("certificate")
	}
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}}
	defer c.CloseIdleConnections()
	send := func(body, password, id string, want int) {
		req, _ := http.NewRequest("POST", "https://127.0.0.1:9286"+mobilePath, strings.NewReader(body))
		req.SetBasicAuth("sund", password)
		req.Header.Set(session, id)
		res, e := c.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != want || want == 409 && res.Header.Get(session) != "session-id" {
			t.Fatalf("status %d expected %d", res.StatusCode, want)
		}
	}
	pwd := d.Mobile.Password
	send("{}", "incorrect", "", 401)
	send(`{"method":"session-get"}`, pwd, "", 409)
	for _, m := range []string{"torrent-get", "torrent-start", "torrent-stop", "session-get"} {
		send(`{"method":"`+m+`","arguments":{},"tag":1}`, pwd, "session-id", 200)
	}
	send(`{"jsonrpc":"2.0","method":"torrent_get","params":{},"id":2}`, pwd, "session-id", 200)
	send(`{"method":"session-set","arguments":{"script-torrent-done-enabled":true}}`, pwd, "session-id", 403)
	send(`{"method":"session-close"}`, pwd, "session-id", 403)
}
