# P116 S2-ACL-PROVISION: shared library for the frozen-policy ACL provisioning discipline.
#
# One source of truth for: the elevated-token gate, subject resolution, the baseline
# snapshot, the target DACL computation (apply), the baseline DACL restore (revert),
# the read-back verification and the diff classification. The apply, revert and
# rehearsal scripts only orchestrate; they never re-implement an ACL rule.
#
# Discipline (mirrors B2-EXTERNAL-ENFORCEMENT section 4): every machine change is
# paired (apply + revert), compared against a baseline snapshot, and rehearsed before
# it is trusted. Aligned with the P116 stop-1 ruling:
#   - the deny subject is the DEDICATED account SID only (a restricted token keeps the
#     operator's user SID, so denying it would also deny the operator);
#   - deny rights mirror installSourceDirectoryMutationRights / installSourceFileMutationRights
#     one by one (directory 7 rights incl. FILE_DELETE_CHILD, file 7 rights), never TRAVERSE/READ;
#   - the run root deny is applied to the run root object itself and NEVER inherits
#     (inheritance would reach the run-workspace); the policy directory deny inherits;
#   - the run-workspace gets an explicit (OI)(CI)M allow.
# No password or any other secret is accepted or emitted by this library.

Set-StrictMode -Version 2.0
$ErrorActionPreference = 'Stop'

# Windows PowerShell 5.1 launched from a PowerShell 7 session inherits a PSModulePath
# that only lists the 7.x modules; the 5.1 host then fails to load its own Security
# module (format-data collision) and Get-Acl is unavailable. Under 5.1 the path is
# replaced with the host's own roots; PowerShell 6+ keeps its path unchanged.
if ($PSVersionTable.PSVersion.Major -lt 6) {
    $env:PSModulePath = (@((Join-Path $PSHOME 'Modules'), (Join-Path $env:ProgramFiles 'WindowsPowerShell\Modules')) -join ';')
}
if (-not (Get-Command Get-Acl -ErrorAction SilentlyContinue)) {
    throw 'Get-Acl is unavailable even after restoring the host module path'
}

