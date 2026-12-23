# Invoke-P136Matrix.ps1 - runs the P136 launch/terminal process-kill durability
# matrix.
#
# It executes the p136native + c6slot Go test matrix and saves the raw
# stdout/stderr next to the evidence output directory.
#
# Output directory protection (P134 fix round 4 precedent): -Out must be a NEW
# or EMPTY directory. The script never deletes existing content there. A
# non-empty directory, a reparse point (symlink/junction) anywhere in the path,
# the repository root or an ancestor, the rig directory or an ancestor, or a
# drive root is refused before the matrix is launched.
#
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$Out = '',
    [int]$Rounds = 5,
    [string]$RepoRoot = '',
    [string]$TestName = '^TestP136NativeDurabilityMatrix$'
)

$ErrorActionPreference = 'Stop'

function Resolve-P136SafePath {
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

function Test-P136PathAncestorOrEqual {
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

if ([string]::IsNullOrEmpty($RepoRoot)) {
    $RepoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
}
$RepoRoot = Resolve-P136SafePath -Path $RepoRoot -Label 'Invoke-P136Matrix -RepoRoot'
if ([string]::IsNullOrEmpty($Out)) {
    $Out = Join-Path $RepoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\05-evidence-raw'
}
$Out = Resolve-P136SafePath -Path $Out -Label 'Invoke-P136Matrix -Out'
$rigFull = Resolve-P136SafePath -Path $PSScriptRoot -Label 'Invoke-P136Matrix rig'
if (Test-P136PathAncestorOrEqual -Ancestor $Out -Path $RepoRoot) {
    throw 'Invoke-P136Matrix: refusing to use the repository root or an ancestor as -Out'
}
if (Test-P136PathAncestorOrEqual -Ancestor $Out -Path $rigFull) {
    throw 'Invoke-P136Matrix: refusing to use the rig directory or an ancestor as -Out'
}
if ($Out.Equals([System.IO.Path]::GetPathRoot($Out), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'Invoke-P136Matrix: refusing to use a drive root as -Out'
}
if ($Rounds -lt 5 -or $Rounds -gt 5) {
    throw 'Invoke-P136Matrix: -Rounds must be exactly 5 (the P136 premise is pinned at N=5 rounds per cell; premise text and claimScope derive from this pinned value)'
}

if (Test-Path -LiteralPath $Out) {
    $outItem = Get-Item -LiteralPath $Out -Force
    if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'Invoke-P136Matrix: refusing a reparse point as -Out'
    }
    if (-not $outItem.PSIsContainer) {
        throw 'Invoke-P136Matrix: -Out exists and is not a directory'
    }
    $existing = @(Get-ChildItem -LiteralPath $Out -Force)
    if ($existing.Count -gt 0) {
        throw ('Invoke-P136Matrix: refusing non-empty -Out directory; use a new or empty directory: ' + $Out)
    }
} else {
    [void](New-Item -ItemType Directory -Path $Out -Force)
}
$outItem = Get-Item -LiteralPath $Out -Force
if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
    throw 'Invoke-P136Matrix: -Out became a reparse point'
}
$verifierDir = Join-Path $Out 'verifier'
[void](New-Item -ItemType Directory -Path $verifierDir -Force)

$previousOut = $env:PROOFRAIL_P136_OUT
$previousRounds = $env:PROOFRAIL_P136_ROUNDS
$env:PROOFRAIL_P136_OUT = $Out
$env:PROOFRAIL_P136_ROUNDS = [string]$Rounds

$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = 'go'
$psi.Arguments = 'test -v -tags "p136native,c6slot" -count=1 -run "' + $TestName + '" ./internal/adapters/'
$psi.WorkingDirectory = $RepoRoot
$psi.UseShellExecute = $false
$psi.RedirectStandardOutput = $true
$psi.RedirectStandardError = $true
$psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
$psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
$process = [System.Diagnostics.Process]::Start($psi)
# The child inherited its own copy; restore the caller's environment.
if ($null -eq $previousOut) { Remove-Item Env:PROOFRAIL_P136_OUT -ErrorAction SilentlyContinue } else { $env:PROOFRAIL_P136_OUT = $previousOut }
if ($null -eq $previousRounds) { Remove-Item Env:PROOFRAIL_P136_ROUNDS -ErrorAction SilentlyContinue } else { $env:PROOFRAIL_P136_ROUNDS = $previousRounds }
$outTask = $process.StandardOutput.ReadToEndAsync()
$errTask = $process.StandardError.ReadToEndAsync()
$process.WaitForExit()
$stdout = $outTask.Result
$stderr = $errTask.Result

$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
[System.IO.File]::WriteAllText((Join-Path $verifierDir 'invoke-matrix.stdout.txt'), $stdout, $utf8NoBom)
[System.IO.File]::WriteAllText((Join-Path $verifierDir 'invoke-matrix.stderr.txt'), $stderr, $utf8NoBom)
$summaryText = 'exitCode=' + $process.ExitCode + ' rounds=' + $Rounds + ' out=' + $Out + "`n"
[System.IO.File]::WriteAllText((Join-Path $verifierDir 'invoke-matrix.exit.txt'), $summaryText, $utf8NoBom)

Write-Output ('INVOKE-P136-MATRIX exitCode=' + $process.ExitCode + ' rounds=' + $Rounds + ' out=' + $Out)
if (-not [string]::IsNullOrEmpty($stdout)) { Write-Output $stdout }
if (-not [string]::IsNullOrEmpty($stderr)) { Write-Output $stderr }
exit $process.ExitCode
