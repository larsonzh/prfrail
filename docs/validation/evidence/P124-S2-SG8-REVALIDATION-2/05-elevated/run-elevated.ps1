# P124 S2-SG8-REVALIDATION-2: elevated runner (prepared by role 3, executed by the USER).
#
# RUN FROM AN ELEVATED POWERSHELL:
#   powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
#
# One run answers the elevation-only legs of this slice:
#   Guard leg : go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters
#               (must print --- PASS: TestP116AclRehearsalWindows, never --- SKIP;
#                this test carries the A-neg conservation face and drives the
#                s2-acl apply/revert scripts)
#   A1 leg    : go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters
#               (both must print --- PASS: dedicated derivation success face and
#                dedicated-subject refusal face, no fallback)
#   Guard A1  : go test -count=1 -v ./internal/guard -run "<seven P115 dedicated tests>"
#               (P123-style guard-a1 leg; all 7 PASS when elevated)
#
# All output is written byte for byte with cmd /c redirection under this folder.
# The script only RUNS tests; it applies no ACL and creates no probe tree itself.
#
# Isolation: the existing P116 test hard-codes tmp\P116-S2-ACL-PROVISION\rehearsal-guard
# relative to the repository root and this slice must not edit tests. The script
# therefore extracts `git archive <BaselineCommit>` into 05-elevated\isolated-repo
# and runs all three elevated legs there, so the hard-coded path resolves inside
# this P124 folder. The real workspace's tmp\P116-S2-ACL-PROVISION is never written
# or removed. On a failed guard leg the isolated copy is retained at its original
# path for inspection; on a confirmed pass the rehearsal directory is moved to
# 05-elevated\rehearsal-guard and the isolated copy is removed.
[CmdletBinding()]
param(
    [string]$BaselineCommit = 'da971f2'
)

$ErrorActionPreference = 'Stop'

$hostModules = Join-Path $PSHOME 'Modules'
$currentModules = ($env:PSModulePath -split ';')
if (($PSVersionTable.PSVersion.Major -lt 6) -or ($currentModules -notcontains $hostModules)) {
    $env:PSModulePath = (@($hostModules, (Join-Path $env:ProgramFiles 'WindowsPowerShell\Modules')) -join ';')
}

