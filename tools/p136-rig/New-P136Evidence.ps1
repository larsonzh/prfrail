# New-P136Evidence.ps1 - assembles the P136 evidence bundle.
#
# Copies premise.json, rounds/, journal.jsonl, matrix/ and verifier/ from -Root
# into -Out. The source is never modified and is never deleted.
#
# Safety rules (P134 fix round 4 + fix round 5 + fix round 6 + fix round 7 + fix round 8):
#   - source and target real paths are resolved before any change; equal paths,
#     ancestor/descendant containment in either direction, aliases (including
#     8.3 short names, subst drives and junctions) and reparse points
#     (symlink/junction) anywhere in either path are refused. Directory identity
#     is compared by volume serial + file index through Win32 handles and by the
#     canonical final path returned by GetFinalPathNameByHandleW;
#   - every source item must exist before any target change starts;
#   - the copy is assembled in a temporary staging directory in the same parent
#     and verified item by item against the source;
#   - there is no replace or overwrite mode. ANY pre-existing -Out is rejected
#     before anything changes (including an empty directory); the final publish
#     is non-overwriting and fails if the target exists at any point. No rename,
#     rollback or delete operation is performed on an existing target;
#   - single-writer discipline: this script never deletes or replaces a target.
#     To update an existing evidence archive the operator must explicitly delete
#     or rename the old directory first (after confirming no reader or writer is
#     active), then rerun this script into the now-clean -Out;
#   - any extra positional argument or switch parameter (including -Replace) is
#     rejected before anything else runs.
#
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$Root = '',
    [string]$Out = ''
)

$unexpectedArguments = @()
if ($null -ne $args) { $unexpectedArguments += @($args) }
if ($null -ne $MyInvocation.UnboundArguments) {
    foreach ($unboundArgument in $MyInvocation.UnboundArguments) {
        if ($unexpectedArguments -notcontains $unboundArgument) { $unexpectedArguments += $unboundArgument }
    }
}
if ($unexpectedArguments.Count -gt 0) {
    throw ('New-P136Evidence: unexpected arguments or switch parameters are not accepted: ' + (($unexpectedArguments | ForEach-Object { [string]$_ }) -join ' '))
}

$ErrorActionPreference = 'Stop'

