package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type preferences struct {
	AutoStart, Tray, Recover, Startup bool
	Console                           int
	Theme                             int
	Delay                             int
	MaxRetries                        int
	Notify                            bool
	LogMB, LogBackups                 int
}

// Portable configuration contains preferences only, never state or credentials.
type configuration struct {
	Version     int         `json:"version"`
	Preferences preferences `json:"preferences"`
}

func normalized(p preferences) preferences {
	if p.LogMB == 0 {
		p.LogMB = 5
	}
	if p.LogBackups == 0 {
		p.LogBackups = 5
	}
	return p
}

// Read legacy local preferences without partially applying malformed JSON.
func loadLocalPreferences(b []byte, defaults preferences) (preferences, error) {
	p := defaults
	if err := json.Unmarshal(b, &p); err != nil {
		return defaults, err
	}
	if p.Console < 0 || p.Console > 2 {
		p.Console = defaults.Console
	}
	if p.Theme < 0 || p.Theme > 2 {
		p.Theme = defaults.Theme
	}
	if p.Delay < 1 || p.Delay > 300 {
		p.Delay = defaults.Delay
	}
	if p.MaxRetries < 1 || p.MaxRetries > 20 {
		p.MaxRetries = defaults.MaxRetries
	}
	if p.LogMB < 1 || p.LogMB > 50 {
		p.LogMB = defaults.LogMB
	}
	if p.LogBackups < 1 || p.LogBackups > 20 {
		p.LogBackups = defaults.LogBackups
	}
	return p, nil
}
func validatePreferences(p preferences) error {
	if p.Console < 0 || p.Console > 2 || p.Theme < 0 || p.Theme > 2 || p.Delay < 1 || p.Delay > 300 || p.MaxRetries < 1 || p.MaxRetries > 20 || p.LogMB < 1 || p.LogMB > 50 || p.LogBackups < 1 || p.LogBackups > 20 {
		return fmt.Errorf("configuration values outside supported ranges")
	}
	return nil
}
func encodeConfiguration(p preferences) ([]byte, error) {
	p = normalized(p)
	if e := validatePreferences(p); e != nil {
		return nil, e
	}
	return json.MarshalIndent(configuration{1, p}, "", "  ")
}
func decodeConfiguration(b []byte) (preferences, error) {
	var c configuration
	if len(b) > 65536 {
		return c.Preferences, fmt.Errorf("configuration exceeds 64 KiB")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e := d.Decode(&c); e != nil {
		return c.Preferences, e
	}
	if d.Decode(new(any)) != io.EOF {
		return c.Preferences, fmt.Errorf("trailing JSON data")
	}
	if c.Version != 1 {
		return c.Preferences, fmt.Errorf("unsupported configuration version")
	}
	// Require every field; reject null fields by parsing the object explicitly.
	var outer map[string]json.RawMessage
	if e := json.Unmarshal(b, &outer); e != nil {
		return c.Preferences, e
	}
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(outer["preferences"], &fields); e != nil {
		return c.Preferences, e
	}
	expected, _ := json.Marshal(preferences{})
	var keys map[string]json.RawMessage
	json.Unmarshal(expected, &keys)
	if len(fields) != len(keys) {
		return c.Preferences, fmt.Errorf("missing or unknown preference fields")
	}
	for k := range keys {
		v, ok := fields[k]
		if !ok || string(v) == "null" {
			return c.Preferences, fmt.Errorf("missing or null preference: %s", k)
		}
	}
	return c.Preferences, validatePreferences(c.Preferences)
}
func readConfiguration(path string) (preferences, error) {
	f, e := os.Open(path)
	if e != nil {
		return preferences{}, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil {
		return preferences{}, e
	}
	return decodeConfiguration(b)
}
func atomicWrite(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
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

// Deliberately omit arbitrary log messages and history event details: these can contain paths or secrets.
func sanitizedLog(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		stamp, _, _ := strings.Cut(line, " ")
		if _, e := time.Parse(time.RFC3339, stamp); e != nil {
			continue
		}
		l, c := classifyLog(line)
		if _, e := fmt.Fprintf(w, "%s [%s] [%s]\n", stamp, l, c); e != nil {
			return e
		}
	}
	return sc.Err()
}
func diagnosticZip(path, dir string, p preferences, h sessionHistory) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".diagnostics-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	z := zip.NewWriter(f)
	add := func(name string, b []byte) error {
		w, e := z.Create(name)
		if e != nil {
			return e
		}
		_, e = w.Write(b)
		return e
	}
	b, e := encodeConfiguration(p)
	if e != nil {
		return e
	}
	if e = add("settings.json", b); e != nil {
		return e
	}
	h.Events = append([]historyEvent(nil), h.Events...)
	h.Sessions = append([]agentSession(nil), h.Sessions...)
	for i := range h.Events {
		h.Events[i].Detail = ""
		switch h.Events[i].Kind {
		case "Agent / recovery", "Recovery attempt", "Remote verified", "Remote verification", "Session ended", "Interrupted session":
		default:
			h.Events[i].Kind = "Other"
		}
	}
	for i := range h.Sessions {
		switch h.Sessions[i].Reason {
		case "Running", "Normal exit", "Manual stop", "Manual restart", "Application exit", "Unexpected exit", "Interrupted (last checkpoint)":
		default:
			h.Sessions[i].Reason = "Other"
		}
	}
	b, e = json.MarshalIndent(h, "", "  ")
	if e != nil {
		return e
	}
	if e = add("session-history.json", b); e != nil {
		return e
	}
	for i := 0; i <= 20; i++ {
		name := "activity.log"
		if i > 0 {
			name += fmt.Sprintf(".%d", i)
		}
		r, e := os.Open(filepath.Join(dir, name))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		w, e := z.Create(name)
		if e == nil {
			e = sanitizedLog(r, w)
		}
		r.Close()
		if e != nil {
			return e
		}
	}
	if e = add("README.txt", []byte("Desktop Commander Remote v0.4.0 diagnostics. Log message bodies and history event details omitted; timestamps, categories, counters and preferences retained. No challenge files, credentials or raw logs included. Review before sharing.\n")); e != nil {
		return e
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
