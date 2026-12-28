# P133 S2-BYOK-ACL-ADMISSION: manage the machine-level admission state file.
#
# This script never writes an ACL, invokes icacls, or modifies accounts or
# credentials; the -Set write door only enumerates (never reads the secret of)
# the proofrail/agent-runner credential to bind the proof subject. It validates
# an admission proof JSON produced by the elevated P133
# admission test leg and atomically installs it at the fixed machine path
# %LOCALAPPDATA%\ProofRail\agent-runner-admission.json (or an explicit test
# override). Actions (exactly one):
#   -Set    -ProofPath <path> -WitnessPath <path> [-StatePath <path>]
#   -Clear  [-StatePath <path>]
#   -Status [-StatePath <path>]
#
# Output is a single-line JSON object on stdout; exit 0 on success, 1 on failure.
[CmdletBinding()]
param(
    [switch]$Set,
    [switch]$Clear,
    [switch]$Status,
    [string]$ProofPath = '',
    [string]$WitnessPath = '',
    [string]$StatePath = ''
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'p116-acl-lib.ps1')

function Write-P133JsonLine {
    param($Object)
    Write-Output ($Object | ConvertTo-Json -Compress -Depth 6)
}

function Resolve-P133StatePath {
    param([string]$Override)
    if (-not [string]::IsNullOrWhiteSpace($Override)) {
        return (Get-P116NormalizedPath -Path $Override)
    }
    $local = $env:LOCALAPPDATA
    if ([string]::IsNullOrWhiteSpace($local)) {
        throw 'the local application data directory is unavailable'
    }
    return (Get-P116NormalizedPath -Path (Join-Path (Join-Path $local 'ProofRail') 'agent-runner-admission.json'))
}