if (-not ('P116.Token' -as [type])) {
    Add-Type -Namespace 'P116' -Name 'Token' -MemberDefinition @'
[StructLayout(LayoutKind.Sequential)]
public struct TOKEN_ELEVATION { public UInt32 TokenIsElevated; }

[DllImport("kernel32.dll", SetLastError = true)]
public static extern IntPtr GetCurrentProcess();

[DllImport("advapi32.dll", SetLastError = true)]
public static extern bool OpenProcessToken(IntPtr processHandle, UInt32 desiredAccess, out IntPtr tokenHandle);

[DllImport("advapi32.dll", SetLastError = true)]
public static extern bool GetTokenInformation(IntPtr tokenHandle, int tokenInformationClass, out TOKEN_ELEVATION tokenInformation, UInt32 tokenInformationLength, out UInt32 returnLength);

[DllImport("kernel32.dll", SetLastError = true)]
public static extern bool CloseHandle(IntPtr handle);

[DllImport("advapi32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
public static extern bool LookupAccountSid(string systemName, IntPtr sid, System.Text.StringBuilder name, ref UInt32 nameLength, System.Text.StringBuilder domain, ref UInt32 domainLength, out int sidUse);
'@
}

# SID_NAME_USE values (winnt.h): 1 = SidTypeUser. Anything else - a group, an
# alias, a service or an unknown SID - is not a manageable subject: denying a group
# silently denies every member (the operator included), and denying an unknown SID
# protects nobody.
function Test-P116UserSid {
    param([System.Security.Principal.SecurityIdentifier]$Sid)
    $bytes = New-Object byte[] ($Sid.BinaryLength)
    $Sid.GetBinaryForm($bytes, 0)
    $pointer = [System.Runtime.InteropServices.Marshal]::AllocHGlobal($bytes.Length)
    try {
        [System.Runtime.InteropServices.Marshal]::Copy($bytes, 0, $pointer, $bytes.Length)
        # Two-call contract: the sizing call fails with ERROR_INSUFFICIENT_BUFFER and
        # fills the required name/domain lengths; only the second call with real
        # buffers can report the SID_NAME_USE. A single null-buffer call always
        # returns false, which would reject every subject including a valid user.
        $nameLength = [uint32]0
        $domainLength = [uint32]0
        $use = [int]0
        [void][P116.Token]::LookupAccountSid($null, $pointer, $null, [ref]$nameLength, $null, [ref]$domainLength, [ref]$use)
        if ($nameLength -eq 0) {
            # Not even the sizing call could name this SID: it does not resolve.
            return $false
        }
        $nameBuilder = New-Object System.Text.StringBuilder ([int]$nameLength)
        $domainBuilder = New-Object System.Text.StringBuilder ([int][Math]::Max($domainLength, 1))
        $ok = [P116.Token]::LookupAccountSid($null, $pointer, $nameBuilder, [ref]$nameLength, $domainBuilder, [ref]$domainLength, [ref]$use)
        if (-not $ok) {
            return $false
        }
        return ($use -eq 1)
    } finally {
        [System.Runtime.InteropServices.Marshal]::FreeHGlobal($pointer)
    }
}

# TokenElevation, not the Administrators SID (a UAC-filtered token carries that SID
# deny-only). Real administrator rights are what setting a DACL for another account
# and creating a probe account need.
function Test-P116Elevated {
    $process = [P116.Token]::GetCurrentProcess()
    $token = [IntPtr]::Zero
    if (-not [P116.Token]::OpenProcessToken($process, 0x0008, [ref]$token)) {
        return $false
    }
    try {
        $elevation = New-Object P116.Token+TOKEN_ELEVATION
        $returned = [uint32]0
        $ok = [P116.Token]::GetTokenInformation($token, 20, [ref]$elevation, [uint32][System.Runtime.InteropServices.Marshal]::SizeOf($elevation), [ref]$returned)
        if (-not $ok) {
            return $false
        }
        return ($elevation.TokenIsElevated -ne 0)
    } finally {
        [void][P116.Token]::CloseHandle($token)
    }
}

function Assert-P116Admin {
    if (-not (Test-P116Elevated)) {
        throw 'P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session'
    }
}

# Canonical absolute path without a trailing separator, except for a volume root
# (C:\) where the separator is the root itself and must stay.
function Get-P116NormalizedPath {
    param([string]$Path)
    $full = [System.IO.Path]::GetFullPath($Path)
    $root = [System.IO.Path]::GetPathRoot($full)
    if ($full.TrimEnd('\', '/') -ne $root.TrimEnd('\', '/')) {
        $full = $full.TrimEnd('\', '/')
    }
    return $full
}

# The operator SID, used to refuse a subject that would lock the operator out.
function Get-P116OperatorSid {
    $identity = [System.Security.Principal.WindowsIdentity]::GetCurrent()
    return $identity.User
}

# Resolves the deny subject. Exactly one of -AccountName / -SubjectSid is required.
# Refusals are deliberate: the operator SID, World, SYSTEM and the built-in
# Administrators group would either lock the operator out or deny everyone.
function Resolve-P116SubjectSid {
    param(
        [string]$AccountName = '',
        [string]$SubjectSid = ''
    )
    $hasAccount = -not [string]::IsNullOrWhiteSpace($AccountName)
    $hasSid = -not [string]::IsNullOrWhiteSpace($SubjectSid)
    if ($hasAccount -eq $hasSid) {
        throw 'exactly one of -AccountName or -SubjectSid is required'
    }
    if ($hasAccount) {
        try {
            $account = New-Object System.Security.Principal.NTAccount($AccountName)
            $resolved = $account.Translate([System.Security.Principal.SecurityIdentifier])
        } catch {
            throw ('the account {0} cannot be resolved to a SID; nothing was changed' -f $AccountName)
        }
    } else {
        try {
            $resolved = New-Object System.Security.Principal.SecurityIdentifier($SubjectSid)
        } catch {
            throw ('the subject SID {0} is not a well-formed SID; nothing was changed' -f $SubjectSid)
        }
    }
    if ($resolved -eq (Get-P116OperatorSid)) {
        throw 'refusing to deny the operator SID: the operator owns the tree and must keep full control (restricted tokens keep the operator user SID)'
    }
    if ($resolved.IsWellKnown([System.Security.Principal.WellKnownSidType]::WorldSid)) {
        throw 'refusing to deny Everyone (S-1-1-0): it would deny every principal, not one managed subject'
    }
    if ($resolved.IsWellKnown([System.Security.Principal.WellKnownSidType]::LocalSystemSid)) {
        throw 'refusing to deny SYSTEM'
    }
    if ($resolved.IsWellKnown([System.Security.Principal.WellKnownSidType]::BuiltinAdministratorsSid)) {
        throw 'refusing to deny the built-in Administrators group'
    }
    if (-not (Test-P116UserSid -Sid $resolved)) {
        throw ('the subject {0} is not an existing user account SID; group, service and unknown SIDs are refused' -f $resolved.Value)
    }
    return $resolved
}

# The deny rights, mirrored one by one from installSourceFileMutationRights and
# installSourceDirectoryMutationRights. TRAVERSE and every READ right stay out.
function Get-P116DenyRights {
    param([bool]$IsDirectory)
    if ($IsDirectory) {
        # .NET spells FILE_ADD_FILE as WriteData and FILE_ADD_SUBDIRECTORY as
        # AppendData; there are no AddFile / AddSubdirectory enum members.
        return [int]([System.Security.AccessControl.FileSystemRights]::WriteData -bor
            [System.Security.AccessControl.FileSystemRights]::AppendData -bor
            [System.Security.AccessControl.FileSystemRights]::DeleteSubdirectoriesAndFiles -bor
            [System.Security.AccessControl.FileSystemRights]::WriteAttributes -bor
            [System.Security.AccessControl.FileSystemRights]::Delete -bor
            [System.Security.AccessControl.FileSystemRights]::ChangePermissions -bor
            [System.Security.AccessControl.FileSystemRights]::TakeOwnership)
    }
    return [int]([System.Security.AccessControl.FileSystemRights]::WriteData -bor
        [System.Security.AccessControl.FileSystemRights]::AppendData -bor
        [System.Security.AccessControl.FileSystemRights]::WriteExtendedAttributes -bor
        [System.Security.AccessControl.FileSystemRights]::WriteAttributes -bor
        [System.Security.AccessControl.FileSystemRights]::Delete -bor
        [System.Security.AccessControl.FileSystemRights]::ChangePermissions -bor
        [System.Security.AccessControl.FileSystemRights]::TakeOwnership)
}

function Get-P116WorkspaceAllowMask {
    # [FileSystemRights]::Modify = 0x301BF. Windows persists an allow ACE with the
    # SYNCHRONIZE bit added, so the read-back rights are 0x1301BF; the exact-rule test
    # accepts both spellings rather than comparing to a value Windows never stores.
    return [int][System.Security.AccessControl.FileSystemRights]::Modify
}

# The DACL-only spelling this object OWNS: explicit ACEs plus its own inheritance
# protection state. Inherited ACEs are excluded on purpose. Writing the full
# descriptor back would materialize the inherited ACEs as explicit ones (the
# INHERITED_ACE flag cannot be set), so the re-read descriptor would differ from the
# baseline even though nothing semantic changed. Restoring the explicit DACL lets the
# parent supply the inherited part again, exactly as before.
function Get-P116ExplicitDaclSddl {
    param(
        [string]$Path,
        [bool]$IsDirectory
    )
    $acl = Get-Acl -LiteralPath $Path
    if ($IsDirectory) {
        $explicit = New-Object System.Security.AccessControl.DirectorySecurity
    } else {
        $explicit = New-Object System.Security.AccessControl.FileSecurity
    }
    foreach ($rule in $acl.GetAccessRules($true, $false, [System.Security.Principal.SecurityIdentifier])) {
        $explicit.AddAccessRule($rule)
    }
    if ($acl.AreAccessRulesProtected) {
        $explicit.SetAccessRuleProtection($true, $false)
    }
    $rendered = $explicit.GetSecurityDescriptorSddlForm([System.Security.AccessControl.AccessControlSections]::Access)
    if ([string]::IsNullOrEmpty($rendered)) {
        # An empty explicit DACL still has to be spelled as a DACL section so the
        # restore never turns into a null-DACL (null and empty are both "everyone",
        # but only the empty one can be compared back against the baseline).
        return 'D:'
    }
    return $rendered
}

# True when the object already carries the EXACT explicit ACE this rule would add
# (same subject, type, right mask, inheritance and propagation). Apply uses it to
# stay idempotent: adding a duplicate ACE would change the DACL on every run.
function Test-P116ExactExplicitRule {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid,
        [int]$Mask,
        [System.Security.AccessControl.InheritanceFlags]$Inheritance,
        [System.Security.AccessControl.PropagationFlags]$Propagation,
        [System.Security.AccessControl.AccessControlType]$Type
    )
    $acl = Get-Acl -LiteralPath $Path
    foreach ($rule in $acl.GetAccessRules($true, $false, [System.Security.Principal.SecurityIdentifier])) {
        if ($rule.AccessControlType -ne $Type) {
            continue
        }
        if ($rule.IdentityReference.Value -ne $Sid.Value) {
            continue
        }
        if ([int]$rule.FileSystemRights -ne $Mask) {
            # Windows adds SYNCHRONIZE when it persists an allow ACE; accept that one
            # documented spelling in addition to the exact mask, and nothing else.
            $synchronized = $Mask -bor [int][System.Security.AccessControl.FileSystemRights]::Synchronize
            if (($Type -ne [System.Security.AccessControl.AccessControlType]::Allow) -or ([int]$rule.FileSystemRights -ne $synchronized)) {
                continue
            }
        }
        if ($rule.InheritanceFlags -ne $Inheritance) {
            continue
        }
        if ($rule.PropagationFlags -ne $Propagation) {
            continue
        }
        return $true
    }
    return $false
}

# The deny read-back is an EXACT assertion, not a coverage one. A superset mask would
# also deny TRAVERSE / READ bits the ruling excludes, and an InheritOnly ACE would
# leave the object itself unprotected; a "covers" test cannot see either because the
# guard probes would still be denied. Exact mask + expected inheritance + no
# propagation is what the apply step actually promises.
function Test-P116DenyPresent {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid,
        [bool]$IsDirectory,
        [bool]$Inherited
    )
    $mask = Get-P116DenyRights -IsDirectory $IsDirectory
    $inheritance = [System.Security.AccessControl.InheritanceFlags]::None
    if ($Inherited) {
        $inheritance = [System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit
    }
    return (Test-P116ExactExplicitRule -Path $Path -Sid $Sid -Mask $mask -Inheritance $inheritance -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny))
}

function Test-P116AllowPresent {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid,
        [int]$Mask
    )
    return (Test-P116ExactExplicitRule -Path $Path -Sid $Sid -Mask $Mask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit) -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Allow))
}

