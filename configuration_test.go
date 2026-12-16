package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func samplePreferences() preferences {
	return preferences{AutoStart: true, Console: 2, Theme: 2, Delay: 5, MaxRetries: 3, LogMB: 5, LogBackups: 5}
}
func TestConfigurationRoundtrip(t *testing.T) {
	p := samplePreferences()
	b, e := encodeConfiguration(p)
	if e != nil {
		t.Fatal(e)
	}
	q, e := decodeConfiguration(b)
	if e != nil || p != q {
		t.Fatal(q, e)
	}
	for _, bad := range []string{strings.Replace(string(b), `"version": 1`, `"version": 2`, 1), strings.Replace(string(b), `"Delay": 5`, `"Delay": 301`, 1), strings.Replace(string(b), `"AutoStart": true`, `"AutoStart": null`, 1), strings.Replace(string(b), `"AutoStart": true,`, ``, 1), strings.Replace(string(b), `"AutoStart": true`, `"Unknown": true`, 1), string(b) + ` {}`, `{`, strings.Repeat(" ", 65537)} {
		if _, e := decodeConfiguration([]byte(bad)); e == nil {
			t.Fatalf("accepted malformed data: %.100s", bad)
		}
	}
}
func TestAtomicConfigurationBackup(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "settings-previous.json")
	a := samplePreferences()
	b, _ := encodeConfiguration(a)
	if e := atomicWrite(p, b); e != nil {
		t.Fatal(e)
	}
	a.Delay = 25
	b, _ = encodeConfiguration(a)
	if e := atomicWrite(p, b); e != nil {
		t.Fatal(e)
	}
	v, e := readConfiguration(p)
	if e != nil || v.Delay != 25 {
		t.Fatal(v, e)
	}
}
func TestSanitizedDiagnostics(t *testing.T) {
	d := t.TempDir()
	secret := "private-token-and-path"
	stamp := time.Now().Format(time.RFC3339)
	for _, name := range []string{"activity.log", "activity.log.1", "verification-challenge.txt", "verification-response.txt"} {
		if e := os.WriteFile(filepath.Join(d, name), []byte(stamp+" Remote access: Verified "+secret+"\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	h := newHistory()
	h.begin(time.Now(), false)
	h.event(time.Now(), "Remote verified", secret)
	p := filepath.Join(d, "diagnostics.zip")
	if e := diagnosticZip(p, d, samplePreferences(), h); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(p)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 5 {
		t.Fatal(len(z.File))
	}
	for _, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil || bytes.Contains(b, []byte(secret)) || strings.Contains(f.Name, "verification-") {
			t.Fatal(f.Name, e)
		}
	}
	if h.Events[0].Detail != secret {
		t.Fatal("original history modified")
	}
}

func TestLocalPreferencesRecovery(t *testing.T) {
	d := samplePreferences()
	p, e := loadLocalPreferences([]byte(`{"Delay":17,"LogMB":99,"LogBackups":-1}`), d)
	if e != nil || p.Delay != 17 || p.LogMB != d.LogMB || p.LogBackups != d.LogBackups {
		t.Fatal(p, e)
	}
	p, e = loadLocalPreferences([]byte(`{"Delay":17,"AutoStart":"bad"}`), d)
	if e == nil || p != d {
		t.Fatal(p, e)
	}
}
