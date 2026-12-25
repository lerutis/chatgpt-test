package main

import (
	"bytes"
	"net"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestProxy(t *testing.T) {
	ip := net.IPv4(192, 168, 4, 42)
	p := make([]byte, 240)
	p[0], p[1], p[2] = 1, 1, 6
	order.PutUint32(p[236:], 0x63825363)
	p = append(p, 53, 1, 1, 93, 2, 0, 9, 60, 9)
	p = append(p, "PXEClient"...)
	for i := range p {
		if reply(p[:i], ip, 67) != nil {
			t.Fatal("truncated packet accepted")
		}
	}
	b := reply(p, ip, 67)
	if len(b) < 300 || b[242] != 2 || !bytes.Equal(b[16:20], make([]byte, 4)) || !bytes.HasPrefix(b[108:], []byte("snponly-shim.efi")) {
		t.Fatal("expected proxy offer without address lease")
	}
	p[246] = 11
	if reply(p, ip, 67) != nil {
		t.Fatal("ARM accepted")
	}
	p[246] = 7
	p[242] = 3
	if reply(p, ip, 67) != nil {
		t.Fatal("responded to lease request")
	}
	p = append(p, 175, 0, 255)
	if b = reply(p, ip, 4011); len(b) < 300 || b[242] != 5 || !bytes.HasPrefix(b[108:], []byte("autoexec.ipxe")) {
		t.Fatal("PXE request failed")
	}
}
func TestLocalOnly(t *testing.T) {
	for _, test := range []struct {
		host, key string
		want      int
	}{{"evil.invalid", token, 403}, {"127.0.0.1:8787", "", 403}, {"127.0.0.1:8787", token, 200}} {
		r := httptest.NewRequest("GET", "http://"+test.host+"/state", nil)
		r.Header.Set("X-Deployr", test.key)
		w := httptest.NewRecorder()
		admin(w, r)
		if w.Code != test.want {
			t.Fatal(w.Code)
		}
	}
}
func TestTFTP(t *testing.T) {
	t.Chdir(t.TempDir())
	os.Mkdir("Boot", 0700)
	os.WriteFile("Boot/autoexec.ipxe", bytes.Repeat([]byte{7}, 512), 0600)
	ip := net.IPv4(127, 0, 0, 1)
	c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	slots <- struct{}{}
	done := make(chan bool)
	go func() { sendFile(c.LocalAddr().(*net.UDPAddr), ip, "autoexec.ipxe"); done <- true }()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	for i, size := range []int{516, 4} {
		b := make([]byte, 600)
		n, a, e := c.ReadFromUDP(b)
		if e != nil || n != size || b[1] != 3 || int(b[3]) != i+1 {
			t.Fatal(n, e)
		}
		c.WriteToUDP([]byte{0, 4, 0, b[3]}, a)
	}
	select {
	case <-done:
	case <-time.After(4 * time.Second):
		t.Fatal("missing ACK")
	}
}

func TestMissingBuild(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("Data", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("Data/ready.json", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8787/state", nil)
	req.Header.Set("X-Deployr", token)
	w := httptest.NewRecorder()
	admin(w, req)
	if !bytes.Contains(w.Body.Bytes(), []byte("\"ready\":false")) {
		t.Fatal(w.Body.String())
	}
}

func TestUpdates(t *testing.T) {
	t.Chdir(t.TempDir())
	os.Mkdir("Patches", 0700)
	for _, n := range []string{"01-A.msu", "02-B.MSU", "run.cmd", "bad$.msu"} {
		os.WriteFile("Patches/"+n, []byte("fixture"), 0600)
	}
	if len(patches()) != 2 || !validSelection([]string{"01-A.msu", "02-B.MSU"}) {
		t.Fatal(patches())
	}
	for _, bad := range [][]string{{"02-B.MSU", "01-A.msu"}, {"01-A.msu", "01-A.msu"}, {"../01-A.msu"}, {"absent.msu"}, {"bad$.msu"}} {
		if validSelection(bad) {
			t.Fatal(bad)
		}
	}
}