# The workspace must not carry a deny for the subject at all: an explicit deny would
# win over the Modify allow and break the run-workspace the candidate needs.
function Test-P116DenyAbsent {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid
    )
    $acl = Get-Acl -LiteralPath $Path
    foreach ($rule in $acl.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier])) {
        if ($rule.AccessControlType -ne [System.Security.AccessControl.AccessControlType]::Deny) {
            continue
        }
        if ($rule.IdentityReference.Value -eq $Sid.Value) {
            return $false
        }
    }
    return $true
}

# The slot must carry exactly the expected explicit deny set and no other deny for
# the subject. The policy directory carries TWO complementary ACEs: the directory
# mask (inheriting to every child) and, InheritOnly, the FILE mask. The second one
# exists because the directory mask has no FILE_WRITE_EA bit, so a file created after
# provisioning would otherwise inherit no deny for that right.
function Test-P116OnlyExpectedDeny {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid,
        [bool]$IsDirectory,
        [bool]$Inherited
    )
    $dirMask = Get-P116DenyRights -IsDirectory $true
    $fileMask = Get-P116DenyRights -IsDirectory $false
    $containerFlags = [System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit
    $noneFlags = [System.Security.AccessControl.InheritanceFlags]::None
    $noPropagation = [System.Security.AccessControl.PropagationFlags]::None

    $expected = New-Object System.Collections.Generic.List[object]
    if (-not $IsDirectory) {
        $expected.Add([pscustomobject]@{ mask = $fileMask; inheritance = $noneFlags; propagation = $noPropagation })
    } elseif ($Inherited) {
        $expected.Add([pscustomobject]@{ mask = $dirMask; inheritance = $containerFlags; propagation = $noPropagation })
        $expected.Add([pscustomobject]@{ mask = $fileMask; inheritance = [System.Security.AccessControl.InheritanceFlags]::ObjectInherit; propagation = [System.Security.AccessControl.PropagationFlags]::InheritOnly })
    } else {
        $expected.Add([pscustomobject]@{ mask = $dirMask; inheritance = $noneFlags; propagation = $noPropagation })
    }

    $acl = Get-Acl -LiteralPath $Path
    $explicitRules = New-Object System.Collections.Generic.List[object]
    foreach ($rule in $acl.GetAccessRules($true, $false, [System.Security.Principal.SecurityIdentifier])) {
        if ($rule.AccessControlType -eq [System.Security.AccessControl.AccessControlType]::Deny -and $rule.IdentityReference.Value -eq $Sid.Value) {
            $explicitRules.Add($rule)
        }
    }
    if ($explicitRules.Count -ne $expected.Count) {
        return $false
    }
    foreach ($want in $expected) {
        $found = $false
        foreach ($rule in $explicitRules) {
            if (([int]$rule.FileSystemRights -eq $want.mask) -and ($rule.InheritanceFlags -eq $want.inheritance) -and ($rule.PropagationFlags -eq $want.propagation)) {
                $found = $true
                break
            }
        }
        if (-not $found) {
            return $false
        }
    }

    $inheritedCount = 0
    $seenDirectoryMask = $false
    $seenFileMask = $false
    foreach ($rule in $acl.GetAccessRules($false, $true, [System.Security.Principal.SecurityIdentifier])) {
        if ($rule.AccessControlType -ne [System.Security.AccessControl.AccessControlType]::Deny) {
            continue
        }
        if ($rule.IdentityReference.Value -ne $Sid.Value) {
            continue
        }
        if ($IsDirectory) {
            return $false
        }
        # A file inherits the two policy-directory masks. Anything else is a deny the
        # provisioning did not write.
        $mask = [int]$rule.FileSystemRights
        if ($mask -eq $dirMask) {
            $seenDirectoryMask = $true
        } elseif ($mask -eq $fileMask) {
            $seenFileMask = $true
        } else {
            return $false
        }
        $inheritedCount++
    }
    if (-not $IsDirectory) {
        if ($acl.AreAccessRulesProtected) {
            # A protected file carries its own explicit deny only; zero inherited is
            # expected and the explicit assertion above already covers it.
            if ($inheritedCount -ne 0) {
                return $false
            }
        } else {
            # An unprotected file must show BOTH inherited masks: the directory mask
            # alone lacks FILE_WRITE_EA, so accepting it would not prove that a file
            # created later inherits the full file rights.
            if (-not ($seenDirectoryMask -and $seenFileMask)) {
                return $false
            }
            if ($inheritedCount -ne 2) {
                return $false
            }
        }
    }
    return $true
}

