# Invoke-P149Matrix.ps1 - runs the P149 launch-identity / terminal-closure C6 slot
# process-kill durability matrix.
#
# It executes the p149native + c6slot Go test matrix and captures the combined
# stdout/stderr into <Out>\matrix\run.log (UTF-8 without BOM, LF line endings,
# exclusive creation: the file must not exist before this run).
#
# -Out must be a NEW or EMPTY directory. The script creates only the empty
# <Out> directory before running go test (it never pre-creates matrix\ or any
# other artifact: the direct native entry refuses any non-empty output
# directory). After go test exits 0 it still verifies that the current run
# produced premise.json, journal.jsonl, both payload fixtures, the four
# matrix\*.json files and exactly 50 round directories with round.json /
# marker.json / slot.bin; any missing artifact makes the script exit non-zero.
# The script never deletes existing content. A non-empty directory, a reparse
# point (symlink/junction) anywhere in the path, the repository root or an
# ancestor, the rig directory or an ancestor, a drive root, or a path
# containing a ".." component is refused before the matrix starts.
#
# The P149 premise pins the rounds per cell at exactly 5: the -Rounds parameter
# must be 5 and a pre-set PROOFRAIL_P149_ROUNDS environment variable must be
# unset or exactly "5".
#
# PowerShell 5.1 and pwsh 7 compatible. Encoding: UTF-8 with BOM + LF.
# All comments and messages are English.

[CmdletBinding()]
param(
    [string]$Out = '',
    [int]$Rounds = 5,
    [string]$RepoRoot = '',
    [string]$TestName = '^TestP149NativeDurabilityMatrix$'
)

$ErrorActionPreference = 'Stop'

function Resolve-P149SafePath {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $full = [System.IO.Path]::GetFullPath($Path)
    $root = [System.IO.Path]::GetPathRoot($full)
    if ([string]::IsNullOrEmpty($root)) {
        throw ($Label + ': path has no root')
    }
    $current = $root
    $relative = $full.Substring($root.Length)
    foreach ($part in ($relative -split '[\\/]')) {
        if ([string]::IsNullOrEmpty($part) -or $part -eq '.' -or $part -eq '..') { continue }
        $next = Join-Path $current $part
        if (Test-Path -LiteralPath $next) {
            $item = Get-Item -LiteralPath $next -Force
            if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
                throw ($Label + ': refusing a reparse point in path: ' + $next)
            }
            if (-not [string]::IsNullOrEmpty($item.FullName)) { $next = $item.FullName }
        }
        $current = $next
    }
    return $current
}

function Test-P149PathAncestorOrEqual {
    param(
        [Parameter(Mandatory = $true)][string]$Ancestor,
        [Parameter(Mandatory = $true)][string]$Path
    )
    $a = [System.IO.Path]::GetFullPath($Ancestor)
    $p = [System.IO.Path]::GetFullPath($Path)
    $aRoot = [System.IO.Path]::GetPathRoot($a)
    $pRoot = [System.IO.Path]::GetPathRoot($p)
    if ($a.Length -gt $aRoot.Length) {
        $a = $a.TrimEnd([System.IO.Path]::DirectorySeparatorChar, [System.IO.Path]::AltDirectorySeparatorChar)
    }
    if ($p.Length -gt $pRoot.Length) {
        $p = $p.TrimEnd([System.IO.Path]::DirectorySeparatorChar, [System.IO.Path]::AltDirectorySeparatorChar)
    }
    if ($p.Equals($a, [System.StringComparison]::OrdinalIgnoreCase)) { return $true }
    if (-not $a.EndsWith([System.IO.Path]::DirectorySeparatorChar)) {
        $a = $a + [System.IO.Path]::DirectorySeparatorChar
    }
    if (-not $p.EndsWith([System.IO.Path]::DirectorySeparatorChar)) {
        $p = $p + [System.IO.Path]::DirectorySeparatorChar
    }
    return $p.StartsWith($a, [System.StringComparison]::OrdinalIgnoreCase)
}

function Test-P149HasDotDotComponent {
    param([string]$Path)
    if ([string]::IsNullOrEmpty($Path)) { return $false }
    foreach ($part in ($Path -split '[\\/]')) {
        if ($part -eq '..') { return $true }
    }
    return $false
}