if ($null -eq ('P136PathIdentity' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;

public sealed class P136PathIdentityInfo
{
    public uint VolumeSerial;
    public uint FileIndexHigh;
    public uint FileIndexLow;
    public long CreationTime;
    public string FinalPath;
}

public static class P136PathIdentity
{
    internal const uint FILE_READ_ATTRIBUTES = 0x80;
    internal const uint FILE_SHARE_READ = 0x1;
    internal const uint FILE_SHARE_WRITE = 0x2;
    internal const uint FILE_SHARE_DELETE = 0x4;
    internal const uint OPEN_EXISTING = 3;
    internal const uint FILE_FLAG_BACKUP_SEMANTICS = 0x02000000;
    internal const uint VOLUME_NAME_DOS = 0x0;

    [StructLayout(LayoutKind.Sequential)]
    private struct BY_HANDLE_FILE_INFORMATION
    {
        public uint FileAttributes;
        public System.Runtime.InteropServices.ComTypes.FILETIME CreationTime;
        public System.Runtime.InteropServices.ComTypes.FILETIME LastAccessTime;
        public System.Runtime.InteropServices.ComTypes.FILETIME LastWriteTime;
        public uint VolumeSerialNumber;
        public uint FileSizeHigh;
        public uint FileSizeLow;
        public uint NumberOfLinks;
        public uint FileIndexHigh;
        public uint FileIndexLow;
    }

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    internal static extern IntPtr CreateFileW(string lpFileName, uint dwDesiredAccess, uint dwShareMode, IntPtr lpSecurityAttributes, uint dwCreationDisposition, uint dwFlagsAndAttributes, IntPtr hTemplateFile);

    [DllImport("kernel32.dll", SetLastError = true)]
    private static extern bool GetFileInformationByHandle(IntPtr hFile, out BY_HANDLE_FILE_INFORMATION lpFileInformation);

    [DllImport("kernel32.dll", SetLastError = true)]
    internal static extern bool CloseHandle(IntPtr hObject);

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    private static extern uint GetFinalPathNameByHandleW(IntPtr hFile, StringBuilder lpszFilePath, uint cchFilePath, uint dwFlags);

    internal static P136PathIdentityInfo ReadIdentity(IntPtr handle, string path)
    {
        BY_HANDLE_FILE_INFORMATION native;
        if (!GetFileInformationByHandle(handle, out native))
        {
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "GetFileInformationByHandle failed for " + path);
        }
        P136PathIdentityInfo info = new P136PathIdentityInfo();
        info.VolumeSerial = native.VolumeSerialNumber;
        info.FileIndexHigh = native.FileIndexHigh;
        info.FileIndexLow = native.FileIndexLow;
        info.CreationTime = (((long)native.CreationTime.dwHighDateTime) << 32) | (long)(uint)native.CreationTime.dwLowDateTime;
        return info;
    }

    internal static string ReadFinalPath(IntPtr handle, string path)
    {
        StringBuilder builder = new StringBuilder(1024);
        uint length = GetFinalPathNameByHandleW(handle, builder, (uint)builder.Capacity, VOLUME_NAME_DOS);
        if (length == 0)
        {
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "GetFinalPathNameByHandleW failed for " + path);
        }
        if (length >= builder.Capacity)
        {
            builder = new StringBuilder((int)length + 1);
            length = GetFinalPathNameByHandleW(handle, builder, (uint)builder.Capacity, VOLUME_NAME_DOS);
            if (length == 0 || length >= builder.Capacity)
            {
                throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "GetFinalPathNameByHandleW failed for " + path);
            }
        }
        string finalPath = builder.ToString();
        if (finalPath.StartsWith(@"\\?\UNC\", StringComparison.OrdinalIgnoreCase))
        {
            finalPath = @"\\" + finalPath.Substring(8);
        }
        else if (finalPath.StartsWith(@"\\?\", StringComparison.Ordinal))
        {
            finalPath = finalPath.Substring(4);
        }
        return finalPath;
    }

    public static P136PathIdentityInfo Open(string path)
    {
        IntPtr handle = CreateFileW(path, FILE_READ_ATTRIBUTES, FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE, IntPtr.Zero, OPEN_EXISTING, FILE_FLAG_BACKUP_SEMANTICS, IntPtr.Zero);
        if (handle == new IntPtr(-1))
        {
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "CreateFileW failed for " + path);
        }
        try
        {
            P136PathIdentityInfo info = ReadIdentity(handle, path);
            info.FinalPath = ReadFinalPath(handle, path);
            return info;
        }
        finally
        {
            CloseHandle(handle);
        }
    }

    public static string ResolveFinalPath(string path)
    {
        string full = Path.GetFullPath(path);
        string probe = full;
        string suffix = "";
        while (true)
        {
            if (File.Exists(probe) || Directory.Exists(probe))
            {
                P136PathIdentityInfo info = Open(probe);
                if (suffix.Length == 0)
                {
                    return info.FinalPath;
                }
                return Path.Combine(info.FinalPath, suffix);
            }
            string parent = Path.GetDirectoryName(probe);
            if (string.IsNullOrEmpty(parent) || parent == probe)
            {
                break;
            }
            string leaf = Path.GetFileName(probe);
            if (suffix.Length == 0)
            {
                suffix = leaf;
            }
            else
            {
                suffix = Path.Combine(leaf, suffix);
            }
            probe = parent;
        }
        return full;
    }

    public static bool SameIdentity(P136PathIdentityInfo left, P136PathIdentityInfo right)
    {
        if (left == null || right == null) { return false; }
        return left.VolumeSerial == right.VolumeSerial && left.FileIndexHigh == right.FileIndexHigh && left.FileIndexLow == right.FileIndexLow;
    }
}
'@
}

function Get-P136CanonicalPath {
    param([Parameter(Mandatory = $true)][string]$Path)
    try {
        return [P136PathIdentity]::ResolveFinalPath($Path)
    } catch {
        return [System.IO.Path]::GetFullPath($Path)
    }
}

function Get-P136PathIdentityInfo {
    param([Parameter(Mandatory = $true)][string]$Path)
    return [P136PathIdentity]::Open($Path)
}

function Test-P136SamePathIdentity {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    return [P136PathIdentity]::SameIdentity($Left, $Right)
}

function Test-P136AncestorIdentity {
    param($AncestorInfo, [Parameter(Mandatory = $true)][string]$Path)
    if ($null -eq $AncestorInfo) { return $false }
    $current = [System.IO.Path]::GetFullPath($Path)
    while (-not [string]::IsNullOrEmpty($current)) {
        if (Test-Path -LiteralPath $current) {
            try {
                $info = Get-P136PathIdentityInfo -Path $current
                if (Test-P136SamePathIdentity -Left $AncestorInfo -Right $info) { return $true }
            } catch {
            }
        }
        $root = [System.IO.Path]::GetPathRoot($current)
        if ($current.Length -le $root.Length) { break }
        $parent = Split-Path -Parent $current
        if ([string]::IsNullOrEmpty($parent) -or $parent -eq $current) { break }
        $current = $parent
    }
    return $false
}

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

function Get-P136FileSha256 {
    param([Parameter(Mandatory = $true)][string]$Path)
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        $stream = [System.IO.File]::OpenRead($Path)
        try { $digest = $sha.ComputeHash($stream) } finally { $stream.Dispose() }
    } finally {
        $sha.Dispose()
    }
    return ([System.BitConverter]::ToString($digest)).Replace('-', '').ToLowerInvariant()
}

