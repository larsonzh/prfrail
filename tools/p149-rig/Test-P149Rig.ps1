# Test-P149Rig.ps1 - hermetic self-test for the P149 launch-identity /
# terminal-closure C6 slot rig.
#
# Builds a synthetic POSITIVE evidence fixture (50 rounds, valid marker/round/
# slot.bin/journal hash chain/plan/cut/reconcile/verdict/payload fixtures) and
# asserts Get-P149Verdict.ps1 exits 0. It then builds NEGATIVE fixture variants
# and asserts Get-P149Verdict.ps1 exits 1 for each one with hashes/chains
# repaired where the mutation targets a semantic field. Static checks cover the
# rig scripts' encoding (UTF-8 BOM + LF), parser validity, the absence of inline
# if-subexpression syntax, and extra-argument rejection on New-P149Evidence.ps1.
# Archive guard checks cover the mandatory matrix\run.log negative case, a
# host-gated round leaf reparse negative case and a static round leaf reparse
# guard assertion. Baseline payload anchors (fixed baseline vs off-baseline
# self-consistent fixture), slot-create mechanism token expectations, the
# orphan/counterexample mixed verdict rules, the missing-mechanism-token
# dual-shell unresolved output, and the Invoke-P149Matrix zero-match artifact
# guard are covered as well.
#
# All temporary fixtures live under the repository tmp slice directory
# (tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\rig-selftest-*) and are removed at the
# end. The script never uses the system TEMP directory and never modifies
# repository files.
#
# PowerShell 5.1 and pwsh 7 compatible. Encoding: UTF-8 with BOM + LF.
# All comments and messages are English.

[CmdletBinding()]
param(
    [string]$RigDir = ''
)

$ErrorActionPreference = 'Stop'

if ([string]::IsNullOrEmpty($RigDir)) {
    $RigDir = $PSScriptRoot
}

$script:P149Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P149Classes = @('launch-identity', 'terminal-closure')
$script:P149PremiseName = 'windows-local-ntfs-fixed-c6slot-process-kill-identity-closure'

# Fixed out-of-package baseline payloads (base64 of the real P149 class
# payload bytes) and their frozen hashes. The positive fixture uses these exact
# bytes; an internally self-consistent off-baseline fixture is a negative case
# that the baseline anchors in Get-P149Verdict.ps1 must reject.
$script:P149LaunchPayloadBase64 = 'eyJpZGVudGl0eSI6eyJpbnRlbnRSZWNvcmRIYXNoIjoic2hhMjU2Ojk0Njc1NDYxMTY2Mzg5YTdlMzJmZTlkYTFlNjQyYzFlMTIzZTEwN2YyZWE5NDFjYmRhNDE2YWI4ZGQ1MWI1M2UiLCJraW5kIjoiYWdlbnQtcnVubmVyLXByb2Nlc3MtaWRlbnRpdHkiLCJsYXVuY2hJZCI6ImxhdW5jaC1yZXF1ZXN0LXAxNDktbGkiLCJwcm9jZXNzSWQiOiJwcm9jZXNzLXN0dWItb25lIiwicmVxdWVzdElkIjoicmVxdWVzdC1wMTQ5LWxpIiwic3RhcnRlZEF0IjoiMjAyNi0wOS0xMVQwODowNTowMVoifSwicmVjb3JkSGFzaCI6InNoYTI1NjozMGE0ZmU0Y2U3ZmRiODM0NDg0MTgwZmUwMjk5ZDI0MjAyYzhjYmZhMDdhMzRkNDFjYzQzOTQ2NzZkNzJhODRjIiwic2NoZW1hVmVyc2lvbiI6IjEuMC4wIn0K'
$script:P149TerminalPayloadBase64 = 'eyJjbG9zdXJlIjp7ImNsb3NlZEF0IjoiMjAyNi0wOS0xMVQwODowNTowMFoiLCJjb21wbGV0aW9uSGFzaCI6InNoYTI1NjpmM2UwYWIyNmY4NzUwYmE2MzdjNmIwM2JiOTU0YmFiYzM3ZDUzNzE1NTM4ODM4YjVkODhjMmU2MGI3MzZiMzNjIiwiaW50ZW50UmVjb3JkSGFzaCI6InNoYTI1NjpmM2Y3MzZhMzhlODMzYjgwYjU5ZDViNTNlOTBkYzRmMTZjZjI0NjA3ZTA1ZmZmZWMxMDE1OTQ0NTQ2NGJlODI0Iiwia2luZCI6ImFnZW50LXJ1bm5lci10ZXJtaW5hbC1jbG9zdXJlIiwicmVxdWVzdElkIjoicmVxdWVzdC1wMTQ5LXRjIiwic2V0dGxlbWVudEVudHJ5SWQiOiJzZXR0bGUtNTVkMDYwMzJmNTAzYzUwMDdkNDYiLCJzZXR0bGVtZW50SWRlbXBvdGVuY3lLZXkiOiJzZXR0bGUtNTVkMDYwMzJmNTAzYzUwMDdkNDYifSwicmVjb3JkSGFzaCI6InNoYTI1NjpkMzVhZjJmMWExNjVjMWJkMDgzZWFhZmEwNmE1ZTYxY2E2Njg3MGM0ZmE5ZDRlMDkxMWM3MGQyN2I0MjY3YWMxIiwic2NoZW1hVmVyc2lvbiI6IjEuMC4wIn0K'
$script:P149LaunchPayloadBytes = [System.Convert]::FromBase64String($script:P149LaunchPayloadBase64)
$script:P149TerminalPayloadBytes = [System.Convert]::FromBase64String($script:P149TerminalPayloadBase64)
$script:P149LaunchPayloadText = [System.Text.Encoding]::UTF8.GetString($script:P149LaunchPayloadBytes)
$script:P149TerminalPayloadText = [System.Text.Encoding]::UTF8.GetString($script:P149TerminalPayloadBytes)
$script:P149LaunchIntentHash = 'sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e'
$script:P149LaunchRecordHash = 'sha256:30a4fe4ce7fdb834484180fe0299d24202c8cbfa07a34d41cc4394676d72a84c'
$script:P149TerminalIntentHash = 'sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824'
$script:P149TerminalCompletionHash = 'sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c'
$script:P149TerminalRecordHash = 'sha256:d35af2f1a165c1bd083eaafa06a5e61ca66870c4fa9d4e0911c70d27b4267ac1'
$script:P149ChecksPassed = 0
$script:P149ChecksTotal = 0

$script:P149RigFull = [System.IO.Path]::GetFullPath($RigDir)
$script:P149VerifierPath = Join-Path $script:P149RigFull 'Get-P149Verdict.ps1'
$script:P149NewEvidencePath = Join-Path $script:P149RigFull 'New-P149Evidence.ps1'
$script:P149InvokeMatrixPath = Join-Path $script:P149RigFull 'Invoke-P149Matrix.ps1'
$script:P149HostExe = [System.Diagnostics.Process]::GetCurrentProcess().MainModule.FileName
$script:P149HostName = [System.IO.Path]::GetFileNameWithoutExtension($script:P149HostExe)
$script:P149HostIsWindowsPowerShell = ($script:P149HostName.ToLowerInvariant() -eq 'powershell')

$script:P149JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P149JsonSupportsDateKind = $true
} catch {
    $script:P149JsonSupportsDateKind = $false
}

