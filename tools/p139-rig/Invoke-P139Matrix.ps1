# Invoke-P139Matrix.ps1 - runs the P139 L/T C6 slot process-kill durability matrix.
#
# It executes the p139native + c6slot Go test matrix and captures the combined
# stdout/stderr into <Out>\matrix\run.log.
#
# -Out must be a NEW or EMPTY directory. The script never deletes existing
# content there. A non-empty directory, a reparse point (symlink/junction)
# anywhere in the path, the repository root or an ancestor, the rig directory or
# an ancestor, a drive root, or a path containing a ".." component is refused
# before the matrix starts.
#
# PowerShell 5.1 and pwsh 7 compatible. Encoding: UTF-8 with BOM + LF.
# All comments and messages are English.

[CmdletBinding()]
param(
    [string]$Out = '',
    [int]$Rounds = 5,
    [string]$RepoRoot = '',
    [string]$TestName = '^TestP139NativeDurabilityMatrix$'
)

$ErrorActionPreference = 'Stop'

function Resolve-P139SafePath {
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

function Test-P139PathAncestorOrEqual {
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

function Test-P139HasDotDotComponent {
    param([string]$Path)
    if ([string]::IsNullOrEmpty($Path)) { return $false }
    foreach ($part in ($Path -split '[\\/]')) {
        if ($part -eq '..') { return $true }
    }
    return $false
}

if ([string]::IsNullOrWhiteSpace($Out)) {
    throw 'Invoke-P139Matrix: -Out is required'
}
if (Test-P139HasDotDotComponent -Path $Out) {
    throw 'Invoke-P139Matrix: refusing -Out containing a .. component'
}
if ($Rounds -ne 5) {
    throw 'Invoke-P139Matrix: -Rounds must be exactly 5 (the P139 premise is pinned at N=5 rounds per cell)'
}
if ([string]::IsNullOrWhiteSpace($TestName)) {
    throw 'Invoke-P139Matrix: -TestName is required'
}
if ($TestName -notmatch '^[A-Za-z0-9_\^\$\.\|\(\)\[\]\?\*\+\-\\/]+$') {
    throw 'Invoke-P139Matrix: -TestName contains unsupported characters (quotes, whitespace or shell metacharacters are refused)'
}
if ([string]::IsNullOrEmpty($RepoRoot)) {
    $RepoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
}
if (Test-P139HasDotDotComponent -Path $RepoRoot) {
    throw 'Invoke-P139Matrix: refusing -RepoRoot containing a .. component'
}
$RepoRoot = Resolve-P139SafePath -Path $RepoRoot -Label 'Invoke-P139Matrix -RepoRoot'
$Out = Resolve-P139SafePath -Path $Out -Label 'Invoke-P139Matrix -Out'
$rigFull = Resolve-P139SafePath -Path $PSScriptRoot -Label 'Invoke-P139Matrix rig'
if (Test-P139PathAncestorOrEqual -Ancestor $Out -Path $RepoRoot) {
    throw 'Invoke-P139Matrix: refusing to use the repository root or an ancestor as -Out'
}
if (Test-P139PathAncestorOrEqual -Ancestor $Out -Path $rigFull) {
    throw 'Invoke-P139Matrix: refusing to use the rig directory or an ancestor as -Out'
}
if ($Out.Equals([System.IO.Path]::GetPathRoot($Out), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'Invoke-P139Matrix: refusing to use a drive root as -Out'
}

if (Test-Path -LiteralPath $Out) {
    $outItem = Get-Item -LiteralPath $Out -Force
    if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'Invoke-P139Matrix: refusing a reparse point as -Out'
    }
    if (-not $outItem.PSIsContainer) {
        throw 'Invoke-P139Matrix: -Out exists and is not a directory'
    }
    $existing = @(Get-ChildItem -LiteralPath $Out -Force)
    if ($existing.Count -gt 0) {
        throw ('Invoke-P139Matrix: refusing non-empty -Out directory; use a new or empty directory: ' + $Out)
    }
} else {
    [void](New-Item -ItemType Directory -Path $Out -Force)
}
$outItem = Get-Item -LiteralPath $Out -Force
if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
    throw 'Invoke-P139Matrix: -Out became a reparse point'
}
$matrixDir = Join-Path $Out 'matrix'
if (-not (Test-Path -LiteralPath $matrixDir)) {
    [void](New-Item -ItemType Directory -Path $matrixDir -Force)
}

$previousOut = $env:PROOFRAIL_P139_OUT
$previousRounds = $env:PROOFRAIL_P139_ROUNDS
$env:PROOFRAIL_P139_OUT = $Out
$env:PROOFRAIL_P139_ROUNDS = '5'

$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = 'go'
$psi.Arguments = 'test -count=1 -tags "p139native c6slot" -timeout 30m -run "' + $TestName + '" ./internal/adapters'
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
        Remove-Item Env:PROOFRAIL_P139_OUT -ErrorAction SilentlyContinue
    } else {
        $env:PROOFRAIL_P139_OUT = $previousOut
    }
    if ($null -eq $previousRounds) {
        Remove-Item Env:PROOFRAIL_P139_ROUNDS -ErrorAction SilentlyContinue
    } else {
        $env:PROOFRAIL_P139_ROUNDS = $previousRounds
    }
}
if ($null -eq $process) {
    throw 'Invoke-P139Matrix: failed to start go test process'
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
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
[System.IO.File]::WriteAllText((Join-Path $matrixDir 'run.log'), $combined, $utf8NoBom)

Write-Output ('INVOKE-P139-MATRIX exitCode=' + $process.ExitCode + ' rounds=5 out=' + $Out)
if (-not [string]::IsNullOrEmpty($stdout)) { Write-Output $stdout }
if (-not [string]::IsNullOrEmpty($stderr)) { Write-Output $stderr }
exit $process.ExitCode