function Get-P136TreeManifest {
    param([Parameter(Mandatory = $true)][string]$Path)
    $lines = New-Object System.Collections.Generic.List[string]
    $item = Get-Item -LiteralPath $Path -Force
    if ($item.PSIsContainer) {
        $base = $item.FullName.TrimEnd([System.IO.Path]::DirectorySeparatorChar, [System.IO.Path]::AltDirectorySeparatorChar)
        $children = @(Get-ChildItem -LiteralPath $item.FullName -Recurse -Force | Sort-Object FullName)
        foreach ($child in $children) {
            $relative = $child.FullName.Substring($base.Length).TrimStart([System.IO.Path]::DirectorySeparatorChar, [System.IO.Path]::AltDirectorySeparatorChar)
            $relative = $relative.Replace([System.IO.Path]::DirectorySeparatorChar, '/')
            if ($child.PSIsContainer) {
                $lines.Add('D|' + $relative)
            } else {
                $lines.Add('F|' + $relative + '|' + $child.Length + '|' + (Get-P136FileSha256 -Path $child.FullName))
            }
        }
    } else {
        $lines.Add('F|' + $item.Name + '|' + $item.Length + '|' + (Get-P136FileSha256 -Path $item.FullName))
    }
    return ($lines.ToArray() -join "`n")
}

