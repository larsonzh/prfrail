# New-P139Evidence.ps1 - archives the raw P139 L/T C6 slot evidence directory into
# a new target directory with single-writer, no-overwrite semantics.
#
# The source must contain premise.json, journal.jsonl, matrix\verdict.json and
# rounds\ with 50 round directories. Copying happens into a staging directory in
# the target parent; every copied file is verified against the source by size and
# SHA-256 (both directions), and the staging tree must contain no store/
# directories and no temporary entries. The staging directory is then published
# to -Out with a non-overwriting move. -Out must NOT exist; the script never
# overwrites, replaces or rolls back an existing target, and it only removes its
# own staging directory on failure.
#
# PowerShell 5.1 and pwsh 7 compatible. Encoding: UTF-8 with BOM + LF.
# All comments and messages are English.

[CmdletBinding()]
param(
    [string]$Root = '',
    [string]$Out = ''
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

function Get-P139Sha256Hex {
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

function Get-P139FileFingerprint {
    param([string]$Path)
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    return [pscustomobject]@{
        size   = [int64]$bytes.Length
        sha256 = Get-P139Sha256Hex -Bytes $bytes
    }
}

function Add-P139FileToMap {
    param([string]$Base, [string]$RelativePath, $Map)
    $full = Join-Path $Base $RelativePath
    $Map[$RelativePath] = Get-P139FileFingerprint -Path $full
}

function Add-P139TreeToMap {
    param([string]$Base, [string]$RelativeDir, [bool]$SkipStore, $Map)
    $directory = Join-Path $Base $RelativeDir
    foreach ($item in @(Get-ChildItem -LiteralPath $directory -Force)) {
        if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('refusing a reparse point inside the evidence tree: ' + $item.FullName)
        }
        $relative = $RelativeDir + '\' + $item.Name
        if ($item.PSIsContainer) {
            if ($SkipStore -and $item.Name -eq 'store') { continue }
            Add-P139TreeToMap -Base $Base -RelativeDir $relative -SkipStore $SkipStore -Map $Map
            continue
        }
        $Map[$relative] = Get-P139FileFingerprint -Path $item.FullName
    }
}

function Copy-P139Tree {
    param([string]$Source, [string]$Destination, [bool]$SkipStore)
    if (-not (Test-Path -LiteralPath $Destination)) {
        [void][System.IO.Directory]::CreateDirectory($Destination)
    }
    foreach ($item in @(Get-ChildItem -LiteralPath $Source -Force)) {
        if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('refusing a reparse point during copy: ' + $item.FullName)
        }
        $target = Join-Path $Destination $item.Name
        if ($item.PSIsContainer) {
            if ($SkipStore -and $item.Name -eq 'store') { continue }
            Copy-P139Tree -Source $item.FullName -Destination $target -SkipStore $SkipStore
            continue
        }
        [System.IO.File]::Copy($item.FullName, $target, $false)
    }
}

function Assert-P139SourceRegularLeaf {
    param([string]$Path, [string]$Label)
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        throw ('New-P139Evidence: source is missing required file: ' + $Label)
    }
    $item = Get-Item -LiteralPath $Path -Force
    if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw ('New-P139Evidence: source required file is a reparse point: ' + $Path)
    }
}

function Assert-P139SourceDirectory {
    param([string]$Path, [string]$Label)
    if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
        throw ('New-P139Evidence: source is missing required directory: ' + $Label)
    }
    $item = Get-Item -LiteralPath $Path -Force
    if (($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw ('New-P139Evidence: source required directory is a reparse point: ' + $Path)
    }
}

function Assert-P139PathNotProtected {
    param([string]$Path, [string]$Label, [string]$RepoRoot, [string]$RigDir)
    if ($Path.Equals([System.IO.Path]::GetPathRoot($Path), [System.StringComparison]::OrdinalIgnoreCase)) {
        throw ($Label + ': refusing a drive root: ' + $Path)
    }
    if (Test-P139PathAncestorOrEqual -Ancestor $Path -Path $RepoRoot) {
        throw ($Label + ': refusing the repository root or an ancestor: ' + $Path)
    }
    if (Test-P139PathAncestorOrEqual -Ancestor $Path -Path $RigDir) {
        throw ($Label + ': refusing the rig directory or an ancestor: ' + $Path)
    }
}

