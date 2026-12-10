[CmdletBinding()]
param(
    [string]$RepoRoot = 'd:\LZProjects\prfrail'
)

# P117 mechanics smoke: non-elevated evidence for the two P116 residues.
# Prints one "True/False :: <label>" line per assertion, then the restore line.
$ErrorActionPreference = 'Stop'
$script:failures = 0

function Write-Assert {
    param([bool]$Condition, [string]$Label)
    if ($Condition) {
        Write-Output ('True  :: ' + $Label)
    } else {
        $script:failures = $script:failures + 1
        Write-Output ('False :: ' + $Label)
    }
}

$lib = Join-Path $RepoRoot 'tools\agent-probe\s2-acl\p116-acl-lib.ps1'
$rehearsal = Join-Path $RepoRoot 'tools\agent-probe\s2-acl\Invoke-P116AclRehearsal.ps1'
$root = Join-Path $RepoRoot 'tmp\P117-P116-FIX-SUMMARY-HYGIENE\smoke'
$markerText = 'p116-s2-acl-provision rehearsal tree; safe to delete'

if (-not (Test-Path -LiteralPath $lib)) { throw 'missing lib: ' + $lib }
if (-not (Test-Path -LiteralPath $rehearsal)) { throw 'missing rehearsal script: ' + $rehearsal }
if (Test-Path -LiteralPath $root) { Remove-Item -LiteralPath $root -Recurse -Force }
$null = New-Item -ItemType Directory -Path $root

. $lib

# --- 1. helper truth table -------------------------------------------------
$matchPath = Join-Path $root 'match.marker'
[System.IO.File]::WriteAllText($matchPath, $markerText, (New-Object System.Text.UTF8Encoding($false)))
$stateMatch = Test-P116MarkerOwned -Path $matchPath -MarkerText $markerText
Write-Assert ($stateMatch.owned -eq $true -and $stateMatch.reason -eq 'match') 'marker/match -> owned=true reason=match'

$mismatchPath = Join-Path $root 'mismatch.marker'
[System.IO.File]::WriteAllText($mismatchPath, 'someone else', (New-Object System.Text.UTF8Encoding($false)))
$stateMismatch = Test-P116MarkerOwned -Path $mismatchPath -MarkerText $markerText
Write-Assert ($stateMismatch.owned -eq $false -and $stateMismatch.reason -eq 'mismatch') 'marker/mismatch -> owned=false reason=mismatch'

$stateAbsent = Test-P116MarkerOwned -Path (Join-Path $root 'absent.marker') -MarkerText $markerText
Write-Assert ($stateAbsent.owned -eq $false -and $stateAbsent.reason -eq 'absent') 'marker/absent -> owned=false reason=absent'

$dirMarker = Join-Path $root 'dir-marker.marker'
$null = New-Item -ItemType Directory -Path $dirMarker
$stateDir = Test-P116MarkerOwned -Path $dirMarker -MarkerText $markerText
Write-Assert ($stateDir.owned -eq $false -and $stateDir.reason -like 'read-error:*') 'marker/directory -> owned=false reason=read-error (fail-closed, no throw)'

$junctionTarget = Join-Path $root 'junction-target'
$null = New-Item -ItemType Directory -Path $junctionTarget
$junctionMarker = Join-Path $root 'junction-marker.marker'
$junctionCreated = $true
try {
    $null = New-Item -ItemType Junction -Path $junctionMarker -Target $junctionTarget
} catch {
    $junctionCreated = $false
}
if ($junctionCreated) {
    $stateJunction = Test-P116MarkerOwned -Path $junctionMarker -MarkerText $markerText
    Write-Assert ($stateJunction.owned -eq $false -and $stateJunction.reason.Contains('reparse point')) 'marker/junction -> owned=false reason=read-error: reparse point'
} else {
    Write-Assert $false 'marker/junction -> junction could not be created (environment limitation)'
}

# --- 2. helper fallback line ----------------------------------------------
$fallbackTarget = Join-Path $root 'never-written.json'
$fallbackObject = [pscustomobject]@{ ok = $false; error = 'smoke-base'; steps = @(); residue = @() }
$fallbackOut = @(& { Write-P116ResultOrStdout -Path $fallbackTarget -Object $fallbackObject -Kind 'summary' -AllowWrite $false -Refusal 'smoke-refusal' })
$fallbackText = ($fallbackOut -join "`n")
Write-Assert ($fallbackText.StartsWith('summary-json: ')) 'fallback/strict -> stdout line starts with "summary-json: "'
$fallbackJson = $null
try { $fallbackJson = ($fallbackText.Substring('summary-json: '.Length) | ConvertFrom-Json) } catch { $fallbackJson = $null }
Write-Assert ($null -ne $fallbackJson -and $fallbackJson.ok -eq $false) 'fallback/strict -> JSON parses with ok=false'
Write-Assert ($fallbackObject.error.Contains('[summary-not-written: smoke-refusal]')) 'fallback/strict -> error carries [summary-not-written: ...]'
Write-Assert (-not (Test-Path -LiteralPath $fallbackTarget)) 'fallback/strict -> refused write leaves no file'