# Walks every ancestor of the run root and reports the ones carrying a deny ACE for
# the subject. A deny above the matrix (for example a TRAVERSE deny on the probe
# root) would make the workspace unreachable while every slot assertion stays green.
function Get-P116AncestorDenyHits {
    param(
        [string]$Path,
        [System.Security.Principal.SecurityIdentifier]$Sid
    )
    $hits = New-Object System.Collections.Generic.List[string]
    # Do NOT trim the trailing separator: GetDirectoryName keeps it only for a volume
    # root (C:\), and trimming would turn C:\ into the drive-relative C: (the drive's
    # current directory rather than its root). A caller-supplied trailing separator is
    # removed by the normalizer instead, so the run root itself is never an ancestor.
    $current = [System.IO.Path]::GetDirectoryName((Get-P116NormalizedPath -Path $Path))
    while (-not [string]::IsNullOrEmpty($current)) {
        $acl = Get-Acl -LiteralPath $current -ErrorAction SilentlyContinue
        if ($null -eq $acl) {
            # An unreadable ancestor is a refusal, not a skip: its effective rights are
            # unknown and the workspace could be unreachable.
            $hits.Add($current + ' (unreadable ACL)')
        } else {
            foreach ($rule in $acl.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier])) {
                if ($rule.AccessControlType -eq [System.Security.AccessControl.AccessControlType]::Deny -and $rule.IdentityReference.Value -eq $Sid.Value) {
                    $hits.Add($current)
                    break
                }
            }
        }
        $current = [System.IO.Path]::GetDirectoryName($current)
    }
    return $hits.ToArray()
}

