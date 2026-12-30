package main

import (
	"bytes"
	"errors"
)

var errMetadata = errors.New("Ogiltig eller ofullständig torrentfil. Hämta filen igen.")
var errV2Only = errors.New("Torrenten är enbart v2. Sunds motor behöver en v1- eller hybridtorrent.")

// Walk the bencoded structure without converting binary values to text or
// re-encoding info. In particular, "pieces" inside file data is not a v1 key.
type metaReader struct {
	data             []byte
	info, v2, pieces bool
}

func (m *metaReader) str() ([]byte, bool) {
	n := 0
	for i, b := range m.data {
		if b == ':' && i > 0 {
			if n > len(m.data)-i-1 {
				return nil, false
			}
			v := m.data[i+1 : i+1+n]
			m.data = m.data[i+1+n:]
			return v, true
		}
		if b < '0' || b > '9' || i >= 9 {
			return nil, false
		}
		n = n*10 + int(b-'0')
	}
	return nil, false
}
func (m *metaReader) value(depth int, info bool) bool {
	if depth > 64 || len(m.data) == 0 {
		return false
	}
	switch m.data[0] {
	case 'd', 'l':
		dict := m.data[0] == 'd'
		m.data = m.data[1:]
		for len(m.data) > 0 {
			if m.data[0] == 'e' {
				m.data = m.data[1:]
				return true
			}
			isInfo := false
			if dict {
				k, ok := m.str()
				if !ok || len(m.data) == 0 {
					return false
				}
				if depth == 0 && bytes.Equal(k, []byte("info")) {
					if m.info || m.data[0] != 'd' {
						return false
					}
					isInfo = true
					m.info = true
				}
				if info {
					switch string(k) {
					case "file tree":
						m.v2 = true
					case "meta version":
						if bytes.HasPrefix(m.data, []byte("i2e")) {
							m.v2 = true
						}
					case "pieces":
						v, ok := m.str()
						if !ok || m.pieces || len(v)%20 != 0 {
							return false
						}
						m.pieces = true
						continue
					}
				}
			}
			if !m.value(depth+1, isInfo) {
				return false
			}
		}
		return false
	case 'i':
		m.data = m.data[1:]
		if len(m.data) > 0 && m.data[0] == '-' {
			m.data = m.data[1:]
		}
		for i, b := range m.data {
			if b == 'e' && i > 0 {
				m.data = m.data[i+1:]
				return true
			}
			if b < '0' || b > '9' {
				return false
			}
		}
		return false
	default:
		_, ok := m.str()
		return ok
	}
}
func inspectMetadata(data []byte) error {
	m := metaReader{data: data}
	if len(data) == 0 || len(data) > maxTorrent || data[0] != 'd' || !m.value(0, false) || len(m.data) != 0 || !m.info {
		return errMetadata
	}
	if !m.pieces {
		if m.v2 {
			return errV2Only
		}
		return errMetadata
	}
	return nil
}
