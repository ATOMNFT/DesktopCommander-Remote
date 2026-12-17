# Desktop Commander Remote

[![Windows x64 build](https://github.com/ATOMNFT/DesktopCommander-Remote/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/ATOMNFT/DesktopCommander-Remote/actions/workflows/build.yml) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

An unofficial, portable Windows x64 desktop and system tray launcher for Desktop Commander Remote. This project is not affiliated with or endorsed by the upstream project.

## Download for Windows x64

[Download DesktopCommander-Remote-x64.exe](https://github.com/ATOMNFT/DesktopCommander-Remote/releases/download/v0.4.0/DesktopCommander-Remote-x64.exe) · [SHA-256 checksum](https://github.com/ATOMNFT/DesktopCommander-Remote/releases/download/v0.4.0/SHA256SUMS.txt) · [v0.4.0 release notes](https://github.com/ATOMNFT/DesktopCommander-Remote/releases/tag/v0.4.0)

Download the EXE, not GitHub’s source archive. The launcher is portable and unsigned, so Windows may display a warning. Compare the EXE’s SHA-256 hash with the value in `SHA256SUMS.txt` before running it.

## Screenshots

| Dashboard | Activity log |
| --- | --- |
| ![Dashboard](Images/main.webp) | ![Activity log](Images/activitylog.webp) |

![Session history](Images/sessionhistory.webp)

## Getting started

1. Exit any previous launcher instance. Back up `%LOCALAPPDATA%\DesktopCommanderRemote` if you have existing records.
2. Run `DesktopCommander-Remote-x64.exe`. Use Normal or Minimized PowerShell visibility for upstream setup and authentication.
3. Double-click the tray icon to open the dashboard. Start, Stop and Restart manage the agent process. Closing the dashboard hides it; Exit from the tray stops the agent.
4. If Windows login startup was previously enabled, toggle it off and back on to register the new executable path.

## Features

- Native Go/Win32 interface, light/dark/system palette, dynamic tray icons.
- Process supervision, bounded automatic recovery, retry countdown and recovery timeline.
- Independent, client-assisted remote verification; no additional listener or credentials stored by this launcher.
- JSON session history, retention, lifetime counters and CSV export.
- Active log search, severity/category filters, rotation and export.
- Versioned JSON preference import/export, rollback and sanitized diagnostic ZIP.

## Remote verification

With the agent running, click Verify remote access. Within two minutes, ask your authenticated remote client to read the exact challenge file contents and write them unchanged to the response path shown in the dialog. Do not answer locally. A match indicates a successful round trip at that moment; verification expires after five minutes and is invalidated by agent stop/restart. Green tray icon means agent running, not remote access verified.

## Data and privacy

Preferences, session history and logs are stored under `%LOCALAPPDATA%\DesktopCommanderRemote`. The launcher does not need a database or extra application runtime; the upstream agent has its own requirements. Diagnostic ZIPs omit raw log messages and free-text history details but retain usage timestamps and statistics. Review all exports before sharing. Do not commit local data or credentials.

## Build from source

Requires Go 1.23 or later and Python 3 for the post-link icon resource correction. No external Go packages are required. From the source root in PowerShell:

```powershell
$env:GO111MODULE = 'off'
go test ./...
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -ldflags='-s -w -H windowsgui' -o DesktopCommander-Remote.exe .
if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
python fix_resources.py DesktopCommander-Remote.exe
if ($LASTEXITCODE -ne 0) { throw 'Resource correction failed' }
```

The icon resource correction is mandatory. See [known limitations](KNOWN_LIMITATIONS.md), [changelog](CHANGELOG.md), [security notes](SECURITY.md) and [release test plan](RELEASE_TEST_PLAN.md).

Stable release: v0.4.0. The maintainer passed all nine final Windows acceptance checks. The release provides a Windows x64 executable and its SHA-256 checksum. MIT license; see upstream notices. The bootstrap is pinned and SHA-256 checked, and the agent launch version is pinned to 0.3.6.