if (-not ('P124.Token' -as [type])) {
    Add-Type -Namespace 'P124' -Name 'Token' -MemberDefinition @'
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
    $process = [P124.Token]::GetCurrentProcess()
    $token = [IntPtr]::Zero
    if (-not [P124.Token]::OpenProcessToken($process, 0x0008, [ref]$token)) { return $false }
    try {
        $elevation = New-Object P124.Token+TOKEN_ELEVATION
        $returned = [uint32]0
        $ok = [P124.Token]::GetTokenInformation($token, 20, [ref]$elevation, [uint32][System.Runtime.InteropServices.Marshal]::SizeOf($elevation), [ref]$returned)
        if (-not $ok) { return $false }
        return ($elevation.TokenIsElevated -ne 0)
    }
    finally {
        [void][P124.Token]::CloseHandle($token)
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

$outDir = $PSScriptRoot
$repoRoot = $null
$probe = $PSScriptRoot
while ($probe) {
    if (Test-Path -LiteralPath (Join-Path $probe 'go.mod')) {
        $repoRoot = $probe
        break
    }
    $parent = Split-Path -Parent $probe
    if (-not $parent -or $parent -eq $probe) { break }
    $probe = $parent
}
if (-not $repoRoot) {
    Write-Output 'run-elevated: REFUSED - repository root (go.mod) not found from script path'
    exit 4
}
Set-Location $repoRoot
$cleanupErrors = @()

# Pre-run isolation (review r2 finding 1): the existing P116 rehearsal test
# hard-codes tmp\P116-S2-ACL-PROVISION\rehearsal-guard relative to the repo root
# (p116_acl_rehearsal_windows_test.go:207) and this slice must not edit tests.
# Run the elevated legs in a disposable tracked-tree copy produced by
# `git archive HEAD`, so the hard-coded path resolves INSIDE this P124 folder
# and the real workspace's tmp\P116-S2-ACL-PROVISION is never touched or removed.
if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    Write-Output 'run-elevated: REFUSED - git is not on PATH in this elevated session'
    exit 4
}
$baselineRequested = $BaselineCommit
$baselineFullRaw = & git -C $repoRoot rev-parse --verify ($baselineRequested + '^{commit}') 2>$null
if ($LASTEXITCODE -ne 0 -or -not $baselineFullRaw) {
    Write-Output ('run-elevated: REFUSED - baseline commit cannot be resolved: ' + $baselineRequested)
    exit 6
}
$baselineFull = ([string]($baselineFullRaw | Select-Object -First 1)).Trim()
$expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'
if ($baselineFull -ne $expectedBaselineFull) {
    Write-Output ('run-elevated: REFUSED - baseline commit must resolve exactly to ' + $expectedBaselineFull + ' (got ' + $baselineFull + ')')
    exit 6
}
$headAtRunRaw = & git -C $repoRoot rev-parse HEAD 2>$null
if ($LASTEXITCODE -ne 0 -or -not $headAtRunRaw) {
    Write-Output 'run-elevated: REFUSED - cannot resolve HEAD'
    exit 6
}
$headAtRun = ([string]($headAtRunRaw | Select-Object -First 1)).Trim()
& git -C $repoRoot merge-base --is-ancestor $baselineFull HEAD
if ($LASTEXITCODE -ne 0) {
    Write-Output ('run-elevated: REFUSED - baseline commit is not an ancestor of HEAD: ' + $baselineFull)
    exit 6
}
$codeDirty = & git -C $repoRoot status --porcelain --untracked-files=all -- internal tools go.mod go.sum 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Output 'run-elevated: REFUSED - git status failed while checking source equivalence with the baseline'
    exit 6
}
if (@($codeDirty).Count -gt 0) {
    Write-Output 'run-elevated: REFUSED - uncommitted/untracked source paths under internal/tools/go.mod/go.sum; source tree must match the archived baseline'
    exit 6
}
$baselineDiff = & git -C $repoRoot diff --name-only $baselineFull -- internal tools go.mod go.sum 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Output 'run-elevated: REFUSED - git diff against the baseline failed'
    exit 6
}
if (@($baselineDiff).Count -gt 0) {
    Write-Output ('run-elevated: REFUSED - working tree source differs from baseline commit ' + $baselineFull)
    exit 6
}

$isolatedRoot = Join-Path $outDir 'isolated-repo'
$isolatedZip = Join-Path $outDir 'isolated-repo.zip'
$rehearsalDest = Join-Path $outDir 'rehearsal-guard'
$guardOut = Join-Path $outDir 'elevated-guard-test.txt'
$a1Out = Join-Path $outDir 'elevated-a1-tests.txt'
$guardA1Out = Join-Path $outDir 'guard-a1.txt'
$summaryPath = Join-Path $outDir 'elevated-summary.json'
foreach ($existing in @($isolatedRoot, $isolatedZip, $rehearsalDest, $guardOut, $a1Out, $guardA1Out, $summaryPath)) {
    if (Test-Path -LiteralPath $existing) {
        Write-Output ('run-elevated: REFUSED - existing path or prior output will not be overwritten (archive old outputs before retry): ' + $existing)
        exit 5
    }
}

& git -C $repoRoot archive --format=zip $baselineFull -o $isolatedZip
if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $isolatedZip)) {
    Write-Output ('run-elevated: REFUSED - git archive of baseline failed: ' + $baselineFull)
    exit 7
}
try {
    Expand-Archive -LiteralPath $isolatedZip -DestinationPath $isolatedRoot -Force -ErrorAction Stop
}
catch {
    Write-Output ('run-elevated: REFUSED - expand isolated archive failed (archive retained): ' + $_.Exception.Message)
    exit 7
}
try {
    Remove-Item -LiteralPath $isolatedZip -Force -ErrorAction Stop
}
catch {
    $cleanupErrors += ('archive-remove-error:' + $_.Exception.Message)
}

$env:GOTOOLCHAIN = 'local'
Push-Location -LiteralPath $isolatedRoot
$pushed = $true

