# New-P149Evidence.ps1 - archives the raw P149 launch-identity / terminal-closure
# C6 slot evidence directory into a new target directory with single-writer,
# no-overwrite semantics.
#
# The source must contain premise.json, journal.jsonl, payload\launch-identity.bin,
# payload\terminal-closure.bin, matrix\{plan,cut,reconcile,verdict}.json,
# matrix\run.log and rounds\ with 50 round directories each holding round.json,
# marker.json and slot.bin. Every required source leaf (including matrix\run.log
# and each round leaf) and every required source directory must be a regular,
# non-reparse entry.
#
# The archive is an explicit allow-list fixed at 159 files: premise.json (1),
# journal.jsonl (1), payload\*.bin (2), matrix\{plan,cut,reconcile,verdict}.json
# plus matrix\run.log (5) and rounds\*\{round.json,marker.json,slot.bin} (150).
# The source manifest count is asserted to be exactly 159 before staging is
# created. Every rounds\*\store directory is EXCLUDED and must never appear in
# the staged tree.
#
# Copying happens into a staging directory in the target parent; every copied
# file is verified against the source by size and SHA-256 (both directions), and
# the staging tree must contain no store/ directories and no temporary entries.
# The staging directory is then published to -Out with a non-overwriting move.
# -Out must NOT exist; the script never overwrites, replaces or rolls back an
# existing target, and it only removes its own staging directory on failure.
#
# PowerShell 5.1 and pwsh 7 compatible. Encoding: UTF-8 with BOM + LF.
# All comments and messages are English.

[CmdletBinding()]
param(
    [string]$Root = '',
    [string]$Out = ''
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

function Get-P149Sha256Hex {
    param([byte[]]$Bytes)
    if ($null -eq $Bytes) { $Bytes = New-Object byte[] 0 }
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        $hash = $sha.ComputeHash($Bytes)
        return ([System.BitConverter]::ToString($hash) -replace '-', '').ToLowerInvariant()
    } finally {
        $sha.Dispose()
    }
}

function Get-P149FileFingerprint {
    param([string]$Path)
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    return [pscustomobject]@{
        size   = [int64]$bytes.Length
        sha256 = Get-P149Sha256Hex -Bytes $bytes
    }
}

function Add-P149FileToMap {
    param([string]$Base, [string]$RelativePath, $Map)
    $full = Join-Path $Base $RelativePath
    $Map[$RelativePath] = Get-P149FileFingerprint -Path $full
}

function Assert-P149SourceRegularLeaf {
    param([string]$Path, [string]$Label)
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        throw ('New-P149Evidence: source is missing required file: ' + $Label)
    }
    $item = Get-Item -LiteralPath $Path -Force
    if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw ('New-P149Evidence: source required file is a reparse point: ' + $Path)
    }
}

function Assert-P149SourceDirectory {
    param([string]$Path, [string]$Label)
    if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
        throw ('New-P149Evidence: source is missing required directory: ' + $Label)
    }
    $item = Get-Item -LiteralPath $Path -Force
    if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw ('New-P149Evidence: source required directory is a reparse point: ' + $Path)
    }
}

function Assert-P149PathNotProtected {
    param([string]$Path, [string]$Label, [string]$RepoRoot, [string]$RigDir)
    if ($Path.Equals([System.IO.Path]::GetPathRoot($Path), [System.StringComparison]::OrdinalIgnoreCase)) {
        throw ($Label + ': refusing a drive root: ' + $Path)
    }
    if (Test-P149PathAncestorOrEqual -Ancestor $Path -Path $RepoRoot) {
        throw ($Label + ': refusing the repository root or an ancestor: ' + $Path)
    }
    if (Test-P149PathAncestorOrEqual -Ancestor $Path -Path $RigDir) {
        throw ($Label + ': refusing the rig directory or an ancestor: ' + $Path)
    }
}

function Copy-P149SingleFile {
    param([string]$SourceBase, [string]$StagingBase, [string]$RelativePath)
    $sourcePath = Join-Path $SourceBase $RelativePath
    $targetPath = Join-Path $StagingBase $RelativePath
    $parent = Split-Path -Parent $targetPath
    if (-not (Test-Path -LiteralPath $parent)) {
        [void][System.IO.Directory]::CreateDirectory($parent)
    }
    [System.IO.File]::Copy($sourcePath, $targetPath, $false)
}