if ([string]::IsNullOrWhiteSpace($Out)) {
    throw 'Invoke-P149Matrix: -Out is required'
}
if (Test-P149HasDotDotComponent -Path $Out) {
    throw 'Invoke-P149Matrix: refusing -Out containing a .. component'
}
if ($Rounds -ne 5) {
    throw 'Invoke-P149Matrix: -Rounds must be exactly 5 (the P149 premise is pinned at N=5 rounds per cell)'
}
$existingRounds = [System.Environment]::GetEnvironmentVariable('PROOFRAIL_P149_ROUNDS', 'Process')
if (-not [string]::IsNullOrEmpty($existingRounds) -and $existingRounds -ne '5') {
    throw 'Invoke-P149Matrix: pre-set PROOFRAIL_P149_ROUNDS must be unset or exactly 5'
}
if ([string]::IsNullOrWhiteSpace($TestName)) {
    throw 'Invoke-P149Matrix: -TestName is required'
}
if ($TestName -notmatch '^[A-Za-z0-9_\^\$\.\|\(\)\[\]\?\*\+\-\\/]+$') {
    throw 'Invoke-P149Matrix: -TestName contains unsupported characters (quotes, whitespace or shell metacharacters are refused)'
}
if ([string]::IsNullOrEmpty($RepoRoot)) {
    $RepoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
}
if (Test-P149HasDotDotComponent -Path $RepoRoot) {
    throw 'Invoke-P149Matrix: refusing -RepoRoot containing a .. component'
}
$RepoRoot = Resolve-P149SafePath -Path $RepoRoot -Label 'Invoke-P149Matrix -RepoRoot'
$Out = Resolve-P149SafePath -Path $Out -Label 'Invoke-P149Matrix -Out'
$rigFull = Resolve-P149SafePath -Path $PSScriptRoot -Label 'Invoke-P149Matrix rig'
if (Test-P149PathAncestorOrEqual -Ancestor $Out -Path $RepoRoot) {
    throw 'Invoke-P149Matrix: refusing to use the repository root or an ancestor as -Out'
}
if (Test-P149PathAncestorOrEqual -Ancestor $Out -Path $rigFull) {
    throw 'Invoke-P149Matrix: refusing to use the rig directory or an ancestor as -Out'
}
if ($Out.Equals([System.IO.Path]::GetPathRoot($Out), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'Invoke-P149Matrix: refusing to use a drive root as -Out'
}

if (Test-Path -LiteralPath $Out) {
    $outItem = Get-Item -LiteralPath $Out -Force
    if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'Invoke-P149Matrix: refusing a reparse point as -Out'
    }
    if (-not $outItem.PSIsContainer) {
        throw 'Invoke-P149Matrix: -Out exists and is not a directory'
    }
    $existing = @(Get-ChildItem -LiteralPath $Out -Force)
    if ($existing.Count -gt 0) {
        throw ('Invoke-P149Matrix: refusing non-empty -Out directory; use a new or empty directory: ' + $Out)
    }
} else {
    [void](New-Item -ItemType Directory -Path $Out -Force)
}
$outItem = Get-Item -LiteralPath $Out -Force
if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
    throw 'Invoke-P149Matrix: -Out became a reparse point'
}

$previousOut = $env:PROOFRAIL_P149_OUT
$previousRounds = $env:PROOFRAIL_P149_ROUNDS
$env:PROOFRAIL_P149_OUT = $Out
$env:PROOFRAIL_P149_ROUNDS = '5'

$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = 'go'
$psi.Arguments = 'test -count=1 -tags "p149native c6slot" -timeout 40m -run "' + $TestName + '" ./internal/adapters'
$psi.WorkingDirectory = $RepoRoot
$psi.UseShellExecute = $false
$psi.RedirectStandardOutput = $true
$psi.RedirectStandardError = $true
$psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
$psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
$process = $null
try {
    $process = [System.Diagnostics.Process]::Start($psi)
} finally {
    # The child inherited its own copy; restore the caller's environment even
    # when Process.Start throws.
    if ($null -eq $previousOut) {
        Remove-Item Env:PROOFRAIL_P149_OUT -ErrorAction SilentlyContinue
    } else {
        $env:PROOFRAIL_P149_OUT = $previousOut
    }
    if ($null -eq $previousRounds) {
        Remove-Item Env:PROOFRAIL_P149_ROUNDS -ErrorAction SilentlyContinue
    } else {
        $env:PROOFRAIL_P149_ROUNDS = $previousRounds
    }
}
if ($null -eq $process) {
    throw 'Invoke-P149Matrix: failed to start go test process'
}
$outTask = $process.StandardOutput.ReadToEndAsync()
$errTask = $process.StandardError.ReadToEndAsync()
$process.WaitForExit()
$stdout = $outTask.Result
$stderr = $errTask.Result