# One slot of the observed object set.
function New-P116ObjectSlot {
    param([string]$Role, [string]$Path, [string]$Kind)
    $exists = Test-Path -LiteralPath $Path
    $slot = [pscustomobject]@{
        role   = $Role
        path   = $Path
        kind   = $Kind
        exists = $exists
        sddl   = $null
        dacl   = $null
    }
    if ($exists) {
        $slot.sddl = (Get-Acl -LiteralPath $Path).Sddl
        $slot.dacl = Get-P116ExplicitDaclSddl -Path $Path -IsDirectory ($Kind -eq 'dir')
    }
    return $slot
}

# Takes the baseline snapshot. It is recorded BEFORE any change (B2 order).
function New-P116Snapshot {
    param(
        [string]$RunRoot,
        [string]$PolicyDirectory,
        [string[]]$ArtifactPaths,
        [string[]]$AnchorPaths,
        [string]$WorkspacePath,
        [string]$ControlPath,
        [string]$SubjectAccount,
        [System.Security.Principal.SecurityIdentifier]$SubjectSid
    )
    $objects = New-Object System.Collections.Generic.List[object]
    $objects.Add((New-P116ObjectSlot -Role 'run-root' -Path $RunRoot -Kind 'dir'))
    $objects.Add((New-P116ObjectSlot -Role 'policy-directory' -Path $PolicyDirectory -Kind 'dir'))
    foreach ($path in $ArtifactPaths) {
        $objects.Add((New-P116ObjectSlot -Role 'artifact' -Path $path -Kind 'file'))
    }
    foreach ($path in $AnchorPaths) {
        $objects.Add((New-P116ObjectSlot -Role 'anchor' -Path $path -Kind 'file'))
    }
    $objects.Add((New-P116ObjectSlot -Role 'workspace' -Path $WorkspacePath -Kind 'dir'))
    if (-not [string]::IsNullOrWhiteSpace($ControlPath)) {
        $objects.Add((New-P116ObjectSlot -Role 'control' -Path $ControlPath -Kind 'dir'))
    }
    return [pscustomobject]@{
        schemaVersion = 1
        takenAtUtc    = (Get-Date).ToUniversalTime().ToString('o')
        subjectAccount = $SubjectAccount
        subjectSid    = $SubjectSid.Value
        runRootPath   = $RunRoot
        policyDirectory = $PolicyDirectory
        objects       = $objects.ToArray()
    }
}