$staging = ''
$createdStaging = $false
try {
    if ([string]::IsNullOrWhiteSpace($Root)) { throw 'New-P139Evidence: -Root is required' }
    if ([string]::IsNullOrWhiteSpace($Out)) { throw 'New-P139Evidence: -Out is required' }
    if (Test-P139HasDotDotComponent -Path $Root) { throw 'New-P139Evidence: refusing -Root containing a .. component' }
    if (Test-P139HasDotDotComponent -Path $Out) { throw 'New-P139Evidence: refusing -Out containing a .. component' }

    $repoRoot = Resolve-P139SafePath -Path ([System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))) -Label 'New-P139Evidence repo root'
    $rigDir = Resolve-P139SafePath -Path $PSScriptRoot -Label 'New-P139Evidence rig dir'

    $sourceFull = Resolve-P139SafePath -Path $Root -Label 'New-P139Evidence -Root'
    if (-not (Test-Path -LiteralPath $sourceFull -PathType Container)) {
        throw ('New-P139Evidence: -Root directory does not exist: ' + $sourceFull)
    }
    $targetFull = Resolve-P139SafePath -Path $Out -Label 'New-P139Evidence -Out'

    Assert-P139PathNotProtected -Path $sourceFull -Label 'New-P139Evidence -Root' -RepoRoot $repoRoot -RigDir $rigDir
    Assert-P139PathNotProtected -Path $targetFull -Label 'New-P139Evidence -Out' -RepoRoot $repoRoot -RigDir $rigDir
    if (Test-P139PathAncestorOrEqual -Ancestor $sourceFull -Path $targetFull) {
        throw 'New-P139Evidence: refusing a target equal to or inside the source'
    }
    if (Test-P139PathAncestorOrEqual -Ancestor $targetFull -Path $sourceFull) {
        throw 'New-P139Evidence: refusing a source equal to or inside the target'
    }
    if (Test-Path -LiteralPath $targetFull) {
        throw ('New-P139Evidence: refusing an existing target (no overwrite/replace/rollback): ' + $targetFull)
    }

    foreach ($required in @('premise.json', 'journal.jsonl', 'matrix\verdict.json')) {
        Assert-P139SourceRegularLeaf -Path (Join-Path $sourceFull $required) -Label $required
    }
    $matrixPath = Join-Path $sourceFull 'matrix'
    Assert-P139SourceDirectory -Path $matrixPath -Label 'matrix'
    $roundsPath = Join-Path $sourceFull 'rounds'
    Assert-P139SourceDirectory -Path $roundsPath -Label 'rounds'
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsPath -Force)
    if ($roundDirs.Count -ne 50) {
        throw ('New-P139Evidence: source rounds directory must contain exactly 50 round directories, got ' + $roundDirs.Count)
    }
    foreach ($roundDir in $roundDirs) {
        if (-not $roundDir.PSIsContainer) {
            throw ('New-P139Evidence: source rounds contains a non-directory entry: ' + $roundDir.Name)
        }
        if (($roundDir.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('New-P139Evidence: source rounds contains a reparse point: ' + $roundDir.FullName)
        }
        foreach ($fileName in @('round.json', 'marker.json', 'slot.bin')) {
            if (-not (Test-Path -LiteralPath (Join-Path $roundDir.FullName $fileName) -PathType Leaf)) {
                throw ('New-P139Evidence: source round ' + $roundDir.Name + ' is missing ' + $fileName)
            }
        }
    }

    # Source manifest: premise.json, journal.jsonl, matrix/ and rounds/ excluding
    # every store/ directory.
    $sourceMap = @{}
    Add-P139FileToMap -Base $sourceFull -RelativePath 'premise.json' -Map $sourceMap
    Add-P139FileToMap -Base $sourceFull -RelativePath 'journal.jsonl' -Map $sourceMap
    Add-P139TreeToMap -Base $sourceFull -RelativeDir 'matrix' -SkipStore $false -Map $sourceMap
    Add-P139TreeToMap -Base $sourceFull -RelativeDir 'rounds' -SkipStore $true -Map $sourceMap

    $targetParent = Split-Path -Parent $targetFull
    $targetLeaf = Split-Path -Leaf $targetFull
    if ([string]::IsNullOrEmpty($targetParent) -or [string]::IsNullOrEmpty($targetLeaf)) {
        throw ('New-P139Evidence: cannot derive the target parent for ' + $targetFull)
    }
    if (-not (Test-Path -LiteralPath $targetParent -PathType Container)) {
        [void][System.IO.Directory]::CreateDirectory($targetParent)
    }
    $stagingName = '.' + $targetLeaf + '.staging-' + $PID + '-' + [DateTime]::UtcNow.Ticks
    $staging = Join-Path $targetParent $stagingName
    if (Test-Path -LiteralPath $staging) {
        throw ('New-P139Evidence: staging directory unexpectedly exists: ' + $staging)
    }
    [void][System.IO.Directory]::CreateDirectory($staging)
    $createdStaging = $true

    Copy-Item -LiteralPath (Join-Path $sourceFull 'premise.json') -Destination (Join-Path $staging 'premise.json')
    Copy-Item -LiteralPath (Join-Path $sourceFull 'journal.jsonl') -Destination (Join-Path $staging 'journal.jsonl')
    Copy-P139Tree -Source (Join-Path $sourceFull 'matrix') -Destination (Join-Path $staging 'matrix') -SkipStore $false
    Copy-P139Tree -Source (Join-Path $sourceFull 'rounds') -Destination (Join-Path $staging 'rounds') -SkipStore $true

    # Staging hygiene: only the four expected top-level entries, no store
    # directories and no temporary entries anywhere inside the staging tree.
    $topEntries = @(Get-ChildItem -LiteralPath $staging -Force)
    foreach ($entry in $topEntries) {
        if ($entry.Name -ne 'premise.json' -and $entry.Name -ne 'journal.jsonl' -and $entry.Name -ne 'matrix' -and $entry.Name -ne 'rounds') {
            throw ('New-P139Evidence: staging contains an unexpected top-level entry: ' + $entry.Name)
        }
    }
    foreach ($entry in @(Get-ChildItem -LiteralPath $staging -Recurse -Force)) {
        if ($entry.Name -eq 'store') {
            throw ('New-P139Evidence: staging contains a forbidden store directory: ' + $entry.FullName)
        }
        if ($entry.Name.StartsWith('.') -or $entry.Name.EndsWith('.tmp')) {
            throw ('New-P139Evidence: staging contains a temporary entry: ' + $entry.FullName)
        }
        if (($entry.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('New-P139Evidence: staging contains a reparse point: ' + $entry.FullName)
        }
    }

    # Verify every copied file by size and SHA-256, and ensure nothing is missing
    # or extra in either direction.
    $stagedMap = @{}
    Add-P139FileToMap -Base $staging -RelativePath 'premise.json' -Map $stagedMap
    Add-P139FileToMap -Base $staging -RelativePath 'journal.jsonl' -Map $stagedMap
    Add-P139TreeToMap -Base $staging -RelativeDir 'matrix' -SkipStore $false -Map $stagedMap
    Add-P139TreeToMap -Base $staging -RelativeDir 'rounds' -SkipStore $true -Map $stagedMap

    if ($stagedMap.Count -ne $sourceMap.Count) {
        throw ('New-P139Evidence: staged file count ' + $stagedMap.Count + ' differs from source file count ' + $sourceMap.Count)
    }
    $totalBytes = [int64]0
    foreach ($relative in $sourceMap.Keys) {
        if (-not $stagedMap.ContainsKey($relative)) {
            throw ('New-P139Evidence: staged file is missing: ' + $relative)
        }
        $expected = $sourceMap[$relative]
        $actual = $stagedMap[$relative]
        if ($actual.size -ne $expected.size) {
            throw ('New-P139Evidence: staged size mismatch for ' + $relative + ': ' + $actual.size + ' vs ' + $expected.size)
        }
        if ($actual.sha256 -ne $expected.sha256) {
            throw ('New-P139Evidence: staged sha256 mismatch for ' + $relative)
        }
        $totalBytes = $totalBytes + $actual.size
    }
    foreach ($relative in $stagedMap.Keys) {
        if (-not $sourceMap.ContainsKey($relative)) {
            throw ('New-P139Evidence: staged tree contains an unexpected file: ' + $relative)
        }
    }

    # Non-overwriting publish. Directory.Move fails when the target exists, so a
    # concurrently created target is never replaced or rolled back.
    if (Test-Path -LiteralPath $targetFull) {
        throw ('New-P139Evidence: target appeared concurrently; refusing to overwrite: ' + $targetFull)
    }
    [System.IO.Directory]::Move($staging, $targetFull)
    $createdStaging = $false
    Write-Output ('NEW-P139-EVIDENCE OK files=' + $sourceMap.Count + ' bytes=' + $totalBytes + ' out=' + $targetFull)
    exit 0
} catch {
    if ($createdStaging -and -not [string]::IsNullOrEmpty($staging)) {
        if (Test-Path -LiteralPath $staging) {
            Remove-Item -LiteralPath $staging -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    Write-Output ('NEW-P139-EVIDENCE FAIL: ' + $_.Exception.Message)
    exit 1
}
