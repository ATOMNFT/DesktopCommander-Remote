# Changelog

## v0.4.0 — release candidate 1

- Recovery timeline, retry countdown and explicit agent/remote status separation.
- Five dynamic tray states and Explorer recreation handling.
- User-initiated remote challenge-response, expiration and invalidation.
- Persistent JSON session history, retention, lifetime totals and CSV export.
- Activity log filtering, rotation, exports and restored Windows icon resources.
- Versioned configuration import/export, preview, backup/restore and sanitized diagnostic ZIP.
- RC1: safe temporary-file settings replacement; malformed local settings no longer partially apply; invalid settings backed up; invalid numeric preferences normalized; explicit system registry utility path; synchronized shutdown flag assignment.

## v0.3.0

Dashboard redesign, themes, live log, configurable retry limits, notifications, session counters and diagnostic export.

## v0.2.0

Desktop dashboard, persistent preferences, Windows login startup and automatic recovery.

## v0.1.1

Application and tray icons, minimized PowerShell and restart controls.

## v0.1.0

Initial native Windows launcher and tray controls.

## RC2 hardening

- Pin upstream bootstrap and verify SHA-256 before execution.
- Pin requested npm agent to 0.3.6.
- Add README screenshots and upstream MIT attribution.

## RC3 launcher correction

- Encode the PowerShell startup command as UTF-16LE Base64 to avoid nested Windows command-line quoting.
- Verify the exact downloaded bytes before decoding and preparing the pinned agent script.
- Log fixed startup failure stage labels (40–43), without persisting raw console output.
- Add encoding, guard-order and failure-label tests. Windows startup and negative integrity testing remain required.