# Lays out the object set from the baseline. Used by revert and by the diff.
function Get-P116SnapshotObjects {
    param($Snapshot)
    return @($Snapshot.objects)
}

# Applies one ACL change only when the target differs from the current DACL, which
# makes the operation idempotent by construction. Returns 'applied' or 'unchanged'.
function Invoke-P116AddRule {
    param(
        [string]$Path,
        [bool]$IsDirectory,
        [System.Security.AccessControl.FileSystemAccessRule]$Rule,
        [string]$Role
    )
    $current = Get-Acl -LiteralPath $Path
    $target = Get-Acl -LiteralPath $Path
    $target.AddAccessRule($Rule)
    if ($target.Sddl -eq $current.Sddl) {
        return [pscustomobject]@{ role = $Role; action = 'unchanged' }
    }
    Set-Acl -LiteralPath $Path -AclObject $target
    return [pscustomobject]@{ role = $Role; action = 'applied' }
}

# Reverts one object to the DACL recorded in the baseline (the exact inverse).
function Invoke-P116RestoreDacl {
    param([string]$Path, [bool]$IsDirectory, [string]$DaclSddl)
    if ($IsDirectory) {
        $security = New-Object System.Security.AccessControl.DirectorySecurity
    } else {
        $security = New-Object System.Security.AccessControl.FileSecurity
    }
    $security.SetSecurityDescriptorSddlForm($DaclSddl)
    Set-Acl -LiteralPath $Path -AclObject $security
}

