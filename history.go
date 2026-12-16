package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxHistorySessions = 2000
const maxHistoryEvents = 10000

type agentSession struct {
	ID        uint64     `json:"id"`
	Start     time.Time  `json:"start"`
	LastSeen  time.Time  `json:"last_seen"`
	End       *time.Time `json:"end,omitempty"`
	Seconds   int64      `json:"duration_seconds"`
	Reason    string     `json:"reason"`
	ExitCode  *uint32    `json:"exit_code,omitempty"`
	Recovered bool       `json:"recovery_start"`
}
type historyEvent struct {
	At        time.Time `json:"at"`
	SessionID uint64    `json:"session_id,omitempty"`
	Kind      string    `json:"kind"`
	Detail    string    `json:"detail"`
}
type sessionHistory struct {
	Version          int            `json:"version"`
	RetentionDays    int            `json:"retention_days"`
	NextID           uint64         `json:"next_id"`
	TotalSessions    uint64         `json:"total_sessions"`
	TotalSeconds     int64          `json:"total_completed_seconds"`
	UnexpectedExits  uint64         `json:"unexpected_exits"`
	RecoveryAttempts uint64         `json:"recovery_attempts"`
	RecoveryStarts   uint64         `json:"recovery_starts"`
	VerifiedChecks   uint64         `json:"verified_checks"`
	Sessions         []agentSession `json:"sessions"`
	Events           []historyEvent `json:"events"`
}

