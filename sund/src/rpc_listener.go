package main

import (
	"bufio"
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"time"
)

// Only POST can be a plain RPC request. TLS connections stay *tls.Conn so
// net/http performs the handshake and sets Request.TLS before dispatch.
type peekConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *peekConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

type rpcListener struct {
	net.Listener
	ready chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (l *rpcListener) Close() error {
	var err error
	l.once.Do(func() { close(l.done); err = l.Listener.Close() })
	return err
}
func (l *rpcListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ready:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func rpcListen(network, address string, cfg *tls.Config) (net.Listener, error) {
	raw, err := net.Listen(network, address)
	if err != nil {
		return nil, err
	}
	l := &rpcListener{Listener: raw, ready: make(chan net.Conn), done: make(chan struct{})}
	go func() {
		defer l.Close()
		slots := make(chan struct{}, 64)
		for {
			c, err := raw.Accept()
			if err != nil {
				return
			}
			select {
			case slots <- struct{}{}:
			default:
				c.Close()
				continue
			}
			go func(conn net.Conn) {
				defer func() { <-slots }()
				conn.SetReadDeadline(time.Now().Add(5 * time.Second))
				b := bufio.NewReader(conn)
				first, err := b.Peek(1)
				if err != nil {
					conn.Close()
					return
				}
				conn.SetReadDeadline(time.Time{})
				var next net.Conn = &peekConn{conn, b}
				if first[0] != 'P' {
					next = tls.Server(next, cfg)
				}
				select {
				case l.ready <- next:
				case <-l.done:
					conn.Close()
				}
			}(c)
		}
	}()
	return l, nil
}

// Plain traffic never reaches either the Sund administration handler or
// the password-authenticated mobile handler, even with valid credentials.
func withLAN(secure http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			lanRPC(w, r)
			return
		}
		secure(w, r)
	}
}