# Removes the auto-inherited (AI) DACL control flag from an SDDL spelling. Windows
# sets AI whenever the DACL was written explicitly, so the raw spelling of an
# unchanged object can differ from its baseline by this flag alone.
function Get-P116ComparableSddl {
    param([string]$Sddl)
    if ([string]::IsNullOrEmpty($Sddl)) {
        return ''
    }
    $match = [regex]::Match($Sddl, 'D:([A-Z]*)')
    if (-not $match.Success) {
        return $Sddl
    }
    $flags = $match.Groups[1].Value
    if (-not $flags.Contains('AI')) {
        return $Sddl
    }
    $cleaned = $flags.Replace('AI', '')
    return ($Sddl.Substring(0, $match.Index) + 'D:' + $cleaned + $Sddl.Substring($match.Index + $match.Length))
}

# Compares two snapshots object by object: existence plus the whole security
# descriptor must match byte for byte (after the AI normalization). Identity gates
# refuse a comparison across a different run root or a different subject (B2
# containerName gate).
function Compare-P116Snapshot {
    param($Baseline, $Current)
    if ($Baseline.runRootPath -ne $Current.runRootPath) {
        throw ('the baseline belongs to run root {0}, not {1}' -f $Baseline.runRootPath, $Current.runRootPath)
    }
    if ($Baseline.subjectSid -ne $Current.subjectSid) {
        throw ('the baseline belongs to subject {0}, not {1}' -f $Baseline.subjectSid, $Current.subjectSid)
    }
    $differences = New-Object System.Collections.Generic.List[string]
    $currentByRole = @{}
    foreach ($slot in $Current.objects) {
        $currentByRole[$slot.role + '|' + $slot.path] = $slot
    }
    foreach ($baseSlot in $Baseline.objects) {
        $key = $baseSlot.role + '|' + $baseSlot.path
        if (-not $currentByRole.ContainsKey($key)) {
            $differences.Add(('{0}: object-missing' -f $baseSlot.role))
            continue
        }
        $currentSlot = $currentByRole[$key]
        if ([bool]$baseSlot.exists -ne [bool]$currentSlot.exists) {
            $differences.Add(('{0}: existence-changed' -f $baseSlot.role))
            continue
        }
        if (-not $baseSlot.exists) {
            continue
        }
        # Compare the whole descriptor with ONE normalization: the auto-inherited
        # (AI) DACL control flag. Writing an explicit DACL makes Windows set AI, so
        # the raw spelling differs by that flag even when the security meaning is the
        # same. Every other difference - an inherited ACE that failed to re-apply, a
        # changed explicit ACE, a different owner - still shows up.
        $baselineComparable = Get-P116ComparableSddl -Sddl ([string]$baseSlot.sddl)
        $currentComparable = Get-P116ComparableSddl -Sddl ([string]$currentSlot.sddl)
        if ($baselineComparable -ne $currentComparable) {
            $differences.Add(('{0}: sddl-changed' -f $baseSlot.role))
        }
    }
    foreach ($currentSlot in $Current.objects) {
        $key = $currentSlot.role + '|' + $currentSlot.path
        $found = $false
        foreach ($baseSlot in $Baseline.objects) {
            if (($baseSlot.role + '|' + $baseSlot.path) -eq $key) {
                $found = $true
                break
            }
        }
        if (-not $found) {
            $differences.Add(('{0}: object-added' -f $currentSlot.role))
        }
    }
    return $differences.ToArray()
}