function Test-P136TreeReparseFree {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Read-only recursive scan: every descendant entry of the source tree is checked for a reparse point without following links.')]
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    # Every descendant (file or directory) must be free of reparse points.
    # Get-ChildItem -Recurse does not follow directory junctions or symlinks,
    # so a link itself appears as one entry and is refused by its attributes.
    $descendants = @(Get-ChildItem -LiteralPath $Path -Recurse -Force -ErrorAction SilentlyContinue)
    foreach ($descendant in $descendants) {
        if (($descendant.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ($Label + ': refusing a reparse point inside the source tree: ' + $descendant.FullName)
        }
    }
}

function Move-P136StagingIntoPlace {
    param(
        [Parameter(Mandatory = $true)][string]$Staging,
        [Parameter(Mandatory = $true)][string]$Out,
        [int]$Attempts = 20,
        [int]$DelayMs = 250
    )
    # A directory rename can fail transiently with access denied while a
    # watcher/indexer holds a handle to a freshly copied child. Retry briefly,
    # but never overwrite: if the target exists at any retry boundary, fail.
    $lastError = $null
    for ($attempt = 1; $attempt -le $Attempts; $attempt++) {
        try {
            [System.IO.Directory]::Move($Staging, $Out)
            return
        } catch {
            $lastError = $_
            if (Test-Path -LiteralPath $Out) { throw }
            if ($attempt -lt $Attempts) { Start-Sleep -Milliseconds $DelayMs }
        }
    }
    throw $lastError
}

$repoRoot = Resolve-P136SafePath -Path (Join-Path $PSScriptRoot '..\..') -Label 'New-P136Evidence repo root'
if ([string]::IsNullOrEmpty($Root)) {
    $Root = Join-Path $repoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\05-evidence-raw'
}
if ([string]::IsNullOrEmpty($Out)) {
    $Out = Join-Path $repoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\06-evidence-bundle'
}
$Root = Resolve-P136SafePath -Path $Root -Label 'New-P136Evidence -Root'
$Out = Resolve-P136SafePath -Path $Out -Label 'New-P136Evidence -Out'
$rigFull = Resolve-P136SafePath -Path $PSScriptRoot -Label 'New-P136Evidence rig'

if (-not (Test-Path -LiteralPath $Root)) {
    throw ('New-P136Evidence: source root missing: ' + $Root)
}
$rootItem = Get-Item -LiteralPath $Root -Force
if (-not $rootItem.PSIsContainer) {
    throw ('New-P136Evidence: source root is not a directory: ' + $Root)
}

$rootCanonical = Get-P136CanonicalPath -Path $Root
$outCanonical = Get-P136CanonicalPath -Path $Out
$repoCanonical = Get-P136CanonicalPath -Path $repoRoot
$rigCanonical = Get-P136CanonicalPath -Path $rigFull
$rootIdentity = Get-P136PathIdentityInfo -Path $Root
$outExistedAtStart = Test-Path -LiteralPath $Out
$outIdentity = $null
if ($outExistedAtStart) { $outIdentity = Get-P136PathIdentityInfo -Path $Out }

$overlap = $false
if ($outExistedAtStart -and (Test-P136SamePathIdentity -Left $rootIdentity -Right $outIdentity)) { $overlap = $true }
if (Test-P136PathAncestorOrEqual -Ancestor $rootCanonical -Path $outCanonical) { $overlap = $true }
if (Test-P136PathAncestorOrEqual -Ancestor $outCanonical -Path $rootCanonical) { $overlap = $true }
if (Test-P136AncestorIdentity -AncestorInfo $rootIdentity -Path $Out) { $overlap = $true }
if (Test-P136AncestorIdentity -AncestorInfo $outIdentity -Path $Root) { $overlap = $true }
if ($overlap) {
    throw 'New-P136Evidence: -Root and -Out must not be equal, an ancestor of each other, or contain one another'
}
if ((Test-P136PathAncestorOrEqual -Ancestor $Out -Path $repoRoot) -or (Test-P136PathAncestorOrEqual -Ancestor $outCanonical -Path $repoCanonical)) {
    throw 'New-P136Evidence: refusing to use the repository root or an ancestor as -Out'
}
if ((Test-P136PathAncestorOrEqual -Ancestor $Out -Path $rigFull) -or (Test-P136PathAncestorOrEqual -Ancestor $outCanonical -Path $rigCanonical)) {
    throw 'New-P136Evidence: refusing to use the rig directory or an ancestor as -Out'
}
if ($Out.Equals([System.IO.Path]::GetPathRoot($Out), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'New-P136Evidence: refusing to use a drive root as -Out'
}
if ($outCanonical.Equals([System.IO.Path]::GetPathRoot($outCanonical), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'New-P136Evidence: refusing to use a drive root as -Out'
}

$items = @('rounds', 'journal.jsonl', 'matrix', 'premise.json', 'verifier')
foreach ($item in $items) {
    $source = Join-Path $Root $item
    [void](Resolve-P136SafePath -Path $source -Label ('New-P136Evidence source item ' + $item))
    if (-not (Test-Path -LiteralPath $source)) {
        throw ('New-P136Evidence: required source item missing: ' + $item)
    }
}
# H1 archive-completeness gate: a matrix whose verifier evidence records a
# failure, a blocked run or an incomplete round set must never be published
# as a normal archive. The exit file must record a successful run, the round
# set must be complete (10 cells x rounds per cell) and the verdict must
# exist.
$verifierExitCheckPath = Join-Path $Root 'verifier\invoke-matrix.exit.txt'
if (-not (Test-Path -LiteralPath $verifierExitCheckPath -PathType Leaf)) {
    throw 'New-P136Evidence: verifier/invoke-matrix.exit.txt is missing; a matrix without complete verifier evidence must not be archived'
}
$verifierExitCheckText = [System.IO.File]::ReadAllText($verifierExitCheckPath, [System.Text.Encoding]::UTF8)
$verifierExitCheckFirst = ($verifierExitCheckText -split "`r?`n")[0].Trim()
$verifierExitCheckMatch = [regex]::Match($verifierExitCheckFirst, '^exitCode=0 rounds=([0-9]+) out=.+')
if (-not $verifierExitCheckMatch.Success) {
    throw 'New-P136Evidence: verifier/invoke-matrix.exit.txt must start with exitCode=0 rounds=<n> out=<dir>; a failed or blocked matrix must not be archived'
}
$verifierExitCheckRounds = [int64]0
if (-not [int64]::TryParse($verifierExitCheckMatch.Groups[1].Value, [ref]$verifierExitCheckRounds) -or $verifierExitCheckRounds -lt 5) {
    throw 'New-P136Evidence: verifier/invoke-matrix.exit.txt rounds must be an integer >= 5'
}
$verifierRoundDirs = @(Get-ChildItem -LiteralPath (Join-Path $Root 'rounds') -Directory -Force -ErrorAction SilentlyContinue)
$verifierExpectedRounds = 10 * $verifierExitCheckRounds
if ($verifierRoundDirs.Count -ne $verifierExpectedRounds) {
    throw ('New-P136Evidence: incomplete round set: found ' + $verifierRoundDirs.Count + ' round directories, want ' + $verifierExpectedRounds + ' (10 cells x ' + $verifierExitCheckRounds + ' rounds per cell); a blocked matrix must not be archived')
}
if (-not (Test-Path -LiteralPath (Join-Path $Root 'matrix\verdict.json') -PathType Leaf)) {
    throw 'New-P136Evidence: matrix/verdict.json is missing; a matrix without a verdict must not be archived'
}
# H1 r4 per-round 1:1 completeness: every round directory must hold a
# non-empty round.json whose roundId matches the directory name, and a
# non-empty marker named by round.json markerFile whose round field matches
# the directory name. A missing or empty record or marker fails closed
# before anything is copied.
foreach ($verifierRoundDir in $verifierRoundDirs) {
    $roundRecordPath = Join-Path $verifierRoundDir.FullName 'round.json'
    if (-not (Test-Path -LiteralPath $roundRecordPath -PathType Leaf)) {
        throw ('New-P136Evidence: round directory ' + $verifierRoundDir.Name + ' is missing round.json; a round without its record must not be archived')
    }
    $roundRecordBytes = [System.IO.File]::ReadAllBytes($roundRecordPath)
    if ($roundRecordBytes.Length -le 0) {
        throw ('New-P136Evidence: round record is empty: ' + $roundRecordPath)
    }
    try {
        $roundRecordDoc = ([System.IO.File]::ReadAllText($roundRecordPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json)
        if ($null -eq $roundRecordDoc) { throw 'round.json parses to null' }
        $roundRecordIdProperty = $roundRecordDoc.PSObject.Properties['roundId']
        if ($null -eq $roundRecordIdProperty -or [string]::IsNullOrWhiteSpace([string]$roundRecordIdProperty.Value)) {
            throw 'roundId is missing or empty'
        }
        if ([string]$roundRecordIdProperty.Value -ne $verifierRoundDir.Name) {
            throw ('roundId ' + [string]$roundRecordIdProperty.Value + ' does not match directory ' + $verifierRoundDir.Name)
        }
        $markerNameProperty = $roundRecordDoc.PSObject.Properties['markerFile']
        if ($null -eq $markerNameProperty -or [string]::IsNullOrWhiteSpace([string]$markerNameProperty.Value)) {
            throw 'markerFile is missing or empty'
        }
        if ([System.IO.Path]::GetFileName([string]$markerNameProperty.Value) -ne [string]$markerNameProperty.Value) {
            throw ('markerFile must be a plain file name inside the round directory: ' + [string]$markerNameProperty.Value)
        }
        $markerPath = Join-Path $verifierRoundDir.FullName ([string]$markerNameProperty.Value)
        if (-not (Test-Path -LiteralPath $markerPath -PathType Leaf)) {
            throw ('round directory ' + $verifierRoundDir.Name + ' is missing its marker ' + [string]$markerNameProperty.Value + '; a round without a marker must not be archived')
        }
        $markerBytes = [System.IO.File]::ReadAllBytes($markerPath)
        if ($markerBytes.Length -le 0) {
            throw ('round directory ' + $verifierRoundDir.Name + ' marker is empty: ' + $markerPath)
        }
        $markerDoc = ([System.IO.File]::ReadAllText($markerPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json)
        if ($null -eq $markerDoc) { throw 'marker parses to null' }
        $markerRoundProperty = $markerDoc.PSObject.Properties['round']
        if ($null -eq $markerRoundProperty -or [string]$markerRoundProperty.Value -ne $verifierRoundDir.Name) {
            throw ('marker round field does not match directory ' + $verifierRoundDir.Name)
        }
    } catch {
        throw ('New-P136Evidence: round directory ' + $verifierRoundDir.Name + ' is incomplete: ' + $_.Exception.Message)
    }
}
# The verdict must be non-empty and carry a non-empty verdict field; an empty
# verdict fails closed before anything is copied.
$verdictJsonPath = Join-Path $Root 'matrix\verdict.json'
$verdictJsonBytes = [System.IO.File]::ReadAllBytes($verdictJsonPath)
if ($verdictJsonBytes.Length -le 0) {
    throw 'New-P136Evidence: matrix/verdict.json is empty; an empty verdict must not be archived'
}
try {
    $verdictJsonDoc = ([System.IO.File]::ReadAllText($verdictJsonPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json)
    if ($null -eq $verdictJsonDoc) { throw 'verdict.json parses to null' }
    $verdictFieldProperty = $verdictJsonDoc.PSObject.Properties['verdict']
    if ($null -eq $verdictFieldProperty -or [string]::IsNullOrWhiteSpace([string]$verdictFieldProperty.Value)) {
        throw 'verdict field is missing or empty'
    }
} catch {
    throw ('New-P136Evidence: matrix/verdict.json must carry a non-empty verdict: ' + $_.Exception.Message)
}
# Every descendant of the source tree must be free of reparse points before
# anything is copied (the recursive copy and the manifest must never read
# through a link).
Test-P136TreeReparseFree -Path $Root -Label 'New-P136Evidence -Root tree'

if ($outExistedAtStart) {
    $outItem = Get-Item -LiteralPath $Out -Force
    if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'New-P136Evidence: refusing a reparse point as -Out'
    }
    if (-not $outItem.PSIsContainer) {
        throw 'New-P136Evidence: -Out exists and is not a directory'
    }
    throw 'New-P136Evidence: -Out already exists; refusing to archive into a pre-existing target (delete or rename it explicitly after confirming no reader or writer is active, then rerun with a clean -Out; single-writer discipline)'
}

$parent = Split-Path -Parent $Out
$leaf = Split-Path -Leaf $Out
if (-not (Test-Path -LiteralPath $parent)) {
    [void](New-Item -ItemType Directory -Path $parent -Force)
}
$staging = Join-Path $parent ('.' + $leaf + '.p136-staging-' + [guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Path $staging -Force)

try {
    foreach ($item in $items) {
        $source = Join-Path $Root $item
        $target = Join-Path $staging $item
        Copy-Item -LiteralPath $source -Destination $target -Recurse -Force
        if (-not (Test-Path -LiteralPath $target)) {
            throw ('New-P136Evidence: copy failed for ' + $item)
        }
        $sourceManifest = Get-P136TreeManifest -Path $source
        $targetManifest = Get-P136TreeManifest -Path $target
        if ($sourceManifest -ne $targetManifest) {
            throw ('New-P136Evidence: copy verification failed for ' + $item)
        }
    }

    try {
        Move-P136StagingIntoPlace -Staging $staging -Out $Out
    } catch {
        if (Test-Path -LiteralPath $Out) {
            throw 'New-P136Evidence: -Out exists at publish time; refusing to overwrite'
        }
        throw
    }
} catch {
    if (Test-Path -LiteralPath $staging) {
        Remove-Item -LiteralPath $staging -Recurse -Force -ErrorAction SilentlyContinue
    }
    throw
}

$files = @(Get-ChildItem -LiteralPath $Out -Recurse -File -Force)
Write-Output ('NEW-P136-EVIDENCE root=' + $Root + ' out=' + $Out + ' files=' + $files.Count)
exit 0
