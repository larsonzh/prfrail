# frozen-recheck.ps1 - one-shot frozen-integrity recheck (pure .NET, no module deps).
# Output lines: "<OK|BAD> <recomputed-prefix-16> <relative-path>"
# Run: powershell -NoProfile -ExecutionPolicy Bypass -File <this file>
$pack = Join-Path (Get-Location) 'docs\validation\evidence\P112-S2-SG8-VALIDATION'
$sha256 = [System.Security.Cryptography.SHA256]::Create()
Get-Content (Join-Path $pack 'SHA256SUMS.txt') | ForEach-Object {
    if ($_ -match '^([0-9a-f]{64})\s+(.+)$') {
        $stream = [System.IO.File]::OpenRead((Join-Path $pack $matches[2]))
        try {
            $hash = $sha256.ComputeHash($stream)
        } finally {
            $stream.Dispose()
        }
        $hex = ([System.BitConverter]::ToString($hash)).Replace('-', '').ToLower()
        if ($hex -eq $matches[1]) {
            '{0} {1} {2}' -f 'OK', $hex.Substring(0, 16), $matches[2]
        } else {
            '{0} {1} {2}' -f 'BAD', $hex.Substring(0, 16), $matches[2]
        }
    }
}
$sha256.Dispose()
