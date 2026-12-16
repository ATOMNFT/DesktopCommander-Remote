package main

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

const verifyTTL = 5 * time.Minute
const challengeTTL = 2 * time.Minute

type verification struct {
	token                string
	deadline, verifiedAt time.Time
	state                string
}

func (v *verification) begin(now time.Time) error {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return err
	}
	*v = verification{token: hex.EncodeToString(b[:]), deadline: now.Add(challengeTTL), state: "Verifying"}
	return nil
}
func (v *verification) advance(now time.Time, response string) bool {
	if v.state == "Verifying" {
		if !now.Before(v.deadline) {
			v.token = ""
			v.state = "Check timed out"
			return true
		}
		if response != "" && strings.TrimSpace(response) == v.token {
			v.token = ""
			v.verifiedAt = now
			v.state = "Verified"
			return true
		}
	}
	if v.state == "Verified" && !now.Before(v.verifiedAt.Add(verifyTTL)) {
		v.state = "Verification expired"
		return true
	}
	return false
}
func (v *verification) label() string {
	if v.state == "" {
		return "Not verified"
	}
	return v.state
}