# --- 3. -Force counting ----------------------------------------------------
$stateDirRoot = Join-Path $root 'state'
$null = New-Item -ItemType Directory -Path $stateDirRoot
$expectedState = @('apply-result.json', 'baseline.json', 'revert-diff.txt', 'revert-result.json', 'step3-revert-diff.txt', 'step3-revert-result.json')
foreach ($name in $expectedState) {
    [System.IO.File]::WriteAllText((Join-Path $stateDirRoot $name), '{}', (New-Object System.Text.UTF8Encoding($false)))
}
$hiddenPath = Join-Path $stateDirRoot 'hidden-leftover.json'
[System.IO.File]::WriteAllText($hiddenPath, '{}', (New-Object System.Text.UTF8Encoding($false)))
[System.IO.File]::SetAttributes($hiddenPath, [System.IO.FileAttributes]::Hidden)

$countNoForce = @(Get-ChildItem -LiteralPath $stateDirRoot -File | ForEach-Object { $_.FullName }).Count
$countForce = @(Get-ChildItem -LiteralPath $stateDirRoot -File -Force | ForEach-Object { $_.FullName }).Count
$countForceRecurse = @(Get-ChildItem -LiteralPath $stateDirRoot -File -Force -Recurse | ForEach-Object { $_.FullName }).Count
$namesForce = @(Get-ChildItem -LiteralPath $stateDirRoot -File -Force | ForEach-Object { $_.Name } | Sort-Object)
$unexpectedForce = @($namesForce | Where-Object { $expectedState -notcontains $_ })
Write-Assert ($countNoForce -eq 6) ('count/no-force = 6 (measured ' + $countNoForce + ')')
Write-Assert ($countForce -eq 7) ('count/force = 7 (measured ' + $countForce + ')')
Write-Assert ($countForceRecurse -eq 7) ('count/force-recurse = 7 (measured ' + $countForceRecurse + ')')
Write-Assert ($unexpectedForce -contains 'hidden-leftover.json') 'state/unexpected -> hidden file detected as unexpected'

# --- 4. rehearsal reject branch, non-elevated subprocess -------------------
function Invoke-RehearsalCase {
    param([string]$CaseDir, [string]$Tag)
    $stdout = Join-Path $root ($Tag + '-stdout.txt')
    $stderr = Join-Path $root ($Tag + '-stderr.txt')
    $arguments = '-NoProfile -ExecutionPolicy Bypass -File "{0}" -RehearsalDir "{1}" -AccountName "{2}"' -f $rehearsal, $CaseDir, $env:USERNAME
    $process = Start-Process -FilePath 'powershell.exe' -ArgumentList $arguments -NoNewWindow -Wait -PassThru -RedirectStandardOutput $stdout -RedirectStandardError $stderr
    $lines = @()
    if (Test-Path -LiteralPath $stdout) { $lines = @(Get-Content -LiteralPath $stdout) }
    return [pscustomobject]@{
        exitCode = $process.ExitCode
        lines    = $lines
        stdout   = $stdout
        stderr   = $stderr
    }
}

