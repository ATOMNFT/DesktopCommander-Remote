package main

import (
	"strings"
	"testing"
	"time"
)

func TestTimeline(t *testing.T) {
	var h recoveryTimeline
	now := time.Now()
	for i := 0; i < 205; i++ {
		h.add(now, "event")
	}
	if len(h.Events) != 200 || strings.Count(h.render(), "event") != 200 {
		t.Fatal("history bound")
	}
}
func TestCountdown(t *testing.T) {
	now := time.Now()
	if got := recoveryStatus(now, now.Add(1500*time.Millisecond), 1, 3); got != "Recovery: attempt 2/3 in 2s" {
		t.Fatal(got)
	}
	if got := recoveryStatus(now, now.Add(-time.Second), 0, 3); !strings.HasSuffix(got, "0s") {
		t.Fatal(got)
	}
	if got := recoveryStatus(now, time.Time{}, 3, 3); got != "Recovery: 3/3 attempts used" {
		t.Fatal(got)
	}
}
