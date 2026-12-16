# v0.4.0 RC1 release gate

Back up application data before destructive tests. Use a disposable Windows user/profile for malformed settings, history corruption and rotation stress tests. Do not interrupt the only remote access path if needed for ongoing work.

- Clean launch and migration from Phase 6; no duplicate instances; icons in Explorer, title bar, taskbar, tray.
- Normal/minimized/hidden PowerShell, start/stop/restart, bounded recovery, cancel, countdown, Explorer restart, exit cleanup.
- Live remote challenge/response, expiry, timeout, invalidation on restart, no false verified status, cleanup.
- History persistence, counters, retention, interrupted checkpoint, CSV and clear confirmation.
- Search and combined filters, actual rotation across a size threshold, backup cap, export and clear without deleting history.
- Settings JSON export/import/rollback, invalid file rejection, preview cancellation, stopped-agent requirement, unchanged startup registry, sanitized diagnostic ZIP.
- RC1 local settings: legacy missing fields, invalid numeric settings normalization, malformed JSON backup and no partial application, ordinary preference persistence.
- Windows login startup points at the correct new executable; themes and version display; exit cleanup.
- Verify published SHA-256 before distribution. Review upstream bootstrap risk, select license, publish only after acceptance. No GitHub changes made by this build.

Automated portable tests: 13 passed on Linux with Go 1.23.2; Windows amd64 cross-compilation and icon correction succeeded. Windows native runtime checks are not covered by these tests.

## RC2 release gates

- Independently confirm raw upstream bootstrap SHA-256.
- Test normal startup and live remote verification with agent 0.3.6.
- Test hash mismatch fails closed in an isolated test build.
- Review upstream automatic update behavior and dependency risks.

## RC3 release gates

- Confirm normal startup and remote challenge-response on Windows.
- In an isolated test build, change the expected hash to an incorrect value; confirm exit 41 and no upstream script execution. Do not change the production hash.
- Confirm failure stage labels appear in activity log and no raw authentication output is persisted.

## Recorded acceptance

Owner-reported RC1: 32/32; RC3: 9/9. Independent bootstrap SHA-256 matched. Isolated negative test returned exit 41. GitHub CI and final release publication pending. The isolated test does not exercise the production executable directly.
