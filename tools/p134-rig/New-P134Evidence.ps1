# New-P134Evidence.ps1 - assembles the P134 evidence bundle.
#
# Copies premise.json, rounds/, journal.jsonl, matrix/ and verifier/ from -Root
# into -Out. The source is never modified and is never deleted.
#
# Safety rules (P134 fix round 4 + fix round 5 + fix round 6 + fix round 7):
#   - source and target real paths are resolved before any change; equal paths,
#     ancestor/descendant containment in either direction, aliases (including
#     8.3 short names, subst drives and junctions) and reparse points
#     (symlink/junction) anywhere in either path are refused. Directory identity
#     is compared by volume serial + file index through Win32 handles and by the
#     canonical final path returned by GetFinalPathNameByHandleW;
#   - every source item must exist before any target change starts;
#   - the copy is assembled in a temporary staging directory in the same parent
#     and verified item by item against the source;
#   - P134 fix round 7 (Critical/High surface removal): there is no replace or
#     overwrite mode. ANY pre-existing -Out is rejected before anything changes
#     (including an empty directory and the recognized P134 evidence directory);
#     the final publish is non-overwriting and fails if the target exists at any
#     point (pre-existing or appearing concurrently), leaving the target and
#     source untouched. No rename, rollback or delete operation is performed on
#     an existing target;
#   - single-writer discipline: this script never deletes or replaces a target.
#     To update an existing evidence archive the operator must explicitly delete
#     or rename the old directory first (after confirming no reader or writer is
#     active), then rerun this script into the now-clean -Out;
#
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$Root = '',
    [string]$Out = ''
)

# P134 fix round 8 (M1): reject any extra positional argument or switch
# parameter before anything else runs. The only accepted parameters are -Root
# and -Out; an old -Replace (or any other switch) must fail fast instead of
# being silently ignored by parameter binding, so a caller can never believe an
# archive was produced under the removed replace semantics.
$unexpectedArguments = @()
if ($null -ne $args) { $unexpectedArguments += @($args) }
if ($null -ne $MyInvocation.UnboundArguments) {
    foreach ($unboundArgument in $MyInvocation.UnboundArguments) {
        if ($unexpectedArguments -notcontains $unboundArgument) { $unexpectedArguments += $unboundArgument }
    }
}
if ($unexpectedArguments.Count -gt 0) {
    throw ('New-P134Evidence: unexpected arguments or switch parameters are not accepted: ' + (($unexpectedArguments | ForEach-Object { [string]$_ }) -join ' '))
}

$ErrorActionPreference = 'Stop'

