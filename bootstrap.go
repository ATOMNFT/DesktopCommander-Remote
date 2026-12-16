package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"unicode/utf16"
)

const bootstrapSHA256 = "a2370cb6aa9cdb8fb3b0fd9e62e2ed555ebc6d1e6d9dc6b0e4979f940dfdc5f6"

func encodePowerShell(script string) string {
	units := utf16.Encode([]rune(script))
	b := make([]byte, len(units)*2)
	for i, u := range units {
		binary.LittleEndian.PutUint16(b[i*2:], u)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// Verify the very bytes subsequently decoded and executed, avoiding a second file read.
// Error messages in the persistent activity log are fixed stage labels, not raw output.
func bootstrapPayload(expected string) string {
	return fmt.Sprintf(`$ErrorActionPreference='Stop'; $ProgressPreference='SilentlyContinue'; $stage=40; $tmp=$null
try {
 $tmp=Join-Path ([IO.Path]::GetTempPath()) ('dcr-bootstrap-'+[Guid]::NewGuid().ToString('N')+'.ps1')
 [Net.ServicePointManager]::SecurityProtocol=[Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
 Invoke-WebRequest -UseBasicParsing -Uri 'https://raw.githubusercontent.com/wonderwhy-er/DesktopCommanderMCP/db3430f23c1fd487f66412e93f7022b8c34ccd6f/scripts/remote/remote-windows.ps1' -OutFile $tmp
 $stage=41
 $bytes=[IO.File]::ReadAllBytes($tmp)
 $sha=[Security.Cryptography.SHA256]::Create()
 try { $actual=([BitConverter]::ToString($sha.ComputeHash($bytes))).Replace('-','') } finally { $sha.Dispose() }
 if ($actual -ne '%s') { throw 'Upstream bootstrap integrity check failed' }
 $stage=42
 $script=[Text.UTF8Encoding]::new($false,$true).GetString($bytes)
 if (-not $script.Contains('@wonderwhy-er/desktop-commander@latest')) { throw 'Expected upstream agent reference missing' }
 $script=$script.Replace('@wonderwhy-er/desktop-commander@latest','@wonderwhy-er/desktop-commander@0.3.6')
 $block=[ScriptBlock]::Create($script)
 $stage=43
 & $block
} catch { Write-Host ('Desktop Commander startup failed at stage '+$stage+'. Use normal PowerShell mode for troubleshooting.'); Write-Error $_ -ErrorAction Continue; exit $stage } finally { if ($tmp) { Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue } }
`, expected)
}

func bootstrapFailure(code uint32) string {
	switch code {
	case 40:
		return "Startup error: bootstrap download or temporary file setup failed"
	case 41:
		return "Startup error: bootstrap SHA-256 integrity verification failed"
	case 42:
		return "Startup error: bootstrap decoding or pinned agent preparation failed"
	case 43:
		return "Startup error: upstream bootstrap or pinned agent execution failed"
	default:
		return ""
	}
}