$guardOut = Join-Path $outDir 'elevated-guard-test.txt'
cmd.exe /c ('go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters > "' + $guardOut + '" 2>&1')
$guardExit = $LASTEXITCODE
$guardSkipFound = $false
$guardPassFound = $false
if (Test-Path -LiteralPath $guardOut) {
    if (Select-String -Path $guardOut -Pattern '--- SKIP' -Quiet) { $guardSkipFound = $true }
    if (Select-String -Path $guardOut -Pattern '--- PASS: TestP116AclRehearsalWindows(\s|$)' -Quiet) { $guardPassFound = $true }
}

# Move the rehearsal artifacts only after a confirmed passing guard leg (which
# includes a successful paired revert). On failure, keep the entire isolated copy
# at its original path for inspection and report the failure; never overwrite
# existing evidence.
$guardOk = (($guardExit -eq 0) -and $guardPassFound -and (-not $guardSkipFound))
$isolatedRehearsal = Join-Path $isolatedRoot 'tmp\P116-S2-ACL-PROVISION\rehearsal-guard'
$rehearsalCaptured = $false
$rehearsalRelocationError = ''
if ($guardOk) {
    if (Test-Path -LiteralPath $isolatedRehearsal) {
        try {
            Move-Item -LiteralPath $isolatedRehearsal -Destination $rehearsalDest -ErrorAction Stop
            $rehearsalCaptured = $true
        }
        catch {
            $rehearsalRelocationError = $_.Exception.Message
        }
    }
    else {
        $rehearsalRelocationError = 'guard leg passed but isolated rehearsal-guard directory was not found'
    }
}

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

$guardA1Out = Join-Path $outDir 'guard-a1.txt'
$guardA1Pattern = 'TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestStartManagedDedicatedNeverFallsBackWindows|TestDeriveManagedIdentityTokenDedicatedAccountPinMismatchWindows|TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows|TestDeriveManagedIdentityTokenDedicatedUnusableSecretWindows|TestDeriveManagedIdentityTokenDedicatedWithoutCredentialWindows|TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows'
cmd.exe /c ('go test -count=1 -v ./internal/guard -run "' + $guardA1Pattern + '" > "' + $guardA1Out + '" 2>&1')
$guardA1Exit = $LASTEXITCODE
$guardA1PassCount = 0
$guardA1SkipCount = 0
$guardA1FailCount = 0
if (Test-Path -LiteralPath $guardA1Out) {
    $guardA1Text = [IO.File]::ReadAllText($guardA1Out)
    $guardA1PassCount = ([regex]::Matches($guardA1Text, '(?m)^--- PASS: ')).Count
    $guardA1SkipCount = ([regex]::Matches($guardA1Text, '(?m)^--- SKIP: ')).Count
    $guardA1FailCount = ([regex]::Matches($guardA1Text, '(?m)^--- FAIL: ')).Count
}

if ($pushed) { Pop-Location; $pushed = $false }
$isolatedCleaned = $false
$isolatedRetained = $false
if ($rehearsalCaptured) {
    $removed = $false
    $removeError = ''
    for ($attempt = 1; $attempt -le 5; $attempt++) {
        try {
            Remove-Item -LiteralPath $isolatedRoot -Recurse -Force -ErrorAction Stop
            $removed = $true
            break
        }
        catch {
            $removeError = $_.Exception.Message
            if ($attempt -lt 5) { Start-Sleep -Milliseconds 300 }
        }
    }
    if ($removed) {
        $isolatedCleaned = $true
    }
    else {
        $cleanupErrors += ('isolated-remove-error:' + $removeError)
    }
}
else {
    $isolatedRetained = (Test-Path -LiteralPath $isolatedRoot)
}

