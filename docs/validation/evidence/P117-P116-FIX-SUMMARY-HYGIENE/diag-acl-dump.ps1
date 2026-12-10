# P117 diagnostic (READ-ONLY w.r.t. product code): replay the 3b competing-grant state
# and dump the real SDDL / icacls form of every guarded object.
#
# RUN FROM AN ELEVATED POWERSHELL (dump only; nothing under tools/ or internal/ is edited):
#   powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P117-P116-FIX-SUMMARY-HYGIENE\diag-acl-dump.ps1 > tmp\P117-P116-FIX-SUMMARY-HYGIENE\diag-acl-dump.txt 2>&1
#
# Why: the elevated leg stopped at p116_acl_rehearsal_windows_test.go:285 with
#   policy directory 4, artifact 5, anchor 5 obtainable mutation rights.
# That arithmetic equals exactly what the injected Modify grants confer, which means the
# deny contributed nothing at those objects. This script answers ONE question with bytes:
#   after apply-policy-acl.ps1, do the three objects carry an EXPLICIT deny ACE
#   (type=D, not inherited), and what does it turn into after the four grants?
#
# Safety: the tree lives at <SystemDrive>\pfrail-diag-<pid> (a disposable volume-root
# sibling, never a real project path), every object is created and removed by this script,
# the ACL subject is the local Guest SID (a real user SID that the subject gate accepts and
# that owns nothing here), and the tree is deleted in a finally block.