# P133 r2 object binding: the final path of an opened object is resolved with
# CreateFileW + GetFinalPathNameByHandleW so a junction, symlink or reparse
# redirect at any level cannot make the script touch a different object than
# the expected GetFullPath. P133 fix11a extends the helper to handle-bound
# create, atomic replace and delete: the parent directory handle is opened,
# verified against the expected final path and used as the NtCreateFile /
# NtSetInformationFile RootDirectory, so no path-based replacement or cleanup
# window remains. The helper is fail-closed: if Add-Type fails, any API call
# fails or a final path disagrees with the expected path, the caller throws.
function Initialize-P133PathBinding {
    if ('P133.PathBinding' -as [type]) {
        return
    }
    try {
        Add-Type -Namespace 'P133' -Name 'PathBinding' -MemberDefinition @'
[DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
public static extern IntPtr CreateFileW(string lpFileName, uint dwDesiredAccess, uint dwShareMode, IntPtr lpSecurityAttributes, uint dwCreationDisposition, uint dwFlagsAndAttributes, IntPtr hTemplateFile);

[DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
public static extern uint GetFinalPathNameByHandleW(IntPtr hFile, System.Text.StringBuilder lpszFilePath, uint cchFilePath, uint dwFlags);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool CloseHandle(IntPtr hObject);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool GetFileInformationByHandle(IntPtr hFile, out BY_HANDLE_FILE_INFORMATION lpFileInformation);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool WriteFile(IntPtr hFile, IntPtr lpBuffer, uint nNumberOfBytesToWrite, out uint lpNumberOfBytesWritten, IntPtr lpOverlapped);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool FlushFileBuffers(IntPtr hFile);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool SetFileInformationByHandle(IntPtr hFile, int FileInformationClass, IntPtr lpFileInformation, uint dwBufferSize);

[DllImport("ntdll.dll")]
public static extern int NtCreateFile(out IntPtr FileHandle, uint DesiredAccess, ref OBJECT_ATTRIBUTES ObjectAttributes, out IO_STATUS_BLOCK IoStatusBlock, IntPtr AllocationSize, uint FileAttributes, uint ShareAccess, uint CreateDisposition, uint CreateOptions, IntPtr EaBuffer, uint EaLength);

[DllImport("ntdll.dll")]
public static extern int NtSetInformationFile(IntPtr FileHandle, out IO_STATUS_BLOCK IoStatusBlock, IntPtr FileInformation, uint Length, int FileInformationClass);

[DllImport("ntdll.dll")]
public static extern uint RtlNtStatusToDosError(int status);

[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
public struct UNICODE_STRING {
    public ushort Length;
    public ushort MaximumLength;
    public IntPtr Buffer;
}

[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
public struct OBJECT_ATTRIBUTES {
    public int Length;
    public IntPtr RootDirectory;
    public IntPtr ObjectName;
    public uint Attributes;
    public IntPtr SecurityDescriptor;
    public IntPtr SecurityQualityOfService;
}

[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
public struct IO_STATUS_BLOCK {
    public IntPtr Status;
    public IntPtr Information;
}

[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
public struct FILETIME {
    public uint dwLowDateTime;
    public uint dwHighDateTime;
}

[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
public struct BY_HANDLE_FILE_INFORMATION {
    public uint dwFileAttributes;
    public FILETIME ftCreationTime;
    public FILETIME ftLastAccessTime;
    public FILETIME ftLastWriteTime;
    public uint dwVolumeSerialNumber;
    public uint nFileSizeHigh;
    public uint nFileSizeLow;
    public uint nNumberOfLinks;
    public uint nFileIndexHigh;
    public uint nFileIndexLow;
}

private const uint GENERIC_READ_ACCESS = 0x80000000u;
private const uint GENERIC_WRITE_ACCESS = 0x40000000u;
private const uint DELETE_ACCESS = 0x00010000u;
private const uint SYNCHRONIZE_ACCESS = 0x00100000u;
private const uint FILE_READ_ATTRIBUTES_ACCESS = 0x00000080u;
private const uint FILE_SHARE_ALL = 0x00000007u;
private const uint OPEN_EXISTING_DISPOSITION = 3u;
private const uint FILE_FLAG_BACKUP_SEMANTICS_FLAG = 0x02000000u;
private const uint FILE_ATTRIBUTE_NORMAL_VALUE = 0x00000080u;
private const uint FILE_ATTRIBUTE_DIRECTORY_VALUE = 0x00000010u;
private const uint FILE_ATTRIBUTE_REPARSE_POINT_VALUE = 0x00000400u;
private const uint FILE_CREATE_DISPOSITION = 2u;
private const uint FILE_NON_DIRECTORY_FILE_OPTION = 0x00000040u;
private const uint FILE_SYNCHRONOUS_IO_NONALERT_OPTION = 0x00000020u;
private const int FILE_DISPOSITION_INFO_CLASS = 4;
private const int FILE_RENAME_INFORMATION_CLASS = 10;

public static string GetFinalPath(string path, bool isDirectory) {
    uint flags = isDirectory ? FILE_FLAG_BACKUP_SEMANTICS_FLAG : 0u;
    IntPtr handle = CreateFileW(path, FILE_READ_ATTRIBUTES_ACCESS, FILE_SHARE_ALL, IntPtr.Zero, OPEN_EXISTING_DISPOSITION, flags, IntPtr.Zero);
    if (handle == new IntPtr(-1)) {
        throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
    }
    try {
        return GetFinalPathFromHandle(handle);
    } finally {
        CloseHandle(handle);
    }
}

public static string GetFinalPathFromHandle(IntPtr handle) {
    if (handle == IntPtr.Zero || handle == new IntPtr(-1)) {
        throw new System.ArgumentException("the file handle is invalid");
    }
    uint required = GetFinalPathNameByHandleW(handle, null, 0u, 0u);
    if (required == 0u) {
        throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
    }
    System.Text.StringBuilder builder = new System.Text.StringBuilder((int)required + 1);
    uint written = GetFinalPathNameByHandleW(handle, builder, (uint)builder.Capacity, 0u);
    if (written == 0u || written >= (uint)builder.Capacity) {
        throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
    }
    return builder.ToString();
}

public static string NormalizeFinalPath(string path) {
    if (FoldASCIIPath(path).StartsWith(@"\\?\UNC\", System.StringComparison.Ordinal)) {
        return @"\\" + path.Substring(8);
    }
    if (path.StartsWith(@"\\?\", System.StringComparison.Ordinal)) {
        return path.Substring(4);
    }
    return path;
}

private static bool IsInvalidHandle(IntPtr handle) {
    return handle == IntPtr.Zero || handle == new IntPtr(-1);
}

private static string FoldASCIIPath(string path) {
    if (path == null) {
        return null;
    }
    char[] chars = path.ToCharArray();
    for (int index = 0; index < chars.Length; index++) {
        char value = chars[index];
        if (value >= 'a' && value <= 'z') {
            chars[index] = (char)(value - 32);
        }
    }
    return new string(chars);
}

private static bool PathsEqual(string left, string right) {
    return System.String.Equals(FoldASCIIPath(left), FoldASCIIPath(right), System.StringComparison.Ordinal);
}

private static string NormalizeExpectedPath(string path) {
    string full = System.IO.Path.GetFullPath(path);
    string root = System.IO.Path.GetPathRoot(full);
    if (!System.String.IsNullOrEmpty(root)) {
        string trimmed = full.TrimEnd('\\', '/');
        string rootTrimmed = root.TrimEnd('\\', '/');
        if (!System.String.Equals(trimmed, rootTrimmed, System.StringComparison.Ordinal)) {
            full = trimmed;
        }
    }
    return NormalizeFinalPath(full);
}

private static void RequireLeafName(string name, string label) {
    if (System.String.IsNullOrEmpty(name)) {
        throw new System.ArgumentException("the " + label + " is required");
    }
    if (name == "." || name == "..") {
        throw new System.ArgumentException("the " + label + " is not a file name");
    }
    for (int index = 0; index < name.Length; index++) {
        char value = name[index];
        if (value == '\\' || value == '/' || value == ':' || value == '\0') {
            throw new System.ArgumentException("the " + label + " must be a relative file name");
        }
    }
}

private static System.Exception NtStatusException(string operation, int status) {
    uint code = RtlNtStatusToDosError(status);
    string detail = operation + " failed with NTSTATUS 0x" + status.ToString("X8");
    if (code != 0u) {
        System.ComponentModel.Win32Exception mapped = new System.ComponentModel.Win32Exception(unchecked((int)code));
        return new System.ComponentModel.Win32Exception(unchecked((int)code), detail + ": " + mapped.Message);
    }
    return new System.InvalidOperationException(detail);
}

private static IntPtr OpenVerifiedParent(string expectedParent) {
    uint access = GENERIC_READ_ACCESS | GENERIC_WRITE_ACCESS | DELETE_ACCESS | SYNCHRONIZE_ACCESS;
    IntPtr handle = CreateFileW(expectedParent, access, FILE_SHARE_ALL, IntPtr.Zero, OPEN_EXISTING_DISPOSITION, FILE_FLAG_BACKUP_SEMANTICS_FLAG, IntPtr.Zero);
    if (handle == new IntPtr(-1)) {
        throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
    }
    try {
        BY_HANDLE_FILE_INFORMATION info;
        if (!GetFileInformationByHandle(handle, out info)) {
            throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
        }
        if ((info.dwFileAttributes & FILE_ATTRIBUTE_DIRECTORY_VALUE) == 0u) {
            throw new System.InvalidOperationException("the admission state parent path is not a directory");
        }
        if ((info.dwFileAttributes & FILE_ATTRIBUTE_REPARSE_POINT_VALUE) != 0u) {
            throw new System.InvalidOperationException("the admission state parent directory is a reparse point");
        }
        string actual = NormalizeFinalPath(GetFinalPathFromHandle(handle));
        if (!PathsEqual(actual, expectedParent)) {
            throw new System.InvalidOperationException("the admission state parent directory final path does not match the expected path");
        }
        return handle;
    } catch {
        CloseHandle(handle);
        throw;
    }
}

private static IntPtr CreateTempRelative(IntPtr parentHandle, string tempFileName) {
    IntPtr nameBuffer = IntPtr.Zero;
    IntPtr unicodePointer = IntPtr.Zero;
    try {
        nameBuffer = System.Runtime.InteropServices.Marshal.StringToHGlobalUni(tempFileName);
        UNICODE_STRING unicodeName = new UNICODE_STRING();
        unicodeName.Length = (ushort)(tempFileName.Length * 2);
        unicodeName.MaximumLength = (ushort)((tempFileName.Length + 1) * 2);
        unicodeName.Buffer = nameBuffer;
        unicodePointer = System.Runtime.InteropServices.Marshal.AllocHGlobal(System.Runtime.InteropServices.Marshal.SizeOf(typeof(UNICODE_STRING)));
        System.Runtime.InteropServices.Marshal.StructureToPtr(unicodeName, unicodePointer, false);
        OBJECT_ATTRIBUTES attributes = new OBJECT_ATTRIBUTES();
        attributes.Length = System.Runtime.InteropServices.Marshal.SizeOf(typeof(OBJECT_ATTRIBUTES));
        attributes.RootDirectory = parentHandle;
        attributes.ObjectName = unicodePointer;
        attributes.Attributes = 0u;
        attributes.SecurityDescriptor = IntPtr.Zero;
        attributes.SecurityQualityOfService = IntPtr.Zero;
        IO_STATUS_BLOCK ioStatus;
        IntPtr created = IntPtr.Zero;
        uint access = GENERIC_READ_ACCESS | GENERIC_WRITE_ACCESS | DELETE_ACCESS | SYNCHRONIZE_ACCESS;
        uint options = FILE_NON_DIRECTORY_FILE_OPTION | FILE_SYNCHRONOUS_IO_NONALERT_OPTION;
        int status = NtCreateFile(out created, access, ref attributes, out ioStatus, IntPtr.Zero, FILE_ATTRIBUTE_NORMAL_VALUE, FILE_SHARE_ALL, FILE_CREATE_DISPOSITION, options, IntPtr.Zero, 0u);
        if (status != 0) {
            throw NtStatusException("NtCreateFile", status);
        }
        if (IsInvalidHandle(created)) {
            throw new System.InvalidOperationException("NtCreateFile returned an invalid handle");
        }
        return created;
    } finally {
        if (unicodePointer != IntPtr.Zero) {
            System.Runtime.InteropServices.Marshal.FreeHGlobal(unicodePointer);
        }
        if (nameBuffer != IntPtr.Zero) {
            System.Runtime.InteropServices.Marshal.FreeHGlobal(nameBuffer);
        }
    }
}

private static void WriteAllBytesToHandle(IntPtr handle, byte[] content) {
    if (content == null) {
        throw new System.ArgumentNullException("content");
    }
    if (content.Length == 0) {
        return;
    }
    System.Runtime.InteropServices.GCHandle pinned = System.Runtime.InteropServices.GCHandle.Alloc(content, System.Runtime.InteropServices.GCHandleType.Pinned);
    try {
        long offset = 0;
        while (offset < content.Length) {
            int remaining = content.Length - (int)offset;
            uint written = 0u;
            IntPtr address = new IntPtr(System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(content, 0).ToInt64() + offset);
            if (!WriteFile(handle, address, (uint)remaining, out written, IntPtr.Zero)) {
                throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
            }
            if (written == 0u) {
                throw new System.IO.IOException("WriteFile wrote no bytes");
            }
            offset += (long)written;
        }
    } finally {
        pinned.Free();
    }
}

private static void FlushHandle(IntPtr handle) {
    if (!FlushFileBuffers(handle)) {
        throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
    }
}

private static void RenameRelative(IntPtr tempHandle, IntPtr parentHandle, string stateFileName) {
    int pointerSize = IntPtr.Size;
    int rootOffset = pointerSize;
    int nameLengthOffset = pointerSize * 2;
    int fileNameOffset = pointerSize * 2 + 4;
    byte[] nameBytes = System.Text.Encoding.Unicode.GetBytes(stateFileName);
    int totalSize = fileNameOffset + nameBytes.Length;
    IntPtr buffer = System.Runtime.InteropServices.Marshal.AllocHGlobal(totalSize);
    try {
        for (int index = 0; index < fileNameOffset; index++) {
            System.Runtime.InteropServices.Marshal.WriteByte(buffer, index, 0);
        }
        System.Runtime.InteropServices.Marshal.WriteByte(buffer, 0, 1);
        System.Runtime.InteropServices.Marshal.WriteIntPtr(buffer, rootOffset, parentHandle);
        System.Runtime.InteropServices.Marshal.WriteInt32(buffer, nameLengthOffset, nameBytes.Length);
        if (nameBytes.Length > 0) {
            System.Runtime.InteropServices.Marshal.Copy(nameBytes, 0, new IntPtr(buffer.ToInt64() + fileNameOffset), nameBytes.Length);
        }
        IO_STATUS_BLOCK ioStatus;
        int status = NtSetInformationFile(tempHandle, out ioStatus, buffer, (uint)totalSize, FILE_RENAME_INFORMATION_CLASS);
        if (status != 0) {
            throw NtStatusException("NtSetInformationFile", status);
        }
    } finally {
        System.Runtime.InteropServices.Marshal.FreeHGlobal(buffer);
    }
}

private static void MarkDeleteOnClose(IntPtr handle) {
    IntPtr buffer = System.Runtime.InteropServices.Marshal.AllocHGlobal(1);
    try {
        System.Runtime.InteropServices.Marshal.WriteByte(buffer, 0, 1);
        if (!SetFileInformationByHandle(handle, FILE_DISPOSITION_INFO_CLASS, buffer, 1u)) {
            throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
        }
    } finally {
        System.Runtime.InteropServices.Marshal.FreeHGlobal(buffer);
    }
}

public static void WriteStateAtomically(string parentDir, string stateFileName, string tempFileName, byte[] content) {
    RequireLeafName(stateFileName, "admission state file name");
    RequireLeafName(tempFileName, "admission state temporary file name");
    if (System.String.Equals(stateFileName, tempFileName, System.StringComparison.Ordinal)) {
        throw new System.ArgumentException("the admission state temporary file name must differ from the state file name");
    }
    string expectedParent = NormalizeExpectedPath(parentDir);
    string expectedTemp = NormalizeExpectedPath(System.IO.Path.Combine(expectedParent, tempFileName));
    IntPtr parentHandle = IntPtr.Zero;
    IntPtr tempHandle = IntPtr.Zero;
    bool renamed = false;
    try {
        parentHandle = OpenVerifiedParent(expectedParent);
        tempHandle = CreateTempRelative(parentHandle, tempFileName);
        string tempActual = NormalizeFinalPath(GetFinalPathFromHandle(tempHandle));
        if (!PathsEqual(tempActual, expectedTemp)) {
            throw new System.InvalidOperationException("the admission state temporary file final path does not match the expected path");
        }
        WriteAllBytesToHandle(tempHandle, content);
        FlushHandle(tempHandle);
        RenameRelative(tempHandle, parentHandle, stateFileName);
        renamed = true;
    } finally {
        if (!IsInvalidHandle(tempHandle)) {
            if (!renamed) {
                try {
                    MarkDeleteOnClose(tempHandle);
                } catch {
                }
            }
            CloseHandle(tempHandle);
        }
        if (!IsInvalidHandle(parentHandle)) {
            CloseHandle(parentHandle);
        }
    }
}

public static bool DeleteVerifiedFile(string path) {
    if (System.String.IsNullOrEmpty(path)) {
        throw new System.ArgumentException("the admission state path is required");
    }
    string expected = NormalizeExpectedPath(path);
    uint access = DELETE_ACCESS | SYNCHRONIZE_ACCESS | FILE_READ_ATTRIBUTES_ACCESS;
    IntPtr handle = CreateFileW(expected, access, FILE_SHARE_ALL, IntPtr.Zero, OPEN_EXISTING_DISPOSITION, 0u, IntPtr.Zero);
    if (handle == new IntPtr(-1)) {
        int error = System.Runtime.InteropServices.Marshal.GetLastWin32Error();
        if (error == 2) {
            return false;
        }
        throw new System.ComponentModel.Win32Exception(error);
    }
    try {
        string actual = NormalizeFinalPath(GetFinalPathFromHandle(handle));
        if (!PathsEqual(actual, expected)) {
            throw new System.InvalidOperationException("the admission state file final path does not match the expected path");
        }
        BY_HANDLE_FILE_INFORMATION info;
        if (!GetFileInformationByHandle(handle, out info)) {
            throw new System.ComponentModel.Win32Exception(System.Runtime.InteropServices.Marshal.GetLastWin32Error());
        }
        if ((info.dwFileAttributes & FILE_ATTRIBUTE_DIRECTORY_VALUE) != 0u || (info.dwFileAttributes & FILE_ATTRIBUTE_REPARSE_POINT_VALUE) != 0u) {
            throw new System.InvalidOperationException("the admission state path is not a regular file");
        }
        MarkDeleteOnClose(handle);
        return true;
    } finally {
        if (!IsInvalidHandle(handle)) {
            CloseHandle(handle);
        }
    }
}
'@
    } catch {
        throw ('the P133 final-path binding helper could not be loaded: ' + $_.Exception.Message)
    }
}

# P146 R-1 Gate 2 (stop-1 ruling, option A): binds an admission proof subject to
# the managed credential entry that owns the dedicated runner account. The helper
# only ENUMERATES credentials with CredEnumerateW (never CredRead, never touches
# CredentialBlob), keeps CRED_TYPE_GENERIC entries, normalizes an optional
# "LegacyGeneric:target=" prefix before an OrdinalIgnoreCase target match on
# proofrail/agent-runner and compares the entry UserName with the proof
# subjectAccount (OrdinalIgnoreCase). A missing entry, a different UserName or
# any enumeration failure returns false so the caller fails closed with the fixed
# binding refusal string.
function Initialize-P133CredentialBinding {
    if ('P133.CredentialBinding' -as [type]) {
        return
    }
    try {
        Add-Type -Namespace 'P133' -Name 'CredentialBinding' -MemberDefinition @'
[System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential, CharSet = System.Runtime.InteropServices.CharSet.Unicode)]
public struct CREDENTIAL_RECORD {
    public uint Flags;
    public uint Type;
    public IntPtr TargetName;
    public IntPtr Comment;
    public uint LastWrittenLow;
    public uint LastWrittenHigh;
    public uint CredentialBlobSize;
    public IntPtr CredentialBlob;
    public uint Persist;
    public uint AttributeCount;
    public IntPtr Attributes;
    public IntPtr TargetAlias;
    public IntPtr UserName;
}

[DllImport("advapi32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
public static extern bool CredEnumerateW(string filter, uint flags, out uint count, out IntPtr credentials);

[DllImport("advapi32.dll")]
public static extern void CredFree(IntPtr buffer);

// wincred.h: CRED_TYPE_GENERIC is 1 (CRED_TYPE_DOMAIN_PASSWORD is 2).
private const uint CRED_TYPE_GENERIC = 1u;
private const string AgentRunnerTarget = "proofrail/agent-runner";
private const string LegacyGenericTargetPrefix = "LegacyGeneric:target=";

public static bool IsSubjectBound(string subjectAccount) {
    if (subjectAccount == null || subjectAccount.Length == 0) {
        return false;
    }
    uint count = 0u;
    IntPtr credentials = IntPtr.Zero;
    if (!CredEnumerateW(null, 0u, out count, out credentials) || credentials == IntPtr.Zero) {
        return false;
    }
    try {
        for (int index = 0; index < (int)count; index++) {
            IntPtr credentialPointer = System.Runtime.InteropServices.Marshal.ReadIntPtr(credentials, index * IntPtr.Size);
            if (credentialPointer == IntPtr.Zero) {
                continue;
            }
            CREDENTIAL_RECORD credential = (CREDENTIAL_RECORD)System.Runtime.InteropServices.Marshal.PtrToStructure(credentialPointer, typeof(CREDENTIAL_RECORD));
            if (credential.Type != CRED_TYPE_GENERIC) {
                continue;
            }
            if (credential.TargetName == IntPtr.Zero) {
                continue;
            }
            string targetName = System.Runtime.InteropServices.Marshal.PtrToStringUni(credential.TargetName);
            if (!IsAgentRunnerTarget(targetName)) {
                continue;
            }
            if (credential.UserName == IntPtr.Zero) {
                continue;
            }
            string userName = System.Runtime.InteropServices.Marshal.PtrToStringUni(credential.UserName);
            if (userName != null && System.String.Equals(userName, subjectAccount, System.StringComparison.OrdinalIgnoreCase)) {
                return true;
            }
        }
        return false;
    } finally {
        CredFree(credentials);
    }
}

private static bool IsAgentRunnerTarget(string targetName) {
    if (targetName == null) {
        return false;
    }
    string normalized = targetName;
    if (normalized.StartsWith(LegacyGenericTargetPrefix, System.StringComparison.OrdinalIgnoreCase)) {
        normalized = normalized.Substring(LegacyGenericTargetPrefix.Length);
    }
    return System.String.Equals(normalized, AgentRunnerTarget, System.StringComparison.OrdinalIgnoreCase);
}
'@
    } catch {
        throw ('the P133 credential binding helper could not be loaded: ' + $_.Exception.Message)
    }
}

# ASCII-only case fold shared with the Go path comparison key: only a-z maps to
# A-Z; every other character is preserved, so non-ASCII case variants such as
# U+00C4/U+00E4 stay distinct on both sides of the validator.
function ConvertTo-P133PathComparisonKey {
    param([string]$Path)
    if ($null -eq $Path) {
        return ''
    }
    $builder = New-Object System.Text.StringBuilder $Path.Length
    for ($index = 0; $index -lt $Path.Length; $index++) {
        $code = [int]$Path[$index]
        if ($code -ge 0x61 -and $code -le 0x7A) {
            $code = $code - 0x20
        }
        $null = $builder.Append([char]$code)
    }
    return $builder.ToString()
}

function Assert-P133PathKeyEquals {
    param([string]$Left, [string]$Right, [string]$Message)
    $leftKey = ConvertTo-P133PathComparisonKey -Path $Left
    $rightKey = ConvertTo-P133PathComparisonKey -Path $Right
    # P133 fix12: every folded path comparison is an explicit ordinal string
    # comparison; PowerShell -ceq is ordinal too, but the explicit form pins the
    # closed set on both hosts.
    if (-not [string]::Equals($leftKey, $rightKey, [System.StringComparison]::Ordinal)) {
        throw $Message
    }
}

function Assert-P133FinalPathMatches {
    param([string]$Path, [string]$Label, [switch]$IsDirectory)
    Initialize-P133PathBinding
    $expected = [System.IO.Path]::GetFullPath($Path)
    $raw = ''
    try {
        $raw = [P133.PathBinding]::GetFinalPath($expected, [bool]$IsDirectory)
    } catch {
        throw ('the {0} final path could not be resolved: {1}' -f $Label, $_.Exception.Message)
    }
    $actual = [P133.PathBinding]::NormalizeFinalPath($raw)
    $expectedNormalized = [P133.PathBinding]::NormalizeFinalPath($expected)
    $actualKey = ConvertTo-P133PathComparisonKey -Path $actual
    $expectedKey = ConvertTo-P133PathComparisonKey -Path $expectedNormalized
    if (-not [string]::Equals($actualKey, $expectedKey, [System.StringComparison]::Ordinal)) {
        throw ('the {0} final path does not match the expected path' -f $Label)
    }
}

function Assert-P133HandleFinalPathMatches {
    param([System.IntPtr]$Handle, [string]$Path, [string]$Label)
    Initialize-P133PathBinding
    $expected = [P133.PathBinding]::NormalizeFinalPath([System.IO.Path]::GetFullPath($Path))
    $raw = ''
    try {
        $raw = [P133.PathBinding]::GetFinalPathFromHandle($Handle)
    } catch {
        throw ('the {0} handle final path could not be resolved: {1}' -f $Label, $_.Exception.Message)
    }
    $actual = [P133.PathBinding]::NormalizeFinalPath($raw)
    $actualKey = ConvertTo-P133PathComparisonKey -Path $actual
    $expectedKey = ConvertTo-P133PathComparisonKey -Path $expected
    if (-not [string]::Equals($actualKey, $expectedKey, [System.StringComparison]::Ordinal)) {
        throw ('the {0} handle final path does not match the expected path' -f $Label)
    }
}

function Assert-P133NotReparse {
    param([string]$Path)
    if (Test-Path -LiteralPath $Path) {
        $attributes = (Get-Item -LiteralPath $Path -Force).Attributes
        if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('the path {0} is a reparse point; refusing to touch it' -f $Path)
        }
    }
}

# Checks the state path and every existing ancestor up to the volume root (the
# same all-ancestor rule the Go production reader checks) before any directory
# creation, deletion or read, so a junction ancestor at any depth cannot
# redirect the state path. Missing components are skipped; every existing
# component must not be a reparse point.
function Assert-P133StateChainNotReparse {
    param([string]$StatePath)
    $current = $StatePath
    while (-not [string]::IsNullOrWhiteSpace($current)) {
        if (Test-Path -LiteralPath $current) {
            Assert-P133NotReparse -Path $current
        }
        $next = [System.IO.Path]::GetDirectoryName($current)
        if ([string]::IsNullOrEmpty($next)) {
            break
        }
        $nextKey = ConvertTo-P133PathComparisonKey -Path $next
        $currentKey = ConvertTo-P133PathComparisonKey -Path $current
        if ([string]::Equals($nextKey, $currentKey, [System.StringComparison]::Ordinal)) {
            break
        }
        $current = $next
    }
}

function Assert-P133ExactProperties {
    param($Object, [string[]]$Expected, [string]$Label)
    if ($null -eq $Object -or -not ($Object -is [System.Management.Automation.PSCustomObject])) {
        throw ('the {0} must be a JSON object' -f $Label)
    }
    $actual = @($Object.PSObject.Properties | ForEach-Object { $_.Name })
    if ($actual.Count -ne $Expected.Count) {
        throw ('the {0} must carry exactly {1} fields' -f $Label, $Expected.Count)
    }
    foreach ($want in $Expected) {
        $found = $false
        foreach ($name in $actual) {
            if ([string]::Equals([string]$name, [string]$want, [System.StringComparison]::Ordinal)) {
                $found = $true
                break
            }
        }
        if (-not $found) {
            throw ('the {0} is missing the required field {1}' -f $Label, $want)
        }
    }
}

function Test-P133IntegerValue {
    param($Value)
    if ($Value -is [bool]) {
        return $false
    }
    return (($Value -is [int]) -or ($Value -is [long]) -or ($Value -is [int16]) -or ($Value -is [byte]))
}

# Maps one JSON member name to its comparison key. Case variants collide, and
# U+017F (LATIN SMALL LETTER LONG S) folds to "S" (plus U+212A KELVIN SIGN to
# "K") so the PowerShell scanner mirrors the Go validator's simple-fold duplicate
# key equivalence class.
function ConvertTo-P133FoldedJsonKey {
    param([string]$Key)
    $value = $Key.Replace([string][char]0x017F, 'S')
    $value = $value.Replace([string][char]0x212A, 'K')
    return $value.ToUpperInvariant()
}

function Invoke-P133JsonSkipWhitespace {
    param($State)
    while ($State.Index -lt $State.Length) {
        $code = [int]$State.Text[$State.Index]
        if ($code -eq 0x20 -or $code -eq 0x09 -or $code -eq 0x0A -or $code -eq 0x0D) {
            $State.Index = $State.Index + 1
            continue
        }
        break
    }
}

function Invoke-P133JsonExpectLiteral {
    param($State, [string]$Literal)
    if (($State.Index + $Literal.Length) -gt $State.Length) {
        throw 'the JSON document is not valid JSON: truncated literal'
    }
    if (-not [string]::Equals($State.Text.Substring($State.Index, $Literal.Length), $Literal, [System.StringComparison]::Ordinal)) {
        throw 'the JSON document is not valid JSON: invalid literal'
    }
    $State.Index = $State.Index + $Literal.Length
}

function Read-P133JsonString {
    param($State)
    if ($State.Index -ge $State.Length -or ([string]$State.Text[$State.Index]) -cne '"') {
        throw 'the JSON document is not valid JSON: expected a string'
    }
    $State.Index = $State.Index + 1
    $builder = New-Object System.Text.StringBuilder
    while ($true) {
        if ($State.Index -ge $State.Length) {
            throw 'the JSON document is not valid JSON: unterminated string'
        }
        $ch = [string]$State.Text[$State.Index]
        $State.Index = $State.Index + 1
        if ($ch -ceq '"') {
            return $builder.ToString()
        }
        if ($ch -ceq '\') {
            if ($State.Index -ge $State.Length) {
                throw 'the JSON document is not valid JSON: unterminated string escape'
            }
            $escape = [string]$State.Text[$State.Index]
            $State.Index = $State.Index + 1
            if ($escape -ceq '"') {
                $null = $builder.Append('"')
            } elseif ($escape -ceq '\') {
                $null = $builder.Append('\')
            } elseif ($escape -ceq '/') {
                $null = $builder.Append('/')
            } elseif ($escape -ceq 'b') {
                $null = $builder.Append([char]0x08)
            } elseif ($escape -ceq 'f') {
                $null = $builder.Append([char]0x0C)
            } elseif ($escape -ceq 'n') {
                $null = $builder.Append([char]0x0A)
            } elseif ($escape -ceq 'r') {
                $null = $builder.Append([char]0x0D)
            } elseif ($escape -ceq 't') {
                $null = $builder.Append([char]0x09)
            } elseif ($escape -ceq 'u') {
                if (($State.Index + 4) -gt $State.Length) {
                    throw 'the JSON document is not valid JSON: truncated unicode escape'
                }
                $hexText = $State.Text.Substring($State.Index, 4)
                if (-not ($hexText -cmatch '^[0-9a-fA-F]{4}\z')) {
                    throw 'the JSON document is not valid JSON: invalid unicode escape'
                }
                $codeValue = [System.Convert]::ToInt32($hexText, 16)
                $null = $builder.Append([char]$codeValue)
                $State.Index = $State.Index + 4
            } else {
                throw 'the JSON document is not valid JSON: invalid string escape'
            }
            continue
        }
        if ([int][char]$ch -lt 0x20) {
            throw 'the JSON document is not valid JSON: unescaped control character'
        }
        $null = $builder.Append($ch)
    }
}

function Read-P133JsonNumber {
    param($State)
    $start = $State.Index
    if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq '-') {
        $State.Index = $State.Index + 1
    }
    if ($State.Index -ge $State.Length) {
        throw 'the JSON document is not valid JSON: invalid number'
    }
    $code = [int]$State.Text[$State.Index]
    if ($code -eq 0x30) {
        $State.Index = $State.Index + 1
        if ($State.Index -lt $State.Length) {
            $nextCode = [int]$State.Text[$State.Index]
            if ($nextCode -ge 0x30 -and $nextCode -le 0x39) {
                throw 'the JSON document is not valid JSON: invalid number'
            }
        }
    } elseif ($code -ge 0x31 -and $code -le 0x39) {
        $State.Index = $State.Index + 1
        while ($State.Index -lt $State.Length) {
            $nextCode = [int]$State.Text[$State.Index]
            if ($nextCode -ge 0x30 -and $nextCode -le 0x39) {
                $State.Index = $State.Index + 1
                continue
            }
            break
        }
    } else {
        throw 'the JSON document is not valid JSON: invalid number'
    }
    $isFractional = $false
    if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq '.') {
        $isFractional = $true
        $State.Index = $State.Index + 1
        $fractionDigits = 0
        while ($State.Index -lt $State.Length) {
            $fractionCode = [int]$State.Text[$State.Index]
            if ($fractionCode -ge 0x30 -and $fractionCode -le 0x39) {
                $State.Index = $State.Index + 1
                $fractionDigits = $fractionDigits + 1
                continue
            }
            break
        }
        if ($fractionDigits -eq 0) {
            throw 'the JSON document is not valid JSON: invalid number'
        }
    }
    if ($State.Index -lt $State.Length) {
        $exponentChar = [string]$State.Text[$State.Index]
        if ($exponentChar -ceq 'e' -or $exponentChar -ceq 'E') {
            $isFractional = $true
            $State.Index = $State.Index + 1
            if ($State.Index -lt $State.Length) {
                $signChar = [string]$State.Text[$State.Index]
                if ($signChar -ceq '+' -or $signChar -ceq '-') {
                    $State.Index = $State.Index + 1
                }
            }
            $exponentDigits = 0
            while ($State.Index -lt $State.Length) {
                $exponentCode = [int]$State.Text[$State.Index]
                if ($exponentCode -ge 0x30 -and $exponentCode -le 0x39) {
                    $State.Index = $State.Index + 1
                    $exponentDigits = $exponentDigits + 1
                    continue
                }
                break
            }
            if ($exponentDigits -eq 0) {
                throw 'the JSON document is not valid JSON: invalid number'
            }
        }
    }
    $tokenText = $State.Text.Substring($start, $State.Index - $start)
    if ($isFractional) {
        try {
            return [double]::Parse($tokenText, [System.Globalization.CultureInfo]::InvariantCulture)
        } catch {
            throw 'the JSON document is not valid JSON: invalid number'
        }
    }
    $longValue = [long]0
    if ([long]::TryParse($tokenText, [System.Globalization.NumberStyles]::AllowLeadingSign, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$longValue)) {
        return $longValue
    }
    try {
        return [double]::Parse($tokenText, [System.Globalization.CultureInfo]::InvariantCulture)
    } catch {
        throw 'the JSON document is not valid JSON: invalid number'
    }
}

function Read-P133JsonObject {
    param($State)
    if ($State.Depth -ge 128) {
        throw 'the JSON document nests too deeply'
    }
    $State.Depth = $State.Depth + 1
    $State.Index = $State.Index + 1
    $seen = New-Object 'System.Collections.Generic.HashSet[string]' ([System.StringComparer]::Ordinal)
    $ordered = [ordered]@{}
    Invoke-P133JsonSkipWhitespace -State $State
    if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq '}') {
        $State.Index = $State.Index + 1
        $State.Depth = $State.Depth - 1
        return [pscustomobject]$ordered
    }
    while ($true) {
        Invoke-P133JsonSkipWhitespace -State $State
        if ($State.Index -ge $State.Length -or ([string]$State.Text[$State.Index]) -cne '"') {
            throw 'the JSON document is not valid JSON: expected an object key string'
        }
        $key = Read-P133JsonString -State $State
        $foldedKey = ConvertTo-P133FoldedJsonKey -Key $key
        if ($seen.Contains($foldedKey)) {
            throw 'the JSON document carries a duplicate object key'
        }
        $null = $seen.Add($foldedKey)
        Invoke-P133JsonSkipWhitespace -State $State
        if ($State.Index -ge $State.Length -or ([string]$State.Text[$State.Index]) -cne ':') {
            throw 'the JSON document is not valid JSON: expected a colon after an object key'
        }
        $State.Index = $State.Index + 1
        $value = Read-P133JsonValue -State $State
        $ordered[$key] = $value
        Invoke-P133JsonSkipWhitespace -State $State
        if ($State.Index -ge $State.Length) {
            throw 'the JSON document is not valid JSON: unterminated object'
        }
        $next = [string]$State.Text[$State.Index]
        if ($next -ceq ',') {
            $State.Index = $State.Index + 1
            Invoke-P133JsonSkipWhitespace -State $State
            if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq '}') {
                throw 'the JSON document is not valid JSON: trailing comma in object'
            }
            continue
        }
        if ($next -ceq '}') {
            $State.Index = $State.Index + 1
            $State.Depth = $State.Depth - 1
            return [pscustomobject]$ordered
        }
        throw 'the JSON document is not valid JSON: expected a comma or the end of an object'
    }
}

function Read-P133JsonArray {
    param($State)
    if ($State.Depth -ge 128) {
        throw 'the JSON document nests too deeply'
    }
    $State.Depth = $State.Depth + 1
    $State.Index = $State.Index + 1
    $items = New-Object System.Collections.ArrayList
    Invoke-P133JsonSkipWhitespace -State $State
    if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq ']') {
        $State.Index = $State.Index + 1
        $State.Depth = $State.Depth - 1
        return ,($items.ToArray())
    }
    while ($true) {
        $value = Read-P133JsonValue -State $State
        $null = $items.Add($value)
        Invoke-P133JsonSkipWhitespace -State $State
        if ($State.Index -ge $State.Length) {
            throw 'the JSON document is not valid JSON: unterminated array'
        }
        $next = [string]$State.Text[$State.Index]
        if ($next -ceq ',') {
            $State.Index = $State.Index + 1
            Invoke-P133JsonSkipWhitespace -State $State
            if ($State.Index -lt $State.Length -and ([string]$State.Text[$State.Index]) -ceq ']') {
                throw 'the JSON document is not valid JSON: trailing comma in array'
            }
            continue
        }
        if ($next -ceq ']') {
            $State.Index = $State.Index + 1
            $State.Depth = $State.Depth - 1
            return ,($items.ToArray())
        }
        throw 'the JSON document is not valid JSON: expected a comma or the end of an array'
    }
}

function Read-P133JsonValue {
    param($State)
    Invoke-P133JsonSkipWhitespace -State $State
    if ($State.Index -ge $State.Length) {
        throw 'the JSON document is not valid JSON: unexpected end of input'
    }
    $ch = [string]$State.Text[$State.Index]
    if ($ch -ceq '{') {
        return (Read-P133JsonObject -State $State)
    }
    if ($ch -ceq '[') {
        return ,(Read-P133JsonArray -State $State)
    }
    if ($ch -ceq '"') {
        return (Read-P133JsonString -State $State)
    }
    if ($ch -ceq 't') {
        Invoke-P133JsonExpectLiteral -State $State -Literal 'true'
        return $true
    }
    if ($ch -ceq 'f') {
        Invoke-P133JsonExpectLiteral -State $State -Literal 'false'
        return $false
    }
    if ($ch -ceq 'n') {
        Invoke-P133JsonExpectLiteral -State $State -Literal 'null'
        return $null
    }
    $code = [int]$State.Text[$State.Index]
    if ($ch -ceq '-' -or ($code -ge 0x30 -and $code -le 0x39)) {
        return (Read-P133JsonNumber -State $State)
    }
    throw 'the JSON document is not valid JSON: unexpected character'
}

# Recursive-descent JSON parser that builds PowerShell values. It replaces
# ConvertFrom-Json so a string field such as takenAtUtc stays a [string] on
# PowerShell 7 (ConvertFrom-Json rewrites ISO timestamps to DateTime). Every
# object scope keeps its own case-folded duplicate-key set (including U+017F and
# U+212A), the parser fails closed on malformed JSON, arrays stay [System.Array]
# and the top level must be exactly one JSON object.
function ConvertFrom-P133JsonText {
    param([string]$Text)
    $state = [pscustomobject]@{
        Text = $Text
        Index = 0
        Length = $Text.Length
        Depth = 0
    }
    Invoke-P133JsonSkipWhitespace -State $state
    if ($state.Index -ge $state.Length) {
        throw 'the JSON document is not valid JSON: empty document'
    }
    if (([string]$state.Text[$state.Index]) -cne '{') {
        throw 'the JSON document must be a top-level JSON object'
    }
    $document = Read-P133JsonValue -State $state
    Invoke-P133JsonSkipWhitespace -State $state
    if ($state.Index -lt $state.Length) {
        throw 'the JSON document is not valid JSON: trailing content after the JSON value'
    }
    if (-not ($document -is [System.Management.Automation.PSCustomObject])) {
        throw 'the JSON document must be a top-level JSON object'
    }
    return $document
}

function Get-P133BytesSha256 {
    param([byte[]]$Bytes)
    $algorithm = [System.Security.Cryptography.SHA256]::Create()
    try {
        $digest = $algorithm.ComputeHash($Bytes)
    } finally {
        $algorithm.Dispose()
    }
    return ([System.BitConverter]::ToString($digest).Replace('-', '').ToLowerInvariant())
}

# P133 r2: reads a JSON file through a single FileStream with a hard read cap
# of 262145 bytes (one byte past the 256 KiB bound); the same byte array feeds
# decoding, parsing and the returned Bytes, and the stream is always closed in
# finally. The opened handle's final path must match the expected GetFullPath.
# P133 fix11a: the FileStream is constructed with an explicit buffer size of 1
# (r3 Low) so the single-stream read shape is pinned on both hosts.
# P133 fix12: the read phase is split from the byte-to-document validation so
# the pending admission state bytes are validated by the exact same
# ConvertFrom-P133JsonBytes helper before an atomic replace.
function Read-P133JsonBytes {
    param([string]$Path)
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        throw ('the file {0} does not exist' -f $Path)
    }
    Assert-P133NotReparse -Path $Path
    $maxBytes = 262144
    $bytes = $null
    $stream = $null
    try {
        $stream = New-Object System.IO.FileStream($Path, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::Read, 1, [System.IO.FileOptions]::None)
        if ($null -eq $stream) {
            throw 'the JSON file could not be opened'
        }
        $handle = $stream.SafeFileHandle.DangerousGetHandle()
        Assert-P133HandleFinalPathMatches -Handle $handle -Path $Path -Label 'JSON file'
        $memory = New-Object System.IO.MemoryStream
        try {
            $buffer = New-Object byte[] 8192
            $total = 0
            while ($true) {
                $allowed = ($maxBytes + 1) - $total
                if ($allowed -le 0) {
                    break
                }
                $request = [Math]::Min($buffer.Length, $allowed)
                $read = $stream.Read($buffer, 0, $request)
                if ($read -le 0) {
                    break
                }
                $total = $total + $read
                if ($total -gt $maxBytes) {
                    throw 'the JSON file must be between 1 byte and 256 KiB'
                }
                $memory.Write($buffer, 0, $read)
            }
            $bytes = $memory.ToArray()
        } finally {
            $memory.Dispose()
        }
    } finally {
        if ($null -ne $stream) {
            $stream.Dispose()
        }
    }
    if ($null -eq $bytes -or $bytes.Length -le 0 -or $bytes.Length -gt $maxBytes) {
        throw 'the JSON file must be between 1 byte and 256 KiB'
    }
    return ,$bytes
}

# P133 fix12: shared bounded byte-to-document validator. It enforces the same
# 1..262144 byte bound, no UTF-8 BOM, strict UTF-8 decoding and the custom
# strict JSON parser (duplicate keys) for JSON file reads and for the pending
# admission state bytes before an atomic replace; callers apply the exact
# field closed set (Assert-P133AdmissionProof / Assert-P133AdmissionWitness).
function ConvertFrom-P133JsonBytes {
    param([byte[]]$Bytes, [string]$Label = 'JSON file')
    $maxBytes = 262144
    if ($null -eq $Bytes -or $Bytes.Length -le 0 -or $Bytes.Length -gt $maxBytes) {
        throw ('the {0} must be between 1 byte and 256 KiB' -f $Label)
    }
    if ($Bytes.Length -ge 3 -and $Bytes[0] -eq 0xEF -and $Bytes[1] -eq 0xBB -and $Bytes[2] -eq 0xBF) {
        throw ('the {0} must not carry a UTF-8 BOM' -f $Label)
    }
    $encoding = New-Object System.Text.UTF8Encoding($false, $true)
    try {
        $text = $encoding.GetString($Bytes)
    } catch {
        throw ('the {0} is not valid UTF-8' -f $Label)
    }
    if ([string]::IsNullOrWhiteSpace($text)) {
        throw ('the {0} is empty' -f $Label)
    }
    try {
        $document = ConvertFrom-P133JsonText -Text $text
    } catch {
        throw ('the {0} is not valid JSON: {1}' -f $Label, $_.Exception.Message)
    }
    return [pscustomobject]@{ Document = $document; Bytes = $Bytes }
}

function Read-P133JsonDocumentWithBytes {
    param([string]$Path)
    $bytes = Read-P133JsonBytes -Path $Path
    return (ConvertFrom-P133JsonBytes -Bytes $bytes -Label 'JSON file')
}

function Read-P133JsonDocument {
    param([string]$Path)
    $read = Read-P133JsonDocumentWithBytes -Path $Path
    return $read.Document
}

# P133 r2 Windows path segment rule shared with the Go validator: control
# characters (< 0x20, including NUL), the reserved characters < > " | ? * and
# ':' are refused, empty segments and "."/".." are refused, a segment ending in
# a space or '.' is refused, and reserved device names (CON, PRN, AUX, NUL,
# COM1..9, LPT1..9; case-insensitive, extension ignored) are refused. The
# explicit segment check runs before GetFullPath because GetFullPath accepts
# some characters Windows later rejects.
function Test-P133WindowsPathSegment {
    param([string]$Segment)
    if ([string]::IsNullOrEmpty($Segment)) {
        return $false
    }
    if ([string]::Equals($Segment, '.', [System.StringComparison]::Ordinal) -or [string]::Equals($Segment, '..', [System.StringComparison]::Ordinal)) {
        return $false
    }
    for ($index = 0; $index -lt $Segment.Length; $index++) {
        $code = [int]$Segment[$index]
        if ($code -lt 0x20) {
            return $false
        }
        if ($code -eq 0x3C -or $code -eq 0x3E -or $code -eq 0x22 -or $code -eq 0x7C -or $code -eq 0x3F -or $code -eq 0x2A -or $code -eq 0x3A) {
            return $false
        }
    }
    $lastCode = [int]$Segment[$Segment.Length - 1]
    if ($lastCode -eq 0x20 -or $lastCode -eq 0x2E) {
        return $false
    }
    $dotIndex = $Segment.IndexOf('.')
    $base = $Segment
    if ($dotIndex -ge 0) {
        $base = $Segment.Substring(0, $dotIndex)
    }
    $base = $base.TrimEnd(' ', '.')
    if ($base.Length -gt 0) {
        $upper = $base.ToUpperInvariant()
        if ([string]::Equals($upper, 'CON', [System.StringComparison]::Ordinal) -or
            [string]::Equals($upper, 'PRN', [System.StringComparison]::Ordinal) -or
            [string]::Equals($upper, 'AUX', [System.StringComparison]::Ordinal) -or
            [string]::Equals($upper, 'NUL', [System.StringComparison]::Ordinal)) {
            return $false
        }
        if ($upper -match '^COM[1-9]\z' -or $upper -match '^LPT[1-9]\z') {
            return $false
        }
    }
    return $true
}

# Validates a canonical Windows absolute path (drive "X:\..." or UNC
# "\\server\share\...") without requiring it to exist. Forward slashes are
# normalized to backslashes, trailing separators are trimmed and GetFullPath
# renders the comparison form. Relative paths, NUL characters, illegal
# characters, empty segments, "."/".." segments, segment-trailing spaces/dots
# and reserved device names are refused.
function ConvertTo-P133CanonicalWindowsPath {
    param([string]$Path, [string]$Label)
    if ($null -eq $Path -or $Path.Length -eq 0) {
        throw ('the admission proof {0} is required' -f $Label)
    }
    if ($Path.IndexOf([char]0) -ge 0) {
        throw ('the admission proof {0} carries a NUL character' -f $Label)
    }
    $text = $Path.Replace('/', '\')
    $prefix = ''
    $remainder = ''
    if ($text -cmatch '^[A-Za-z]:\\') {
        $prefix = $text.Substring(0, 2).ToUpperInvariant() + '\'
        $remainder = $text.Substring(3)
    } elseif ($text.StartsWith('\\', [System.StringComparison]::Ordinal)) {
        $body = $text.Substring(2)
        $serverEnd = $body.IndexOf('\')
        if ($serverEnd -le 0) {
            throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
        }
        $server = $body.Substring(0, $serverEnd)
        $afterServer = $body.Substring($serverEnd + 1)
        $shareEnd = $afterServer.IndexOf('\')
        if ($shareEnd -eq 0) {
            throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
        }
        $share = ''
        if ($shareEnd -lt 0) {
            $share = $afterServer
            $remainder = ''
        } else {
            $share = $afterServer.Substring(0, $shareEnd)
            $remainder = $afterServer.Substring($shareEnd + 1)
        }
        if (-not (Test-P133WindowsPathSegment -Segment $server) -or -not (Test-P133WindowsPathSegment -Segment $share)) {
            throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
        }
        $prefix = '\\' + $server + '\' + $share
    } else {
        throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
    }
    if ($remainder.StartsWith('\', [System.StringComparison]::Ordinal)) {
        throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
    }
    if ($remainder.EndsWith('\', [System.StringComparison]::Ordinal)) {
        $remainder = $remainder.Substring(0, $remainder.Length - 1)
        if ($remainder.EndsWith('\', [System.StringComparison]::Ordinal)) {
            throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
        }
    }
    if ($remainder.Length -eq 0) {
        $normalized = $prefix
    } else {
        $segments = $remainder.Split('\')
        foreach ($segment in $segments) {
            if (-not (Test-P133WindowsPathSegment -Segment $segment)) {
                throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
            }
        }
        $normalized = $prefix + '\' + $remainder
    }
    try {
        $full = [System.IO.Path]::GetFullPath($normalized)
    } catch {
        throw ('the admission proof {0} is not a canonical Windows absolute path' -f $Label)
    }
    $full = $full.Replace('/', '\')
    $root = [System.IO.Path]::GetPathRoot($full)
    if (-not [string]::IsNullOrEmpty($root)) {
        $trimmed = $full.TrimEnd('\')
        $trimmedKey = ConvertTo-P133PathComparisonKey -Path $trimmed
        $rootKey = ConvertTo-P133PathComparisonKey -Path $root.TrimEnd('\')
        if ([string]::Equals($trimmedKey, $rootKey, [System.StringComparison]::Ordinal)) {
            if ($trimmed.Length -eq 0) {
                $full = $root
            }
        } else {
            $full = $trimmed
        }
    }
    return $full
}

function Assert-P133AdmissionProof {
    param($Proof)
    $topFields = @(
        'schemaVersion', 'takenAtUtc', 'subjectAccount', 'subjectSid', 'kind', 'runRoot',
        'identityDomainDigest', 'fourSlotDomainDigest', 'slotResults', 'tokenBinding', 'refusal'
    )
    Assert-P133ExactProperties -Object $Proof -Expected $topFields -Label 'admission proof'

    if (-not (Test-P133IntegerValue $Proof.schemaVersion) -or ([int]$Proof.schemaVersion -ne 1)) {
        throw 'the admission proof schemaVersion must be 1'
    }
    if (-not ($Proof.takenAtUtc -is [string]) -or [string]::IsNullOrWhiteSpace([string]$Proof.takenAtUtc)) {
        throw 'the admission proof takenAtUtc is required'
    }
    $takenAt = [string]$Proof.takenAtUtc
    if (-not ($takenAt -cmatch '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,7})?(Z|[+-](0[0-9]|1[0-3]):[0-5][0-9]|[+-]14:00)\z')) {
        throw 'the admission proof takenAtUtc is not an RFC3339 timestamp'
    }
    $parsed = [System.DateTimeOffset]::MinValue
    $culture = [System.Globalization.CultureInfo]::InvariantCulture
    $takenAtFormats = [string[]]@(
        'yyyy-MM-ddTHH:mm:ssZ',
        'yyyy-MM-ddTHH:mm:sszzz',
        'yyyy-MM-ddTHH:mm:ss.FFFFFFFZ',
        'yyyy-MM-ddTHH:mm:ss.FFFFFFFzzz'
    )
    if (-not [System.DateTimeOffset]::TryParseExact($takenAt, $takenAtFormats, $culture, [System.Globalization.DateTimeStyles]::None, [ref]$parsed)) {
        throw 'the admission proof takenAtUtc is not a parseable RFC3339 timestamp'
    }
    if (-not ($Proof.kind -is [string]) -or (-not [string]::Equals([string]$Proof.kind, 'dedicated', [System.StringComparison]::Ordinal))) {
        throw 'the admission proof kind must be dedicated'
    }
    if (-not ($Proof.runRoot -is [string]) -or [string]::IsNullOrWhiteSpace([string]$Proof.runRoot)) {
        throw 'the admission proof runRoot is required'
    }
    $normalizedRunRoot = ConvertTo-P133CanonicalWindowsPath -Path ([string]$Proof.runRoot) -Label 'runRoot'
    if (-not ($Proof.subjectAccount -is [string]) -or [string]::IsNullOrWhiteSpace([string]$Proof.subjectAccount)) {
        throw 'the admission proof subjectAccount is required'
    }
    if (-not ($Proof.subjectSid -is [string]) -or ([string]$Proof.subjectSid -notmatch '^S-1-5-21-[0-9]+-[0-9]+-[0-9]+-[0-9]+\z')) {
        throw 'the admission proof subjectSid must be a user account SID'
    }
    $subjectSidText = [string]$Proof.subjectSid
    $normalizedSubjectSid = $subjectSidText.ToUpperInvariant()
    if ([string]::Equals($normalizedSubjectSid, 'S-1-1-0', [System.StringComparison]::Ordinal) -or
        [string]::Equals($normalizedSubjectSid, 'S-1-5-18', [System.StringComparison]::Ordinal) -or
        [string]::Equals($normalizedSubjectSid, 'S-1-5-32-544', [System.StringComparison]::Ordinal)) {
        throw 'the admission proof subjectSid names a built-in principal'
    }
    if (-not ($Proof.identityDomainDigest -is [string]) -or -not ($Proof.identityDomainDigest -cmatch '^sha256:[0-9a-f]{64}\z')) {
        throw 'the admission proof identityDomainDigest is not a valid hash'
    }
    if (-not ($Proof.fourSlotDomainDigest -is [string]) -or -not ($Proof.fourSlotDomainDigest -cmatch '^sha256:[0-9a-f]{64}\z')) {
        throw 'the admission proof fourSlotDomainDigest is not a valid hash'
    }
    if ([string]::Equals([string]$Proof.identityDomainDigest, [string]$Proof.fourSlotDomainDigest, [System.StringComparison]::Ordinal)) {
        throw 'the admission proof identity-domain and four-slot digests must differ'
    }
    if (-not ($Proof.slotResults -is [System.Array])) {
        throw 'the admission proof slotResults must be an array of four slots'
    }
    $slots = @($Proof.slotResults)
    if ($slots.Count -ne 4) {
        throw 'the admission proof slotResults must carry exactly four slots'
    }
    $roleNames = @('parent directory', 'policy directory', 'artifact', 'anchor')
    $roleKinds = @('dir', 'dir', 'file', 'file')
    $slotFields = @('role', 'path', 'kind', 'rightsProbed', 'granted')
    $seenRoles = @{}
    $normalizedPaths = @('', '', '', '')
    foreach ($slot in $slots) {
        Assert-P133ExactProperties -Object $slot -Expected $slotFields -Label 'admission proof slotResult'
        if (-not ($slot.role -is [string])) {
            throw 'an admission proof slotResult role must be a string'
        }
        $roleIndex = -1
        for ($index = 0; $index -lt $roleNames.Count; $index++) {
            if ([string]::Equals([string]$slot.role, $roleNames[$index], [System.StringComparison]::Ordinal)) {
                $roleIndex = $index
                break
            }
        }
        if ($roleIndex -lt 0) {
            throw 'an admission proof slotResult carries an unknown role'
        }
        if ($seenRoles.ContainsKey($roleIndex)) {
            throw 'the admission proof slotResults repeats a role'
        }
        $seenRoles[$roleIndex] = $true
        if (-not ($slot.kind -is [string]) -or (-not [string]::Equals([string]$slot.kind, $roleKinds[$roleIndex], [System.StringComparison]::Ordinal))) {
            throw 'an admission proof slotResult kind disagrees with its role'
        }
        if (-not ($slot.path -is [string]) -or [string]::IsNullOrWhiteSpace([string]$slot.path)) {
            throw 'an admission proof slotResult path is required'
        }
        $normalizedPaths[$roleIndex] = ConvertTo-P133CanonicalWindowsPath -Path ([string]$slot.path) -Label 'slotResult path'
        if (-not (Test-P133IntegerValue $slot.rightsProbed) -or ([int]$slot.rightsProbed -ne 7)) {
            throw 'an admission proof slotResult rightsProbed must be 7'
        }
        if (-not (Test-P133IntegerValue $slot.granted) -or ([int]$slot.granted -ne 0)) {
            throw 'an admission proof slotResult granted must be 0'
        }
    }
    Assert-P133PathKeyEquals -Left $normalizedPaths[0] -Right $normalizedRunRoot -Message 'the admission proof parent directory slot path must equal runRoot'
    $policyParent = [System.IO.Path]::GetDirectoryName($normalizedPaths[1])
    if ([string]::IsNullOrEmpty($policyParent)) {
        throw 'the admission proof policy directory slot path must be a direct child of runRoot'
    }
    Assert-P133PathKeyEquals -Left $policyParent -Right $normalizedRunRoot -Message 'the admission proof policy directory slot path must be a direct child of runRoot'
    $artifactParent = [System.IO.Path]::GetDirectoryName($normalizedPaths[2])
    if ([string]::IsNullOrEmpty($artifactParent)) {
        throw 'the admission proof artifact slot path must be a direct child of the policy directory'
    }
    Assert-P133PathKeyEquals -Left $artifactParent -Right $normalizedPaths[1] -Message 'the admission proof artifact slot path must be a direct child of the policy directory'
    $anchorParent = [System.IO.Path]::GetDirectoryName($normalizedPaths[3])
    if ([string]::IsNullOrEmpty($anchorParent)) {
        throw 'the admission proof anchor slot path must be a direct child of the policy directory'
    }
    Assert-P133PathKeyEquals -Left $anchorParent -Right $normalizedPaths[1] -Message 'the admission proof anchor slot path must be a direct child of the policy directory'
    $artifactKey = ConvertTo-P133PathComparisonKey -Path $normalizedPaths[2]
    $anchorKey = ConvertTo-P133PathComparisonKey -Path $normalizedPaths[3]
    if ([string]::Equals($artifactKey, $anchorKey, [System.StringComparison]::Ordinal)) {
        throw 'the admission proof artifact and anchor slot paths must differ'
    }
    $bindingFields = @('source', 'accountMatchesSpec', 'elevated')
    Assert-P133ExactProperties -Object $Proof.tokenBinding -Expected $bindingFields -Label 'admission proof tokenBinding'
    if (-not ($Proof.tokenBinding.source -is [string]) -or (-not [string]::Equals([string]$Proof.tokenBinding.source, 'proofrail/agent-runner', [System.StringComparison]::Ordinal))) {
        throw 'the admission proof tokenBinding.source must be proofrail/agent-runner'
    }
    if (-not ($Proof.tokenBinding.accountMatchesSpec -is [bool]) -or (-not $Proof.tokenBinding.accountMatchesSpec)) {
        throw 'the admission proof tokenBinding.accountMatchesSpec must be true'
    }
    if (-not ($Proof.tokenBinding.elevated -is [bool]) -or (-not $Proof.tokenBinding.elevated)) {
        throw 'the admission proof tokenBinding.elevated must be true'
    }
    if (-not ($Proof.refusal -is [bool])) {
        throw 'the admission proof refusal must be an explicit boolean'
    }
    if ($Proof.refusal) {
        throw 'a refusal proof is refusal evidence only; it can never be installed as admission state'
    }
    $resolvedSubject = Resolve-P116SubjectSid -SubjectSid $subjectSidText
    if (-not [string]::Equals($resolvedSubject.Value, $subjectSidText, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw 'the admission proof subjectSid does not match the resolved subject SID'
    }
    $resolvedAccount = Resolve-P116SubjectSid -AccountName ([string]$Proof.subjectAccount)
    if (-not [string]::Equals([string]$resolvedAccount.Value, [string]$resolvedSubject.Value, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw 'the admission proof subjectAccount does not resolve to subjectSid'
    }
    # P133 r1 6 Medium: the subject SID must belong to a LOCAL SAM user account.
    # Get-LocalUser only queries the local account database, so an AD domain
    # account sharing the S-1-5-21 prefix is refused here (fail-closed).
    $localUsers = @()
    try {
        $localUsers = @(Get-LocalUser -SID $resolvedSubject -ErrorAction Stop)
    } catch {
        throw ('the admission proof subjectSid is not a local account SID: ' + $_.Exception.Message)
    }
    if ($localUsers.Count -ne 1 -or $null -eq $localUsers[0] -or $null -eq $localUsers[0].SID) {
        throw 'the admission proof subjectSid is not a local account SID'
    }
    if (-not ($localUsers[0].SID -is [System.Security.Principal.SecurityIdentifier])) {
        throw 'the admission proof subjectSid is not a local account SID'
    }
    if (-not [string]::Equals([string]$localUsers[0].SID.Value, $subjectSidText, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw 'the admission proof subjectSid is not a local account SID'
    }
    $operatorSid = Get-P116OperatorSid
    if (($resolvedSubject -eq $operatorSid) -or [string]::Equals($subjectSidText, [string]$operatorSid.Value, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw 'the admission proof subjectSid names the current operator'
    }
}

function Read-P133StateDocument {
    param([string]$Path)
    $document = Read-P133JsonDocument -Path $Path
    Assert-P133AdmissionProof -Proof $document
    return $document
}

function Assert-P133AdmissionWitness {
    param($Witness)
    $fields = @(
        'schemaVersion', 'kind', 'proofSha256', 'elevated', 'managedTokenBound',
        'identityDomainObserved', 'fourSlotDomainObserved', 'refusalInjectionsRefused',
        'applyIdempotent', 'revertZeroDifference', 'residueZero'
    )
    Assert-P133ExactProperties -Object $Witness -Expected $fields -Label 'admission witness'
    if (-not (Test-P133IntegerValue $Witness.schemaVersion) -or ([int]$Witness.schemaVersion -ne 1)) {
        throw 'the admission witness schemaVersion must be 1'
    }
    if (-not ($Witness.kind -is [string]) -or (-not [string]::Equals([string]$Witness.kind, 'admission-proof-witness', [System.StringComparison]::Ordinal))) {
        throw 'the admission witness kind must be admission-proof-witness'
    }
    if (-not ($Witness.proofSha256 -is [string]) -or -not ([string]$Witness.proofSha256 -cmatch '^[0-9a-fA-F]{64}\z')) {
        throw 'the admission witness proofSha256 must be a 64-character hexadecimal digest'
    }
    $booleanFields = @(
        'elevated', 'managedTokenBound', 'identityDomainObserved', 'fourSlotDomainObserved',
        'refusalInjectionsRefused', 'applyIdempotent', 'revertZeroDifference', 'residueZero'
    )
    foreach ($field in $booleanFields) {
        $value = $Witness.PSObject.Properties[$field].Value
        if (-not ($value -is [bool])) {
            throw ('the admission witness {0} must be an explicit boolean' -f $field)
        }
        if (-not $value) {
            throw ('the admission witness {0} must be true' -f $field)
        }
    }
}

function Read-P133WitnessDocument {
    param([string]$Path)
    $document = Read-P133JsonDocument -Path $Path
    Assert-P133AdmissionWitness -Witness $document
    return $document
}

$actionCount = 0
if ($Set) {
    $actionCount = $actionCount + 1
}
if ($Clear) {
    $actionCount = $actionCount + 1
}
if ($Status) {
    $actionCount = $actionCount + 1
}
if ($actionCount -ne 1) {
    Write-P133JsonLine ([pscustomobject]@{ ok = $false; error = 'exactly one of -Set, -Clear or -Status is required' })
    exit 1
}
if ((-not $Set) -and (-not [string]::IsNullOrWhiteSpace($ProofPath))) {
    Write-P133JsonLine ([pscustomobject]@{ ok = $false; error = '-ProofPath is only valid with -Set' })
    exit 1
}
if ((-not $Set) -and (-not [string]::IsNullOrWhiteSpace($WitnessPath))) {
    Write-P133JsonLine ([pscustomobject]@{ ok = $false; error = '-WitnessPath is only valid with -Set' })
    exit 1
}

if ($Set) {
    if ([string]::IsNullOrWhiteSpace($ProofPath)) {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'set'; error = '-ProofPath is required with -Set' })
        exit 1
    }
    if ([string]::IsNullOrWhiteSpace($WitnessPath)) {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'set'; error = '-WitnessPath is required with -Set' })
        exit 1
    }
    $proofFile = Get-P116NormalizedPath -Path $ProofPath
    if (-not (Test-Path -LiteralPath $proofFile -PathType Leaf)) {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'set'; error = 'the proof file does not exist' })
        exit 1
    }
    $witnessFile = Get-P116NormalizedPath -Path $WitnessPath
    if (-not (Test-Path -LiteralPath $witnessFile -PathType Leaf)) {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'set'; error = 'the witness file does not exist' })
        exit 1
    }
    try {
        $witness = Read-P133WitnessDocument -Path $witnessFile
        $proofRead = Read-P133JsonDocumentWithBytes -Path $proofFile
        $proof = $proofRead.Document
        Assert-P133AdmissionProof -Proof $proof
        $proofSha256 = Get-P133BytesSha256 -Bytes $proofRead.Bytes
        if (-not [string]::Equals($proofSha256, [string]$witness.proofSha256, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw 'the admission witness proofSha256 does not match the proof file digest'
        }
        $stateFull = Resolve-P133StatePath -Override $StatePath
        $parent = [System.IO.Path]::GetDirectoryName($stateFull)
        if ([string]::IsNullOrWhiteSpace($parent)) {
            throw 'the admission state path has no parent directory'
        }
        Assert-P133StateChainNotReparse -StatePath $stateFull
        # P133 fix12: the script never creates directories. A missing parent
        # directory is refused before any directory or file is created; the
        # parent is then opened, verified by handle and used as the relative
        # root for the atomic create/replace.
        if (-not (Test-Path -LiteralPath $parent -PathType Container)) {
            throw 'the admission state parent directory does not exist; refusing to create any directory or file'
        }
        Assert-P133StateChainNotReparse -StatePath $stateFull
        Assert-P133FinalPathMatches -Path $parent -Label 'admission state parent directory' -IsDirectory
        if (Test-Path -LiteralPath $stateFull) {
            if (-not (Test-Path -LiteralPath $stateFull -PathType Leaf)) {
                throw 'the admission state path exists but is not a regular file'
            }
        }
        $parentFull = [System.IO.Path]::GetFullPath($parent)
        $stateFileName = [System.IO.Path]::GetFileName($stateFull)
        if ([string]::IsNullOrWhiteSpace($stateFileName)) {
            throw 'the admission state path has no file name'
        }
        $tempFileName = '.agent-runner-admission.' + [System.Guid]::NewGuid().ToString('N') + '.tmp'
        $stateJson = ($proof | ConvertTo-Json -Depth 8)
        $stateJson = $stateJson.Replace("`r`n", "`n")
        $stateEncoding = New-Object System.Text.UTF8Encoding($false)
        $stateBytes = $stateEncoding.GetBytes($stateJson)
        # P133 fix12: validate the exact pending bytes before the atomic
        # replace: 1..262144 byte bound, no BOM, strict UTF-8, the custom JSON
        # parser (duplicate keys) and the admission proof validator. A pending
        # document that fails any check never touches the existing state file.
        $pendingState = ConvertFrom-P133JsonBytes -Bytes $stateBytes -Label 'admission state JSON'
        Assert-P133AdmissionProof -Proof $pendingState.Document
        # P146 R-1 (stop-1 ruling, option A): the write door runs after every
        # existing validation (witness, proof, hash binding, parent path checks
        # and pending bytes) so existing refusals keep their precedence, and
        # before the atomic write so a refused call never touches the state
        # file. Gate 1 measures TokenElevation through Test-P116Elevated;
        # Gate 2 enumerates the managed credential (no secret read) and requires
        # proof.subjectAccount to be bound to proofrail/agent-runner. The two
        # measured facts are cross-checked against the witness flags; the
        # 11-field witness closed set itself is unchanged.
        $elevatedMeasured = Test-P116Elevated
        if (-not $elevatedMeasured) {
            throw 'P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session'
        }
        if ((-not ($witness.elevated -is [bool])) -or (-not $witness.elevated)) {
            throw 'P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session'
        }
        Initialize-P133CredentialBinding
        $bindingMeasured = [bool][P133.CredentialBinding]::IsSubjectBound([string]$proof.subjectAccount)
        if (-not $bindingMeasured) {
            throw 'the admission proof subjectAccount is not bound to the proofrail/agent-runner credential'
        }
        if ((-not ($witness.managedTokenBound -is [bool])) -or (-not $witness.managedTokenBound)) {
            throw 'the admission proof subjectAccount is not bound to the proofrail/agent-runner credential'
        }
        Initialize-P133PathBinding
        [P133.PathBinding]::WriteStateAtomically($parentFull, $stateFileName, $tempFileName, $stateBytes)
        Assert-P133FinalPathMatches -Path $stateFull -Label 'admission state file'
        $null = Read-P133StateDocument -Path $stateFull
        Write-P133JsonLine ([pscustomobject]@{
            ok = $true
            action = 'set'
            written = $true
            statePath = $stateFull
            subjectAccount = [string]$proof.subjectAccount
            subjectSid = [string]$proof.subjectSid
            kind = [string]$proof.kind
        })
        exit 0
    } catch {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'set'; error = $_.Exception.Message })
        exit 1
    }
}

if ($Clear) {
    try {
        $stateFull = Resolve-P133StatePath -Override $StatePath
        Assert-P133StateChainNotReparse -StatePath $stateFull
        if (-not (Test-Path -LiteralPath $stateFull)) {
            Write-P133JsonLine ([pscustomobject]@{ ok = $true; action = 'clear'; cleared = $false; exists = $false; statePath = $stateFull })
            exit 0
        }
        if (-not (Test-Path -LiteralPath $stateFull -PathType Leaf)) {
            throw 'the admission state path exists but is not a regular file'
        }
        Assert-P133FinalPathMatches -Path $stateFull -Label 'admission state file'
        Initialize-P133PathBinding
        $deleted = [bool][P133.PathBinding]::DeleteVerifiedFile($stateFull)
        if (-not $deleted) {
            Write-P133JsonLine ([pscustomobject]@{ ok = $true; action = 'clear'; cleared = $false; exists = $false; statePath = $stateFull })
            exit 0
        }
        if (Test-Path -LiteralPath $stateFull) {
            throw 'the admission state file still exists after deletion'
        }
        Write-P133JsonLine ([pscustomobject]@{ ok = $true; action = 'clear'; cleared = $true; exists = $false; statePath = $stateFull })
        exit 0
    } catch {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'clear'; cleared = $false; error = $_.Exception.Message })
        exit 1
    }
}

if ($Status) {
    try {
        $stateFull = Resolve-P133StatePath -Override $StatePath
    } catch {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'status'; exists = $false; valid = $false; error = $_.Exception.Message })
        exit 1
    }
    try {
        Assert-P133StateChainNotReparse -StatePath $stateFull
    } catch {
        $failure = $_.Exception.Message
        $exists = $false
        try {
            $exists = [bool](Test-Path -LiteralPath $stateFull)
        } catch {
            $exists = $false
        }
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'status'; exists = $exists; valid = $false; statePath = $stateFull; error = $failure })
        exit 1
    }
    if (-not (Test-Path -LiteralPath $stateFull)) {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'status'; exists = $false; valid = $false; statePath = $stateFull })
        exit 1
    }
    try {
        if (-not (Test-Path -LiteralPath $stateFull -PathType Leaf)) {
            throw 'the admission state path exists but is not a regular file'
        }
        Assert-P133FinalPathMatches -Path $stateFull -Label 'admission state file'
        $document = Read-P133StateDocument -Path $stateFull
        Write-P133JsonLine ([pscustomobject]@{
            ok = $true
            action = 'status'
            exists = $true
            valid = $true
            statePath = $stateFull
            subjectAccount = [string]$document.subjectAccount
            subjectSid = [string]$document.subjectSid
            kind = [string]$document.kind
        })
        exit 0
    } catch {
        Write-P133JsonLine ([pscustomobject]@{ ok = $false; action = 'status'; exists = $true; valid = $false; statePath = $stateFull; error = $_.Exception.Message })
        exit 1
    }
}
