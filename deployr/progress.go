package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// All updates and snapshots are protected by lock.
type buildProgress struct {
	Stage                     string
	Percent                   float64
	Done, Total, Files, Count int64
	Rate                      float64
	Remaining, Age            int64
	last                      time.Time
}

var progress buildProgress
var percentRE = regexp.MustCompile(`([0-9]{1,3}(?:[.,][0-9]+)?)%`)
var installRE = regexp.MustCompile(`(?i)Installing ([0-9]+) of ([0-9]+)`)

func (p *buildProgress) begin(name string) {
	*p = buildProgress{Stage: name, Percent: -1, Remaining: -1, last: time.Now()}
}
func (p *buildProgress) update(s string) {
	if strings.HasPrefix(s, ">> ") {
		p.begin(strings.TrimPrefix(s, ">> "))
		return
	}
	if strings.HasPrefix(s, "PROGRESS ") {
		var done, total, files, count, ms int64
		if n, _ := fmt.Sscanf(s, "PROGRESS %d %d %d %d %d", &done, &total, &files, &count, &ms); n != 5 || done < 0 || total < done || ms < 0 {
			return
		}
		p.Done, p.Total, p.Files, p.Count = done, total, files, count
		if total > 0 {
			p.Percent = 100 * float64(done) / float64(total)
		}
		if ms >= 1000 && done > 0 {
			p.Rate = 1000 * float64(done) / float64(ms)
			p.Remaining = int64(float64(total-done)/p.Rate + 0.5)
		}
		p.last = time.Now()
		return
	}
	if m := installRE.FindStringSubmatch(s); m != nil {
		p.Files, _ = strconv.ParseInt(m[1], 10, 64)
		p.Count, _ = strconv.ParseInt(m[2], 10, 64)
		if p.Count > 0 {
			p.Percent = 100 * float64(p.Files) / float64(p.Count)
		}
	} else if m := percentRE.FindStringSubmatch(s); m != nil {
		v, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		if v <= 100 {
			p.Percent = v
		}
	}
	p.last = time.Now()
}
func (p buildProgress) snapshot() buildProgress {
	if !p.last.IsZero() {
		p.Age = int64(time.Since(p.last).Seconds())
	}
	return p
}
