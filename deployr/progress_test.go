package main

import "testing"

func TestProgress(t *testing.T) {
	var p buildProgress
	p.update(">> Install WinPE drivers")
	p.update("Installing 76 of 76 - example.inf")
	if p.Percent != 100 || p.Count != 76 {
		t.Fatal(p)
	}
	p.update(">> Pack drivers.zip")
	if p.Percent != -1 || p.Count != 0 {
		t.Fatal(p)
	}
	p.update("PROGRESS 5000000000 10000000000 427 900 100000")
	if p.Percent != 50 || p.Rate != 50000000 || p.Remaining != 100 || p.Files != 427 {
		t.Fatal(p)
	}
	p.update("PROGRESS 999 1 4 5 5")
	if p.Percent != 50 {
		t.Fatal(p)
	}
	p.update(">> Commit boot.wim")
	p.update("[=== 12,5%   ]")
	if p.Percent != 12.5 || p.Total != 0 || p.Remaining != -1 {
		t.Fatal(p)
	}
}
