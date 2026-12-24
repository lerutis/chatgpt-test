package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var order = binary.BigEndian

func reply(p []byte, ip net.IP, port int) []byte {
	if len(p) < 240 || p[0] != 1 || p[1] != 1 || p[2] != 6 || order.Uint32(p[236:]) != 0x63825363 {
		return nil
	}
	opt := map[byte][]byte{}
	for b := p[240:]; len(b) > 0; {
		k := b[0]
		b = b[1:]
		if k == 255 {
			break
		}
		if k == 0 {
			continue
		}
		if len(b) < 1 || int(b[0])+1 > len(b) {
			return nil
		}
		opt[k] = b[1 : 1+int(b[0])]
		b = b[1+int(b[0]):]
	}
	if !bytes.HasPrefix(opt[60], []byte("PXEClient")) || len(opt[93]) < 2 || len(opt[53]) != 1 {
		return nil
	}
	a := order.Uint16(opt[93])
	if a != 7 && a != 9 {
		return nil
	}
	t := byte(2)
	if port == 4011 {
		if opt[53][0] != 3 {
			return nil
		}
		t = 5
	} else if opt[53][0] != 1 {
		return nil
	}
	f := "snponly-shim.efi"
	if opt[175] != nil || bytes.Contains(opt[77], []byte("iPXE")) {
		f = "autoexec.ipxe"
	}
	b := make([]byte, 240)
	copy(b, p[:12])
	b[0] = 2
	copy(b[20:], ip.To4())
	copy(b[28:44], p[28:44])
	copy(b[108:], f)
	copy(b[236:], p[236:240])
	b = append(b, 53, 1, t, 54, 4)
	b = append(b, ip.To4()...)
	add := func(k byte, v []byte) { b = append(b, k, byte(len(v))); b = append(b, v...) }
	add(60, []byte("PXEClient"))
	add(67, []byte(f))
	if len(opt[97]) == 17 {
		add(97, opt[97])
	}
	add(43, []byte{6, 1, 8, 255})
	b = append(b, 255)
	for len(b) < 300 {
		b = append(b, 0)
	}
	return b
}

var boot = map[string]bool{"snponly-shim.efi": true, "snponly.efi": true, "shimx64.efi": true, "autoexec.ipxe": true}

func start(addr string) error {
	subnet := networks()[addr]
	if subnet == nil {
		return fmt.Errorf("LAN saknas")
	}
	ip := net.ParseIP(addr)
	var sockets []*net.UDPConn
	defer func() {
		if len(sockets) < 3 {
			for _, c := range sockets {
				c.Close()
			}
		}
	}()
	for _, port := range []int{67, 4011, 69} {
		bind := ip
		if port == 67 {
			bind = net.IPv4zero
		}
		c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: bind, Port: port})
		if e != nil {
			return e
		}
		sockets = append(sockets, c)
	}
	l, e := net.Listen("tcp4", addr+":8788")
	if e != nil {
		for _, c := range sockets {
			c.Close()
		}
		return e
	}
	for i, c := range sockets {
		go serveUDP(c, []int{67, 4011, 69}[i], subnet)
	}
	go http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !subnet.Contains(net.ParseIP(host)) {
			http.Error(w, "LAN", 403)
			return
		}
		switch r.URL.Path {
		case "/boot.wim", "/wimboot", "/install.wim", "/drivers.zip":
			report(host + "  " + r.URL.Path)
			http.ServeFile(w, r, "Data"+r.URL.Path)
		default:
			http.NotFound(w, r)
		}
	}))
	go report("PXE aktiv på " + addr + " • Stäng med Ctrl+C")
	return nil
}

var slots = make(chan struct{}, 16)

func serveUDP(c *net.UDPConn, port int, n *net.IPNet) {
	for {
		b := make([]byte, 2048)
		size, a, e := c.ReadFromUDP(b)
		if e != nil {
			return
		}
		b = b[:size]
		if !n.Contains(a.IP) && !(port == 67 && a.IP.IsUnspecified()) {
			continue
		}
		if port == 69 {
			if len(b) < 5 || order.Uint16(b) != 1 {
				continue
			}
			f := strings.TrimLeft(strings.SplitN(string(b[2:]), "\x00", 2)[0], "/\\")
			if boot[f] {
				select {
				case slots <- struct{}{}:
					go sendFile(a, n.IP, f)
				default:
				}
			}
			continue
		}
		if data := reply(b, n.IP, port); data != nil {
			if port == 67 {
				ip := append(net.IP(nil), n.IP.To4()...)
				for j := range ip {
					ip[j] |= ^n.Mask[j]
				}
				a = &net.UDPAddr{IP: ip, Port: 68}
			}
			if _, e := c.WriteToUDP(data, a); e != nil {
				report(e.Error())
			} else {
				report(fmt.Sprintf("PXE %x • UDP %d", b[28:34], port))
			}
		}
	}
}
func sendFile(a *net.UDPAddr, ip net.IP, name string) {
	defer func() { <-slots }()
	data, e := os.ReadFile("Boot/" + name)
	if e != nil {
		report(e.Error())
		return
	}
	c, e := net.DialUDP("udp4", &net.UDPAddr{IP: ip}, a)
	if e != nil {
		return
	}
	defer c.Close()
	report("TFTP " + name)
	for id := uint16(1); ; id++ {
		block := data[:min(len(data), 512)]
		pkt := append([]byte{0, 3, byte(id >> 8), byte(id)}, block...)
		var ack [4]byte
		for i := 0; ; i++ {
			if i == 5 {
				report("Timeout " + name)
				return
			}
			c.SetDeadline(time.Now().Add(2 * time.Second))
			c.Write(pkt)
			if n, e := c.Read(ack[:]); e == nil && n == 4 && order.Uint16(ack[:]) == 4 && order.Uint16(ack[2:]) == id {
				break
			}
		}
		if len(block) < 512 {
			return
		}
		data = data[512:]
	}
}