# Refuses to write through a final path component that is a reparse point. The
# parent chain is validated by the caller (rehearsal); this closes the last link:
# a summary.json / result JSON that is itself a junction or symlink would redirect
# the write outside the rehearsal directory.
function Assert-P116WritableFile {
    param([string]$Path)
    $parent = [System.IO.Path]::GetDirectoryName($Path)
    if ([string]::IsNullOrEmpty($parent) -or -not (Test-Path -LiteralPath $parent -PathType Container)) {
        throw ('the parent directory of {0} does not exist; refusing the write' -f $Path)
    }
    if (Test-Path -LiteralPath $Path) {
        $attributes = (Get-Item -LiteralPath $Path -Force).Attributes
        if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('the target {0} is a reparse point; refusing to write through it' -f $Path)
        }
    }
}

# JSON artifacts are UTF-8 WITHOUT a BOM and LF-only (repo convention for .json).
function Write-P116JsonFile {
    param([string]$Path, $Object)
    Assert-P116WritableFile -Path $Path
    $json = ($Object | ConvertTo-Json -Depth 8)
    $json = $json.Replace("`r`n", "`n")
    $encoding = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($Path, $json, $encoding)
}

function Read-P116JsonFile {
    param([string]$Path)
    $text = [System.IO.File]::ReadAllText($Path)
    return ($text | ConvertFrom-Json)
}

function Write-P116TextFile {
    param([string]$Path, [string]$Text)
    Assert-P116WritableFile -Path $Path
    $normalized = $Text.Replace("`r`n", "`n")
    $encoding = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($Path, $normalized, $encoding)
}

# Safely decides whether a path carries the P116 rehearsal ownership marker.
# Any read error is a refusal: a path that cannot be read is never treated as owned.
# Path must be a syntactically valid literal path; a malformed path makes Test-Path
# throw, which is intentionally left to the caller (the marker path is always built
# from Join-Path with fixed literals).
function Test-P116MarkerOwned {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$MarkerText
    )
    $state = [pscustomobject]@{ owned = $false; reason = 'absent' }
    if (-not (Test-Path -LiteralPath $Path)) {
        return $state
    }
    try {
        $attributes = [System.IO.File]::GetAttributes($Path)
        if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            $state.reason = 'read-error: the marker is a reparse point'
            return $state
        }
        $content = [System.IO.File]::ReadAllText($Path)
    } catch {
        $state.reason = 'read-error: ' + $_.Exception.Message
        return $state
    }
    if ($content.Trim() -eq $MarkerText) {
        $state.owned = $true
        $state.reason = 'match'
    } else {
        $state.reason = 'mismatch'
    }
    return $state
}

# Writes the result JSON to disk when allowed, and ALWAYS guarantees a
# machine-parseable '<Kind>-json: <json>' line on stdout when the file was not written.
# The fallback line goes through Write-Output: call sites must invoke this helper
# as a plain statement (never assign its output), so the line reaches stdout
# alongside the trailing "<script>-failed:" line. The helper itself returns nothing.
function Write-P116ResultOrStdout {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)]$Object,
        [string]$Kind = 'result',
        [bool]$AllowWrite = $true,
        [string]$Refusal = ''
    )
    $written = $false
    if ($AllowWrite) {
        try {
            Write-P116JsonFile -Path $Path -Object $Object
            $written = $true
        } catch {
            $Object.error = $Object.error + ' [' + $Kind + '-not-written: ' + $_.Exception.Message + ']'
        }
    } else {
        $Object.error = $Object.error + ' [' + $Kind + '-not-written: ' + $Refusal + ']'
    }
    if (-not $written) {
        $json = ''
        try {
            $json = ($Object | ConvertTo-Json -Depth 6).Replace("`r`n", "`n")
        } catch {
            $json = '{"ok":false,"error":"fallback serialization failed"}'
        }
        Write-Output ($Kind + '-json: ' + $json)
    }
}