function ConvertFrom-P149Json {
    param([Parameter(Mandatory = $true)][string]$Text)
    if ($script:P149JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

function Add-P149Check {
    param([string]$Name, [bool]$Ok, [string]$Detail)
    $script:P149ChecksTotal = $script:P149ChecksTotal + 1
    if ($Ok) {
        $script:P149ChecksPassed = $script:P149ChecksPassed + 1
        Write-Output ('PASS: ' + $Name)
        return
    }
    if ([string]::IsNullOrEmpty($Detail)) {
        Write-Output ('FAIL: ' + $Name)
    } else {
        Write-Output ('FAIL: ' + $Name + ' - ' + $Detail)
    }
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

function Write-P149Utf8Bytes {
    param([string]$Path, [byte[]]$Bytes)
    $parent = Split-Path -Parent $Path
    if (-not (Test-Path -LiteralPath $parent)) {
        [void][System.IO.Directory]::CreateDirectory($parent)
    }
    [System.IO.File]::WriteAllBytes($Path, $Bytes)
}

function Write-P149TextFile {
    param([string]$Path, [string]$Text)
    $encoding = New-Object System.Text.UTF8Encoding($false)
    Write-P149Utf8Bytes -Path $Path -Bytes $encoding.GetBytes($Text)
}

function Write-P149JsonFile {
    param([string]$Path, $Object)
    $text = ConvertTo-Json -InputObject $Object -Depth 12
    Write-P149TextFile -Path $Path -Text ($text + "`n")
}

function Read-P149FixtureJson {
    param([string]$Path)
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    $text = [System.Text.Encoding]::UTF8.GetString($bytes)
    if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
    return (ConvertFrom-P149Json -Text $text)
}

function Invoke-P149ChildScript {
    param([string]$ScriptPath, [string[]]$Arguments, [string]$HostExe = '')
    $exe = $HostExe
    if ([string]::IsNullOrEmpty($exe)) { $exe = $script:P149HostExe }
    $exeName = [System.IO.Path]::GetFileNameWithoutExtension($exe).ToLowerInvariant()
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $exe
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
    $argLine = '-NoProfile'
    if ($exeName -eq 'powershell') {
        $argLine = $argLine + ' -ExecutionPolicy Bypass'
    }
    $argLine = $argLine + ' -File "' + $ScriptPath + '"'
    foreach ($argument in $Arguments) {
        $argLine = $argLine + ' "' + $argument + '"'
    }
    $psi.Arguments = $argLine
    $process = [System.Diagnostics.Process]::Start($psi)
    $outTask = $process.StandardOutput.ReadToEndAsync()
    $errTask = $process.StandardError.ReadToEndAsync()
    $process.WaitForExit()
    $stdout = $outTask.Result
    $stderr = $errTask.Result
    return [pscustomobject]@{
        exitCode = $process.ExitCode
        stdout   = $stdout
        stderr   = $stderr
    }
}

function Get-P149RoundDir {
    param([string]$Root, [string]$RoundId)
    return (Join-Path (Join-Path $Root 'rounds') $RoundId)
}

function New-P149SlotBytesFromParts {
    param([byte[]]$Payload, [uint64]$DeclaredPayloadLen)
    $magic = [byte[]](0x50, 0x52, 0x53, 0x4C, 0x4F, 0x54, 0x31, 0x00)
    $stream = New-Object System.IO.MemoryStream
    $stream.Write($magic, 0, 8)
    $lengthBytes = [System.BitConverter]::GetBytes([uint64]$DeclaredPayloadLen)
    $stream.Write($lengthBytes, 0, 8)
    if ($null -ne $Payload -and $Payload.Length -gt 0) {
        $stream.Write($Payload, 0, $Payload.Length)
    }
    return $stream.ToArray()
}

function Get-P149ClassRequestId {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') { return 'request-p149-li' }
    return 'request-p149-tc'
}

function Get-P149ClassIntentHash {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') { return $script:P149LaunchIntentHash }
    return $script:P149TerminalIntentHash
}

function Get-P149ClassPayloadText {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') { return $script:P149LaunchPayloadText }
    return $script:P149TerminalPayloadText
}

function Get-P149ClassPayloadBytes {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') { return [byte[]]$script:P149LaunchPayloadBytes.Clone() }
    return [byte[]]$script:P149TerminalPayloadBytes.Clone()
}

function Get-P149OffBaselinePayloadText {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') {
        return ('{"schemaVersion":"1","identity":{"kind":"agent-runner-process-identity","launchId":"launch-request-p149-li","requestId":"request-p149-li","intentRecordHash":"' + ('sha256:' + ('a' * 64)) + '","processId":"process-stub-one","startedAt":"2026-09-11T08:05:01Z"},"recordHash":"' + ('sha256:' + ('b' * 64)) + '"}' + "`n")
    }
    return ('{"schemaVersion":"1","closure":{"kind":"agent-runner-terminal-closure","requestId":"request-p149-tc","intentRecordHash":"' + ('sha256:' + ('c' * 64)) + '","completionHash":"' + ('sha256:' + ('d' * 64)) + '","settlementEntryId":"settlement-entry-one","settlementIdempotencyKey":"settlement-entry-one","closedAt":"2026-09-11T08:05:00Z"},"recordHash":"' + ('sha256:' + ('e' * 64)) + '"}' + "`n")
}

function Get-P149ExpectedMechanisms {
    param([string]$Stage)
    if ($Stage -ceq 'slot-created' -or $Stage -ceq 'slot-written') { return @('slot-create-executed') }
    if ($Stage -ceq 'slot-data-synced') { return @('slot-create-executed', 'flush-1-executed') }
    if ($Stage -ceq 'slot-header-written') { return @('slot-create-executed', 'flush-1-executed', 'header-write-executed') }
    if ($Stage -ceq 'slot-header-synced') { return @('slot-create-executed', 'flush-1-executed', 'header-write-executed', 'flush-2-executed') }
    return @()
}

function New-P149SyntheticSlotBytes {
    param([string]$Class, [string]$Stage, [byte[]]$PayloadBytes = $null)
    if ($null -eq $PayloadBytes) { $PayloadBytes = Get-P149ClassPayloadBytes -Class $Class }
    if ($Stage -ceq 'slot-header-written' -or $Stage -ceq 'slot-header-synced') {
        return (New-P149SlotBytesFromParts -Payload $PayloadBytes -DeclaredPayloadLen ([uint64]$PayloadBytes.Length))
    }
    if ($Stage -ceq 'slot-written' -or $Stage -ceq 'slot-data-synced') {
        return (New-P149SlotBytesFromParts -Payload $PayloadBytes -DeclaredPayloadLen ([uint64]0))
    }
    return (New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0))
}

function New-P149SyntheticFixture {
    param([string]$RootPath, [switch]$OffBaseline)
    [void][System.IO.Directory]::CreateDirectory($RootPath)

    $launchPayloadText = $script:P149LaunchPayloadText
    $terminalPayloadText = $script:P149TerminalPayloadText
    if ($OffBaseline) {
        $launchPayloadText = Get-P149OffBaselinePayloadText -Class 'launch-identity'
        $terminalPayloadText = Get-P149OffBaselinePayloadText -Class 'terminal-closure'
    }
    $launchPayload = [System.Text.Encoding]::UTF8.GetBytes($launchPayloadText)
    $terminalPayload = [System.Text.Encoding]::UTF8.GetBytes($terminalPayloadText)
    $launchParsed = ConvertFrom-P149Json -Text $launchPayloadText
    $terminalParsed = ConvertFrom-P149Json -Text $terminalPayloadText
    $launchIntentHash = [string]$launchParsed.identity.intentRecordHash
    $terminalIntentHash = [string]$terminalParsed.closure.intentRecordHash
    $terminalCompletionHash = [string]$terminalParsed.closure.completionHash
    Write-P149Utf8Bytes -Path (Join-Path $RootPath 'payload\launch-identity.bin') -Bytes $launchPayload
    Write-P149Utf8Bytes -Path (Join-Path $RootPath 'payload\terminal-closure.bin') -Bytes $terminalPayload

    $premise = [ordered]@{
        schema                          = 'proofrail.p149.premise.v1'
        platform                        = 'windows'
        premise                         = $script:P149PremiseName
        buildTags                       = @('p149native', 'c6slot')
        volume                          = [ordered]@{ satisfied = $true; driveType = 'fixed'; filesystem = 'NTFS'; local = $true }
        injection                       = 'process-kill'
        powerLossCovered                = $false
        roundsPerCell                   = 5
        classes                         = @('launch-identity', 'terminal-closure')
        stages                          = @($script:P149Stages)
        prebuildShape                   = 'six-slot-contract-prebuild-rig'
        productionWiring                = 'not-wired-evidence-only'
        launchIdentityPayloadBytes      = $launchPayload.Length
        launchIdentityPayloadSha256     = Get-P149Sha256Hex -Bytes $launchPayload
        terminalClosurePayloadBytes     = $terminalPayload.Length
        terminalClosurePayloadSha256    = Get-P149Sha256Hex -Bytes $terminalPayload
        launchIdentityIntentRecordHash  = $launchIntentHash
        terminalClosureIntentRecordHash = $terminalIntentHash
        terminalClosureCompletionHash   = $terminalCompletionHash
    }
    Write-P149JsonFile -Path (Join-Path $RootPath 'premise.json') -Object $premise

    $plan = New-Object System.Collections.ArrayList
    $cutEntries = New-Object System.Collections.ArrayList
    $journalLines = New-Object System.Collections.ArrayList
    $roundsDir = Join-Path $RootPath 'rounds'
    [void][System.IO.Directory]::CreateDirectory($roundsDir)
    $prevHash = ('0' * 64)
    $seq = 0
    foreach ($class in $script:P149Classes) {
        foreach ($stage in $script:P149Stages) {
            for ($index = 1; $index -le 5; $index++) {
                $seq = $seq + 1
                $roundId = $class + '-' + $stage + '-' + $index
                $requestId = Get-P149ClassRequestId -Class $class
                $intentHash = $launchIntentHash
                $classPayloadBytes = $launchPayload
                if ($class -ceq 'terminal-closure') {
                    $intentHash = $terminalIntentHash
                    $classPayloadBytes = $terminalPayload
                }
                $pidValue = 1000 + $seq
                $stageIndex = [Array]::IndexOf($script:P149Stages, $stage)
                $trace = New-Object System.Collections.ArrayList
                for ($stagePos = 0; $stagePos -le $stageIndex; $stagePos++) {
                    [void]$trace.Add($script:P149Stages[$stagePos])
                }
                $mechanisms = @(Get-P149ExpectedMechanisms -Stage $stage)
                $roundDir = Join-Path $roundsDir $roundId
                [void][System.IO.Directory]::CreateDirectory($roundDir)

                $marker = [ordered]@{
                    schema     = 'proofrail.p149.marker.v1'
                    roundId    = $roundId
                    class      = $class
                    stage      = $stage
                    cut        = $stage
                    pid        = $pidValue
                    trace      = @($trace)
                    mechanisms = $mechanisms
                    cutAt      = '2026-12-25T00:00:00Z'
                }
                $markerText = (ConvertTo-Json -InputObject $marker -Depth 12 -Compress) + "`n"
                $markerBytes = [System.Text.Encoding]::UTF8.GetBytes($markerText)
                Write-P149Utf8Bytes -Path (Join-Path $roundDir 'marker.json') -Bytes $markerBytes
                $markerSha = Get-P149Sha256Hex -Bytes $markerBytes

                $slotBytes = New-P149SyntheticSlotBytes -Class $class -Stage $stage -PayloadBytes $classPayloadBytes
                Write-P149Utf8Bytes -Path (Join-Path $roundDir 'slot.bin') -Bytes $slotBytes
                $slotSha = Get-P149Sha256Hex -Bytes $slotBytes
                $payloadLen = [System.BitConverter]::ToUInt64($slotBytes, 8)

                $state = 'absent'
                $found = $false
                $decodeOk = $false
                if ($stage -ceq 'slot-header-written' -or $stage -ceq 'slot-header-synced') {
                    $state = 'dispatched-unknown'
                    $found = $true
                    $decodeOk = $true
                }
                $round = [ordered]@{
                    schema           = 'proofrail.p149.round.v1'
                    roundId          = $roundId
                    class            = $class
                    stage            = $stage
                    cut              = $stage
                    roundIndex       = $index
                    requestId        = $requestId
                    pid              = $pidValue
                    killed           = $true
                    exitCode         = 1
                    markerFile       = 'marker.json'
                    markerSha256     = $markerSha
                    slotFile         = 'slot.bin'
                    slotSize         = $slotBytes.Length
                    slotSha256       = $slotSha
                    headerMagicOk    = $true
                    headerPayloadLen = $payloadLen
                    reopen           = [ordered]@{
                        prebuildSetConsistent        = $true
                        sixSlotPrebuildComplete      = $true
                        prerequisiteIntentPresent    = $true
                        prerequisiteIntentRecordHash = $intentHash
                        state                        = $state
                        found                        = $found
                        decodeOk                     = $decodeOk
                        corruption                   = $false
                    }
                    recordedAt       = '2026-12-25T00:00:01Z'
                }
                $roundText = (ConvertTo-Json -InputObject $round -Depth 12) + "`n"
                $roundBytes = [System.Text.Encoding]::UTF8.GetBytes($roundText)
                Write-P149Utf8Bytes -Path (Join-Path $roundDir 'round.json') -Bytes $roundBytes
                $roundSha = Get-P149Sha256Hex -Bytes $roundBytes

                $journalLine = [ordered]@{
                    seq          = $seq
                    roundId      = $roundId
                    class        = $class
                    stage        = $stage
                    pid          = $pidValue
                    markerSha256 = $markerSha
                    slotSha256   = $slotSha
                    roundSha256  = $roundSha
                    prev         = $prevHash
                }
                $lineText = ConvertTo-Json -InputObject $journalLine -Depth 12 -Compress
                $lineBytes = [System.Text.Encoding]::UTF8.GetBytes($lineText)
                [void]$journalLines.Add($lineText)
                $prevHash = Get-P149Sha256Hex -Bytes $lineBytes

                [void]$plan.Add([ordered]@{
                    roundId = $roundId
                    class   = $class
                    stage   = $stage
                    index   = $index
                })
                [void]$cutEntries.Add([ordered]@{
                    roundId      = $roundId
                    class        = $class
                    stage        = $stage
                    cut          = $stage
                    pid          = $pidValue
                    trace        = @($trace)
                    markerSha256 = $markerSha
                })
            }
        }
    }

    # Fake store directories prove that New-P149Evidence excludes them: the
    # archive allow-list never copies store directories or their contents.
    foreach ($storeRound in @('launch-identity-slot-created-1', 'terminal-closure-slot-header-synced-5')) {
        $storeDir = Join-Path (Join-Path $roundsDir $storeRound) 'store'
        [void][System.IO.Directory]::CreateDirectory($storeDir)
        Write-P149TextFile -Path (Join-Path $storeDir 'sentinel.jsonl') -Text '{"storeSentinel":true}' + "`n"
    }

    Write-P149JsonFile -Path (Join-Path $RootPath 'matrix\plan.json') -Object @($plan)
    Write-P149JsonFile -Path (Join-Path $RootPath 'matrix\cut.json') -Object @($cutEntries)
    Write-P149TextFile -Path (Join-Path $RootPath 'matrix\run.log') -Text "P149 synthetic matrix run log`n"
    $journalText = ($journalLines -join "`n") + "`n"
    Write-P149TextFile -Path (Join-Path $RootPath 'journal.jsonl') -Text $journalText

    $reconcile = [ordered]@{
        schema  = 'proofrail.p149.reconcile.v1'
        total   = 50
        classes = [ordered]@{
            'launch-identity' = [ordered]@{
                rounds = 25
                states = [ordered]@{ 'absent' = 15; 'dispatched-unknown' = 10; 'corruption' = 0 }
            }
            'terminal-closure' = [ordered]@{
                rounds = 25
                states = [ordered]@{ 'absent' = 15; 'dispatched-unknown' = 10; 'corruption' = 0 }
            }
        }
    }
    Write-P149JsonFile -Path (Join-Path $RootPath 'matrix\reconcile.json') -Object $reconcile

    $classVerdict = [ordered]@{
        roundsPlanned          = 25
        roundsObserved         = 25
        requirementA           = $true
        requirementB           = $true
        requirementC           = $true
        negativeControlsPassed = 10
        negativeControlsTotal  = 10
        positiveControlsPassed = 5
        positiveControlsTotal  = 5
        mechanismHeaderWritten = 5
        mechanismHeaderSynced  = 5
        verdict                = 'proven'
    }
    $verdict = [ordered]@{
        schema             = 'proofrail.p149.verdict.v1'
        premise            = $script:P149PremiseName
        classes            = [ordered]@{
            'launch-identity'  = $classVerdict
            'terminal-closure' = $classVerdict
        }
        discriminationGate = $true
        globalChecks       = [ordered]@{
            totalRounds      = 50
            corruption       = 0
            orphans          = 0
            journalBindings  = 50
            premiseSatisfied = $true
        }
        verdict            = 'proven'
    }
    Write-P149JsonFile -Path (Join-Path $RootPath 'matrix\verdict.json') -Object $verdict
}

function Update-P149RoundMarkerHash {
    param([string]$RoundDir)
    $markerBytes = [System.IO.File]::ReadAllBytes((Join-Path $RoundDir 'marker.json'))
    $roundPath = Join-Path $RoundDir 'round.json'
    $round = Read-P149FixtureJson -Path $roundPath
    $round.markerSha256 = Get-P149Sha256Hex -Bytes $markerBytes
    Write-P149JsonFile -Path $roundPath -Object $round
}

function Write-P149FixtureMarker {
    param([string]$RoundDir, $Marker)
    $markerText = (ConvertTo-Json -InputObject $Marker -Depth 12 -Compress) + "`n"
    Write-P149TextFile -Path (Join-Path $RoundDir 'marker.json') -Text $markerText
}

function Sync-P149Journal {
    param([string]$Root)
    $lines = New-Object System.Collections.ArrayList
    $prev = ('0' * 64)
    $seq = 0
    foreach ($class in $script:P149Classes) {
        foreach ($stage in $script:P149Stages) {
            for ($index = 1; $index -le 5; $index++) {
                $seq = $seq + 1
                $roundId = $class + '-' + $stage + '-' + $index
                $roundDir = Get-P149RoundDir -Root $Root -RoundId $roundId
                $roundPath = Join-Path $roundDir 'round.json'
                $roundBytes = [System.IO.File]::ReadAllBytes($roundPath)
                $markerBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'marker.json'))
                $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
                $round = Read-P149FixtureJson -Path $roundPath
                $line = [ordered]@{
                    seq          = $seq
                    roundId      = [string]$round.roundId
                    class        = [string]$round.class
                    stage        = [string]$round.stage
                    pid          = [int]$round.pid
                    markerSha256 = Get-P149Sha256Hex -Bytes $markerBytes
                    slotSha256   = Get-P149Sha256Hex -Bytes $slotBytes
                    roundSha256  = Get-P149Sha256Hex -Bytes $roundBytes
                    prev         = $prev
                }
                $lineText = ConvertTo-Json -InputObject $line -Depth 12 -Compress
                $lineBytes = [System.Text.Encoding]::UTF8.GetBytes($lineText)
                [void]$lines.Add($lineText)
                $prev = Get-P149Sha256Hex -Bytes $lineBytes
            }
        }
    }
    Write-P149TextFile -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines -join "`n") + "`n"))
}