$plainCase = Join-Path $root 'reject-case-no-marker'
$null = New-Item -ItemType Directory -Path $plainCase
$plain = Invoke-RehearsalCase -CaseDir $plainCase -Tag 'reject-no-marker'
$plainJsonLine = -1
$plainFailLine = -1
for ($i = 0; $i -lt $plain.lines.Count; $i++) {
    if ($plain.lines[$i].StartsWith('summary-json: ') -and $plainJsonLine -lt 0) { $plainJsonLine = $i }
    if ($plain.lines[$i].StartsWith('rehearsal-failed: ') -and $plainFailLine -lt 0) { $plainFailLine = $i }
}
Write-Assert ($plain.exitCode -ne 0) ('reject/no-marker -> non-zero exit (measured ' + $plain.exitCode + ')')
Write-Assert ($plainJsonLine -ge 0) 'reject/no-marker -> summary-json: line present'
Write-Assert ($plainFailLine -ge 0) 'reject/no-marker -> rehearsal-failed: line present'
Write-Assert ($plainJsonLine -ge 0 -and $plainFailLine -gt $plainJsonLine) 'reject/no-marker -> summary-json: precedes rehearsal-failed:'
$plainJson = $null
if ($plainJsonLine -ge 0 -and $plainFailLine -gt $plainJsonLine) {
    $segment = @($plain.lines[$plainJsonLine..($plainFailLine - 1)])
    $payload = ($segment -join "`n").Substring('summary-json: '.Length)
    try { $plainJson = ($payload | ConvertFrom-Json) } catch { $plainJson = $null }
}
Write-Assert ($null -ne $plainJson -and $plainJson.ok -eq $false) 'reject/no-marker -> JSON parses with ok=false'
Write-Assert (-not (Test-Path -LiteralPath (Join-Path $plainCase 'summary.json'))) 'reject/no-marker -> no summary.json written'

$dirMarkerCase = Join-Path $root 'reject-case-read-error'
$null = New-Item -ItemType Directory -Path $dirMarkerCase
$null = New-Item -ItemType Directory -Path (Join-Path $dirMarkerCase '.p116-rehearsal-owner')
$dirCase = Invoke-RehearsalCase -CaseDir $dirMarkerCase -Tag 'reject-read-error'
$dirJsonLine = -1
for ($i = 0; $i -lt $dirCase.lines.Count; $i++) {
    if ($dirCase.lines[$i].StartsWith('summary-json: ')) { $dirJsonLine = $i; break }
}
Write-Assert ($dirCase.exitCode -ne 0) ('reject/marker-as-directory -> non-zero exit (measured ' + $dirCase.exitCode + ')')
Write-Assert ($dirJsonLine -ge 0) 'reject/marker-as-directory -> summary-json: line present (no fallback blackout)'
Write-Assert (-not (Test-Path -LiteralPath (Join-Path $dirMarkerCase 'summary.json'))) 'reject/marker-as-directory -> no summary.json written'

# --- 5. static shape of the rehearsal script ------------------------------
$rehearsalText = [System.IO.File]::ReadAllText($rehearsal)
$baseDirLines = @($rehearsalText -split "`n" | Where-Object { $_ -like '*Get-ChildItem -LiteralPath $baseDir*' })
Write-Assert ($baseDirLines.Count -eq 2) ('static/baseDir enumerations = 2 (measured ' + $baseDirLines.Count + ')')
$forceCount = @($baseDirLines | Where-Object { $_ -like '*-Force*' }).Count
Write-Assert ($forceCount -eq 2) ('static/baseDir enumerations with -Force = 2 (measured ' + $forceCount + ')')
Write-Assert (-not ($rehearsalText -like '*ReadAllText($markerPath)*')) 'static/no bare marker ReadAllText remains'

# --- 6. read-error refusal wiring (static, non-elevated reachability) -----
# The admin gate runs first, so a non-elevated run never reaches the marker read: the
# two reject cases below prove the reject-write SHAPE (admin-gate branch) only. The
# read-error branch itself is asserted statically here and exercised end-to-end by the
# elevated runner leg (elevated-marker-read-error).
$readErrorHandling = @($rehearsalText -split "`n" | Where-Object { $_ -like "*read-error:*" })
Write-Assert ($readErrorHandling.Count -eq 2) ('static/read-error handling sites = 2 (measured ' + $readErrorHandling.Count + ')')
$markerReadFailedSites = @($rehearsalText -split "`n" | Where-Object { $_ -like '*marker read failed*' })
Write-Assert ($markerReadFailedSites.Count -eq 1) ('static/marker read failed suffix = 1 (measured ' + $markerReadFailedSites.Count + ')')
$refusalSites = @($rehearsalText -split "`n" | Where-Object { $_ -like '*not owned by this script*' })
Write-Assert ($refusalSites.Count -eq 1) ('static/refusal string site = 1 (measured ' + $refusalSites.Count + ')')

# --- cleanup --------------------------------------------------------------
Remove-Item -LiteralPath $root -Recurse -Force
Write-Assert (-not (Test-Path -LiteralPath $root)) 'residue -> smoke tree deleted'
Write-Output 'restoral: zero-difference'

if ($script:failures -gt 0) {
    Write-Output ('SMOKE_FAIL=' + $script:failures)
    exit 1
}
Write-Output 'SMOKE_OK'
exit 0