$combined = $stdout
if (-not [string]::IsNullOrEmpty($stderr)) {
    if ($combined.Length -gt 0 -and -not $combined.EndsWith("`n")) {
        $combined = $combined + "`n"
    }
    $combined = $combined + $stderr
}
# run.log is UTF-8 without BOM and LF-only: normalize any CR the child emitted.
$combined = $combined.Replace("`r`n", "`n").Replace("`r", "`n")
$matrixDir = Join-Path $Out 'matrix'
if (-not (Test-Path -LiteralPath $matrixDir)) {
    [void](New-Item -ItemType Directory -Path $matrixDir -Force)
}
$runLogPath = Join-Path $matrixDir 'run.log'
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
$runLogStream = [System.IO.File]::Open($runLogPath, [System.IO.FileMode]::CreateNew, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
try {
    $runLogBytes = $utf8NoBom.GetBytes($combined)
    if ($runLogBytes.Length -gt 0) {
        $runLogStream.Write($runLogBytes, 0, $runLogBytes.Length)
    }
} finally {
    $runLogStream.Dispose()
}

$effectiveExit = $process.ExitCode
$artifactProblems = New-Object System.Collections.ArrayList
if ($process.ExitCode -eq 0) {
    $requiredArtifacts = @(
        'premise.json',
        'journal.jsonl',
        'payload\launch-identity.bin',
        'payload\terminal-closure.bin',
        'matrix\plan.json',
        'matrix\cut.json',
        'matrix\reconcile.json',
        'matrix\verdict.json'
    )
    foreach ($relative in $requiredArtifacts) {
        $artifactPath = Join-Path $Out $relative
        if (-not (Test-Path -LiteralPath $artifactPath -PathType Leaf)) {
            [void]$artifactProblems.Add('missing required matrix artifact: ' + $relative)
        }
    }
    $roundsDir = Join-Path $Out 'rounds'
    if (-not (Test-Path -LiteralPath $roundsDir -PathType Container)) {
        [void]$artifactProblems.Add('missing required matrix artifact: rounds')
    } else {
        $roundEntries = @(Get-ChildItem -LiteralPath $roundsDir -Force)
        $roundDirs = @($roundEntries | Where-Object { $_.PSIsContainer })
        if (($roundDirs.Count -ne 50) -or ($roundEntries.Count -ne 50)) {
            [void]$artifactProblems.Add('rounds directory must contain exactly 50 round directories, got ' + $roundDirs.Count)
        }
        foreach ($roundDirItem in $roundDirs) {
            foreach ($leaf in @('round.json', 'marker.json', 'slot.bin')) {
                $leafPath = Join-Path $roundDirItem.FullName $leaf
                if (-not (Test-Path -LiteralPath $leafPath -PathType Leaf)) {
                    [void]$artifactProblems.Add('round ' + $roundDirItem.Name + ' missing required artifact: ' + $leaf)
                }
            }
        }
    }
    if ($artifactProblems.Count -gt 0) {
        $effectiveExit = 1
    }
}

Write-Output ('INVOKE-P149-MATRIX exitCode=' + $effectiveExit + ' goTestExit=' + $process.ExitCode + ' rounds=5 out=' + $Out)
foreach ($problem in $artifactProblems) {
    Write-Output ('INVOKE-P149-MATRIX FAIL: ' + $problem)
}
if (-not [string]::IsNullOrEmpty($stdout)) { Write-Output $stdout }
if (-not [string]::IsNullOrEmpty($stderr)) { Write-Output $stderr }
exit $effectiveExit
