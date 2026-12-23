package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestS5(t *testing.T) {
	var w battlePerformanceWindowS5
	start := time.Unix(100, 0)
	w.observe(start, 1, time.Millisecond, &battleScanSampleS5{ElapsedUS: 500}, false)
	r := w.observe(start.Add(5*time.Second), 1, time.Millisecond, &battleScanSampleS5{ElapsedUS: 900}, false)
	if r == nil {
		t.Fatal("missing window")
	}
	raw, _ := json.Marshal(r)
	s, e := summarize(strings.NewReader("bad\n" + string(raw)))
	if e != nil || s.invalid != 1 || s.windows != 1 || s.scans != 2 || s.scan != 1400 || s.max != 900 || s.worst != 2 {
		t.Fatal(s, e)
	}
}
