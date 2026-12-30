package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// Two aligned files, one piece per file. Binary roots are normal BEP 52 data.
func demoMetadata(hybrid bool) []byte {
	var tree, files, pieces bytes.Buffer
	for i, name := range []string{"Åland.txt", "Öland.txt"} {
		block := bytes.Repeat([]byte{byte('a' + i)}, 16384)
		root := sha256.Sum256(block)
		piece := sha1.Sum(block)
		fmt.Fprintf(&tree, "%d:%sd0:d6:lengthi16384e11:pieces root32:", len(name), name)
		tree.Write(root[:])
		tree.WriteString("ee")
		fmt.Fprintf(&files, "d6:lengthi16384e4:pathl%d:%see", len(name), name)
		pieces.Write(piece[:])
	}
	var b bytes.Buffer
	b.WriteString("d4:infod9:file treed")
	b.Write(tree.Bytes())
	b.WriteByte('e')
	if hybrid {
		b.WriteString("5:filesl")
		b.Write(files.Bytes())
		b.WriteByte('e')
	}
	b.WriteString("12:meta versioni2e4:name4:demo12:piece lengthi16384e")
	if hybrid {
		b.WriteString("6:pieces40:")
		b.Write(pieces.Bytes())
	}
	b.WriteString("e12:piece layersdee")
	return b.Bytes()
}
func TestTorrentFormats(t *testing.T) {
	for _, test := range []struct {
		data []byte
		want error
	}{
		{[]byte(exampleTorrent), nil}, {demoMetadata(true), nil}, {demoMetadata(false), errV2Only},
		{[]byte("d4:infod12:meta versioni2e4:name8:6:piecesee"), errV2Only},
		{[]byte(exampleTorrent + "e"), errMetadata}, {[]byte("d4:infod6:pieces9999999999:ee"), errMetadata},
		{[]byte("d4:infod1:x" + strings.Repeat("l", 80) + strings.Repeat("e", 82)), errMetadata},
	} {
		raw := base64.StdEncoding.EncodeToString(test.data)
		b, err := torrentBytes(raw)
		if err != test.want || err == nil && !bytes.Equal(b, test.data) {
			t.Fatalf("expected %v got %v", test.want, err)
		}
		body := []byte(fmt.Sprintf(`{"method":"torrent-add","arguments":{"metainfo":"%s"}}`, raw))
		if _, ok := mobileRequest(body, t.TempDir(), ""); ok != (test.want == nil) {
			t.Fatal("mobile format check")
		}
	}
	if e := addRouted(M{"metainfo": base64.StdEncoding.EncodeToString(demoMetadata(false))}, "Standard", ""); e != errV2Only {
		t.Fatal(e)
	}
}
