# P121 S2-SG8-REVALIDATION: elevated runner (prepared by role 3, executed by the USER).
#
# RUN FROM AN ELEVATED POWERSHELL:
#   powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P121-S2-SG8-REVALIDATION\05-elevated\run-elevated.ps1
#
# One run answers the two elevation-only questions of this slice:
#   Guard leg : go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters
#               (must print --- PASS: TestP116AclRehearsalWindows, never --- SKIP;
#                this test carries the A-neg conservation face)
#   A1 leg    : go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters
#               (both must print --- PASS: the dedicated derivation success face,
#                and the dedicated-subject refusal face where a derivation failure
#                must REFUSE and never fall back to the operator token)
#
# All output is written byte for byte with cmd /c redirection under this folder.
# The script only RUNS tests; it applies no ACL and creates no probe tree itself.
# A cleanup check reports leftover pfrail-p121-* directories and pfrail_t_* local
# probe accounts (the adapter test is expected to remove its own account).
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

$hostModules = Join-Path $PSHOME 'Modules'
$currentModules = ($env:PSModulePath -split ';')
if (($PSVersionTable.PSVersion.Major -lt 6) -or ($currentModules -notcontains $hostModules)) {
    $env:PSModulePath = (@($hostModules, (Join-Path $env:ProgramFiles 'WindowsPowerShell\Modules')) -join ';')
}

if (-not ('P121.Token' -as [type])) {
    Add-Type -Namespace 'P121' -Name 'Token' -MemberDefinition @'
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

function Test-Elevated {
    $process = [P121.Token]::GetCurrentProcess()
    $token = [IntPtr]::Zero
    if (-not [P121.Token]::OpenProcessToken($process, 0x0008, [ref]$token)) { return $false }
    try {
        $elevation = New-Object P121.Token+TOKEN_ELEVATION
        $returned = [uint32]0
        $ok = [P121.Token]::GetTokenInformation($token, 20, [ref]$elevation, [uint32][System.Runtime.InteropServices.Marshal]::SizeOf($elevation), [ref]$returned)
        if (-not $ok) { return $false }
        return ($elevation.TokenIsElevated -ne 0)
    }
    finally {
        [void][P121.Token]::CloseHandle($token)
    }
}

if (-not (Test-Elevated)) {
    Write-Output 'run-elevated: REFUSED - this session is not elevated (launch an elevated PowerShell and retry)'
    exit 2
}

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Output 'run-elevated: REFUSED - the go toolchain is not on PATH in this elevated session'
    exit 4
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
Set-Location $repoRoot
$outDir = $PSScriptRoot

# Guard leg: must PASS and must not SKIP.
$guardOut = Join-Path $outDir 'elevated-guard-test.txt'
cmd.exe /c ('go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters > "' + $guardOut + '" 2>&1')
$guardExit = $LASTEXITCODE
$guardSkipFound = $false
$guardPassFound = $false
if (Test-Path -LiteralPath $guardOut) {
    if (Select-String -Path $guardOut -Pattern '--- SKIP' -Quiet) { $guardSkipFound = $true }
    if (Select-String -Path $guardOut -Pattern '--- PASS: TestP116AclRehearsalWindows(\s|$)' -Quiet) { $guardPassFound = $true }
}

# A1 leg: dedicated derivation success + dedicated-subject refusal (no fallback).
$a1Out = Join-Path $outDir 'elevated-a1-tests.txt'
cmd.exe /c ('go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters > "' + $a1Out + '" 2>&1')
$a1Exit = $LASTEXITCODE
$a1SkipFound = $false
$a1DerivePassFound = $false
$a1RefusalPassFound = $false
if (Test-Path -LiteralPath $a1Out) {
    if (Select-String -Path $a1Out -Pattern '--- SKIP' -Quiet) { $a1SkipFound = $true }
    if (Select-String -Path $a1Out -Pattern '--- PASS: TestDeriveManagedIdentityTokenDedicatedSuccessWindows(\s|$)' -Quiet) { $a1DerivePassFound = $true }
    if (Select-String -Path $a1Out -Pattern '--- PASS: TestManagedPolicyProofRefusedForDedicatedSubjectWindows(\s|$)' -Quiet) { $a1RefusalPassFound = $true }
}

# Residue: probe trees and probe accounts the elevated tests must clean up.
$residue = @()
$leftoverDirs = @(Get-ChildItem -LiteralPath ($env:SystemDrive + '\') -Directory -Filter 'pfrail-p121-*' -ErrorAction SilentlyContinue)
foreach ($dir in $leftoverDirs) { $residue += ('dir:' + $dir.FullName) }
try {
    $probeUsers = @(Get-LocalUser -ErrorAction Stop | Where-Object { $_.Name -like 'pfrail_t_*' })
    foreach ($user in $probeUsers) { $residue += ('user:' + $user.Name) }
}
catch {
    $residue += ('user-check-error:' + $_.Exception.Message)
}

$skipFound = ($guardSkipFound -or $a1SkipFound)
$passFound = ($guardPassFound -and $a1DerivePassFound -and $a1RefusalPassFound)
$ok = (($guardExit -eq 0) -and ($a1Exit -eq 0) -and $passFound -and (-not $skipFound) -and ($residue.Count -eq 0))

$legs = @(
    [pscustomobject][ordered]@{
        id = 'guard'
        command = 'go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters'
        file = $guardOut
        exit = $guardExit
        passFound = $guardPassFound
        skipFound = $guardSkipFound
    },
    [pscustomobject][ordered]@{
        id = 'a1'
        command = 'go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters'
        file = $a1Out
        exit = $a1Exit
        derivePassFound = $a1DerivePassFound
        refusalPassFound = $a1RefusalPassFound
        skipFound = $a1SkipFound
    }
)

$summary = [pscustomobject][ordered]@{
    ok = $ok
    atUtc = (Get-Date).ToUniversalTime().ToString('o')
    guardExit = $guardExit
    a1Exit = $a1Exit
    passFound = $passFound
    skipFound = $skipFound
    guardPassFound = $guardPassFound
    a1DerivePassFound = $a1DerivePassFound
    a1RefusalPassFound = $a1RefusalPassFound
    legs = $legs
    residue = $residue
    elevated = $true
}
$summaryPath = Join-Path $outDir 'elevated-summary.json'
$json = ($summary | ConvertTo-Json -Depth 6).Replace("`r`n", "`n")
[System.IO.File]::WriteAllText($summaryPath, $json, (New-Object System.Text.UTF8Encoding($false)))

Write-Output ('run-elevated: ok=' + $ok + ' guardExit=' + $guardExit + ' a1Exit=' + $a1Exit + ' passFound=' + $passFound + ' skipFound=' + $skipFound + ' residue=' + ($residue -join ','))
Write-Output ('summary: ' + $summaryPath)
if (-not $ok) { exit 1 }
exit 0