# P134 fix round 5 (Critical): identity-based directory comparison. Uses only
# kernel32 through P/Invoke and works in both Windows PowerShell 5.1 and pwsh 7.
if ($null -eq ('P134PathIdentity' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;

public sealed class P134PathIdentityInfo
{
    public uint VolumeSerial;
    public uint FileIndexHigh;
    public uint FileIndexLow;
    public long CreationTime;
    public string FinalPath;
}

public static class P134PathIdentity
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

    internal static P134PathIdentityInfo ReadIdentity(IntPtr handle, string path)
    {
        BY_HANDLE_FILE_INFORMATION native;
        if (!GetFileInformationByHandle(handle, out native))
        {
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "GetFileInformationByHandle failed for " + path);
        }
        P134PathIdentityInfo info = new P134PathIdentityInfo();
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

    public static P134PathIdentityInfo Open(string path)
    {
        IntPtr handle = CreateFileW(path, FILE_READ_ATTRIBUTES, FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE, IntPtr.Zero, OPEN_EXISTING, FILE_FLAG_BACKUP_SEMANTICS, IntPtr.Zero);
        if (handle == new IntPtr(-1))
        {
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "CreateFileW failed for " + path);
        }
        try
        {
            P134PathIdentityInfo info = ReadIdentity(handle, path);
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
                P134PathIdentityInfo info = Open(probe);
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

    public static bool SameIdentity(P134PathIdentityInfo left, P134PathIdentityInfo right)
    {
        if (left == null || right == null) { return false; }
        return left.VolumeSerial == right.VolumeSerial && left.FileIndexHigh == right.FileIndexHigh && left.FileIndexLow == right.FileIndexLow;
    }

    public static string IdentityText(P134PathIdentityInfo info)
    {
        if (info == null) { return ""; }
        return info.VolumeSerial.ToString() + ":" + info.FileIndexHigh.ToString() + ":" + info.FileIndexLow.ToString();
    }
}
'@
}

function Get-P134CanonicalPath {
    param([Parameter(Mandatory = $true)][string]$Path)
    try {
        return [P134PathIdentity]::ResolveFinalPath($Path)
    } catch {
        return [System.IO.Path]::GetFullPath($Path)
    }
}

function Get-P134PathIdentityInfo {
    param([Parameter(Mandatory = $true)][string]$Path)
    return [P134PathIdentity]::Open($Path)
}

function Test-P134SamePathIdentity {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    return [P134PathIdentity]::SameIdentity($Left, $Right)
}

function Test-P134AncestorIdentity {
    param($AncestorInfo, [Parameter(Mandatory = $true)][string]$Path)
    if ($null -eq $AncestorInfo) { return $false }
    $current = [System.IO.Path]::GetFullPath($Path)
    while (-not [string]::IsNullOrEmpty($current)) {
        if (Test-Path -LiteralPath $current) {
            try {
                $info = Get-P134PathIdentityInfo -Path $current
                if (Test-P134SamePathIdentity -Left $AncestorInfo -Right $info) { return $true }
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

# P134 fix round 7: the replace-mode eligibility check and the handle-bound
# rename/rollback/delete helpers were removed together with the replace mode;
# a pre-existing -Out is always rejected and the source/target identity checks
# above remain for overlap protection only.
function Resolve-P134SafePath {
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

function Test-P134PathAncestorOrEqual {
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

function Get-P134FileSha256 {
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

function Get-P134TreeManifest {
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
                $lines.Add('F|' + $relative + '|' + $child.Length + '|' + (Get-P134FileSha256 -Path $child.FullName))
            }
        }
    } else {
        $lines.Add('F|' + $item.Name + '|' + $item.Length + '|' + (Get-P134FileSha256 -Path $item.FullName))
    }
    return ($lines.ToArray() -join "`n")
}

function Move-P134StagingIntoPlace {
    param(
        [Parameter(Mandatory = $true)][string]$Staging,
        [Parameter(Mandatory = $true)][string]$Out,
        [int]$Attempts = 20,
        [int]$DelayMs = 250
    )
    # P134 fix round 6 (H1 robustness): a directory rename can fail transiently
    # with access denied while a watcher/indexer holds a handle to a freshly
    # copied child. Retry briefly, but never overwrite: if the target exists at
    # any retry boundary, fail immediately.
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

$repoRoot = Resolve-P134SafePath -Path (Join-Path $PSScriptRoot '..\..') -Label 'New-P134Evidence repo root'
if ([string]::IsNullOrEmpty($Root)) {
    $Root = Join-Path $repoRoot 'tmp\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence'
}
if ([string]::IsNullOrEmpty($Out)) {
    $Out = Join-Path $repoRoot 'tmp\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\06-evidence-bundle'
}
$Root = Resolve-P134SafePath -Path $Root -Label 'New-P134Evidence -Root'
$Out = Resolve-P134SafePath -Path $Out -Label 'New-P134Evidence -Out'
$rigFull = Resolve-P134SafePath -Path $PSScriptRoot -Label 'New-P134Evidence rig'

if (-not (Test-Path -LiteralPath $Root)) {
    throw ('New-P134Evidence: source root missing: ' + $Root)
}
$rootItem = Get-Item -LiteralPath $Root -Force
if (-not $rootItem.PSIsContainer) {
    throw ('New-P134Evidence: source root is not a directory: ' + $Root)
}

$rootCanonical = Get-P134CanonicalPath -Path $Root
$outCanonical = Get-P134CanonicalPath -Path $Out
$repoCanonical = Get-P134CanonicalPath -Path $repoRoot
$rigCanonical = Get-P134CanonicalPath -Path $rigFull
$rootIdentity = Get-P134PathIdentityInfo -Path $Root
$outExistedAtStart = Test-Path -LiteralPath $Out
$outIdentity = $null
if ($outExistedAtStart) { $outIdentity = Get-P134PathIdentityInfo -Path $Out }

$overlap = $false
if ($outExistedAtStart -and (Test-P134SamePathIdentity -Left $rootIdentity -Right $outIdentity)) { $overlap = $true }
if (Test-P134PathAncestorOrEqual -Ancestor $rootCanonical -Path $outCanonical) { $overlap = $true }
if (Test-P134PathAncestorOrEqual -Ancestor $outCanonical -Path $rootCanonical) { $overlap = $true }
if (Test-P134AncestorIdentity -AncestorInfo $rootIdentity -Path $Out) { $overlap = $true }
if (Test-P134AncestorIdentity -AncestorInfo $outIdentity -Path $Root) { $overlap = $true }
if ($overlap) {
    throw 'New-P134Evidence: -Root and -Out must not be equal, an ancestor of each other, or contain one another'
}
if ((Test-P134PathAncestorOrEqual -Ancestor $Out -Path $repoRoot) -or (Test-P134PathAncestorOrEqual -Ancestor $outCanonical -Path $repoCanonical)) {
    throw 'New-P134Evidence: refusing to use the repository root or an ancestor as -Out'
}
if ((Test-P134PathAncestorOrEqual -Ancestor $Out -Path $rigFull) -or (Test-P134PathAncestorOrEqual -Ancestor $outCanonical -Path $rigCanonical)) {
    throw 'New-P134Evidence: refusing to use the rig directory or an ancestor as -Out'
}
if ($Out.Equals([System.IO.Path]::GetPathRoot($Out), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'New-P134Evidence: refusing to use a drive root as -Out'
}
if ($outCanonical.Equals([System.IO.Path]::GetPathRoot($outCanonical), [System.StringComparison]::OrdinalIgnoreCase)) {
    throw 'New-P134Evidence: refusing to use a drive root as -Out'
}

$items = @('rounds', 'journal.jsonl', 'matrix', 'premise.json', 'verifier')
foreach ($item in $items) {
    $source = Join-Path $Root $item
    [void](Resolve-P134SafePath -Path $source -Label ('New-P134Evidence source item ' + $item))
    if (-not (Test-Path -LiteralPath $source)) {
        throw ('New-P134Evidence: required source item missing: ' + $item)
    }
}

if ($outExistedAtStart) {
    $outItem = Get-Item -LiteralPath $Out -Force
    if (($outItem.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'New-P134Evidence: refusing a reparse point as -Out'
    }
    if (-not $outItem.PSIsContainer) {
        throw 'New-P134Evidence: -Out exists and is not a directory'
    }
    # P134 fix round 7: the replace mode is removed. A pre-existing -Out is
    # always rejected; the operator updates an archive by explicitly deleting
    # or renaming the old directory, then rerunning with a clean -Out.
    throw 'New-P134Evidence: -Out already exists; refusing to archive into a pre-existing target (delete or rename it explicitly after confirming no reader or writer is active, then rerun with a clean -Out; single-writer discipline)'
}

$parent = Split-Path -Parent $Out
$leaf = Split-Path -Leaf $Out
if (-not (Test-Path -LiteralPath $parent)) {
    [void](New-Item -ItemType Directory -Path $parent -Force)
}
$staging = Join-Path $parent ('.' + $leaf + '.p134-staging-' + [guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Path $staging -Force)

try {
    foreach ($item in $items) {
        $source = Join-Path $Root $item
        $target = Join-Path $staging $item
        Copy-Item -LiteralPath $source -Destination $target -Recurse -Force
        if (-not (Test-Path -LiteralPath $target)) {
            throw ('New-P134Evidence: copy failed for ' + $item)
        }
        $sourceManifest = Get-P134TreeManifest -Path $source
        $targetManifest = Get-P134TreeManifest -Path $target
        if ($sourceManifest -ne $targetManifest) {
            throw ('New-P134Evidence: copy verification failed for ' + $item)
        }
    }

    try {
        Move-P134StagingIntoPlace -Staging $staging -Out $Out
    } catch {
        if (Test-Path -LiteralPath $Out) {
            throw 'New-P134Evidence: -Out exists at publish time; refusing to overwrite'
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
Write-Output ('NEW-P134-EVIDENCE root=' + $Root + ' out=' + $Out + ' files=' + $files.Count)
exit 0
