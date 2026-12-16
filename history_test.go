package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryPersistence(t *testing.T) {
	p := filepath.Join(t.TempDir(), "history.json")
	h := newHistory()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	h.begin(now, false)
	h.event(now, "Remote verified", "Remote access: Verified")
	h.checkpoint(now.Add(30 * time.Second))
	if e := h.save(p); e != nil {
		t.Fatal(e)
	}
	h, e := loadHistory(p)
	if e != nil {
		t.Fatal(e)
	}
	h.reconcile(now.Add(time.Hour))
	if h.TotalSeconds != 30 || h.TotalSessions != 1 || h.VerifiedChecks != 1 || h.active() != nil || h.Sessions[0].ExitCode != nil {
		t.Fatalf("unexpected reconciliation: %+v", h)
	}
	h.begin(now.Add(time.Hour), true)
	code := uint32(1)
	h.finish(now.Add(time.Hour+time.Minute), "Unexpected exit", &code)
	if h.TotalSeconds != 90 || h.UnexpectedExits != 1 || h.RecoveryStarts != 1 || h.VerifiedChecks != 1 {
		t.Fatalf("wrong totals: %+v", h)
	}
	if e = h.save(p); e != nil {
		t.Fatal(e)
	}
	r, e := loadHistory(p)
	if e != nil || r.TotalSeconds != 90 {
		t.Fatalf("second save: %+v %v", r, e)
	}
}
func TestHistoryRetentionAndCSV(t *testing.T) {
	h := newHistory()
	h.RetentionDays = 1
	now := time.Now()
	h.begin(now.Add(-48*time.Hour), false)
	h.event(now.Add(-48*time.Hour), "Remote verified", "Remote access: Verified")
	h.finish(now.Add(-47*time.Hour), "Manual stop", nil)
	h.begin(now, false)
	h.event(now, "Recovery attempt", "Recovery attempt 1/3 started")
	h.prune(now)
	if len(h.Sessions) != 1 || len(h.Events) != 1 || h.TotalSessions != 2 || h.TotalSeconds != 3600 || h.VerifiedChecks != 1 || h.RecoveryAttempts != 1 {
		t.Fatalf("retention changed totals: %+v", h)
	}
	p := filepath.Join(t.TempDir(), "export.csv")
	if e := h.export(p, now.Add(time.Minute)); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	rows, e := csv.NewReader(f).ReadAll()
	if e != nil || len(rows) != 3 || rows[1][4] != "60" || rows[2][5] != "Recovery attempt" {
		t.Fatalf("bad csv: %v %v", rows, e)
	}
}
func TestHistoryCorruptFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "history.json")
	os.WriteFile(p, []byte("invalid"), 0600)
	if _, e := loadHistory(p); e == nil {
		t.Fatal("expected load error")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "invalid" {
		t.Fatal("original altered")
	}
}
func TestHistoryCaps(t *testing.T) {
	h := newHistory()
	now := time.Now()
	for i := 0; i < maxHistorySessions+5; i++ {
		h.begin(now, false)
		h.finish(now, "Manual stop", nil)
	}
	for i := 0; i < maxHistoryEvents+5; i++ {
		h.event(now, "Remote verification", "test")
	}
	h.prune(now)
	if len(h.Sessions) != maxHistorySessions || len(h.Events) != maxHistoryEvents || h.TotalSessions != maxHistorySessions+5 {
		t.Fatal("cap or lifetime totals wrong")
	}
}