$staging = ''
$createdStaging = $false
try {
    if ([string]::IsNullOrWhiteSpace($Root)) { throw 'New-P149Evidence: -Root is required' }
    if ([string]::IsNullOrWhiteSpace($Out)) { throw 'New-P149Evidence: -Out is required' }
    if (Test-P149HasDotDotComponent -Path $Root) { throw 'New-P149Evidence: refusing -Root containing a .. component' }
    if (Test-P149HasDotDotComponent -Path $Out) { throw 'New-P149Evidence: refusing -Out containing a .. component' }

    $repoRoot = Resolve-P149SafePath -Path ([System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))) -Label 'New-P149Evidence repo root'
    $rigDir = Resolve-P149SafePath -Path $PSScriptRoot -Label 'New-P149Evidence rig dir'

    $sourceFull = Resolve-P149SafePath -Path $Root -Label 'New-P149Evidence -Root'
    if (-not (Test-Path -LiteralPath $sourceFull -PathType Container)) {
        throw ('New-P149Evidence: -Root directory does not exist: ' + $sourceFull)
    }
    $targetFull = Resolve-P149SafePath -Path $Out -Label 'New-P149Evidence -Out'

    Assert-P149PathNotProtected -Path $sourceFull -Label 'New-P149Evidence -Root' -RepoRoot $repoRoot -RigDir $rigDir
    Assert-P149PathNotProtected -Path $targetFull -Label 'New-P149Evidence -Out' -RepoRoot $repoRoot -RigDir $rigDir
    if (Test-P149PathAncestorOrEqual -Ancestor $sourceFull -Path $targetFull) {
        throw 'New-P149Evidence: refusing a target equal to or inside the source'
    }
    if (Test-P149PathAncestorOrEqual -Ancestor $targetFull -Path $sourceFull) {
        throw 'New-P149Evidence: refusing a source equal to or inside the target'
    }
    if (Test-Path -LiteralPath $targetFull) {
        throw ('New-P149Evidence: refusing an existing target (no overwrite/replace/rollback): ' + $targetFull)
    }

    # Required top-level files and directories. matrix\run.log is mandatory and
    # is part of the fixed 159-file allow-list.
    foreach ($required in @('premise.json', 'journal.jsonl', 'payload\launch-identity.bin', 'payload\terminal-closure.bin', 'matrix\plan.json', 'matrix\cut.json', 'matrix\reconcile.json', 'matrix\verdict.json', 'matrix\run.log')) {
        Assert-P149SourceRegularLeaf -Path (Join-Path $sourceFull $required) -Label $required
    }
    Assert-P149SourceDirectory -Path (Join-Path $sourceFull 'payload') -Label 'payload'
    Assert-P149SourceDirectory -Path (Join-Path $sourceFull 'matrix') -Label 'matrix'
    $roundsPath = Join-Path $sourceFull 'rounds'
    Assert-P149SourceDirectory -Path $roundsPath -Label 'rounds'
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsPath -Force)
    if ($roundDirs.Count -ne 50) {
        throw ('New-P149Evidence: source rounds directory must contain exactly 50 round directories, got ' + $roundDirs.Count)
    }
    foreach ($roundDir in $roundDirs) {
        if (-not $roundDir.PSIsContainer) {
            throw ('New-P149Evidence: source rounds contains a non-directory entry: ' + $roundDir.Name)
        }
        if (($roundDir.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('New-P149Evidence: source rounds contains a reparse point: ' + $roundDir.FullName)
        }
        foreach ($fileName in @('round.json', 'marker.json', 'slot.bin')) {
            Assert-P149SourceRegularLeaf -Path (Join-Path $roundDir.FullName $fileName) -Label ('rounds\' + $roundDir.Name + '\' + $fileName)
        }
    }

    # Allow-listed source manifest (fixed 159 files): premise.json (1),
    # journal.jsonl (1), payload\*.bin (2), matrix\{plan,cut,reconcile,verdict}.json
    # plus matrix\run.log (5) and rounds\*\{round.json,marker.json,slot.bin} (150).
    # Every store directory is excluded by construction.
    $sourceMap = @{}
    foreach ($relative in @('premise.json', 'journal.jsonl', 'payload\launch-identity.bin', 'payload\terminal-closure.bin', 'matrix\plan.json', 'matrix\cut.json', 'matrix\reconcile.json', 'matrix\verdict.json', 'matrix\run.log')) {
        Add-P149FileToMap -Base $sourceFull -RelativePath $relative -Map $sourceMap
    }
    foreach ($roundDir in $roundDirs) {
        foreach ($fileName in @('round.json', 'marker.json', 'slot.bin')) {
            Add-P149FileToMap -Base $sourceFull -RelativePath ('rounds\' + $roundDir.Name + '\' + $fileName) -Map $sourceMap
        }
    }
    if ($sourceMap.Count -ne 159) {
        throw ('New-P149Evidence: source allow-list must contain exactly 159 files, got ' + $sourceMap.Count)
    }

    $targetParent = Split-Path -Parent $targetFull
    $targetLeaf = Split-Path -Leaf $targetFull
    if ([string]::IsNullOrEmpty($targetParent) -or [string]::IsNullOrEmpty($targetLeaf)) {
        throw ('New-P149Evidence: cannot derive the target parent for ' + $targetFull)
    }
    if (-not (Test-Path -LiteralPath $targetParent -PathType Container)) {
        [void][System.IO.Directory]::CreateDirectory($targetParent)
    }
    $stagingName = '.' + $targetLeaf + '.staging-' + $PID + '-' + [DateTime]::UtcNow.Ticks
    $staging = Join-Path $targetParent $stagingName
    if (Test-Path -LiteralPath $staging) {
        throw ('New-P149Evidence: staging directory unexpectedly exists: ' + $staging)
    }
    [void][System.IO.Directory]::CreateDirectory($staging)
    $createdStaging = $true

    foreach ($relative in ($sourceMap.Keys | Sort-Object)) {
        Copy-P149SingleFile -SourceBase $sourceFull -StagingBase $staging -RelativePath ([string]$relative)
    }

    # Staging hygiene: only the five expected top-level entries, no store
    # directories and no temporary entries anywhere inside the staging tree.
    $topEntries = @(Get-ChildItem -LiteralPath $staging -Force)
    foreach ($entry in $topEntries) {
        if ($entry.Name -ne 'premise.json' -and $entry.Name -ne 'journal.jsonl' -and $entry.Name -ne 'payload' -and $entry.Name -ne 'matrix' -and $entry.Name -ne 'rounds') {
            throw ('New-P149Evidence: staging contains an unexpected top-level entry: ' + $entry.Name)
        }
    }
    foreach ($entry in @(Get-ChildItem -LiteralPath $staging -Recurse -Force)) {
        if ($entry.Name -eq 'store') {
            throw ('New-P149Evidence: staging contains a forbidden store directory: ' + $entry.FullName)
        }
        if ($entry.Name.StartsWith('.') -or $entry.Name.EndsWith('.tmp')) {
            throw ('New-P149Evidence: staging contains a temporary entry: ' + $entry.FullName)
        }
        if (($entry.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('New-P149Evidence: staging contains a reparse point: ' + $entry.FullName)
        }
    }

    # Verify every copied file by size and SHA-256, and ensure nothing is
    # missing or extra in either direction.
    $stagedMap = @{}
    foreach ($relative in $sourceMap.Keys) {
        $stagedPath = Join-Path $staging ([string]$relative)
        if (-not (Test-Path -LiteralPath $stagedPath -PathType Leaf)) {
            throw ('New-P149Evidence: staged file is missing: ' + $relative)
        }
        $stagedMap[$relative] = Get-P149FileFingerprint -Path $stagedPath
    }
    $stagedActualCount = 0
    foreach ($entry in @(Get-ChildItem -LiteralPath $staging -Recurse -Force)) {
        if (-not $entry.PSIsContainer) { $stagedActualCount = $stagedActualCount + 1 }
    }
    if ($stagedActualCount -ne $sourceMap.Count) {
        throw ('New-P149Evidence: staged file count ' + $stagedActualCount + ' differs from source file count ' + $sourceMap.Count)
    }
    $totalBytes = [int64]0
    foreach ($relative in $sourceMap.Keys) {
        $expected = $sourceMap[$relative]
        $actual = $stagedMap[$relative]
        if ($actual.size -ne $expected.size) {
            throw ('New-P149Evidence: staged size mismatch for ' + $relative + ': ' + $actual.size + ' vs ' + $expected.size)
        }
        if ($actual.sha256 -ne $expected.sha256) {
            throw ('New-P149Evidence: staged sha256 mismatch for ' + $relative)
        }
        $totalBytes = $totalBytes + $actual.size
    }

    # Non-overwriting publish. Directory.Move fails when the target exists, so a
    # concurrently created target is never replaced or rolled back. High-frequency
    # file create/delete churn can make the directory move fail transiently on
    # Windows, so the publish step retries a bounded number of times. Before every
    # attempt the target existence is re-checked and a concurrently created target
    # is refused immediately.
    $publishAttempts = 10
    $publishDelayMs = 150
    $publishLastError = $null
    $published = $false
    for ($attempt = 1; $attempt -le $publishAttempts; $attempt++) {
        if (Test-Path -LiteralPath $targetFull) {
            throw ('New-P149Evidence: target appeared concurrently; refusing to overwrite: ' + $targetFull)
        }
        try {
            [System.IO.Directory]::Move($staging, $targetFull)
            $published = $true
            break
        } catch {
            $publishLastError = $_.Exception
        }
        if ($attempt -lt $publishAttempts) {
            Start-Sleep -Milliseconds $publishDelayMs
        }
    }
    if (-not $published) {
        throw $publishLastError
    }
    $createdStaging = $false
    Write-Output ('NEW-P149-EVIDENCE OK files=' + $sourceMap.Count + ' bytes=' + $totalBytes + ' out=' + $targetFull)
    exit 0
} catch {
    if ($createdStaging -and -not [string]::IsNullOrEmpty($staging)) {
        if (Test-Path -LiteralPath $staging) {
            Remove-Item -LiteralPath $staging -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    Write-Output ('NEW-P149-EVIDENCE FAIL: ' + $_.Exception.Message)
    exit 1
}
