param(
    [Parameter(Mandatory = $true)][string]$Name
)

$ErrorActionPreference = 'Stop'
$root = 'D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2'
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)

$map = @{
    '01' = @{
        raw    = "$root\03-precheck\01-pinned-cli-recheck.raw"
        final  = "$root\03-precheck\01-pinned-cli-recheck.txt"
        header = @(
            'COMMAND: Get-Item -LiteralPath ''C:\Program Files\prfrail-copilot\copilot.exe'' (FullName)',
            'COMMAND: Get-FileHash -Algorithm SHA256 -LiteralPath ''C:\Program Files\prfrail-copilot\copilot.exe''',
            'COMMAND: (Get-Item -LiteralPath ''C:\Program Files\prfrail-copilot\copilot.exe'') | Length / VersionInfo.FileVersion / LastWriteTimeUtc',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section pinned > "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\01-pinned-cli-recheck.raw" 2>&1',
            'EXPECTED: SHA256=D3F3BB7B...0F671EE2 (DR-1 pin), SIZE=144796448',
            '---'
        )
    }
    '02' = @{
        raw    = "$root\03-precheck\02-host-auth-credential-recheck.raw"
        final  = "$root\03-precheck\02-host-auth-credential-recheck.txt"
        header = @(
            'COMMAND: "C:\Program Files\prfrail-copilot\copilot.exe" --version',
            'COMMAND: cmdkey /list | Select-String -Pattern ''github|GitHub|Copilot''   (target-name presence only; no secret value is read)',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section hostauth > "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\02-host-auth-credential-recheck.raw" 2>&1',
            'REFERENCE: P112 C1-r2 (docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md section 5) already proved host-auth usable; this file is a presence recheck only, not a paid probe.',
            '---'
        )
    }
    '03' = @{
        raw    = "$root\03-precheck\03-install-source-precheck.raw"
        final  = "$root\03-precheck\03-install-source-precheck.txt"
        header = @(
            'COMMAND: icacls "C:\Program Files\prfrail-copilot"',
            'COMMAND: icacls "C:\Program Files\prfrail-copilot\copilot.exe"',
            'COMMAND: (Get-Acl -LiteralPath <path>).Owner',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section install > "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\03-install-source-precheck.raw" 2>&1',
            'EXPECTED: admin/SYSTEM-owned read-only install surface (Users RX only, owner BUILTIN\Administrators); P112 04-admin-install-dir-precheck.txt already recorded the product verifier PASS (WINDOWS_DENIES=true, OK).',
            '---'
        )
    }
    '04' = @{
        raw    = "$root\03-precheck\04-admin-install-dir-precheck.raw"
        final  = "$root\03-precheck\04-admin-install-dir-precheck.txt"
        header = @(
            'COMMAND: Test-Path -LiteralPath ''C:\Program Files\prfrail-copilot'' -> TRUE (icacls below succeeds on the directory)',
            'COMMAND: icacls "C:\Program Files\prfrail-copilot"',
            'COMMAND: icacls "C:\Program Files\prfrail-copilot\copilot.exe"',
            'COMMAND: (Get-Acl -LiteralPath <path>).Owner',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section install > "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\04-admin-install-dir-precheck.raw" 2>&1',
            'EXPECTED: the admin-owned install directory exists, is readable (Users RX), and is owned by BUILTIN\Administrators.',
            '---'
        )
    }
    '05' = @{
        raw    = "$root\03-precheck\05-connectivity-precheck.raw"
        final  = "$root\03-precheck\05-connectivity-precheck.txt"
        header = @(
            'COMMAND: curl.exe -sI -m 12 https://api.github.com',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section connectivity > "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\05-connectivity-precheck.raw" 2>&1',
            'EXPECTED: CURL_EXIT=0 and an HTTP status line; a non-reachable endpoint blocks the paid probe with zero consumption.',
            '---'
        )
    }
    'byok' = @{
        raw    = "$root\03-byok\00-byok-credential-recheck.raw"
        final  = "$root\03-byok\00-byok-credential-recheck.txt"
        header = @(
            'COMMAND: [Environment]::GetEnvironmentVariable(''<KEY>'', ''Process'') for COPILOT_PROVIDER_TYPE / COPILOT_PROVIDER_BASE_URL / COPILOT_PROVIDER_API_KEY / COPILOT_PROVIDER_MODEL / COPILOT_PROVIDER_WIRE_API   (presence only; no value is read or recorded)',
            'COMMAND: cmdkey /list | Select-String -Pattern ''ProofRail''   (MATCHES count)',
            'CAPTURE: cmd /c powershell -NoProfile -ExecutionPolicy Bypass -File "tmp\P124-S2-SG8-REVALIDATION-2\03-precheck\precheck.ps1" -Section byok > "tmp\P124-S2-SG8-REVALIDATION-2\03-byok\00-byok-credential-recheck.raw" 2>&1',
            'EXPECTED (P112 C2 form): all five PRESENT=False and ProofRail credential targets = 0 => R-1 (BYOK confinement cannot be exercised; recorded as such, availability is never substituted for the confinement verdict).',
            '---'
        )
    }
}

if (-not $map.ContainsKey($Name)) {
    Write-Output ('UNKNOWN_NAME=' + $Name)
    exit 3
}

$entry = $map[$Name]
$raw = Get-Content -Raw -LiteralPath $entry.raw
$normalized = ($raw -replace "`r`n", "`n").TrimEnd("`n")
$text = (($entry.header -join "`n") + "`n" + $normalized + "`n")
[System.IO.File]::WriteAllText($entry.final, $text, $utf8NoBom)
Write-Output ('WROTE=' + $entry.final)
