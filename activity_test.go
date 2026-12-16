package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestActivity(t *testing.T) {
	p := filepath.Join(t.TempDir(), "activity.log")
	for _, s := range []string{"12345678\n", "abcdefgh\n", "ijklmnop\n", "qrstuvwx\n"} {
		if e := appendActivity(p, s, 10, 2); e != nil {
			t.Fatal(e)
		}
	}
	b, _ := os.ReadFile(p + ".2")
	if string(b) != "abcdefgh\n" {
		t.Fatal(string(b))
	}
	if _, e := os.Stat(p + ".3"); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	v := filterLog("Agent running\nRemote access: Verified\nUnexpected exit\n", "remote", "SUCCESS", "Verification")
	if !strings.Contains(v, "Verified") || strings.Contains(v, "Agent running") {
		t.Fatal(v)
	}
	if e := clearActivity(p); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(p + ".1"); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