# Invoke-P149MissingFixtureCorruptSlotMutation removes the class payload fixture
# and rewrites the recordHash of one committed slot to another format-valid hash
# while keeping the payload length and the journal/round hashes coherent. The
# fixed out-of-package baseline SHA-256 must still classify that slot as
# corruption even though the fixture comparison basis is unavailable.
function Invoke-P149MissingFixtureCorruptSlotMutation {
    param([string]$RootPath, [string]$Class)
    Remove-Item -LiteralPath (Join-Path $RootPath ('payload\' + $Class + '.bin')) -Force
    $roundDir = Get-P149RoundDir -Root $RootPath -RoundId ($Class + '-slot-header-synced-1')
    $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
    $payloadLen = $slotBytes.Length - 16
    $payloadBytes = New-Object byte[] $payloadLen
    [System.Array]::Copy($slotBytes, 16, $payloadBytes, 0, $payloadLen)
    $payloadText = [System.Text.Encoding]::UTF8.GetString($payloadBytes)
    $recordHash = $script:P149LaunchRecordHash
    if ($Class -ceq 'terminal-closure') { $recordHash = $script:P149TerminalRecordHash }
    $mutatedText = $payloadText.Replace($recordHash, ('sha256:' + ('7' * 64)))
    $mutatedBytes = [System.Text.Encoding]::UTF8.GetBytes($mutatedText)
    $newSlotBytes = New-P149SlotBytesFromParts -Payload $mutatedBytes -DeclaredPayloadLen ([uint64]$mutatedBytes.Length)
    Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $newSlotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
    Sync-P149Journal -Root $RootPath
}

# Invoke-P149UnparseableFixtureMutation overwrites the class payload fixture
# with a truncated (invalid JSON) payload so the fixture parse fails and the
# class is reported as input-incomplete.
function Invoke-P149UnparseableFixtureMutation {
    param([string]$RootPath, [string]$Class)
    $fixturePath = Join-Path $RootPath ('payload\' + $Class + '.bin')
    Write-P149TextFile -Path $fixturePath -Text '{"schemaVersion":'
}

function Update-P149SlotAndRoundObservation {
    param(
        [string]$RoundDir,
        [byte[]]$SlotBytes,
        [string]$State,
        [bool]$Found,
        [bool]$DecodeOk,
        [bool]$Corruption,
        [bool]$HeaderMagicOk = $true
    )
    Write-P149Utf8Bytes -Path (Join-Path $RoundDir 'slot.bin') -Bytes $SlotBytes
    $roundPath = Join-Path $RoundDir 'round.json'
    $round = Read-P149FixtureJson -Path $roundPath
    $round.slotSize = $SlotBytes.Length
    $round.slotSha256 = Get-P149Sha256Hex -Bytes $SlotBytes
    $round.headerMagicOk = $HeaderMagicOk
    $round.headerPayloadLen = [System.BitConverter]::ToUInt64($SlotBytes, 8)
    $round.reopen.state = $State
    $round.reopen.found = $Found
    $round.reopen.decodeOk = $DecodeOk
    $round.reopen.corruption = $Corruption
    Write-P149JsonFile -Path $roundPath -Object $round
}

function Read-P149JournalObjects {
    param([string]$Root)
    $text = [System.IO.File]::ReadAllText((Join-Path $Root 'journal.jsonl'), [System.Text.Encoding]::UTF8)
    $objects = New-Object System.Collections.ArrayList
    foreach ($line in ($text -split "`n")) {
        if ($line.Length -eq 0) { continue }
        [void]$objects.Add((ConvertFrom-P149Json -Text $line))
    }
    return $objects
}

function Write-P149JournalFromObjects {
    param([string]$Root, $Objects, [bool]$RecomputePrev)
    $lines = New-Object System.Collections.ArrayList
    $prev = ('0' * 64)
    foreach ($obj in $Objects) {
        $prevValue = [string]$obj.prev
        if ($RecomputePrev) { $prevValue = $prev }
        $line = [ordered]@{
            seq          = [int]$obj.seq
            roundId      = [string]$obj.roundId
            class        = [string]$obj.class
            stage        = [string]$obj.stage
            pid          = [int]$obj.pid
            markerSha256 = [string]$obj.markerSha256
            slotSha256   = [string]$obj.slotSha256
            roundSha256  = [string]$obj.roundSha256
            prev         = $prevValue
        }
        $lineText = ConvertTo-Json -InputObject $line -Depth 12 -Compress
        $lineBytes = [System.Text.Encoding]::UTF8.GetBytes($lineText)
        [void]$lines.Add($lineText)
        $prev = Get-P149Sha256Hex -Bytes $lineBytes
    }
    Write-P149TextFile -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines -join "`n") + "`n"))
}

function Convert-P149FirstHexChar {
    param([string]$Value)
    if ([string]::IsNullOrEmpty($Value)) { return '0' }
    $first = $Value.Substring(0, 1)
    $replacement = '0'
    if ($first -eq '0') { $replacement = '1' }
    return ($replacement + $Value.Substring(1))
}

$script:P149RepoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
$script:P149WorkRoot = Join-Path $script:P149RepoRoot 'tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE'
if (-not (Test-Path -LiteralPath $script:P149WorkRoot)) {
    [void][System.IO.Directory]::CreateDirectory($script:P149WorkRoot)
}
$script:P149WorkDir = Join-Path $script:P149WorkRoot ('rig-selftest-' + $PID + '-' + [DateTime]::UtcNow.Ticks)

