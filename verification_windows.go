//go:build windows

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

var remoteCheck verification

func challengePath() string   { return filepath.Join(configDir(), "verification-challenge.txt") }
func responsePath() string    { return filepath.Join(configDir(), "verification-response.txt") }
func clearVerificationFiles() { os.Remove(challengePath()); os.Remove(responsePath()) }

// Caller holds mu.
func invalidateVerification() {
	if remoteCheck.state != "" {
		recordRecovery("Remote verification reset: agent state changed")
	}
	remoteCheck = verification{}
	clearVerificationFiles()
}
func beginVerification() {
	mu.Lock()
	if child == 0 || last != "Agent running" || restartPending {
		mu.Unlock()
		alert("Start the agent before verifying remote access.")
		return
	}
	clearVerificationFiles()
	err := remoteCheck.begin(time.Now())
	if err == nil {
		err = os.WriteFile(challengePath(), []byte(remoteCheck.token), 0600)
	}
	if err != nil {
		invalidateVerification()
		mu.Unlock()
		alert("Could not create verification challenge: " + err.Error())
		return
	}
	recordRecovery("Remote verification challenge created (120 second deadline)")
	mu.Unlock()
	tick()
	alert("Within 2 minutes, ask your authenticated Remote Desktop Commander client to read the challenge file and write its exact contents to the response file. Do not copy the token locally.\n\nChallenge:\n" + challengePath() + "\n\nResponse:\n" + responsePath())
}
func pollVerificationLocked(now time.Time) {
	if child == 0 || last != "Agent running" {
		return
	}
	response := ""
	if remoteCheck.state == "Verifying" {
		if f, e := os.Open(responsePath()); e == nil {
			b, _ := io.ReadAll(io.LimitReader(f, 257))
			f.Close()
			if len(b) <= 256 {
				response = string(b)
			}
		}
	}
	if remoteCheck.advance(now, response) {
		clearVerificationFiles()
		recordRecovery("Remote access: " + remoteCheck.label())
	}
}
func verificationDetailLocked(now time.Time) string {
	if remoteCheck.state == "Verified" {
		return fmt.Sprintf("Remote access: Verified (%ds ago)", int(now.Sub(remoteCheck.verifiedAt).Seconds()))
	}
	return "Remote access: " + remoteCheck.label()
}
