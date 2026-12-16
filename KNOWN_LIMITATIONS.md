# Known limitations

- Unsigned Windows executable; SmartScreen may warn. No installer, updater or code signing is included.
- The bootstrap is commit-pinned and hash-checked; the requested npm agent is pinned to 0.3.6. Transitive dependencies, upstream update behavior and Node installation are not fully pinned. See SECURITY.md.
- Remote verification is manual, client-assisted, time-limited and not tamper-proof against a local writer. A timeout is inconclusive. No unattended verification.
- Recovery applies to unexpected nonzero process exits, not process creation failures or normal exits. Successful process startup is not verified remote access.
- Hidden PowerShell cannot be reopened on demand; it can conceal authentication prompts.
- Native fixed-size dashboard; theme colors do not fully restyle native widgets. System theme is read at launch or selection.
- Activity search covers the active log only; category/severity classification is heuristic. Log rotation always enabled. Large files and diagnostic exports can temporarily block the UI. Auto-scroll is a session preference.
- History starts at Phase 4; no retrospective import. Interrupted sessions use the last checkpoint, not a guessed end time. Visible history capped at 100 sessions/events each; CSV includes retained records. Retention and count caps apply.
- Import accepts the versioned export format, not raw settings.json. Startup registration and history retention are unchanged by import/restore. Restoring swaps prior/current preferences. Lower imported log backup limits do not immediately prune existing backups.
- Data is stored under LOCALAPPDATA, not beside the portable EXE. Diagnostic sanitization is best effort and timestamps may be sensitive.
- File replacement uses same-directory temporary files and rename; Windows rename is not guaranteed atomic in all circumstances.
- RC1 passed owner acceptance tests; RC3 startup and remote verification require retesting.
