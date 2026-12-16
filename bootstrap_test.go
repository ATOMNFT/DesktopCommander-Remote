package main

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestEncodedPowerShell(t *testing.T) {
	s := bootstrapPayload(bootstrapSHA256) + "\n# Unicode: 🔒"
	b, e := base64.StdEncoding.DecodeString(encodePowerShell(s))
	if e != nil || len(b)%2 != 0 {
		t.Fatal("invalid encoding")
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	if string(utf16.Decode(u)) != s {
		t.Fatal("round trip failed")
	}
}
func TestBootstrapGuardOrdering(t *testing.T) {
	s := bootstrapPayload(bootstrapSHA256)
	a := strings.Index(s, "if ($actual -ne '")
	b := strings.Index(s, "$script=$script.Replace")
	c := strings.Index(s, "& $block")
	if a < 0 || b <= a || c <= b || !strings.Contains(s, bootstrapSHA256) || !strings.Contains(s, "@wonderwhy-er/desktop-commander@0.3.6") || !strings.Contains(s, "exit $stage") {
		t.Fatal("bootstrap guard ordering or pin missing")
	}
}
func TestBootstrapFailureLabels(t *testing.T) {
	for i := uint32(40); i <= 43; i++ {
		if bootstrapFailure(i) == "" {
			t.Fatal(i)
		}
	}
	if bootstrapFailure(0) != "" {
		t.Fatal("normal exit labeled failure")
	}
}