func newHistory() sessionHistory { return sessionHistory{Version: 1, RetentionDays: 90, NextID: 1} }
func (h *sessionHistory) active() *agentSession {
	if n := len(h.Sessions); n > 0 && h.Sessions[n-1].End == nil {
		return &h.Sessions[n-1]
	}
	return nil
}
func (h *sessionHistory) begin(now time.Time, recovered bool) {
	h.Sessions = append(h.Sessions, agentSession{ID: h.NextID, Start: now, LastSeen: now, Reason: "Running", Recovered: recovered})
	h.NextID++
	h.TotalSessions++
	if recovered {
		h.RecoveryStarts++
	}
}
func (h *sessionHistory) checkpoint(now time.Time) {
	if a := h.active(); a != nil && now.After(a.LastSeen) {
		a.LastSeen = now
		a.Seconds = int64(now.Sub(a.Start) / time.Second)
	}
}
func (h *sessionHistory) finish(now time.Time, reason string, code *uint32) {
	if a := h.active(); a != nil {
		h.checkpoint(now)
		a.End = &a.LastSeen
		a.Reason = reason
		a.ExitCode = code
		h.TotalSeconds += a.Seconds
		if reason == "Unexpected exit" {
			h.UnexpectedExits++
		}
	}
}
func (h *sessionHistory) event(now time.Time, kind, detail string) {
	var id uint64
	if a := h.active(); a != nil {
		id = a.ID
	}
	h.Events = append(h.Events, historyEvent{now, id, kind, detail})
	if kind == "Recovery attempt" {
		h.RecoveryAttempts++
	}
	if kind == "Remote verified" {
		h.VerifiedChecks++
	}
}
func (h *sessionHistory) reconcile(now time.Time) {
	if a := h.active(); a != nil {
		h.event(now, "Interrupted session", "Previous launcher ended without a recorded shutdown; duration ends at last checkpoint")
		h.finish(a.LastSeen, "Interrupted (last checkpoint)", nil)
	}
}
func (h *sessionHistory) prune(now time.Time) {
	cutoff := now.AddDate(0, 0, -h.RetentionDays)
	ss := h.Sessions[:0]
	for _, s := range h.Sessions {
		if s.End == nil || !s.End.Before(cutoff) {
			ss = append(ss, s)
		}
	}
	if len(ss) > maxHistorySessions {
		ss = ss[len(ss)-maxHistorySessions:]
	}
	h.Sessions = ss
	es := h.Events[:0]
	for _, e := range h.Events {
		if !e.At.Before(cutoff) {
			es = append(es, e)
		}
	}
	if len(es) > maxHistoryEvents {
		es = es[len(es)-maxHistoryEvents:]
	}
	h.Events = es
}
func loadHistory(path string) (sessionHistory, error) {
	h := newHistory()
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return h, nil
	}
	if e != nil {
		return h, e
	}
	var stored sessionHistory
	if e = json.Unmarshal(b, &stored); e != nil {
		return h, e
	}
	if stored.Version != 1 || stored.RetentionDays < 1 || stored.RetentionDays > 3650 || stored.NextID == 0 {
		return h, fmt.Errorf("invalid or unsupported history format")
	}
	return stored, nil
}
func (h *sessionHistory) save(path string) error {
	b, e := json.MarshalIndent(h, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".history-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func durationLabel(n int64) string { return fmt.Sprintf("%dh %02dm %02ds", n/3600, n/60%60, n%60) }
func (h *sessionHistory) render(now time.Time) string {
	var b strings.Builder
	total := h.TotalSeconds
	if a := h.active(); a != nil {
		d := int64(now.Sub(a.Start) / time.Second)
		if d > 0 {
			total += d
		}
	}
	fmt.Fprintf(&b, "LIFETIME (since history enabled / cleared)\r\nSessions: %d   Agent uptime: %s   Unexpected exits: %d\r\nRecovery attempts: %d   Recovery process starts: %d   Remote checks verified: %d\r\n\r\nRECENT SESSIONS (latest 100 of %d retained)\r\n", h.TotalSessions, durationLabel(total), h.UnexpectedExits, h.RecoveryAttempts, h.RecoveryStarts, h.VerifiedChecks, len(h.Sessions))
	for i := len(h.Sessions) - 1; i >= 0 && i >= len(h.Sessions)-100; i-- {
		s := h.Sessions[i]
		d := s.Seconds
		end := "active"
		if s.End != nil {
			end = s.End.Local().Format("2006-01-02 15:04:05")
		} else {
			d = int64(now.Sub(s.Start) / time.Second)
		}
		code := ""
		if s.ExitCode != nil {
			code = fmt.Sprintf(" | exit %d", *s.ExitCode)
		}
		fmt.Fprintf(&b, "#%d  %s -> %s | %s | %s%s\r\n", s.ID, s.Start.Local().Format("2006-01-02 15:04:05"), end, durationLabel(d), s.Reason, code)
	}
	fmt.Fprintf(&b, "\r\nRECENT EVENTS (latest 100 of %d retained)\r\n", len(h.Events))
	for i := len(h.Events) - 1; i >= 0 && i >= len(h.Events)-100; i-- {
		e := h.Events[i]
		fmt.Fprintf(&b, "%s | session %d | %s\r\n", e.At.Local().Format("2006-01-02 15:04:05"), e.SessionID, e.Detail)
	}
	return b.String()
}
func (h *sessionHistory) export(path string, now time.Time) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	c := csv.NewWriter(f)
	c.Write([]string{"type", "session_id", "start_or_event_utc", "end_utc", "duration_seconds", "reason_or_kind", "exit_code", "recovery_start", "detail"})
	for _, s := range h.Sessions {
		end, code := "", ""
		d := s.Seconds
		if s.End != nil {
			end = s.End.UTC().Format(time.RFC3339Nano)
		} else {
			d = int64(now.Sub(s.Start) / time.Second)
		}
		if s.ExitCode != nil {
			code = strconv.FormatUint(uint64(*s.ExitCode), 10)
		}
		c.Write([]string{"session", strconv.FormatUint(s.ID, 10), s.Start.UTC().Format(time.RFC3339Nano), end, strconv.FormatInt(d, 10), s.Reason, code, strconv.FormatBool(s.Recovered), ""})
	}
	for _, ev := range h.Events {
		c.Write([]string{"event", strconv.FormatUint(ev.SessionID, 10), ev.At.UTC().Format(time.RFC3339Nano), "", "", ev.Kind, "", "", ev.Detail})
	}
	c.Flush()
	e = c.Error()
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(path)
	}
	return e
}