try {
    [void][System.IO.Directory]::CreateDirectory($script:P149WorkDir)
    $script:P149BaseDir = Join-Path $script:P149WorkDir 'base'
    New-P149SyntheticFixture -RootPath $script:P149BaseDir

    # ------------------------------------------------------------------
    # Positive fixture: the verifier must accept it.
    # ------------------------------------------------------------------
    $positive = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $script:P149BaseDir)
    $positiveCombined = $positive.stdout
    if (-not [string]::IsNullOrEmpty($positive.stderr)) { $positiveCombined = $positiveCombined + $positive.stderr }
    $positiveOk = ($positive.exitCode -eq 0) -and ($positive.stdout -match 'VERDICT proven')
    Add-P149Check -Name 'positive-fixture-verdict' -Ok $positiveOk -Detail ('exit=' + $positive.exitCode + ' output=' + $positiveCombined.Trim())

    # ------------------------------------------------------------------
    # Negative fixtures: every one must make the verifier exit 1.
    # ------------------------------------------------------------------
    function Test-P149NegativeCase {
        param([string]$Name, [scriptblock]$Mutate, [string]$Expect = '', [string[]]$ExpectAll = @(), [string[]]$NotExpect = @())
        $caseDir = Join-Path $script:P149WorkDir ('neg-' + $Name)
        Copy-Item -LiteralPath $script:P149BaseDir -Destination $caseDir -Recurse -Force
        & $Mutate $caseDir
        $result = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $caseDir)
        $combined = $result.stdout
        if (-not [string]::IsNullOrEmpty($result.stderr)) { $combined = $combined + $result.stderr }
        $firstLine = ''
        $split = $combined.Trim() -split "`n"
        if ($split.Length -gt 0) { $firstLine = $split[0].Trim() }
        $ok = ($result.exitCode -eq 1)
        $detail = 'exit=' + $result.exitCode + ' first=' + $firstLine
        $expectations = New-Object System.Collections.ArrayList
        if (-not [string]::IsNullOrEmpty($Expect)) { [void]$expectations.Add($Expect) }
        foreach ($item in $ExpectAll) {
            if (-not [string]::IsNullOrEmpty($item)) { [void]$expectations.Add([string]$item) }
        }
        foreach ($expectedText in $expectations) {
            if ($combined.IndexOf([string]$expectedText, [System.StringComparison]::Ordinal) -lt 0) {
                $ok = $false
                $detail = $detail + ' expect="' + [string]$expectedText + '"'
            }
        }
        foreach ($forbiddenText in $NotExpect) {
            if (-not [string]::IsNullOrEmpty($forbiddenText) -and ($combined.IndexOf([string]$forbiddenText, [System.StringComparison]::Ordinal) -ge 0)) {
                $ok = $false
                $detail = $detail + ' notExpect="' + [string]$forbiddenText + '"'
            }
        }
        Add-P149Check -Name ('negative-' + $Name) -Ok $ok -Detail $detail
    }

    Test-P149NegativeCase -Name 'missing-round-record' -Expect 'round launch-identity-slot-created-1: round.json is missing' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        Remove-Item -LiteralPath (Join-Path $roundDir 'round.json') -Force
    }

    Test-P149NegativeCase -Name 'empty-verdict' -Expect 'matrix/verdict.json is empty' -Mutate {
        param($caseRoot)
        [System.IO.File]::WriteAllBytes((Join-Path $caseRoot 'matrix\verdict.json'), (New-Object byte[] 0))
    }

    Test-P149NegativeCase -Name 'missing-verdict' -Expect 'matrix/verdict.json is missing' -Mutate {
        param($caseRoot)
        Remove-Item -LiteralPath (Join-Path $caseRoot 'matrix\verdict.json') -Force
    }

    Test-P149NegativeCase -Name 'pid-not-bound' -Expect 'is not bound to round pid' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.pid = [int]$marker.pid + 1
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-count-49' -Expect 'round directory is missing' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-synced-5'
        Remove-Item -LiteralPath $roundDir -Recurse -Force
    }

    Test-P149NegativeCase -Name 'round-count-51' -Expect 'rounds contains an extra entry: extra-round-1' -Mutate {
        param($caseRoot)
        $source = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $extra = Join-Path (Join-Path $caseRoot 'rounds') 'extra-round-1'
        Copy-Item -LiteralPath $source -Destination $extra -Recurse -Force
    }

    Test-P149NegativeCase -Name 'out-of-set-written-dispatched' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-written-1'
        $payloadBytes = Get-P149ClassPayloadBytes -Class 'launch-identity'
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'dispatched-unknown' -Found $true -DecodeOk $true -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'out-of-set-header-synced-absent' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $slotBytes = New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'trace-tampering-remove-header-synced' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-synced-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $traceItems = @($marker.trace)
        $newTrace = New-Object System.Collections.ArrayList
        for ($i = 0; $i -lt $traceItems.Count - 1; $i++) { [void]$newTrace.Add($traceItems[$i]) }
        $marker.trace = @($newTrace)
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'mechanism-header-written-trace-missing' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-written-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.trace = @('slot-created', 'slot-written', 'slot-header-written')
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'journal-round-digest-mismatch' -Expect 'journal roundSha256 does not match round.json bytes' -Mutate {
        param($caseRoot)
        $objects = @(Read-P149JournalObjects -Root $caseRoot)
        $objects[10].roundSha256 = Convert-P149FirstHexChar -Value ([string]$objects[10].roundSha256)
        Write-P149JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $true
    }

    Test-P149NegativeCase -Name 'journal-chain-break' -Expect 'prev hash chain break' -Mutate {
        param($caseRoot)
        $objects = @(Read-P149JournalObjects -Root $caseRoot)
        $objects[20].prev = Convert-P149FirstHexChar -Value ([string]$objects[20].prev)
        Write-P149JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $false
    }

    Test-P149NegativeCase -Name 'cross-class-mixing' -Expect 'does not match the plan class' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.class = 'terminal-closure'
        Write-P149JsonFile -Path $roundPath -Object $round
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.class = 'terminal-closure'
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'corruption-bad-slot-magic' -Expect 'slot magic mismatch' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-data-synced-1'
        $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $slotBytes[0] = 0x58
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true -HeaderMagicOk $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'corruption-bad-length' -Expect 'does not match header payload length' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-synced-1'
        $original = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $payloadLength = $original.Length - 16
        $payloadBytes = New-Object byte[] $payloadLength
        [System.Array]::Copy($original, 16, $payloadBytes, 0, $payloadLength)
        $declaredLength = [uint64]($payloadLength + 100)
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen $declaredLength
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'corruption-invalid-payload' -Expect 'slot payload is not a JSON object' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes("not json`n")
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'discrimination-gate-failure' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-written-1'
        $payloadBytes = Get-P149ClassPayloadBytes -Class 'terminal-closure'
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'dispatched-unknown' -Found $true -DecodeOk $true -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'slotbin-round-header-mismatch' -Expect 'does not match raw slot.bin header' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.headerPayloadLen = [uint64]$round.headerPayloadLen + [uint64]1
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'cut-mismatch' -Expect 'matrix/cut.json launch-identity-slot-created-1 pid mismatch' -Mutate {
        param($caseRoot)
        $cutPath = Join-Path $caseRoot 'matrix\cut.json'
        $cutEntries = @(Read-P149FixtureJson -Path $cutPath)
        $cutEntries[0].pid = [int]$cutEntries[0].pid + 1
        Write-P149JsonFile -Path $cutPath -Object $cutEntries
    }

    Test-P149NegativeCase -Name 'reconcile-mismatch' -Expect 'matrix/reconcile.json total = 49, recomputed 50' -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $reconcile = Read-P149FixtureJson -Path $reconcilePath
        $reconcile.total = 49
        Write-P149JsonFile -Path $reconcilePath -Object $reconcile
    }

    Test-P149NegativeCase -Name 'premise-power-loss-covered' -Expect 'premise.json powerLossCovered must be false' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.powerLossCovered = $true
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'premise-prebuildshape-tamper' -Expect 'premise.json prebuildShape must be six-slot-contract-prebuild-rig' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.prebuildShape = 'six-slot-contract-prebuild-rig-x'
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'premise-productionwiring-tamper' -Expect 'premise.json productionWiring must be not-wired-evidence-only' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.productionWiring = 'wired'
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'premise-intent-hash-tamper' -Expect 'premise.json launchIdentityIntentRecordHash does not match the launch-identity fixture intentRecordHash' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.launchIdentityIntentRecordHash = 'sha256:' + ('9' * 64)
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    # Isolate the class-specific payload binding guards. The round observation
    # stays at the allowed dispatched-unknown state, the slot header/length/
    # magic stay valid, and the hashes/journal/reconcile/cut/verdict stay at the
    # coherent base values; only the bound field inside the slot payload is
    # rewritten, so the fixture passes if (and only if) the guard is removed.
    Test-P149NegativeCase -Name 'slot-launchid-binding-mismatch' -Expect 'slot payload launchId does not bind the derived launchId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $payloadText = (Get-P149ClassPayloadText -Class 'launch-identity').Replace('"launchId":"launch-request-p149-li"', '"launchId":"launch-request-p149-other"')
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'slot-requestid-binding-mismatch' -Expect 'slot payload identity requestId does not bind the round requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $payloadText = (Get-P149ClassPayloadText -Class 'launch-identity').Replace('"requestId":"request-p149-li"', '"requestId":"request-other-round"')
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'slot-completion-hash-binding-mismatch' -Expect 'slot payload closure completionHash does not match the premise completion hash' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-written-1'
        $payloadText = (Get-P149ClassPayloadText -Class 'terminal-closure').Replace($script:P149TerminalCompletionHash, ('sha256:' + ('8' * 64)))
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'slot-recordhash-binding-mismatch' -Expect 'slot payload recordHash does not match the frozen fixture recordHash' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-synced-1'
        $payloadText = (Get-P149ClassPayloadText -Class 'terminal-closure').Replace($script:P149TerminalRecordHash, ('sha256:' + ('7' * 64)))
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P149Journal -Root $caseRoot
    }

    # A self-consistently rewritten round.requestId must still be rejected
    # because the verifier pins the fixed per-class requestId exactly as Go
    # p149RequestIDForClass does.
    Test-P149NegativeCase -Name 'slot-requestid-derived-mismatch' -Expect 'does not match the derived requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-written-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.requestId = 'request-other-round'
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'journal-marker-sha-mismatch' -Expect 'journal markerSha256 does not match marker.json bytes' -Mutate {
        param($caseRoot)
        $objects = @(Read-P149JournalObjects -Root $caseRoot)
        $objects[12].markerSha256 = Convert-P149FirstHexChar -Value ([string]$objects[12].markerSha256)
        Write-P149JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $true
    }

    Test-P149NegativeCase -Name 'reconcile-state-count-tamper' -Expect "classes.launch-identity.states.absent = 14, recomputed 15" -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $reconcile = Read-P149FixtureJson -Path $reconcilePath
        $reconcile.classes.'launch-identity'.states.absent = 14
        Write-P149JsonFile -Path $reconcilePath -Object $reconcile
    }

    # ------------------------------------------------------------------
    # Payload freeze, premise and fixture negative fixtures.
    # ------------------------------------------------------------------
    Test-P149NegativeCase -Name 'payload-byte-mismatch' -Expect 'payload tail bytes do not match the frozen class payload fixture' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-written-1'
        $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $mutateIndex = 16 + 20
        $slotBytes[$mutateIndex] = [byte]($slotBytes[$mutateIndex] -bxor 1)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'payload-digest-mismatch' -Expect 'premise.json launchIdentityPayloadSha256 does not match the payload fixture sha256' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.launchIdentityPayloadSha256 = Convert-P149FirstHexChar -Value ([string]$premise.launchIdentityPayloadSha256)
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'payload-bytes-tamper' -Expect 'premise.json launchIdentityPayloadBytes does not match the payload fixture bytes' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.launchIdentityPayloadBytes = [int]$premise.launchIdentityPayloadBytes + 1
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'payload-fixture-tamper' -ExpectAll @('premise.json terminalClosurePayloadSha256 does not match the payload fixture sha256', 'slot payload bytes do not match the frozen class payload fixture') -Mutate {
        param($caseRoot)
        $fixturePath = Join-Path $caseRoot 'payload\terminal-closure.bin'
        $fixtureBytes = [System.IO.File]::ReadAllBytes($fixturePath)
        $fixtureText = [System.Text.Encoding]::UTF8.GetString($fixtureBytes)
        $mutatedText = $fixtureText.Replace('settle-55d06032f503c5007d46', 'settle-55d06032f503c5007d4X')
        $mutatedBytes = [System.Text.Encoding]::UTF8.GetBytes($mutatedText)
        Write-P149Utf8Bytes -Path $fixturePath -Bytes $mutatedBytes
    }

    # fix4 Low: a missing frozen payload fixture is an input-incomplete case.
    # It must exit 1 with the generic VERDICT: FAIL summary (never VERDICT
    # unresolved), report payload/<class>.bin missing, and never count the
    # class's committed slots as corruption merely because the comparison
    # fixture is unavailable.
    Test-P149NegativeCase -Name 'missing-payload-fixture-input-incomplete' -Expect 'payload/launch-identity.bin is missing' -ExpectAll @('VERDICT: FAIL (', 'premise.json failed the pinned premise checks') -NotExpect @('VERDICT unresolved', 'slot.bin classified corruption fail-closed') -Mutate {
        param($caseRoot)
        Remove-Item -LiteralPath (Join-Path $caseRoot 'payload\launch-identity.bin') -Force
    }

    # fix5 Medium: a missing fixture skips only the fixture-original byte
    # comparison; the fixed out-of-package baseline SHA-256 still classifies a
    # committed slot with a rewritten format-valid recordHash as corruption,
    # while the input-incomplete exit semantics stay intact.
    Test-P149NegativeCase -Name 'missing-payload-fixture-corrupt-slot-recordhash' -Expect 'slot.bin classified corruption fail-closed: slot payload sha256 does not match the fixed P149 baseline' -ExpectAll @('payload/terminal-closure.bin is missing', 'VERDICT: FAIL (', 'premise.json failed the pinned premise checks') -NotExpect @('VERDICT unresolved') -Mutate {
        param($caseRoot)
        Invoke-P149MissingFixtureCorruptSlotMutation -RootPath $caseRoot -Class 'terminal-closure'
    }

    # fix5 Medium: an unparseable (truncated) payload fixture is input
    # incomplete; valid committed slots must not be miscounted as corruption.
    Test-P149NegativeCase -Name 'unparseable-payload-fixture-input-incomplete' -Expect 'payload/launch-identity.bin is not a valid class payload fixture' -ExpectAll @('VERDICT: FAIL (', 'premise.json failed the pinned premise checks') -NotExpect @('VERDICT unresolved', 'slot.bin classified corruption fail-closed') -Mutate {
        param($caseRoot)
        Invoke-P149UnparseableFixtureMutation -RootPath $caseRoot -Class 'launch-identity'
    }

    # M-1 baseline anchor: an internally self-consistent fixture built from
    # off-baseline payload bytes and record hashes must be rejected by the
    # fixed baseline constants in Get-P149Verdict.ps1.
    $offBaselineDir = Join-Path $script:P149WorkDir 'neg-self-consistent-off-baseline'
    New-P149SyntheticFixture -RootPath $offBaselineDir -OffBaseline
    $offBaselineResult = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $offBaselineDir)
    $offBaselineCombined = $offBaselineResult.stdout
    if (-not [string]::IsNullOrEmpty($offBaselineResult.stderr)) { $offBaselineCombined = $offBaselineCombined + $offBaselineResult.stderr }
    $offBaselineOk = ($offBaselineResult.exitCode -eq 1) -and
        ($offBaselineCombined.IndexOf('does not match the fixed P149 baseline', [System.StringComparison]::Ordinal) -ge 0) -and
        ($offBaselineCombined.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -ge 0) -and
        ($offBaselineCombined.IndexOf('VERDICT: FAIL', [System.StringComparison]::Ordinal) -lt 0)
    Add-P149Check -Name 'negative-self-consistent-off-baseline' -Ok $offBaselineOk -Detail ('exit=' + $offBaselineResult.exitCode + ' first=' + (($offBaselineCombined.Trim() -split "`n")[0]))

    Test-P149NegativeCase -Name 'slot-created-non-16b' -Expect 'slot-created slot.bin size' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $payloadBytes = Get-P149ClassPayloadBytes -Class 'launch-identity'
        $slotBytes = New-P149SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]0)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'slot-written-missing-tail' -Expect 'must carry the uncommitted class payload tail' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-written-1'
        $slotBytes = New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P149SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'trace-skipped-prefix' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-data-synced-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.trace = @('slot-created', 'slot-data-synced')
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'mechanism-missing-header-write' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -ExpectAll @('VERDICT unresolved') -NotExpect @('VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-written-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @('slot-create-executed', 'flush-1-executed')
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'mechanism-missing-create-token' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -ExpectAll @('VERDICT unresolved') -NotExpect @('VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @()
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'mechanism-missing-flush-2' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -ExpectAll @('VERDICT unresolved') -NotExpect @('VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-synced-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @('slot-create-executed', 'flush-1-executed', 'header-write-executed')
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'mechanism-token-order' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -ExpectAll @('VERDICT unresolved') -NotExpect @('VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-written-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @('slot-create-executed', 'header-write-executed', 'flush-1-executed')
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'null-cut' -Expect 'matrix/cut.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\cut.json'), "null`n", $utf8)
    }

    Test-P149NegativeCase -Name 'null-reconcile' -Expect 'matrix/reconcile.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\reconcile.json'), "null`n", $utf8)
    }

    Test-P149NegativeCase -Name 'null-verdict' -Expect 'matrix/verdict.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\verdict.json'), "null`n", $utf8)
    }

    # ------------------------------------------------------------------
    # JSON root shape must be preserved and validated before parse.
    # ------------------------------------------------------------------
    Test-P149NegativeCase -Name 'cut-wrapped-array' -Expect 'matrix/cut.json root must be a JSON array of objects' -Mutate {
        param($caseRoot)
        $cutPath = Join-Path $caseRoot 'matrix\cut.json'
        $original = [System.IO.File]::ReadAllText($cutPath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $cutPath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'reconcile-single-element-array' -Expect 'matrix/reconcile.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $original = [System.IO.File]::ReadAllText($reconcilePath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $reconcilePath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'verdict-single-element-array' -Expect 'matrix/verdict.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $verdictPath = Join-Path $caseRoot 'matrix\verdict.json'
        $original = [System.IO.File]::ReadAllText($verdictPath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $verdictPath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'plan-wrapped-array' -Expect 'matrix/plan.json root must be a JSON array of objects' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $original = [System.IO.File]::ReadAllText($planPath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $planPath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'premise-single-element-array' -Expect 'premise.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $original = [System.IO.File]::ReadAllText($premisePath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $premisePath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'round-single-element-array' -Expect 'round.json is not a JSON object' -Mutate {
        param($caseRoot)
        $roundPath = Join-Path (Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1') 'round.json'
        $original = [System.IO.File]::ReadAllText($roundPath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $roundPath -Text ('[' + $original + "]`n")
    }

    Test-P149NegativeCase -Name 'marker-single-element-array' -Expect 'marker.json is not a JSON object' -Mutate {
        param($caseRoot)
        $markerPath = Join-Path (Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1') 'marker.json'
        $original = [System.IO.File]::ReadAllText($markerPath, [System.Text.Encoding]::UTF8)
        Write-P149TextFile -Path $markerPath -Text ('[' + $original + "]`n")
    }

    # ------------------------------------------------------------------
    # On-disk plan gate and null/bad round parity.
    # ------------------------------------------------------------------
    Test-P149NegativeCase -Name 'missing-plan' -Expect 'matrix/plan.json is missing' -Mutate {
        param($caseRoot)
        Remove-Item -LiteralPath (Join-Path $caseRoot 'matrix\plan.json') -Force
    }

    Test-P149NegativeCase -Name 'wrong-plan' -Expect 'matrix/plan.json entry 0 roundId mismatch' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $plan = @(Read-P149FixtureJson -Path $planPath)
        $plan[0].roundId = 'launch-identity-slot-created-99'
        Write-P149JsonFile -Path $planPath -Object $plan
    }

    # Exact case-sensitive plan keys must fail with an explicit diagnostic.
    Test-P149NegativeCase -Name 'plan-key-case-mismatch' -Expect 'matrix/plan.json entry 0 keys mismatch: missing [roundId], unexpected [ROUNDID]' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $plan = @(Read-P149FixtureJson -Path $planPath)
        $renamed = [ordered]@{
            ROUNDID = [string]$plan[0].roundId
            class   = [string]$plan[0].class
            stage   = [string]$plan[0].stage
            index   = [int]$plan[0].index
        }
        $plan[0] = [pscustomobject]$renamed
        Write-P149JsonFile -Path $planPath -Object $plan
    }

    # An object round with a wrong field type stays observed, is structurally
    # invalid, and is never silently skipped.
    Test-P149NegativeCase -Name 'round-field-type-error' -Expect 'round terminal-closure-slot-created-1: pid must be a positive integer' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('matrix/reconcile.json total = 50, recomputed 49', 'roundsObserved = 25, recomputed 24') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # A valid launch-identity attributable counterexample plus a
    # terminal-closure field type error stays observed at 50 and yields
    # disproven (matching Go).
    Test-P149NegativeCase -Name 'round-field-type-error-plus-L-counterexample' -Expect 'VERDICT disproven' -ExpectAll @('CLASS launch-identity: rounds=25/25', 'CLASS terminal-closure: rounds=25/25 A=false', 'totalRounds=50', 'corruption=0') -NotExpect @('totalRounds=49', 'VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $lRoundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $emptySlot = New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P149SlotAndRoundObservation -RoundDir $lRoundDir -SlotBytes $emptySlot -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        $tRoundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $tRoundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # Fail-closed: a terminal-closure field type error plus a corrupt slot.bin
    # counts corruption and resolves unresolved, overriding the launch-identity
    # counterexample.
    Test-P149NegativeCase -Name 'round-field-type-error-plus-slot-corruption' -Expect 'round terminal-closure-slot-created-1: pid must be a positive integer' -ExpectAll @('round terminal-closure-slot-created-1: slot.bin classified corruption fail-closed: slot magic mismatch', 'verdict.globalChecks.corruption = 0, recomputed 1', 'verdict.classes.launch-identity.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved', 'VERDICT unresolved') -NotExpect @('matrix/reconcile.json total = 50, recomputed 49', 'roundsObserved = 25, recomputed 24', 'VERDICT disproven', 'VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $lRoundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $emptySlot = New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P149SlotAndRoundObservation -RoundDir $lRoundDir -SlotBytes $emptySlot -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        $tRoundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $tSlotPath = Join-Path $tRoundDir 'slot.bin'
        $tSlotBytes = [System.IO.File]::ReadAllBytes($tSlotPath)
        $tSlotBytes[0] = 0x58
        Update-P149SlotAndRoundObservation -RoundDir $tRoundDir -SlotBytes $tSlotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true -HeaderMagicOk $false
        $roundPath = Join-Path $tRoundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # Required evidence field types are validated strictly in both Go and PS;
    # null and wrong JSON types must never decode to a zero value or pass on key
    # presence alone.
    Test-P149NegativeCase -Name 'round-headerpayloadlen-null' -Expect 'round terminal-closure-slot-created-1: round headerPayloadLen must be a JSON integer' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('totalRounds=49', 'roundsObserved = 25, recomputed 24', 'VERDICT proven') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.headerPayloadLen = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-recordedat-nonstring' -Expect 'round terminal-closure-slot-created-1: recordedAt must be a JSON string' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('totalRounds=49', 'roundsObserved = 25, recomputed 24') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.recordedAt = 1700000000
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-recordedat-null' -Expect 'round terminal-closure-slot-created-1: recordedAt must be a JSON string' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.recordedAt = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-slotsize-string' -Expect 'round terminal-closure-slot-created-1: slotSize must be a JSON integer' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.slotSize = [string]$round.slotSize
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-error-null' -Expect 'round terminal-closure-slot-created-1: round error must be a JSON string when present' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue $null -Force
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-reopen-found-null' -Expect 'round terminal-closure-slot-created-1: reopen.found must be a boolean' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.found = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-reopen-sixslot-null' -Expect 'round terminal-closure-slot-created-1: reopen.sixSlotPrebuildComplete must be a JSON boolean' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.sixSlotPrebuildComplete = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-reopen-prerequisite-present-null' -Expect 'round terminal-closure-slot-created-1: reopen.prerequisiteIntentPresent must be a JSON boolean' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prerequisiteIntentPresent = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-reopen-prerequisite-hash-null' -Expect 'round terminal-closure-slot-created-1: reopen.prerequisiteIntentRecordHash must be a JSON string' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prerequisiteIntentRecordHash = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # An empty reopen.state string must not short-circuit the raw-state
    # comparison.
    Test-P149NegativeCase -Name 'round-reopen-state-empty' -Expect 'round terminal-closure-slot-created-1: reopen.state must be a non-empty string' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.state = ''
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'marker-cutat-number' -Expect 'round terminal-closure-slot-created-1: marker cutAt must be a JSON string' -ExpectAll @('verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.cutAt = 1700000000
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'premise-powerloss-null' -Expect 'premise.json powerLossCovered must be a JSON boolean' -ExpectAll @('verdict.classes.launch-identity.verdict = proven, recomputed unresolved', 'verdict.classes.terminal-closure.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved', 'verdict.globalChecks.premiseSatisfied = true, recomputed false') -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P149FixtureJson -Path $premisePath
        $premise.powerLossCovered = $null
        Write-P149JsonFile -Path $premisePath -Object $premise
    }

    Test-P149NegativeCase -Name 'null-round' -Expect 'round.json is not a JSON object' -Mutate {
        param($caseRoot)
        $roundPath = Join-Path (Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1') 'round.json'
        Write-P149TextFile -Path $roundPath -Text "null`n"
    }

    # ------------------------------------------------------------------
    # Natural self-exit / kill failure is never a valid injection.
    # ------------------------------------------------------------------
    Test-P149NegativeCase -Name 'killed-false' -Expect 'killed must be true' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.killed = $false
        $round.exitCode = 3
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue 'helper self-exit bound reached' -Force
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'round-error-nonempty' -Expect 'round error must be empty' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue 'helper exited before marker' -Force
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'case-mismatch-requestid' -Expect 'does not match the derived requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-written-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.requestId = 'REQUEST-P149-LI'
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'case-mismatch-class' -Expect 'does not match the plan class' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.class = 'Launch-Identity'
        Write-P149JsonFile -Path $roundPath -Object $round
        $marker = Read-P149FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.class = 'Launch-Identity'
        Write-P149FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P149RoundMarkerHash -RoundDir $roundDir
        Sync-P149Journal -Root $caseRoot
    }

    # ------------------------------------------------------------------
    # P149 six-slot prebuild and orphan binding negative fixtures.
    # ------------------------------------------------------------------
    Test-P149NegativeCase -Name 'sixslot-prebuild-false' -Expect 'round launch-identity-slot-created-1: reopen.sixSlotPrebuildComplete must be true' -ExpectAll @('verdict.classes.launch-identity.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.sixSlotPrebuildComplete = $false
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'prebuildset-consistent-false' -Expect 'round launch-identity-slot-created-1: reopen.prebuildSetConsistent must be true' -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prebuildSetConsistent = $false
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'orphan-prerequisite-present-false' -Expect 'round launch-identity-slot-header-synced-1: orphan: committed slot prerequisite intent binding is missing or mismatched' -ExpectAll @('verdict.globalChecks.orphans = 0, recomputed 1', 'verdict.classes.launch-identity.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved', 'VERDICT unresolved', 'CLASS terminal-closure: rounds=25/25 A=true B=true C=true') -NotExpect @('VERDICT disproven', 'VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prerequisiteIntentPresent = $false
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    Test-P149NegativeCase -Name 'orphan-prerequisite-hash-mismatch' -Expect 'round terminal-closure-slot-header-written-1: orphan: committed slot prerequisite intent binding is missing or mismatched' -ExpectAll @('round terminal-closure-slot-header-written-1: reopen prerequisiteIntentRecordHash does not match the fixed intent record hash', 'verdict.globalChecks.orphans = 0, recomputed 1', 'verdict.verdict = proven, recomputed unresolved', 'VERDICT unresolved', 'CLASS launch-identity: rounds=25/25 A=true B=true C=true') -NotExpect @('VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'terminal-closure-slot-header-written-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prerequisiteIntentRecordHash = 'sha256:' + ('7' * 64)
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # M-3: JSON null on a committed round's prerequisiteIntentPresent is a
    # structural field error, not an orphan (no zero-value orphan counting).
    Test-P149NegativeCase -Name 'orphan-null-present-committed-not-orphan' -Expect 'round launch-identity-slot-header-synced-1: reopen.prerequisiteIntentPresent must be a JSON boolean' -ExpectAll @('VERDICT unresolved', 'orphans=0') -NotExpect @('orphan: committed slot prerequisite intent binding', 'VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $roundDir = Get-P149RoundDir -Root $caseRoot -RoundId 'launch-identity-slot-header-synced-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P149FixtureJson -Path $roundPath
        $round.reopen.prerequisiteIntentPresent = $null
        Write-P149JsonFile -Path $roundPath -Object $round
        Sync-P149Journal -Root $caseRoot
    }

    # ------------------------------------------------------------------
    # Attributable counterexample. One slot-header-synced round keeps a
    # complete mechanism trace through slot-header-synced, but its slot.bin
    # header has payloadLen=0 / state absent. Hashes, journal, cut, reconcile
    # and the stored verdict are made consistent with the recomputed
    # "disproven" state. The verifier must exit 1 and surface VERDICT
    # disproven (never hiding the counterexample behind a generic failure).
    # ------------------------------------------------------------------
    $counterexampleDir = Join-Path $script:P149WorkDir 'neg-attributable-counterexample'
    Copy-Item -LiteralPath $script:P149BaseDir -Destination $counterexampleDir -Recurse -Force
    $ceRoundDir = Get-P149RoundDir -Root $counterexampleDir -RoundId 'launch-identity-slot-header-synced-1'
    $ceSlotBytes = New-P149SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
    Update-P149SlotAndRoundObservation -RoundDir $ceRoundDir -SlotBytes $ceSlotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
    Sync-P149Journal -Root $counterexampleDir

    $ceReconcilePath = Join-Path $counterexampleDir 'matrix\reconcile.json'
    $ceReconcile = Read-P149FixtureJson -Path $ceReconcilePath
    $ceReconcile.classes.'launch-identity'.states.absent = 16
    $ceReconcile.classes.'launch-identity'.states.'dispatched-unknown' = 9
    Write-P149JsonFile -Path $ceReconcilePath -Object $ceReconcile

    $ceVerdictPath = Join-Path $counterexampleDir 'matrix\verdict.json'
    $ceVerdict = Read-P149FixtureJson -Path $ceVerdictPath
    $ceVerdict.classes.'launch-identity'.requirementA = $false
    $ceVerdict.classes.'launch-identity'.requirementB = $false
    $ceVerdict.classes.'launch-identity'.positiveControlsPassed = 4
    $ceVerdict.classes.'launch-identity'.verdict = 'disproven'
    $ceVerdict.discriminationGate = $false
    $ceVerdict.verdict = 'disproven'
    Write-P149JsonFile -Path $ceVerdictPath -Object $ceVerdict

    $ceResult = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $counterexampleDir)
    $ceCombined = $ceResult.stdout
    if (-not [string]::IsNullOrEmpty($ceResult.stderr)) { $ceCombined = $ceCombined + $ceResult.stderr }
    $ceOk = ($ceResult.exitCode -eq 1) -and ($ceResult.stdout -match 'VERDICT disproven')
    Add-P149Check -Name 'negative-attributable-counterexample-disproven' -Ok $ceOk -Detail ('exit=' + $ceResult.exitCode + ' output=' + $ceCombined.Trim())

    # A null terminal-closure round plus a structurally valid launch-identity
    # counterexample is disproven in both Go and PS (the bad round invalidates
    # only terminal-closure).
    $mixDir = Join-Path $script:P149WorkDir 'neg-cross-class-mix-disproven'
    Copy-Item -LiteralPath $counterexampleDir -Destination $mixDir -Recurse -Force
    $mixRoundPath = Join-Path (Get-P149RoundDir -Root $mixDir -RoundId 'terminal-closure-slot-created-1') 'round.json'
    Write-P149TextFile -Path $mixRoundPath -Text "null`n"
    $mixResult = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $mixDir)
    $mixCombined = $mixResult.stdout
    if (-not [string]::IsNullOrEmpty($mixResult.stderr)) { $mixCombined = $mixCombined + $mixResult.stderr }
    $mixOk = ($mixResult.exitCode -eq 1) -and
        ($mixResult.stdout -match 'VERDICT disproven') -and
        ($mixResult.stdout -match 'totalRounds=49') -and
        ($mixResult.stdout -match 'CLASS launch-identity:.*verdict=disproven') -and
        ($mixResult.stdout -match 'CLASS terminal-closure:.*verdict=unresolved')
    Add-P149Check -Name 'negative-cross-class-mix-disproven' -Ok $mixOk -Detail ('exit=' + $mixResult.exitCode + ' output=' + $mixCombined.Trim())

    # M-3 mixed negative: a real orphan in terminal-closure invalidates only
    # that class; the launch-identity attributable counterexample stays
    # structurally valid and yields top-level disproven (corruption-free).
    $orphanMixDir = Join-Path $script:P149WorkDir 'neg-orphan-plus-counterexample'
    Copy-Item -LiteralPath $counterexampleDir -Destination $orphanMixDir -Recurse -Force
    $orphanMixTcDir = Get-P149RoundDir -Root $orphanMixDir -RoundId 'terminal-closure-slot-header-written-1'
    $orphanMixTcRoundPath = Join-Path $orphanMixTcDir 'round.json'
    $orphanMixTcRound = Read-P149FixtureJson -Path $orphanMixTcRoundPath
    $orphanMixTcRound.reopen.prerequisiteIntentPresent = $false
    Write-P149JsonFile -Path $orphanMixTcRoundPath -Object $orphanMixTcRound
    Sync-P149Journal -Root $orphanMixDir
    $orphanMixVerdictPath = Join-Path $orphanMixDir 'matrix\verdict.json'
    $orphanMixVerdict = Read-P149FixtureJson -Path $orphanMixVerdictPath
    $orphanMixVerdict.classes.'terminal-closure'.requirementA = $false
    $orphanMixVerdict.classes.'terminal-closure'.verdict = 'unresolved'
    $orphanMixVerdict.globalChecks.orphans = 1
    Write-P149JsonFile -Path $orphanMixVerdictPath -Object $orphanMixVerdict
    $orphanMixResult = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $orphanMixDir)
    $orphanMixCombined = $orphanMixResult.stdout
    if (-not [string]::IsNullOrEmpty($orphanMixResult.stderr)) { $orphanMixCombined = $orphanMixCombined + $orphanMixResult.stderr }
    $orphanMixOk = ($orphanMixResult.exitCode -eq 1) -and
        ($orphanMixResult.stdout -match 'VERDICT disproven') -and
        ($orphanMixResult.stdout -notmatch 'VERDICT: FAIL') -and
        ($orphanMixResult.stdout -match 'orphans=1') -and
        ($orphanMixResult.stdout -match 'CLASS launch-identity:.*verdict=disproven') -and
        ($orphanMixResult.stdout -match 'CLASS terminal-closure:.*verdict=unresolved')
    Add-P149Check -Name 'negative-orphan-plus-counterexample-disproven' -Ok $orphanMixOk -Detail ('exit=' + $orphanMixResult.exitCode + ' output=' + $orphanMixCombined.Trim())

    # L-1: a missing mechanism token recomputes to unresolved (not a generic
    # input-failure exit); FAIL diagnostics are preserved and both PowerShell
    # hosts produce identical output.
    $missingTokenDir = Join-Path $script:P149WorkDir 'neg-missing-mechanism-token-unresolved'
    Copy-Item -LiteralPath $script:P149BaseDir -Destination $missingTokenDir -Recurse -Force
    $mtRoundDir = Get-P149RoundDir -Root $missingTokenDir -RoundId 'terminal-closure-slot-header-synced-1'
    $mtMarker = Read-P149FixtureJson -Path (Join-Path $mtRoundDir 'marker.json')
    $mtMarker.mechanisms = @('slot-create-executed', 'flush-1-executed', 'header-write-executed')
    Write-P149FixtureMarker -RoundDir $mtRoundDir -Marker $mtMarker
    Update-P149RoundMarkerHash -RoundDir $mtRoundDir
    Sync-P149Journal -Root $missingTokenDir
    $mtSingle = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingTokenDir)
    $mtSingleCombined = $mtSingle.stdout
    if (-not [string]::IsNullOrEmpty($mtSingle.stderr)) { $mtSingleCombined = $mtSingleCombined + $mtSingle.stderr }
    $mtSingleOk = ($mtSingle.exitCode -eq 1) -and
        ($mtSingleCombined.IndexOf('FAIL: round terminal-closure-slot-header-synced-1: marker mechanisms do not match the expected stage mechanism tokens', [System.StringComparison]::Ordinal) -ge 0) -and
        ($mtSingle.stdout -match '(?m)^VERDICT unresolved$') -and
        ($mtSingleCombined.IndexOf('VERDICT: FAIL', [System.StringComparison]::Ordinal) -lt 0)
    $pwshExe = ''
    $ps51Exe = ''
    $pwshCommand = Get-Command pwsh -ErrorAction SilentlyContinue
    if ($null -ne $pwshCommand) { $pwshExe = [string]$pwshCommand.Source }
    $ps51Command = Get-Command powershell -ErrorAction SilentlyContinue
    if ($null -ne $ps51Command) { $ps51Exe = [string]$ps51Command.Source }
    if (-not [string]::IsNullOrEmpty($pwshExe) -and -not [string]::IsNullOrEmpty($ps51Exe)) {
        $mtPwsh = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingTokenDir) -HostExe $pwshExe
        $mtPs51 = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingTokenDir) -HostExe $ps51Exe
        $mtPwshText = ($mtPwsh.stdout -replace "`r`n", "`n").Trim()
        $mtPs51Text = ($mtPs51.stdout -replace "`r`n", "`n").Trim()
        $mtDualOk = ($mtPwsh.exitCode -eq 1) -and ($mtPs51.exitCode -eq 1) -and
            ($mtPwshText -ceq $mtPs51Text) -and
            ($mtPwshText.IndexOf('FAIL: round terminal-closure-slot-header-synced-1: marker mechanisms do not match the expected stage mechanism tokens', [System.StringComparison]::Ordinal) -ge 0) -and
            ($mtPwshText -match '(?m)^VERDICT unresolved$') -and
            ($mtPwshText.IndexOf('VERDICT: FAIL', [System.StringComparison]::Ordinal) -lt 0)
        Add-P149Check -Name 'missing-mechanism-token-verdict-unresolved-dual-shell' -Ok $mtDualOk -Detail ('pwshExit=' + $mtPwsh.exitCode + ' ps51Exit=' + $mtPs51.exitCode + ' identical=' + ($mtPwshText -ceq $mtPs51Text) + ' singleOk=' + $mtSingleOk)
    } else {
        Add-P149Check -Name 'missing-mechanism-token-verdict-unresolved' -Ok $mtSingleOk -Detail ('exit=' + $mtSingle.exitCode + ' first=' + (($mtSingleCombined.Trim() -split "`n")[0]))
    }

    # fix4 Low + fix5 Medium: missing payload fixture combination assertions
    # in both shells. Assertion A (legal slots): no corruption count, exit 1,
    # VERDICT: FAIL (n failures), never VERDICT unresolved. Assertion B
    # (recordHash rewritten to another format-valid hash): that slot is counted
    # as corruption against the fixed baseline, same exit semantics. Assertion
    # C (truncated/unparseable fixture): input incomplete and valid committed
    # slots are not miscounted as corruption.
    $missingFixtureDir = Join-Path $script:P149WorkDir 'neg-missing-payload-fixture-dual'
    Copy-Item -LiteralPath $script:P149BaseDir -Destination $missingFixtureDir -Recurse -Force
    Remove-Item -LiteralPath (Join-Path $missingFixtureDir 'payload\launch-identity.bin') -Force
    $mfSingle = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingFixtureDir)
    $mfSingleCombined = $mfSingle.stdout
    if (-not [string]::IsNullOrEmpty($mfSingle.stderr)) { $mfSingleCombined = $mfSingleCombined + $mfSingle.stderr }
    $mfSingleOk = ($mfSingle.exitCode -eq 1) -and
        ($mfSingleCombined.IndexOf('FAIL: payload/launch-identity.bin is missing', [System.StringComparison]::Ordinal) -ge 0) -and
        ($mfSingle.stdout -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
        ($mfSingleCombined.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0) -and
        ($mfSingleCombined.IndexOf('slot.bin classified corruption fail-closed', [System.StringComparison]::Ordinal) -lt 0) -and
        ($mfSingleCombined.IndexOf('fixed P149 baseline', [System.StringComparison]::Ordinal) -lt 0)
    if (-not [string]::IsNullOrEmpty($pwshExe) -and -not [string]::IsNullOrEmpty($ps51Exe)) {
        $mfPwsh = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingFixtureDir) -HostExe $pwshExe
        $mfPs51 = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingFixtureDir) -HostExe $ps51Exe
        $mfPwshText = ($mfPwsh.stdout -replace "`r`n", "`n").Trim()
        $mfPs51Text = ($mfPs51.stdout -replace "`r`n", "`n").Trim()
        $mfPwshErrText = ($mfPwsh.stderr -replace "`r`n", "`n").Trim()
        $mfPs51ErrText = ($mfPs51.stderr -replace "`r`n", "`n").Trim()
        $mfDualOk = ($mfPwsh.exitCode -eq 1) -and ($mfPs51.exitCode -eq 1) -and
            ($mfPwshText -ceq $mfPs51Text) -and ($mfPwshErrText -ceq $mfPs51ErrText) -and
            ($mfPwshText -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
            ($mfPwshText.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0) -and
            ($mfPwshText.IndexOf('slot.bin classified corruption fail-closed', [System.StringComparison]::Ordinal) -lt 0) -and
            ($mfPwshText.IndexOf('fixed P149 baseline', [System.StringComparison]::Ordinal) -lt 0)
        Add-P149Check -Name 'missing-payload-fixture-verdict-fail-dual-shell' -Ok $mfDualOk -Detail ('pwshExit=' + $mfPwsh.exitCode + ' ps51Exit=' + $mfPs51.exitCode + ' identical=' + ($mfPwshText -ceq $mfPs51Text) + ' singleOk=' + $mfSingleOk)
    } else {
        Add-P149Check -Name 'missing-payload-fixture-verdict-fail' -Ok $mfSingleOk -Detail ('exit=' + $mfSingle.exitCode + ' first=' + (($mfSingleCombined.Trim() -split "`n")[0]))
    }

    # fix5 Medium combination assertion B (dual shell): missing fixture plus one
    # committed slot whose recordHash is another format-valid hash still counts
    # that slot as corruption via the fixed baseline, keeping input-incomplete
    # exit semantics.
    $missingCorruptFixtureDir = Join-Path $script:P149WorkDir 'neg-missing-payload-fixture-corrupt-dual'
    Copy-Item -LiteralPath $script:P149BaseDir -Destination $missingCorruptFixtureDir -Recurse -Force
    Invoke-P149MissingFixtureCorruptSlotMutation -RootPath $missingCorruptFixtureDir -Class 'terminal-closure'
    $mcfCorruptionLine = 'FAIL: round terminal-closure-slot-header-synced-1: slot.bin classified corruption fail-closed: slot payload sha256 does not match the fixed P149 baseline'
    $mcfSingle = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingCorruptFixtureDir)
    $mcfSingleCombined = $mcfSingle.stdout
    if (-not [string]::IsNullOrEmpty($mcfSingle.stderr)) { $mcfSingleCombined = $mcfSingleCombined + $mcfSingle.stderr }
    $mcfSingleOk = ($mcfSingle.exitCode -eq 1) -and
        ($mcfSingleCombined.IndexOf($mcfCorruptionLine, [System.StringComparison]::Ordinal) -ge 0) -and
        ($mcfSingle.stdout -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
        ($mcfSingleCombined.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0)
    if (-not [string]::IsNullOrEmpty($pwshExe) -and -not [string]::IsNullOrEmpty($ps51Exe)) {
        $mcfPwsh = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingCorruptFixtureDir) -HostExe $pwshExe
        $mcfPs51 = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $missingCorruptFixtureDir) -HostExe $ps51Exe
        $mcfPwshText = ($mcfPwsh.stdout -replace "`r`n", "`n").Trim()
        $mcfPs51Text = ($mcfPs51.stdout -replace "`r`n", "`n").Trim()
        $mcfPwshErrText = ($mcfPwsh.stderr -replace "`r`n", "`n").Trim()
        $mcfPs51ErrText = ($mcfPs51.stderr -replace "`r`n", "`n").Trim()
        $mcfDualOk = ($mcfPwsh.exitCode -eq 1) -and ($mcfPs51.exitCode -eq 1) -and
            ($mcfPwshText -ceq $mcfPs51Text) -and ($mcfPwshErrText -ceq $mcfPs51ErrText) -and
            ($mcfPwshText.IndexOf($mcfCorruptionLine, [System.StringComparison]::Ordinal) -ge 0) -and
            ($mcfPwshText -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
            ($mcfPwshText.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0)
        Add-P149Check -Name 'missing-payload-fixture-corrupt-slot-dual-shell' -Ok $mcfDualOk -Detail ('pwshExit=' + $mcfPwsh.exitCode + ' ps51Exit=' + $mcfPs51.exitCode + ' identical=' + ($mcfPwshText -ceq $mcfPs51Text) + ' singleOk=' + $mcfSingleOk)
    } else {
        Add-P149Check -Name 'missing-payload-fixture-corrupt-slot' -Ok $mcfSingleOk -Detail ('exit=' + $mcfSingle.exitCode + ' first=' + (($mcfSingleCombined.Trim() -split "`n")[0]))
    }

    # fix5 Medium combination assertion C (dual shell): an unparseable
    # (truncated) payload fixture is input incomplete and valid committed slots
    # are not miscounted as corruption.
    $unparseableFixtureDir = Join-Path $script:P149WorkDir 'neg-unparseable-payload-fixture-dual'
    Copy-Item -LiteralPath $script:P149BaseDir -Destination $unparseableFixtureDir -Recurse -Force
    Invoke-P149UnparseableFixtureMutation -RootPath $unparseableFixtureDir -Class 'launch-identity'
    $ufInvalidLine = 'FAIL: payload/launch-identity.bin is not a valid class payload fixture'
    $ufSingle = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $unparseableFixtureDir)
    $ufSingleCombined = $ufSingle.stdout
    if (-not [string]::IsNullOrEmpty($ufSingle.stderr)) { $ufSingleCombined = $ufSingleCombined + $ufSingle.stderr }
    $ufSingleOk = ($ufSingle.exitCode -eq 1) -and
        ($ufSingleCombined.IndexOf($ufInvalidLine, [System.StringComparison]::Ordinal) -ge 0) -and
        ($ufSingle.stdout -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
        ($ufSingleCombined.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0) -and
        ($ufSingleCombined.IndexOf('slot.bin classified corruption fail-closed', [System.StringComparison]::Ordinal) -lt 0) -and
        ($ufSingleCombined.IndexOf('fixed P149 baseline', [System.StringComparison]::Ordinal) -lt 0)
    if (-not [string]::IsNullOrEmpty($pwshExe) -and -not [string]::IsNullOrEmpty($ps51Exe)) {
        $ufPwsh = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $unparseableFixtureDir) -HostExe $pwshExe
        $ufPs51 = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $unparseableFixtureDir) -HostExe $ps51Exe
        $ufPwshText = ($ufPwsh.stdout -replace "`r`n", "`n").Trim()
        $ufPs51Text = ($ufPs51.stdout -replace "`r`n", "`n").Trim()
        $ufPwshErrText = ($ufPwsh.stderr -replace "`r`n", "`n").Trim()
        $ufPs51ErrText = ($ufPs51.stderr -replace "`r`n", "`n").Trim()
        $ufDualOk = ($ufPwsh.exitCode -eq 1) -and ($ufPs51.exitCode -eq 1) -and
            ($ufPwshText -ceq $ufPs51Text) -and ($ufPwshErrText -ceq $ufPs51ErrText) -and
            ($ufPwshText.IndexOf($ufInvalidLine, [System.StringComparison]::Ordinal) -ge 0) -and
            ($ufPwshText -match '(?m)^VERDICT: FAIL \(\d+ failures\)$') -and
            ($ufPwshText.IndexOf('VERDICT unresolved', [System.StringComparison]::Ordinal) -lt 0) -and
            ($ufPwshText.IndexOf('slot.bin classified corruption fail-closed', [System.StringComparison]::Ordinal) -lt 0) -and
            ($ufPwshText.IndexOf('fixed P149 baseline', [System.StringComparison]::Ordinal) -lt 0)
        Add-P149Check -Name 'unparseable-payload-fixture-input-incomplete-dual-shell' -Ok $ufDualOk -Detail ('pwshExit=' + $ufPwsh.exitCode + ' ps51Exit=' + $ufPs51.exitCode + ' identical=' + ($ufPwshText -ceq $ufPs51Text) + ' singleOk=' + $ufSingleOk)
    } else {
        Add-P149Check -Name 'unparseable-payload-fixture-input-incomplete' -Ok $ufSingleOk -Detail ('exit=' + $ufSingle.exitCode + ' first=' + (($ufSingleCombined.Trim() -split "`n")[0]))
    }

    # ------------------------------------------------------------------
    # Static checks on the rig scripts themselves.
    # ------------------------------------------------------------------
    $requiredScripts = @('Invoke-P149Matrix.ps1', 'Get-P149Verdict.ps1', 'New-P149Evidence.ps1', 'Test-P149Rig.ps1')
    foreach ($scriptName in $requiredScripts) {
        $scriptPath = Join-Path $script:P149RigFull $scriptName
        $exists = Test-Path -LiteralPath $scriptPath -PathType Leaf
        Add-P149Check -Name ('static-exists-' + $scriptName) -Ok $exists
    }
    $allScripts = @(Get-ChildItem -LiteralPath $script:P149RigFull -Filter '*.ps1' -File | Sort-Object Name)
    foreach ($scriptItem in $allScripts) {
        $scriptName = $scriptItem.Name
        $scriptPath = $scriptItem.FullName
        $bytes = [System.IO.File]::ReadAllBytes($scriptPath)
        $bomOk = ($bytes.Length -ge 3) -and ($bytes[0] -eq 0xEF) -and ($bytes[1] -eq 0xBB) -and ($bytes[2] -eq 0xBF)
        $lfOnly = $true
        foreach ($byte in $bytes) {
            if ($byte -eq 0x0D) { $lfOnly = $false; break }
        }
        Add-P149Check -Name ('static-encoding-bom-lf-' + $scriptName) -Ok ($bomOk -and $lfOnly) -Detail ('bom=' + $bomOk + ' lfOnly=' + $lfOnly)
        $tokens = $null
        $parseErrors = $null
        [void][System.Management.Automation.Language.Parser]::ParseFile($scriptPath, [ref]$tokens, [ref]$parseErrors)
        $parseOk = ($null -eq $parseErrors) -or ($parseErrors.Count -eq 0)
        $parseDetail = ''
        if (-not $parseOk) { $parseDetail = [string]$parseErrors[0].Message }
        Add-P149Check -Name ('static-parse-' + $scriptName) -Ok $parseOk -Detail $parseDetail
        $text = [System.IO.File]::ReadAllText($scriptPath, [System.Text.Encoding]::UTF8)
        $inlineIfPattern = '\$\(\s*if\b'
        $hasInlineIf = [regex]::IsMatch($text, $inlineIfPattern, [System.Text.RegularExpressions.RegexOptions]::IgnoreCase)
        Add-P149Check -Name ('static-no-inline-if-subexpr-' + $scriptName) -Ok (-not $hasInlineIf)
    }

    # Extra-argument rejection on New-P149Evidence.ps1.
    $extraArgumentTarget = Join-Path $script:P149WorkDir 'extra-arg-target'
    $extraResult = Invoke-P149ChildScript -ScriptPath $script:P149NewEvidencePath -Arguments @('-Root', $script:P149BaseDir, '-Out', $extraArgumentTarget, '-Replace')
    $extraOk = ($extraResult.exitCode -ne 0) -and (-not (Test-Path -LiteralPath $extraArgumentTarget))
    Add-P149Check -Name 'new-evidence-rejects-extra-argument' -Ok $extraOk -Detail ('exit=' + $extraResult.exitCode)

    # Existing-target refusal (never overwrite/replace/rollback).
    $existingTarget = Join-Path $script:P149WorkDir 'existing-target'
    [void][System.IO.Directory]::CreateDirectory($existingTarget)
    $existingResult = Invoke-P149ChildScript -ScriptPath $script:P149NewEvidencePath -Arguments @('-Root', $script:P149BaseDir, '-Out', $existingTarget)
    $existingOk = ($existingResult.exitCode -ne 0) -and (Test-Path -LiteralPath $existingTarget)
    Add-P149Check -Name 'new-evidence-refuses-existing-target' -Ok $existingOk -Detail ('exit=' + $existingResult.exitCode)

    # Positive archive flow: New-P149Evidence copies the allow-listed synthetic
    # fixture (store directories excluded), the archive holds the canonical
    # file count and still verifies.
    $archiveTarget = Join-Path $script:P149WorkDir 'archive-out'
    $archiveResult = Invoke-P149ChildScript -ScriptPath $script:P149NewEvidencePath -Arguments @('-Root', $script:P149BaseDir, '-Out', $archiveTarget)
    Add-P149Check -Name 'new-evidence-archives-positive-fixture' -Ok ($archiveResult.exitCode -eq 0) -Detail ('exit=' + $archiveResult.exitCode + ' out=' + $archiveResult.stdout.Trim())
    $storeDirCount = 0
    $archiveFileCount = 0
    if (Test-Path -LiteralPath $archiveTarget) {
        $storeDirCount = @(Get-ChildItem -LiteralPath $archiveTarget -Recurse -Force -Directory | Where-Object { $_.Name -eq 'store' }).Count
        $archiveFileCount = @(Get-ChildItem -LiteralPath $archiveTarget -Recurse -Force -File).Count
    }
    Add-P149Check -Name 'new-evidence-archive-has-no-store-dirs' -Ok ($archiveResult.exitCode -eq 0 -and $storeDirCount -eq 0) -Detail ('storeDirs=' + $storeDirCount)
    Add-P149Check -Name 'new-evidence-archive-canonical-count' -Ok ($archiveResult.exitCode -eq 0 -and $archiveFileCount -eq 159) -Detail ('files=' + $archiveFileCount)
    if ($archiveResult.exitCode -eq 0) {
        $archiveVerify = Invoke-P149ChildScript -ScriptPath $script:P149VerifierPath -Arguments @('-Root', $archiveTarget)
        Add-P149Check -Name 'new-evidence-archive-verifies' -Ok ($archiveVerify.exitCode -eq 0) -Detail ('exit=' + $archiveVerify.exitCode)
    } else {
        Add-P149Check -Name 'new-evidence-archive-verifies' -Ok $false -Detail 'archive did not succeed'
    }

    # Negative: a source without matrix\run.log must be rejected with exit 1,
    # leave no target directory and no staging residue. The synthetic fixture
    # matrix\run.log is moved away and restored in finally.
    $runLogOriginal = Join-Path $script:P149BaseDir 'matrix\run.log'
    $runLogBackup = Join-Path $script:P149WorkDir 'run-log-backup.txt'
    $missingRunLogTarget = Join-Path $script:P149WorkDir 'missing-run-log-out'
    $missingRunLogResult = $null
    $runLogMoved = $false
    try {
        Move-Item -LiteralPath $runLogOriginal -Destination $runLogBackup -Force
        $runLogMoved = $true
        $missingRunLogResult = Invoke-P149ChildScript -ScriptPath $script:P149NewEvidencePath -Arguments @('-Root', $script:P149BaseDir, '-Out', $missingRunLogTarget)
    } finally {
        if ($runLogMoved -and (Test-Path -LiteralPath $runLogBackup)) {
            if (Test-Path -LiteralPath $runLogOriginal) {
                Remove-Item -LiteralPath $runLogOriginal -Force
            }
            Move-Item -LiteralPath $runLogBackup -Destination $runLogOriginal -Force
        }
    }
    $missingRunLogDetail = 'no-result'
    if ($null -ne $missingRunLogResult) {
        $missingRunLogDetail = 'exit=' + $missingRunLogResult.exitCode + ' out=' + $missingRunLogResult.stdout.Trim()
    }
    $missingRunLogStagingCount = @(Get-ChildItem -LiteralPath $script:P149WorkDir -Force | Where-Object { $_.Name -like '.missing-run-log-out.staging-*' }).Count
    $missingRunLogMentionsFile = ($null -ne $missingRunLogResult) -and ($missingRunLogResult.stdout.IndexOf('matrix\run.log', [System.StringComparison]::Ordinal) -ge 0)
    $runLogRestored = Test-Path -LiteralPath $runLogOriginal -PathType Leaf
    $missingRunLogOk = ($null -ne $missingRunLogResult) -and ($missingRunLogResult.exitCode -eq 1) -and (-not (Test-Path -LiteralPath $missingRunLogTarget)) -and $missingRunLogMentionsFile -and ($missingRunLogStagingCount -eq 0) -and $runLogRestored
    Add-P149Check -Name 'new-evidence-rejects-missing-run-log' -Ok $missingRunLogOk -Detail ($missingRunLogDetail + ' targetExists=' + (Test-Path -LiteralPath $missingRunLogTarget) + ' stagingResidue=' + $missingRunLogStagingCount + ' restored=' + $runLogRestored)

    # Negative: a round leaf that is a reparse point must be rejected. File
    # symbolic link creation needs SeCreateSymbolicLinkPrivilege (or Developer
    # Mode); probe the host first. When the host cannot create symlinks the
    # dynamic case is skipped (never reported as passed) and the static check
    # below pins the round leaf guard to Assert-P149SourceRegularLeaf.
    $symlinkProbeDir = Join-Path $script:P149WorkDir 'symlink-probe'
    [void][System.IO.Directory]::CreateDirectory($symlinkProbeDir)
    $symlinkProbeTarget = Join-Path $symlinkProbeDir 'probe-target.txt'
    $symlinkProbeLink = Join-Path $symlinkProbeDir 'probe-link.txt'
    Write-P149TextFile -Path $symlinkProbeTarget -Text ('symlink probe' + "`n")
    $canCreateFileSymlink = $false
    try {
        [void](New-Item -ItemType SymbolicLink -Path $symlinkProbeLink -Target $symlinkProbeTarget -ErrorAction Stop)
        $probeAttributes = (Get-Item -LiteralPath $symlinkProbeLink -Force).Attributes
        if (($probeAttributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            $canCreateFileSymlink = $true
        }
    } catch {
        $canCreateFileSymlink = $false
    } finally {
        try { [System.IO.File]::Delete($symlinkProbeLink) } catch { }
        Remove-Item -LiteralPath $symlinkProbeDir -Recurse -Force -ErrorAction SilentlyContinue
    }

    if ($canCreateFileSymlink) {
        $leafRoundDir = Get-P149RoundDir -Root $script:P149BaseDir -RoundId 'launch-identity-slot-created-1'
        $leafSlotPath = Join-Path $leafRoundDir 'slot.bin'
        $leafSlotBytes = [System.IO.File]::ReadAllBytes($leafSlotPath)
        $leafTargetFile = Join-Path $script:P149WorkDir 'leaf-reparse-target.bin'
        [System.IO.File]::WriteAllBytes($leafTargetFile, $leafSlotBytes)
        $leafReparseTarget = Join-Path $script:P149WorkDir 'leaf-reparse-out'
        $leafReparseResult = $null
        $leafSlotReplaced = $false
        try {
            [System.IO.File]::Delete($leafSlotPath)
            $leafSlotReplaced = $true
            [void](New-Item -ItemType SymbolicLink -Path $leafSlotPath -Target $leafTargetFile -ErrorAction Stop)
            $leafReparseResult = Invoke-P149ChildScript -ScriptPath $script:P149NewEvidencePath -Arguments @('-Root', $script:P149BaseDir, '-Out', $leafReparseTarget)
        } finally {
            if ($leafSlotReplaced) {
                try { [System.IO.File]::Delete($leafSlotPath) } catch { }
                [System.IO.File]::WriteAllBytes($leafSlotPath, $leafSlotBytes)
            }
            try { [System.IO.File]::Delete($leafTargetFile) } catch { }
        }
        $leafReparseDetail = 'no-result'
        if ($null -ne $leafReparseResult) {
            $leafReparseDetail = 'exit=' + $leafReparseResult.exitCode + ' out=' + $leafReparseResult.stdout.Trim()
        }
        $leafReparseStagingCount = @(Get-ChildItem -LiteralPath $script:P149WorkDir -Force | Where-Object { $_.Name -like '.leaf-reparse-out.staging-*' }).Count
        $leafReparseOk = ($null -ne $leafReparseResult) -and ($leafReparseResult.exitCode -eq 1) -and (-not (Test-Path -LiteralPath $leafReparseTarget)) -and ($leafReparseResult.stdout.IndexOf('reparse point', [System.StringComparison]::Ordinal) -ge 0) -and ($leafReparseStagingCount -eq 0)
        Add-P149Check -Name 'new-evidence-rejects-round-leaf-reparse' -Ok $leafReparseOk -Detail ($leafReparseDetail + ' targetExists=' + (Test-Path -LiteralPath $leafReparseTarget) + ' stagingResidue=' + $leafReparseStagingCount)
    } else {
        Write-Output 'SKIP: new-evidence-rejects-round-leaf-reparse (host cannot create file symbolic links)'
    }

    # Static guard for the skipped reparse case: the round leaf loop in
    # New-P149Evidence.ps1 must call Assert-P149SourceRegularLeaf and must not
    # fall back to a leaf-only Test-Path check.
    $newEvidenceText = [System.IO.File]::ReadAllText($script:P149NewEvidencePath, [System.Text.Encoding]::UTF8)
    $roundLeafGuardPattern = 'foreach\s*\(\s*\$fileName\s+in\s+@\(\s*''round\.json''\s*,\s*''marker\.json''\s*,\s*''slot\.bin''\s*\)\s*\)\s*\{\s*Assert-P149SourceRegularLeaf\b'
    $roundLeafLegacyPattern = '\$fileName\s*\)\s*-PathType\s+Leaf'
    $roundLeafGuardMatch = [regex]::IsMatch($newEvidenceText, $roundLeafGuardPattern)
    $roundLeafLegacyMatch = [regex]::IsMatch($newEvidenceText, $roundLeafLegacyPattern)
    $roundLeafGuardOk = $roundLeafGuardMatch -and (-not $roundLeafLegacyMatch)
    Add-P149Check -Name 'static-new-evidence-round-leaf-reparse-guard' -Ok $roundLeafGuardOk -Detail ('guard=' + $roundLeafGuardMatch + ' legacyLeafOnly=' + $roundLeafLegacyMatch)

    # Invoke-P149Matrix argument validation (without launching Go).
    $roundsTarget = Join-Path $script:P149WorkDir 'rounds-invalid-target'
    $roundsResult = Invoke-P149ChildScript -ScriptPath $script:P149InvokeMatrixPath -Arguments @('-Out', $roundsTarget, '-Rounds', '3')
    Add-P149Check -Name 'invoke-matrix-rejects-rounds-not-5' -Ok ($roundsResult.exitCode -ne 0) -Detail ('exit=' + $roundsResult.exitCode)

    $roundsEnvTarget = Join-Path $script:P149WorkDir 'rounds-env-invalid-target'
    $previousRoundsEnv = $env:PROOFRAIL_P149_ROUNDS
    try {
        $env:PROOFRAIL_P149_ROUNDS = '3'
        $roundsEnvResult = Invoke-P149ChildScript -ScriptPath $script:P149InvokeMatrixPath -Arguments @('-Out', $roundsEnvTarget)
    } finally {
        if ($null -eq $previousRoundsEnv) {
            Remove-Item Env:PROOFRAIL_P149_ROUNDS -ErrorAction SilentlyContinue
        } else {
            $env:PROOFRAIL_P149_ROUNDS = $previousRoundsEnv
        }
    }
    $roundsEnvOk = ($roundsEnvResult.exitCode -ne 0) -and (-not (Test-Path -LiteralPath $roundsEnvTarget))
    Add-P149Check -Name 'invoke-matrix-rejects-env-rounds-not-5' -Ok $roundsEnvOk -Detail ('exit=' + $roundsEnvResult.exitCode)

    $nonEmptyTarget = Join-Path $script:P149WorkDir 'non-empty-out'
    [void][System.IO.Directory]::CreateDirectory($nonEmptyTarget)
    $markerFile = Join-Path $nonEmptyTarget 'keep.txt'
    Write-P149TextFile -Path $markerFile -Text 'keep'
    $nonEmptyResult = Invoke-P149ChildScript -ScriptPath $script:P149InvokeMatrixPath -Arguments @('-Out', $nonEmptyTarget)
    $nonEmptyOk = ($nonEmptyResult.exitCode -ne 0) -and (Test-Path -LiteralPath $markerFile)
    Add-P149Check -Name 'invoke-matrix-refuses-non-empty-out' -Ok $nonEmptyOk -Detail ('exit=' + $nonEmptyResult.exitCode)

    $unsafeTestNameTarget = Join-Path $script:P149WorkDir 'unsafe-testname-out'
    $unsafeTestNameResult = Invoke-P149ChildScript -ScriptPath $script:P149InvokeMatrixPath -Arguments @('-Out', $unsafeTestNameTarget, '-TestName', 'bad name')
    $unsafeTestNameOk = ($unsafeTestNameResult.exitCode -ne 0) -and (-not (Test-Path -LiteralPath $unsafeTestNameTarget))
    Add-P149Check -Name 'invoke-matrix-rejects-unsafe-testname' -Ok $unsafeTestNameOk -Detail ('exit=' + $unsafeTestNameResult.exitCode)

    # M-5: a legal but non-matching -TestName lets `go test` exit 0 without
    # producing any matrix artifact. Invoke-P149Matrix must still fail with a
    # non-zero exit and a clear missing-artifact diagnostic, and the run log is
    # created exclusively after go test.
    $zeroMatchTarget = Join-Path $script:P149WorkDir 'zero-match-out'
    $zeroMatchResult = Invoke-P149ChildScript -ScriptPath $script:P149InvokeMatrixPath -Arguments @('-Out', $zeroMatchTarget, '-TestName', '^TestP149NoSuchTest$')
    $zeroMatchCombined = $zeroMatchResult.stdout
    if (-not [string]::IsNullOrEmpty($zeroMatchResult.stderr)) { $zeroMatchCombined = $zeroMatchCombined + $zeroMatchResult.stderr }
    $zeroMatchRunLog = Join-Path $zeroMatchTarget 'matrix\run.log'
    $zeroMatchOk = ($zeroMatchResult.exitCode -ne 0) -and
        ($zeroMatchCombined.IndexOf('INVOKE-P149-MATRIX exitCode=0', [System.StringComparison]::Ordinal) -lt 0) -and
        ($zeroMatchCombined.IndexOf('INVOKE-P149-MATRIX FAIL: missing required matrix artifact: premise.json', [System.StringComparison]::Ordinal) -ge 0) -and
        (Test-Path -LiteralPath $zeroMatchRunLog -PathType Leaf) -and
        (-not (Test-Path -LiteralPath (Join-Path $zeroMatchTarget 'premise.json')))
    Add-P149Check -Name 'invoke-matrix-zero-match-artifact-guard' -Ok $zeroMatchOk -Detail ('exit=' + $zeroMatchResult.exitCode + ' first=' + (($zeroMatchCombined.Trim() -split "`n")[0]))
} catch {
    Add-P149Check -Name 'selftest-exception' -Ok $false -Detail $_.Exception.Message
} finally {
    if (Test-Path -LiteralPath $script:P149WorkDir) {
        Remove-Item -LiteralPath $script:P149WorkDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

Write-Output ('CHECKS: ' + $script:P149ChecksPassed + '/' + $script:P149ChecksTotal)
if ($script:P149ChecksPassed -ne $script:P149ChecksTotal) {
    exit 1
}
exit 0
