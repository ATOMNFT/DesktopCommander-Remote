package main

import (
	"testing"
	"time"
)

func TestVerification(t *testing.T) {
	now := time.Now()
	var v verification
	if v.label() != "Not verified" {
		t.Fatal(v)
	}
	if e := v.begin(now); e != nil {
		t.Fatal(e)
	}
	token := v.token
	if v.advance(now, "wrong") || v.label() != "Verifying" {
		t.Fatal(v)
	}
	if !v.advance(now.Add(time.Second), token+"\n") || v.label() != "Verified" {
		t.Fatal(v)
	}
	if v.advance(now.Add(verifyTTL), "") {
		t.Fatal("early expiry")
	}
	if !v.advance(now.Add(verifyTTL+time.Second), "") || v.label() != "Verification expired" {
		t.Fatal(v)
	}
	v.begin(now)
	if v.token == token {
		t.Fatal("nonce reused")
	}
	if !v.advance(now.Add(challengeTTL), v.token) || v.label() != "Check timed out" {
		t.Fatal(v)
	}
	v = verification{}
	if v.advance(now, token) || v.label() != "Not verified" {
		t.Fatal(v)
	}
}