[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

$hostModules = Join-Path $PSHOME 'Modules'
$currentModules = ($env:PSModulePath -split ';')
if (($PSVersionTable.PSVersion.Major -lt 6) -or ($currentModules -notcontains $hostModules)) {
    $env:PSModulePath = (@($hostModules, (Join-Path $env:ProgramFiles 'WindowsPowerShell\Modules')) -join ';')
}

if (-not ('P117.Token' -as [type])) {
    Add-Type -Namespace 'P117' -Name 'Token' -MemberDefinition @'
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
'@
}

function Test-P117Elevated {
    $process = [P117.Token]::GetCurrentProcess()
    $token = [IntPtr]::Zero
    if (-not [P117.Token]::OpenProcessToken($process, 0x0008, [ref]$token)) { return $false }
    try {
        $elevation = New-Object P117.Token+TOKEN_ELEVATION
        $returned = [uint32]0
        $ok = [P117.Token]::GetTokenInformation($token, 20, [ref]$elevation, [uint32][System.Runtime.InteropServices.Marshal]::SizeOf($elevation), [ref]$returned)
        if (-not $ok) { return $false }
        return ($elevation.TokenIsElevated -ne 0)
    } finally {
        [void][P117.Token]::CloseHandle($token)
    }
}

if (-not (Test-P117Elevated)) {
    Write-Output 'diag: REFUSED - this session is not elevated (launch an elevated PowerShell and retry)'
    exit 2
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$scriptDir = Join-Path $repoRoot 'tools\agent-probe\s2-acl'
$applyScript = Join-Path $scriptDir 'apply-policy-acl.ps1'
$revertScript = Join-Path $scriptDir 'revert-policy-acl.ps1'
$baseDir = Join-Path $repoRoot 'tmp\P117-P116-FIX-SUMMARY-HYGIENE\diag-state'

$subjectSid = ''
try {
    $guestAccount = New-Object System.Security.Principal.NTAccount($env:COMPUTERNAME, 'Guest')
    $subjectSid = $guestAccount.Translate([System.Security.Principal.SecurityIdentifier]).Value
} catch {
    $subjectSid = ''
}
if ($subjectSid -eq '') {
    Write-Output 'diag: REFUSED - the local Guest account SID could not be resolved'
    exit 3
}

$tree = Join-Path $env:SystemDrive ('pfrail-diag-' + $PID)
$runRoot = Join-Path $tree 'run-root'
$policyDirectory = Join-Path $runRoot 'agent-runner-policy'
$workspace = Join-Path $runRoot 'workspace'
$replay = Join-Path $runRoot 'agent-runner-replay'
$artifactPath = Join-Path $policyDirectory 't.s.1.policy.json'
$anchorPath = Join-Path $policyDirectory 't.s.1.anchor.json'

function Write-Dump {
    param([string]$Phase, [string[]]$Paths)
    Write-Output ''
    Write-Output ('===== ' + $Phase + ' =====')
    foreach ($path in $Paths) {
        Write-Output ('--- ' + $path)
        if (-not (Test-Path -LiteralPath $path)) {
            Write-Output '  <absent>'
            continue
        }
        try {
            $acl = Get-Acl -LiteralPath $path
        } catch {
            Write-Output ('  <acl unreadable: ' + $_.Exception.GetType().Name + '>')
            continue
        }
        Write-Output ('  sddl: ' + $acl.Sddl)
        Write-Output ('  owner: ' + $acl.Owner + ' | daclProtected: ' + $acl.AreAccessRulesProtected)
        foreach ($rule in $acl.Access) {
            $mask = ('{0:X8}' -f [int]$rule.FileSystemRights)
            Write-Output ('  ace type=' + $rule.AccessControlType + ' sid=' + $rule.IdentityReference + ' mask=0x' + $mask + ' inh=' + $rule.InheritanceFlags + ' prop=' + $rule.PropagationFlags + ' inherited=' + $rule.IsInherited)
        }
        foreach ($line in @(icacls $path 2>&1)) {
            Write-Output ('  icacls| ' + $line)
        }
    }
}

function Invoke-ChildScript {
    param([string]$ScriptPath, [string[]]$Arguments, [string]$Tag)
    $quoted = @()
    foreach ($item in $Arguments) {
        $quoted += ('"' + $item + '"')
    }
    $commandLine = 'powershell -NoProfile -ExecutionPolicy Bypass -File "' + $ScriptPath + '" ' + ($quoted -join ' ')
    Write-Output ('--- child[' + $Tag + ']: ' + $commandLine)
    cmd.exe /c $commandLine
    Write-Output ('--- child[' + $Tag + '] exit=' + $LASTEXITCODE)
}

$targets = @($runRoot, $policyDirectory, $artifactPath, $anchorPath)
Write-Output ('diag: subject SID = ' + $subjectSid)
Write-Output ('diag: tree = ' + $tree)

try {
    if (Test-Path -LiteralPath $tree) { Remove-Item -LiteralPath $tree -Recurse -Force }
    $null = New-Item -ItemType Directory -Path $policyDirectory -Force
    $null = New-Item -ItemType Directory -Path $workspace -Force
    $null = New-Item -ItemType Directory -Path $replay -Force
    [System.IO.File]::WriteAllText($artifactPath, '{}', (New-Object System.Text.UTF8Encoding($false)))
    [System.IO.File]::WriteAllText($anchorPath, '{}', (New-Object System.Text.UTF8Encoding($false)))
    if (Test-Path -LiteralPath $baseDir) { Remove-Item -LiteralPath $baseDir -Recurse -Force }
    $null = New-Item -ItemType Directory -Path $baseDir -Force

    Write-Dump -Phase 'PHASE 1 baseline (before apply)' -Paths $targets
    Invoke-ChildScript -ScriptPath $applyScript -Arguments @('-RunRoot', $runRoot, '-SubjectSid', $subjectSid, '-BaseDir', $baseDir) -Tag 'apply'
    Write-Dump -Phase 'PHASE 2 post-apply (this is the decisive dump)' -Paths $targets

    $grants = @(
        [pscustomobject]@{ path = $runRoot; spec = '(OI)(CI)M' },
        [pscustomobject]@{ path = $policyDirectory; spec = '(OI)(CI)M' },
        [pscustomobject]@{ path = $artifactPath; spec = 'M' },
        [pscustomobject]@{ path = $anchorPath; spec = 'M' }
    )
    foreach ($grant in $grants) {
        $grantArg = '"*' + $subjectSid + ':' + $grant.spec + '"'
        $commandLine = 'icacls "' + $grant.path + '" /grant ' + $grantArg
        Write-Output ('--- grant: ' + $commandLine)
        cmd.exe /c ($commandLine + ' 2>&1')
        Write-Output ('--- grant exit=' + $LASTEXITCODE)
    }
    Write-Dump -Phase 'PHASE 3 post-grant (the 3b state)' -Paths $targets

    Invoke-ChildScript -ScriptPath $revertScript -Arguments @('-RunRoot', $runRoot, '-SubjectSid', $subjectSid, '-BaseDir', $baseDir) -Tag 'revert'
    Write-Dump -Phase 'PHASE 4 post-revert' -Paths $targets
} finally {
    $removed = $true
    try {
        if (Test-Path -LiteralPath $tree) { Remove-Item -LiteralPath $tree -Recurse -Force }
    } catch {
        $removed = $false
    }
    Write-Output ''
    Write-Output ('diag-residue: tree=' + $tree + ' exists=' + (Test-Path -LiteralPath $tree) + ' removed=' + $removed)
    Write-Output ('diag-residue: baseDir=' + $baseDir + ' exists=' + (Test-Path -LiteralPath $baseDir))
}

Write-Output 'diag: done'
exit 0