$residue = @()
try {
    $leftoverDirs = @(Get-ChildItem -LiteralPath ($env:SystemDrive + '\') -Directory -Filter 'pfrail-policy-probe-*' -ErrorAction Stop)
    foreach ($dir in $leftoverDirs) { $residue += ('dir:' + $dir.FullName) }
}
catch {
    $cleanupErrors += ('dir-check-error:' + $_.Exception.Message)
}
try {
    $probeUsers = @(Get-LocalUser -ErrorAction Stop | Where-Object { $_.Name -like 'pfrail_t_*' })
    foreach ($user in $probeUsers) { $residue += ('user:' + $user.Name) }
}
catch {
    $cleanupErrors += ('user-check-error:' + $_.Exception.Message)
}
$residualCreds = @()
try {
    $cmdkeyLines = & cmdkey /list 2>$null
    if ($LASTEXITCODE -ne 0) {
        $cleanupErrors += ('credential-check-exit:' + $LASTEXITCODE)
    }
    else {
        $residualCreds = @($cmdkeyLines | Select-String -SimpleMatch 'proofrail/probe')
    }
}
catch {
    $cleanupErrors += ('credential-check-error:' + $_.Exception.Message)
}

$skipFound = ($guardSkipFound -or $a1SkipFound -or ($guardA1SkipCount -gt 0))
$passFound = ($guardPassFound -and $a1DerivePassFound -and $a1RefusalPassFound)
$ok = (($guardExit -eq 0) -and ($a1Exit -eq 0) -and ($guardA1Exit -eq 0) -and $passFound -and (-not $skipFound) -and ($guardA1PassCount -eq 7) -and ($guardA1FailCount -eq 0) -and ($residue.Count -eq 0) -and ($residualCreds.Count -eq 0) -and ($cleanupErrors.Count -eq 0) -and $rehearsalCaptured -and ($rehearsalRelocationError -eq '') -and $isolatedCleaned -and (-not $isolatedRetained))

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
    },
    [pscustomobject][ordered]@{
        id = 'guard-a1'
        command = 'go test -count=1 -v ./internal/guard -run "' + $guardA1Pattern + '"'
        file = $guardA1Out
        exit = $guardA1Exit
        passCount = $guardA1PassCount
        skipCount = $guardA1SkipCount
        failCount = $guardA1FailCount
    }
)

$summary = [pscustomobject][ordered]@{
    ok = $ok
    atUtc = (Get-Date).ToUniversalTime().ToString('o')
    guardExit = $guardExit
    a1Exit = $a1Exit
    guardA1Exit = $guardA1Exit
    passFound = $passFound
    skipFound = $skipFound
    guardPassFound = $guardPassFound
    a1DerivePassFound = $a1DerivePassFound
    a1RefusalPassFound = $a1RefusalPassFound
    guardA1PassCount = $guardA1PassCount
    support = @{
        scripts = @(
            'tools/agent-probe/s2-acl/apply-policy-acl.ps1',
            'tools/agent-probe/s2-acl/revert-policy-acl.ps1',
            'tools/agent-probe/s2-acl/p116-acl-lib.ps1',
            'tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1'
        )
        note = 'the P116 rehearsal test drives the four s2-acl scripts itself; this package invokes the test'
    }
    legs = $legs
    residue = $residue
    residualCreds = $residualCreds
    cleanupErrors = $cleanupErrors
    baselineCommitRequested = $baselineRequested
    baselineCommitFull = $baselineFull
    headAtRun = $headAtRun
    isolatedSource = 'git archive ' + $baselineFull + ' (source paths internal/tools/go.mod/go.sum verified clean vs baseline)'
    isolatedCleaned = $isolatedCleaned
    isolatedRetained = $isolatedRetained
    rehearsalCaptured = $rehearsalCaptured
    rehearsalRelocationError = $rehearsalRelocationError
    elevated = $true
}
$summaryPath = Join-Path $outDir 'elevated-summary.json'
$json = ($summary | ConvertTo-Json -Depth 8).Replace("`r`n", "`n")
[System.IO.File]::WriteAllText($summaryPath, $json, (New-Object System.Text.UTF8Encoding($false)))

Write-Output ('run-elevated: ok=' + $ok + ' guardExit=' + $guardExit + ' a1Exit=' + $a1Exit + ' guardA1Exit=' + $guardA1Exit + ' passFound=' + $passFound + ' skipFound=' + $skipFound + ' guardA1Pass=' + $guardA1PassCount + ' rehearsalCaptured=' + $rehearsalCaptured + ' isolatedCleaned=' + $isolatedCleaned + ' isolatedRetained=' + $isolatedRetained + ' residue=' + ($residue -join ','))
Write-Output ('summary: ' + $summaryPath)
if (-not $ok) { exit 1 }
exit 0
