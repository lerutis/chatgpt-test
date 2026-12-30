package main

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
	"time"
)

// Run only in an isolated CI directory with a verified engine next to the test.
func TestWindowsHybridQueue(t *testing.T) {
	if os.Getenv("SUND_ENGINE_TEST") != "1" {
		t.Skip("requires isolated engine")
	}
	old, oldSID := d, sid
	defer func() { d, sid = old, oldSID }()
	t.Chdir(t.TempDir())
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	d = Data{Config: Config{Base: dir}}
	if err = engineStart(); err != nil {
		t.Fatal(err)
	}
	defer engineClose(true)
	add := func(data []byte) error {
		return addRouted(M{"metainfo": base64.StdEncoding.EncodeToString(data), "paused": true}, "Standard", dir)
	}
	if err = add([]byte(exampleTorrent)); err != nil {
		t.Fatal(err)
	}
	if err = add(demoMetadata(true)); err != nil {
		t.Fatal(err)
	}
	if err = add(demoMetadata(false)); err != errV2Only {
		t.Fatal("v2-only", err)
	}
	check := func() {
		rows, e := readRows(d.Config, &sid, true)
		if e != nil || len(rows) != 2 {
			t.Fatalf("queue length %d, error %v", len(rows), e)
		}
		found := false
		for _, row := range rows {
			if row.Status != 0 {
				t.Fatal("torrent was started")
			}
			if row.Name == "demo" && len(row.Files) == 2 && strings.Contains(row.Files[0].Name, "Åland.txt") && strings.Contains(row.Files[1].Name, "Öland.txt") {
				found = true
			}
		}
		if !found {
			t.Fatalf("hybrid paths missing: %+v", rows)
		}
	}
	check()
	time.Sleep(2 * time.Second)
	engineClose(true)
	sid = ""
	if err = engineStart(); err != nil {
		t.Fatal(err)
	}
	check()
}
