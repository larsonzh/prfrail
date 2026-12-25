# Test-P139Rig.ps1 - hermetic self-test for the P139 L/T C6 slot rig.
#
# Builds a synthetic POSITIVE evidence fixture (50 rounds, valid marker/round/
# slot.bin/journal hash chain/plan/cut/reconcile/verdict) and asserts
# Get-P139Verdict.ps1 exits 0. It then builds NEGATIVE fixture variants and
# asserts Get-P139Verdict.ps1 exits 1 for each one with hashes/chains repaired
# where the mutation targets a semantic field. Static checks cover the rig
# scripts' encoding (UTF-8 BOM + LF), parser validity, the absence of inline
# if-subexpression syntax, and extra-argument rejection on New-P139Evidence.ps1.
#
# All temporary fixtures live under the system TEMP directory and are removed
# at the end. The script never modifies repository files.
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

$script:P139Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P139Classes = @('L', 'T')
$script:P139ChecksPassed = 0
$script:P139ChecksTotal = 0

$script:P139RigFull = [System.IO.Path]::GetFullPath($RigDir)
$script:P139VerifierPath = Join-Path $script:P139RigFull 'Get-P139Verdict.ps1'
$script:P139NewEvidencePath = Join-Path $script:P139RigFull 'New-P139Evidence.ps1'
$script:P139InvokeMatrixPath = Join-Path $script:P139RigFull 'Invoke-P139Matrix.ps1'
$script:P139HostExe = [System.Diagnostics.Process]::GetCurrentProcess().MainModule.FileName
$script:P139HostName = [System.IO.Path]::GetFileNameWithoutExtension($script:P139HostExe)
$script:P139HostIsWindowsPowerShell = ($script:P139HostName.ToLowerInvariant() -eq 'powershell')

$script:P139JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P139JsonSupportsDateKind = $true
} catch {
    $script:P139JsonSupportsDateKind = $false
}

function ConvertFrom-P139Json {
    param([Parameter(Mandatory = $true)][string]$Text)
    if ($script:P139JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

function Add-P139Check {
    param([string]$Name, [bool]$Ok, [string]$Detail)
    $script:P139ChecksTotal = $script:P139ChecksTotal + 1
    if ($Ok) {
        $script:P139ChecksPassed = $script:P139ChecksPassed + 1
        Write-Output ('PASS: ' + $Name)
        return
    }
    if ([string]::IsNullOrEmpty($Detail)) {
        Write-Output ('FAIL: ' + $Name)
    } else {
        Write-Output ('FAIL: ' + $Name + ' - ' + $Detail)
    }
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

function Write-P139Utf8Bytes {
    param([string]$Path, [byte[]]$Bytes)
    $parent = Split-Path -Parent $Path
    if (-not (Test-Path -LiteralPath $parent)) {
        [void][System.IO.Directory]::CreateDirectory($parent)
    }
    [System.IO.File]::WriteAllBytes($Path, $Bytes)
}

function Write-P139TextFile {
    param([string]$Path, [string]$Text)
    $encoding = New-Object System.Text.UTF8Encoding($false)
    Write-P139Utf8Bytes -Path $Path -Bytes $encoding.GetBytes($Text)
}

function Write-P139JsonFile {
    param([string]$Path, $Object)
    $text = ConvertTo-Json -InputObject $Object -Depth 12
    Write-P139TextFile -Path $Path -Text ($text + "`n")
}

function Read-P139FixtureJson {
    param([string]$Path)
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    $text = [System.Text.Encoding]::UTF8.GetString($bytes)
    if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
    return (ConvertFrom-P139Json -Text $text)
}

function Invoke-P139ChildScript {
    param([string]$ScriptPath, [string[]]$Arguments)
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $script:P139HostExe
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
    $argLine = '-NoProfile'
    if ($script:P139HostIsWindowsPowerShell) {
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

function Get-P139RoundDir {
    param([string]$Root, [string]$RoundId)
    return (Join-Path (Join-Path $Root 'rounds') $RoundId)
}

function New-P139SlotBytesFromParts {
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

function Get-P139ClassRequestId {
    param([string]$Class)
    if ($Class -ceq 'L') { return 'request-p139-l' }
    return 'request-p139-t'
}

function Get-P139ClassPayloadText {
    param([string]$Class, [string]$RequestId = '')
    if ([string]::IsNullOrEmpty($RequestId)) {
        $RequestId = Get-P139ClassRequestId -Class $Class
    }
    if ($Class -ceq 'L') {
        return ('{"schema":"proofrail.p139.synthetic.v1","receipt":{"requestId":"' + $RequestId + '"},"padding":"l-0000000000000000000000000000000000000000"}' + "`n")
    }
    return ('{"schema":"proofrail.p139.synthetic.v1","intent":{"requestId":"' + $RequestId + '"},"padding":"t-0000000000000000000000000000000000000000"}' + "`n")
}

function Get-P139ClassPayloadBytes {
    param([string]$Class, [string]$RequestId = '')
    $payloadText = Get-P139ClassPayloadText -Class $Class -RequestId $RequestId
    return [System.Text.Encoding]::UTF8.GetBytes($payloadText)
}

function Get-P139ExpectedMechanisms {
    param([string]$Stage)
    if ($Stage -ceq 'slot-data-synced') { return @('flush-1-executed') }
    if ($Stage -ceq 'slot-header-written') { return @('flush-1-executed', 'header-write-executed') }
    if ($Stage -ceq 'slot-header-synced') { return @('flush-1-executed', 'header-write-executed', 'flush-2-executed') }
    return @()
}

function New-P139SyntheticSlotBytes {
    param([string]$Class, [string]$Stage)
    $payloadBytes = Get-P139ClassPayloadBytes -Class $Class
    if ($Stage -ceq 'slot-header-written' -or $Stage -ceq 'slot-header-synced') {
        return (New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length))
    }
    if ($Stage -ceq 'slot-written' -or $Stage -ceq 'slot-data-synced') {
        return (New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]0))
    }
    return (New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0))
}

function New-P139SyntheticFixture {
    param([string]$RootPath)
    [void][System.IO.Directory]::CreateDirectory($RootPath)

    $launchPayload = Get-P139ClassPayloadBytes -Class 'L'
    $terminalPayload = Get-P139ClassPayloadBytes -Class 'T'
    $premise = [ordered]@{
        schema                      = 'proofrail.p139.premise.v1'
        platform                    = 'windows'
        premise                     = 'windows-local-ntfs-fixed-c6slot-process-kill'
        buildTags                   = @('p139native', 'c6slot')
        volume                      = [ordered]@{ satisfied = $true; driveType = 'fixed'; filesystem = 'NTFS'; local = $true }
        injection                   = 'process-kill'
        powerLossCovered            = $false
        roundsPerCell               = 5
        classes                     = @('L', 'T')
        stages                      = @($script:P139Stages)
        launchIntentPayloadBytes    = $launchPayload.Length
        terminalIntentPayloadBytes  = $terminalPayload.Length
        launchIntentPayloadSha256   = Get-P139Sha256Hex -Bytes $launchPayload
        terminalIntentPayloadSha256 = Get-P139Sha256Hex -Bytes $terminalPayload
    }
    Write-P139JsonFile -Path (Join-Path $RootPath 'premise.json') -Object $premise

    $plan = New-Object System.Collections.ArrayList
    $cutEntries = New-Object System.Collections.ArrayList
    $journalLines = New-Object System.Collections.ArrayList
    $roundsDir = Join-Path $RootPath 'rounds'
    [void][System.IO.Directory]::CreateDirectory($roundsDir)
    $prevHash = ('0' * 64)
    $seq = 0
    foreach ($class in $script:P139Classes) {
        foreach ($stage in $script:P139Stages) {
            for ($index = 1; $index -le 5; $index++) {
                $seq = $seq + 1
                $roundId = $class + '-' + $stage + '-' + $index
                $requestId = Get-P139ClassRequestId -Class $class
                $pidValue = 1000 + $seq
                $stageIndex = [Array]::IndexOf($script:P139Stages, $stage)
                $trace = New-Object System.Collections.ArrayList
                for ($stagePos = 0; $stagePos -le $stageIndex; $stagePos++) {
                    [void]$trace.Add($script:P139Stages[$stagePos])
                }
                $mechanisms = @(Get-P139ExpectedMechanisms -Stage $stage)
                $roundDir = Join-Path $roundsDir $roundId
                [void][System.IO.Directory]::CreateDirectory($roundDir)

                $marker = [ordered]@{
                    schema     = 'proofrail.p139.marker.v1'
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
                Write-P139Utf8Bytes -Path (Join-Path $roundDir 'marker.json') -Bytes $markerBytes
                $markerSha = Get-P139Sha256Hex -Bytes $markerBytes

                $slotBytes = New-P139SyntheticSlotBytes -Class $class -Stage $stage
                Write-P139Utf8Bytes -Path (Join-Path $roundDir 'slot.bin') -Bytes $slotBytes
                $slotSha = Get-P139Sha256Hex -Bytes $slotBytes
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
                    schema           = 'proofrail.p139.round.v1'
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
                        prebuildSetConsistent = $true
                        state                 = $state
                        found                 = $found
                        decodeOk              = $decodeOk
                        corruption            = $false
                    }
                    recordedAt       = '2026-12-25T00:00:01Z'
                }
                $roundText = (ConvertTo-Json -InputObject $round -Depth 12) + "`n"
                $roundBytes = [System.Text.Encoding]::UTF8.GetBytes($roundText)
                Write-P139Utf8Bytes -Path (Join-Path $roundDir 'round.json') -Bytes $roundBytes
                $roundSha = Get-P139Sha256Hex -Bytes $roundBytes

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
                $prevHash = Get-P139Sha256Hex -Bytes $lineBytes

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

    Write-P139JsonFile -Path (Join-Path $RootPath 'matrix\plan.json') -Object @($plan)
    Write-P139JsonFile -Path (Join-Path $RootPath 'matrix\cut.json') -Object @($cutEntries)
    $journalText = ($journalLines -join "`n") + "`n"
    Write-P139TextFile -Path (Join-Path $RootPath 'journal.jsonl') -Text $journalText

    $reconcile = [ordered]@{
        schema  = 'proofrail.p139.reconcile.v1'
        total   = 50
        classes = [ordered]@{
            L = [ordered]@{
                rounds = 25
                states = [ordered]@{ 'absent' = 15; 'dispatched-unknown' = 10; 'corruption' = 0; 'void' = 0 }
            }
            T = [ordered]@{
                rounds = 25
                states = [ordered]@{ 'absent' = 15; 'dispatched-unknown' = 10; 'corruption' = 0; 'void' = 0 }
            }
        }
    }
    Write-P139JsonFile -Path (Join-Path $RootPath 'matrix\reconcile.json') -Object $reconcile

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
        schema             = 'proofrail.p139.verdict.v1'
        premise            = 'windows-local-ntfs-fixed-c6slot-process-kill'
        classes            = [ordered]@{ L = $classVerdict; T = $classVerdict }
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
    Write-P139JsonFile -Path (Join-Path $RootPath 'matrix\verdict.json') -Object $verdict
}

function Update-P139RoundMarkerHash {
    param([string]$RoundDir)
    $markerBytes = [System.IO.File]::ReadAllBytes((Join-Path $RoundDir 'marker.json'))
    $roundPath = Join-Path $RoundDir 'round.json'
    $round = Read-P139FixtureJson -Path $roundPath
    $round.markerSha256 = Get-P139Sha256Hex -Bytes $markerBytes
    Write-P139JsonFile -Path $roundPath -Object $round
}

function Write-P139FixtureMarker {
    param([string]$RoundDir, $Marker)
    $markerText = (ConvertTo-Json -InputObject $Marker -Depth 12 -Compress) + "`n"
    Write-P139TextFile -Path (Join-Path $RoundDir 'marker.json') -Text $markerText
}

function Sync-P139Journal {
    param([string]$Root)
    $lines = New-Object System.Collections.ArrayList
    $prev = ('0' * 64)
    $seq = 0
    foreach ($class in $script:P139Classes) {
        foreach ($stage in $script:P139Stages) {
            for ($index = 1; $index -le 5; $index++) {
                $seq = $seq + 1
                $roundId = $class + '-' + $stage + '-' + $index
                $roundDir = Get-P139RoundDir -Root $Root -RoundId $roundId
                $roundPath = Join-Path $roundDir 'round.json'
                $roundBytes = [System.IO.File]::ReadAllBytes($roundPath)
                $markerBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'marker.json'))
                $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
                $round = Read-P139FixtureJson -Path $roundPath
                $line = [ordered]@{
                    seq          = $seq
                    roundId      = [string]$round.roundId
                    class        = [string]$round.class
                    stage        = [string]$round.stage
                    pid          = [int]$round.pid
                    markerSha256 = Get-P139Sha256Hex -Bytes $markerBytes
                    slotSha256   = Get-P139Sha256Hex -Bytes $slotBytes
                    roundSha256  = Get-P139Sha256Hex -Bytes $roundBytes
                    prev         = $prev
                }
                $lineText = ConvertTo-Json -InputObject $line -Depth 12 -Compress
                $lineBytes = [System.Text.Encoding]::UTF8.GetBytes($lineText)
                [void]$lines.Add($lineText)
                $prev = Get-P139Sha256Hex -Bytes $lineBytes
            }
        }
    }
    Write-P139TextFile -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines -join "`n") + "`n"))
}

function Update-P139SlotAndRoundObservation {
    param(
        [string]$RoundDir,
        [byte[]]$SlotBytes,
        [string]$State,
        [bool]$Found,
        [bool]$DecodeOk,
        [bool]$Corruption,
        [bool]$HeaderMagicOk = $true
    )
    Write-P139Utf8Bytes -Path (Join-Path $RoundDir 'slot.bin') -Bytes $SlotBytes
    $roundPath = Join-Path $RoundDir 'round.json'
    $round = Read-P139FixtureJson -Path $roundPath
    $round.slotSize = $SlotBytes.Length
    $round.slotSha256 = Get-P139Sha256Hex -Bytes $SlotBytes
    $round.headerMagicOk = $HeaderMagicOk
    $round.headerPayloadLen = [System.BitConverter]::ToUInt64($SlotBytes, 8)
    $round.reopen.state = $State
    $round.reopen.found = $Found
    $round.reopen.decodeOk = $DecodeOk
    $round.reopen.corruption = $Corruption
    Write-P139JsonFile -Path $roundPath -Object $round
}

function Read-P139JournalObjects {
    param([string]$Root)
    $text = [System.IO.File]::ReadAllText((Join-Path $Root 'journal.jsonl'), [System.Text.Encoding]::UTF8)
    $objects = New-Object System.Collections.ArrayList
    foreach ($line in ($text -split "`n")) {
        if ($line.Length -eq 0) { continue }
        [void]$objects.Add((ConvertFrom-P139Json -Text $line))
    }
    return $objects
}

function Write-P139JournalFromObjects {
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
        $prev = Get-P139Sha256Hex -Bytes $lineBytes
    }
    Write-P139TextFile -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines -join "`n") + "`n"))
}

function Convert-P139FirstHexChar {
    param([string]$Value)
    if ([string]::IsNullOrEmpty($Value)) { return '0' }
    $first = $Value.Substring(0, 1)
    $replacement = '0'
    if ($first -eq '0') { $replacement = '1' }
    return ($replacement + $Value.Substring(1))
}

$script:P139WorkDir = Join-Path ([System.IO.Path]::GetTempPath()) ('p139-rig-selftest-' + $PID + '-' + [DateTime]::UtcNow.Ticks)

try {
    [void][System.IO.Directory]::CreateDirectory($script:P139WorkDir)
    $script:P139BaseDir = Join-Path $script:P139WorkDir 'base'
    New-P139SyntheticFixture -RootPath $script:P139BaseDir

    # ------------------------------------------------------------------
    # Positive fixture: the verifier must accept it.
    # ------------------------------------------------------------------
    $positive = Invoke-P139ChildScript -ScriptPath $script:P139VerifierPath -Arguments @('-Root', $script:P139BaseDir)
    $positiveCombined = $positive.stdout
    if (-not [string]::IsNullOrEmpty($positive.stderr)) { $positiveCombined = $positiveCombined + $positive.stderr }
    $positiveOk = ($positive.exitCode -eq 0) -and ($positive.stdout -match 'VERDICT proven')
    Add-P139Check -Name 'positive-fixture-verdict' -Ok $positiveOk -Detail ('exit=' + $positive.exitCode + ' output=' + $positiveCombined.Trim())

    # ------------------------------------------------------------------
    # Negative fixtures: every one must make the verifier exit 1.
    # ------------------------------------------------------------------
    function Test-P139NegativeCase {
        param([string]$Name, [scriptblock]$Mutate, [string]$Expect = '', [string[]]$ExpectAll = @(), [string[]]$NotExpect = @())
        $caseDir = Join-Path $script:P139WorkDir ('neg-' + $Name)
        Copy-Item -LiteralPath $script:P139BaseDir -Destination $caseDir -Recurse -Force
        & $Mutate $caseDir
        $result = Invoke-P139ChildScript -ScriptPath $script:P139VerifierPath -Arguments @('-Root', $caseDir)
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
        Add-P139Check -Name ('negative-' + $Name) -Ok $ok -Detail $detail
    }

    Test-P139NegativeCase -Name 'missing-round-record' -Expect 'round L-slot-created-1: round.json is missing' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        Remove-Item -LiteralPath (Join-Path $roundDir 'round.json') -Force
    }

    Test-P139NegativeCase -Name 'empty-verdict' -Expect 'matrix/verdict.json is empty' -Mutate {
        param($caseRoot)
        [System.IO.File]::WriteAllBytes((Join-Path $caseRoot 'matrix\verdict.json'), (New-Object byte[] 0))
    }

    Test-P139NegativeCase -Name 'missing-verdict' -Expect 'matrix/verdict.json is missing' -Mutate {
        param($caseRoot)
        Remove-Item -LiteralPath (Join-Path $caseRoot 'matrix\verdict.json') -Force
    }

    Test-P139NegativeCase -Name 'pid-not-bound' -Expect 'is not bound to round pid' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.pid = [int]$marker.pid + 1
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-count-49' -Expect 'round directory is missing' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-header-synced-5'
        Remove-Item -LiteralPath $roundDir -Recurse -Force
    }

    Test-P139NegativeCase -Name 'round-count-51' -Expect 'rounds contains an extra entry: extra-round-1' -Mutate {
        param($caseRoot)
        $source = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $extra = Join-Path (Join-Path $caseRoot 'rounds') 'extra-round-1'
        Copy-Item -LiteralPath $source -Destination $extra -Recurse -Force
    }

    Test-P139NegativeCase -Name 'out-of-set-written-dispatched' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-written-1'
        $payloadBytes = Get-P139ClassPayloadBytes -Class 'L'
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'dispatched-unknown' -Found $true -DecodeOk $true -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'out-of-set-header-synced-absent' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $slotBytes = New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'trace-tampering-remove-header-synced' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-header-synced-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $traceItems = @($marker.trace)
        $newTrace = New-Object System.Collections.ArrayList
        for ($i = 0; $i -lt $traceItems.Count - 1; $i++) { [void]$newTrace.Add($traceItems[$i]) }
        $marker.trace = @($newTrace)
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'mechanism-header-written-trace-missing' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-written-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.trace = @('slot-created', 'slot-written', 'slot-header-written')
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'journal-round-digest-mismatch' -Expect 'journal roundSha256 does not match round.json bytes' -Mutate {
        param($caseRoot)
        $objects = @(Read-P139JournalObjects -Root $caseRoot)
        $objects[10].roundSha256 = Convert-P139FirstHexChar -Value ([string]$objects[10].roundSha256)
        Write-P139JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $true
    }

    Test-P139NegativeCase -Name 'journal-chain-break' -Expect 'prev hash chain break' -Mutate {
        param($caseRoot)
        $objects = @(Read-P139JournalObjects -Root $caseRoot)
        $objects[20].prev = Convert-P139FirstHexChar -Value ([string]$objects[20].prev)
        Write-P139JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $false
    }

    Test-P139NegativeCase -Name 'cross-class-mixing' -Expect 'does not match the plan class' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.class = 'T'
        Write-P139JsonFile -Path $roundPath -Object $round
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.class = 'T'
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'corruption-bad-slot-magic' -Expect 'slot magic mismatch' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-data-synced-1'
        $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $slotBytes[0] = 0x58
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true -HeaderMagicOk $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'corruption-bad-length' -Expect 'does not match header payload length' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-header-synced-1'
        $original = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $payloadLength = $original.Length - 16
        $payloadBytes = New-Object byte[] $payloadLength
        [System.Array]::Copy($original, 16, $payloadBytes, 0, $payloadLength)
        $declaredLength = [uint64]($payloadLength + 100)
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen $declaredLength
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'corruption-invalid-payload' -Expect 'slot payload is not a JSON object' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes("not json`n")
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'discrimination-gate-failure' -Expect 'is outside the allowed set' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-written-1'
        $payloadBytes = Get-P139ClassPayloadBytes -Class 'T'
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'dispatched-unknown' -Found $true -DecodeOk $true -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'slotbin-round-header-mismatch' -Expect 'does not match raw slot.bin header' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.headerPayloadLen = [uint64]$round.headerPayloadLen + [uint64]1
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'cut-mismatch' -Expect 'matrix/cut.json L-slot-created-1 pid mismatch' -Mutate {
        param($caseRoot)
        $cutPath = Join-Path $caseRoot 'matrix\cut.json'
        $cutEntries = @(Read-P139FixtureJson -Path $cutPath)
        $cutEntries[0].pid = [int]$cutEntries[0].pid + 1
        Write-P139JsonFile -Path $cutPath -Object $cutEntries
    }

    Test-P139NegativeCase -Name 'reconcile-mismatch' -Expect 'matrix/reconcile.json total = 49, recomputed 50' -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $reconcile = Read-P139FixtureJson -Path $reconcilePath
        $reconcile.total = 49
        Write-P139JsonFile -Path $reconcilePath -Object $reconcile
    }

    Test-P139NegativeCase -Name 'premise-power-loss-covered' -Expect 'premise.json powerLossCovered must be false' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P139FixtureJson -Path $premisePath
        $premise.powerLossCovered = $true
        Write-P139JsonFile -Path $premisePath -Object $premise
    }

    # R-7: isolate the class-specific payload requestId binding guard. The
    # round observation stays at the allowed dispatched-unknown state, the
    # slot header/length/magic stay valid, and the hashes/journal/reconcile/
    # cut/verdict stay at the coherent base values. Only the L receipt
    # requestId inside the slot payload is rewritten, so the fixture passes if
    # (and only if) the binding guard is removed.
    Test-P139NegativeCase -Name 'slot-requestid-binding-mismatch' -Expect 'slot payload requestId does not bind the round requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $payloadText = Get-P139ClassPayloadText -Class 'L' -RequestId 'request-other-round'
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Write-P139Utf8Bytes -Path (Join-Path $roundDir 'slot.bin') -Bytes $slotBytes
        $round.slotSize = $slotBytes.Length
        $round.slotSha256 = Get-P139Sha256Hex -Bytes $slotBytes
        $round.headerMagicOk = $true
        $round.headerPayloadLen = [System.BitConverter]::ToUInt64($slotBytes, 8)
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    # R-4: a self-consistently rewritten round.requestId and payload requestId
    # must still be rejected because the verifier pins the fixed per-class
    # requestId (request-p139-l / request-p139-t) exactly as Go
    # p139RequestIDForClass does.
    Test-P139NegativeCase -Name 'slot-requestid-derived-mismatch' -Expect 'does not match the derived requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-written-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $rewrittenRequestId = 'request-other-round'
        $payloadText = Get-P139ClassPayloadText -Class 'L' -RequestId $rewrittenRequestId
        $payloadBytes = [System.Text.Encoding]::UTF8.GetBytes($payloadText)
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]$payloadBytes.Length)
        Write-P139Utf8Bytes -Path (Join-Path $roundDir 'slot.bin') -Bytes $slotBytes
        $round.requestId = $rewrittenRequestId
        $round.slotSize = $slotBytes.Length
        $round.slotSha256 = Get-P139Sha256Hex -Bytes $slotBytes
        $round.headerMagicOk = $true
        $round.headerPayloadLen = [System.BitConverter]::ToUInt64($slotBytes, 8)
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'journal-marker-sha-mismatch' -Expect 'journal markerSha256 does not match marker.json bytes' -Mutate {
        param($caseRoot)
        $objects = @(Read-P139JournalObjects -Root $caseRoot)
        $objects[12].markerSha256 = Convert-P139FirstHexChar -Value ([string]$objects[12].markerSha256)
        Write-P139JournalFromObjects -Root $caseRoot -Objects $objects -RecomputePrev $true
    }

    Test-P139NegativeCase -Name 'reconcile-state-count-tamper' -Expect 'classes.L.states.absent = 14, recomputed 15' -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $reconcile = Read-P139FixtureJson -Path $reconcilePath
        $reconcile.classes.L.states.absent = 14
        Write-P139JsonFile -Path $reconcilePath -Object $reconcile
    }

    # ------------------------------------------------------------------
    # F-1 / N-2 / N-4 / F-6 negative fixtures.
    # ------------------------------------------------------------------
    Test-P139NegativeCase -Name 'payload-byte-mismatch' -Expect 'frozen class payload sha256' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-written-1'
        $slotBytes = [System.IO.File]::ReadAllBytes((Join-Path $roundDir 'slot.bin'))
        $mutateIndex = 16 + 20
        $slotBytes[$mutateIndex] = [byte]($slotBytes[$mutateIndex] -bxor 1)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'payload-digest-mismatch' -Expect 'frozen class payload sha256' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P139FixtureJson -Path $premisePath
        $premise.launchIntentPayloadSha256 = Convert-P139FirstHexChar -Value ([string]$premise.launchIntentPayloadSha256)
        Write-P139JsonFile -Path $premisePath -Object $premise
    }

    Test-P139NegativeCase -Name 'slot-created-non-16b' -Expect 'slot-created slot.bin size' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $payloadBytes = Get-P139ClassPayloadBytes -Class 'L'
        $slotBytes = New-P139SlotBytesFromParts -Payload $payloadBytes -DeclaredPayloadLen ([uint64]0)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'slot-written-missing-tail' -Expect 'must carry the uncommitted class payload tail' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-written-1'
        $slotBytes = New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P139SlotAndRoundObservation -RoundDir $roundDir -SlotBytes $slotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'trace-skipped-prefix' -Expect 'marker trace is not a valid canonical prefix ending at the cut stage' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-data-synced-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.trace = @('slot-created', 'slot-data-synced')
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'mechanism-missing-header-write' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-written-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @('flush-1-executed')
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'mechanism-missing-flush-2' -Expect 'marker mechanisms do not match the expected stage mechanism tokens' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-header-synced-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.mechanisms = @('flush-1-executed', 'header-write-executed')
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'null-cut' -Expect 'matrix/cut.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\cut.json'), "null`n", $utf8)
    }

    Test-P139NegativeCase -Name 'null-reconcile' -Expect 'matrix/reconcile.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\reconcile.json'), "null`n", $utf8)
    }

    Test-P139NegativeCase -Name 'null-verdict' -Expect 'matrix/verdict.json is JSON null' -Mutate {
        param($caseRoot)
        $utf8 = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText((Join-Path $caseRoot 'matrix\verdict.json'), "null`n", $utf8)
    }

    # ------------------------------------------------------------------
    # R2-1: JSON root shape must be preserved and validated before parse.
    # ------------------------------------------------------------------
    Test-P139NegativeCase -Name 'cut-wrapped-array' -Expect 'matrix/cut.json root must be a JSON array of objects' -Mutate {
        param($caseRoot)
        $cutPath = Join-Path $caseRoot 'matrix\cut.json'
        $original = [System.IO.File]::ReadAllText($cutPath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $cutPath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'reconcile-single-element-array' -Expect 'matrix/reconcile.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $reconcilePath = Join-Path $caseRoot 'matrix\reconcile.json'
        $original = [System.IO.File]::ReadAllText($reconcilePath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $reconcilePath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'verdict-single-element-array' -Expect 'matrix/verdict.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $verdictPath = Join-Path $caseRoot 'matrix\verdict.json'
        $original = [System.IO.File]::ReadAllText($verdictPath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $verdictPath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'plan-wrapped-array' -Expect 'matrix/plan.json root must be a JSON array of objects' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $original = [System.IO.File]::ReadAllText($planPath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $planPath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'premise-single-element-array' -Expect 'premise.json root must be a JSON object' -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $original = [System.IO.File]::ReadAllText($premisePath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $premisePath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'round-single-element-array' -Expect 'round.json is not a JSON object' -Mutate {
        param($caseRoot)
        $roundPath = Join-Path (Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1') 'round.json'
        $original = [System.IO.File]::ReadAllText($roundPath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $roundPath -Text ('[' + $original + "]`n")
    }

    Test-P139NegativeCase -Name 'marker-single-element-array' -Expect 'marker.json is not a JSON object' -Mutate {
        param($caseRoot)
        $markerPath = Join-Path (Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1') 'marker.json'
        $original = [System.IO.File]::ReadAllText($markerPath, [System.Text.Encoding]::UTF8)
        Write-P139TextFile -Path $markerPath -Text ('[' + $original + "]`n")
    }

    # ------------------------------------------------------------------
    # R2-2: on-disk plan gate and null/bad round parity.
    # ------------------------------------------------------------------
    Test-P139NegativeCase -Name 'missing-plan' -Expect 'matrix/plan.json is missing' -Mutate {
        param($caseRoot)
        Remove-Item -LiteralPath (Join-Path $caseRoot 'matrix\plan.json') -Force
    }

    Test-P139NegativeCase -Name 'wrong-plan' -Expect 'matrix/plan.json entry 0 roundId mismatch' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $plan = @(Read-P139FixtureJson -Path $planPath)
        $plan[0].roundId = 'L-slot-created-99'
        Write-P139JsonFile -Path $planPath -Object $plan
    }

    # R3-1: exact case-sensitive plan keys must fail with an explicit diagnostic.
    Test-P139NegativeCase -Name 'plan-key-case-mismatch' -Expect 'matrix/plan.json entry 0 keys mismatch: missing [roundId], unexpected [ROUNDID]' -Mutate {
        param($caseRoot)
        $planPath = Join-Path $caseRoot 'matrix\plan.json'
        $plan = @(Read-P139FixtureJson -Path $planPath)
        $renamed = [ordered]@{
            ROUNDID = [string]$plan[0].roundId
            class   = [string]$plan[0].class
            stage   = [string]$plan[0].stage
            index   = [int]$plan[0].index
        }
        $plan[0] = [pscustomobject]$renamed
        Write-P139JsonFile -Path $planPath -Object $plan
    }

    # R3-2: an object round with a wrong field type stays observed, is
    # structurally invalid, and is never silently skipped.
    Test-P139NegativeCase -Name 'round-field-type-error' -Expect 'round T-slot-created-1: pid must be a positive integer' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('matrix/reconcile.json total = 50, recomputed 49', 'roundsObserved = 25, recomputed 24') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    # R3-2 parity: a valid L attributable counterexample plus a T field type
    # error stays observed at 50 and yields disproven (matching Go).
    Test-P139NegativeCase -Name 'round-field-type-error-plus-L-counterexample' -Expect 'VERDICT disproven' -ExpectAll @('CLASS L: rounds=25/25', 'CLASS T: rounds=25/25 A=false', 'totalRounds=50', 'corruption=0') -NotExpect @('totalRounds=49', 'VERDICT: FAIL') -Mutate {
        param($caseRoot)
        $lRoundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $emptySlot = New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P139SlotAndRoundObservation -RoundDir $lRoundDir -SlotBytes $emptySlot -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        $tRoundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $tRoundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    # R3-2 fail-closed: a T field type error plus a corrupt T slot.bin counts
    # corruption and resolves unresolved, overriding the L counterexample.
    Test-P139NegativeCase -Name 'round-field-type-error-plus-slot-corruption' -Expect 'round T-slot-created-1: pid must be a positive integer' -ExpectAll @('round T-slot-created-1: slot.bin classified corruption fail-closed: slot magic mismatch', 'verdict.globalChecks.corruption = 0, recomputed 1', 'verdict.classes.L.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved', 'VERDICT: FAIL') -NotExpect @('matrix/reconcile.json total = 50, recomputed 49', 'roundsObserved = 25, recomputed 24', 'VERDICT disproven') -Mutate {
        param($caseRoot)
        $lRoundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-synced-1'
        $emptySlot = New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
        Update-P139SlotAndRoundObservation -RoundDir $lRoundDir -SlotBytes $emptySlot -State 'absent' -Found $false -DecodeOk $false -Corruption $false
        $tRoundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $tSlotPath = Join-Path $tRoundDir 'slot.bin'
        $tSlotBytes = [System.IO.File]::ReadAllBytes($tSlotPath)
        $tSlotBytes[0] = 0x58
        Update-P139SlotAndRoundObservation -RoundDir $tRoundDir -SlotBytes $tSlotBytes -State 'corruption' -Found $false -DecodeOk $false -Corruption $true -HeaderMagicOk $false
        $roundPath = Join-Path $tRoundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.pid = [string]$round.pid
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    # R4-1: required evidence field types are validated strictly in both Go
    # and PS; null and wrong JSON types must never decode to a zero value or
    # pass on key presence alone.
    Test-P139NegativeCase -Name 'round-headerpayloadlen-null' -Expect 'round T-slot-created-1: round headerPayloadLen must be a JSON integer' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('totalRounds=49', 'roundsObserved = 25, recomputed 24', 'VERDICT proven') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.headerPayloadLen = $null
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-recordedat-nonstring' -Expect 'round T-slot-created-1: recordedAt must be a JSON string' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -NotExpect @('totalRounds=49', 'roundsObserved = 25, recomputed 24') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.recordedAt = 1700000000
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-recordedat-null' -Expect 'round T-slot-created-1: recordedAt must be a JSON string' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.recordedAt = $null
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-slotsize-string' -Expect 'round T-slot-created-1: slotSize must be a JSON integer' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.slotSize = [string]$round.slotSize
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-error-null' -Expect 'round T-slot-created-1: round error must be a JSON string when present' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue $null -Force
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-reopen-found-null' -Expect 'round T-slot-created-1: reopen.found must be a boolean' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.reopen.found = $null
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    # R5-1: an empty reopen.state string must not short-circuit the raw-state
    # comparison; Go rejects it because "" never equals the raw state, and the
    # verifier must fail structurally with an explicit diagnostic.
    Test-P139NegativeCase -Name 'round-reopen-state-empty' -Expect 'round T-slot-created-1: reopen.state must be a non-empty string' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.reopen.state = ''
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'marker-cutat-number' -Expect 'round T-slot-created-1: marker cutAt must be a JSON string' -ExpectAll @('verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.cutAt = 1700000000
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'premise-powerloss-null' -Expect 'premise.json powerLossCovered must be a JSON boolean' -ExpectAll @('verdict.classes.L.verdict = proven, recomputed unresolved', 'verdict.classes.T.verdict = proven, recomputed unresolved', 'verdict.verdict = proven, recomputed unresolved') -Mutate {
        param($caseRoot)
        $premisePath = Join-Path $caseRoot 'premise.json'
        $premise = Read-P139FixtureJson -Path $premisePath
        $premise.powerLossCovered = $null
        Write-P139JsonFile -Path $premisePath -Object $premise
    }

    Test-P139NegativeCase -Name 'null-round' -Expect 'round.json is not a JSON object' -Mutate {
        param($caseRoot)
        $roundPath = Join-Path (Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1') 'round.json'
        Write-P139TextFile -Path $roundPath -Text "null`n"
    }

    # ------------------------------------------------------------------
    # R2-3: natural self-exit / kill failure is never a valid injection.
    # ------------------------------------------------------------------
    Test-P139NegativeCase -Name 'killed-false' -Expect 'killed must be true' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'T-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.killed = $false
        $round.exitCode = 3
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue 'helper self-exit bound reached' -Force
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'round-error-nonempty' -Expect 'round error must be empty' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round | Add-Member -NotePropertyName 'error' -NotePropertyValue 'helper exited before marker' -Force
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'case-mismatch-requestid' -Expect 'does not match the derived requestId' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-header-written-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.requestId = 'REQUEST-P139-L'
        Write-P139JsonFile -Path $roundPath -Object $round
        Sync-P139Journal -Root $caseRoot
    }

    Test-P139NegativeCase -Name 'case-mismatch-class' -Expect 'does not match the plan class' -Mutate {
        param($caseRoot)
        $roundDir = Get-P139RoundDir -Root $caseRoot -RoundId 'L-slot-created-1'
        $roundPath = Join-Path $roundDir 'round.json'
        $round = Read-P139FixtureJson -Path $roundPath
        $round.class = 'l'
        Write-P139JsonFile -Path $roundPath -Object $round
        $marker = Read-P139FixtureJson -Path (Join-Path $roundDir 'marker.json')
        $marker.class = 'l'
        Write-P139FixtureMarker -RoundDir $roundDir -Marker $marker
        Update-P139RoundMarkerHash -RoundDir $roundDir
        Sync-P139Journal -Root $caseRoot
    }

    # ------------------------------------------------------------------
    # R-5: attributable counterexample. One slot-header-synced round keeps a
    # complete mechanism trace through slot-header-synced, but its slot.bin
    # header has payloadLen=0 / state absent. Hashes, journal, cut, reconcile
    # and the stored verdict are made consistent with the recomputed
    # "disproven" state. The verifier must exit 1 and surface VERDICT
    # disproven (never hiding the counterexample behind a generic failure).
    # ------------------------------------------------------------------
    $counterexampleDir = Join-Path $script:P139WorkDir 'neg-attributable-counterexample'
    Copy-Item -LiteralPath $script:P139BaseDir -Destination $counterexampleDir -Recurse -Force
    $ceRoundDir = Get-P139RoundDir -Root $counterexampleDir -RoundId 'L-slot-header-synced-1'
    $ceSlotBytes = New-P139SlotBytesFromParts -Payload (New-Object byte[] 0) -DeclaredPayloadLen ([uint64]0)
    Update-P139SlotAndRoundObservation -RoundDir $ceRoundDir -SlotBytes $ceSlotBytes -State 'absent' -Found $false -DecodeOk $false -Corruption $false
    Sync-P139Journal -Root $counterexampleDir

    $ceReconcilePath = Join-Path $counterexampleDir 'matrix\reconcile.json'
    $ceReconcile = Read-P139FixtureJson -Path $ceReconcilePath
    $ceReconcile.classes.L.states.absent = 16
    $ceReconcile.classes.L.states.'dispatched-unknown' = 9
    Write-P139JsonFile -Path $ceReconcilePath -Object $ceReconcile

    $ceVerdictPath = Join-Path $counterexampleDir 'matrix\verdict.json'
    $ceVerdict = Read-P139FixtureJson -Path $ceVerdictPath
    $ceVerdict.classes.L.requirementA = $false
    $ceVerdict.classes.L.requirementB = $false
    $ceVerdict.classes.L.positiveControlsPassed = 4
    $ceVerdict.classes.L.verdict = 'disproven'
    $ceVerdict.discriminationGate = $false
    $ceVerdict.verdict = 'disproven'
    Write-P139JsonFile -Path $ceVerdictPath -Object $ceVerdict

    $ceResult = Invoke-P139ChildScript -ScriptPath $script:P139VerifierPath -Arguments @('-Root', $counterexampleDir)
    $ceCombined = $ceResult.stdout
    if (-not [string]::IsNullOrEmpty($ceResult.stderr)) { $ceCombined = $ceCombined + $ceResult.stderr }
    $ceOk = ($ceResult.exitCode -eq 1) -and ($ceResult.stdout -match 'VERDICT disproven')
    Add-P139Check -Name 'negative-attributable-counterexample-disproven' -Ok $ceOk -Detail ('exit=' + $ceResult.exitCode + ' output=' + $ceCombined.Trim())

    # R2-2 parity: a null T round plus a structurally valid L counterexample
    # is disproven in both Go and PS (the bad round invalidates only T).
    $mixDir = Join-Path $script:P139WorkDir 'neg-cross-class-mix-disproven'
    Copy-Item -LiteralPath $counterexampleDir -Destination $mixDir -Recurse -Force
    $mixRoundPath = Join-Path (Get-P139RoundDir -Root $mixDir -RoundId 'T-slot-created-1') 'round.json'
    Write-P139TextFile -Path $mixRoundPath -Text "null`n"
    $mixResult = Invoke-P139ChildScript -ScriptPath $script:P139VerifierPath -Arguments @('-Root', $mixDir)
    $mixCombined = $mixResult.stdout
    if (-not [string]::IsNullOrEmpty($mixResult.stderr)) { $mixCombined = $mixCombined + $mixResult.stderr }
    $mixOk = ($mixResult.exitCode -eq 1) -and
        ($mixResult.stdout -match 'VERDICT disproven') -and
        ($mixResult.stdout -match 'totalRounds=49') -and
        ($mixResult.stdout -match 'CLASS L:.*verdict=disproven') -and
        ($mixResult.stdout -match 'CLASS T:.*verdict=unresolved')
    Add-P139Check -Name 'negative-cross-class-mix-disproven' -Ok $mixOk -Detail ('exit=' + $mixResult.exitCode + ' output=' + $mixCombined.Trim())

    # ------------------------------------------------------------------
    # Static checks on the rig scripts themselves.
    # ------------------------------------------------------------------
    $requiredScripts = @('Invoke-P139Matrix.ps1', 'Get-P139Verdict.ps1', 'New-P139Evidence.ps1', 'Test-P139Rig.ps1')
    foreach ($scriptName in $requiredScripts) {
        $scriptPath = Join-Path $script:P139RigFull $scriptName
        $exists = Test-Path -LiteralPath $scriptPath -PathType Leaf
        Add-P139Check -Name ('static-exists-' + $scriptName) -Ok $exists
    }
    $allScripts = @(Get-ChildItem -LiteralPath $script:P139RigFull -Filter '*.ps1' -File | Sort-Object Name)
    foreach ($scriptItem in $allScripts) {
        $scriptName = $scriptItem.Name
        $scriptPath = $scriptItem.FullName
        $bytes = [System.IO.File]::ReadAllBytes($scriptPath)
        $bomOk = ($bytes.Length -ge 3) -and ($bytes[0] -eq 0xEF) -and ($bytes[1] -eq 0xBB) -and ($bytes[2] -eq 0xBF)
        $lfOnly = $true
        foreach ($byte in $bytes) {
            if ($byte -eq 0x0D) { $lfOnly = $false; break }
        }
        Add-P139Check -Name ('static-encoding-bom-lf-' + $scriptName) -Ok ($bomOk -and $lfOnly) -Detail ('bom=' + $bomOk + ' lfOnly=' + $lfOnly)
        $tokens = $null
        $parseErrors = $null
        [void][System.Management.Automation.Language.Parser]::ParseFile($scriptPath, [ref]$tokens, [ref]$parseErrors)
        $parseOk = ($null -eq $parseErrors) -or ($parseErrors.Count -eq 0)
        $parseDetail = ''
        if (-not $parseOk) { $parseDetail = [string]$parseErrors[0].Message }
        Add-P139Check -Name ('static-parse-' + $scriptName) -Ok $parseOk -Detail $parseDetail
        $text = [System.IO.File]::ReadAllText($scriptPath, [System.Text.Encoding]::UTF8)
        $inlineIfPattern = '\$\(\s*if\b'
        $hasInlineIf = [regex]::IsMatch($text, $inlineIfPattern, [System.Text.RegularExpressions.RegexOptions]::IgnoreCase)
        Add-P139Check -Name ('static-no-inline-if-subexpr-' + $scriptName) -Ok (-not $hasInlineIf)
    }

    # Extra-argument rejection on New-P139Evidence.ps1.
    $extraArgumentTarget = Join-Path $script:P139WorkDir 'extra-arg-target'
    $extraResult = Invoke-P139ChildScript -ScriptPath $script:P139NewEvidencePath -Arguments @('-Root', $script:P139BaseDir, '-Out', $extraArgumentTarget, '-Replace')
    $extraOk = ($extraResult.exitCode -ne 0) -and (-not (Test-Path -LiteralPath $extraArgumentTarget))
    Add-P139Check -Name 'new-evidence-rejects-extra-argument' -Ok $extraOk -Detail ('exit=' + $extraResult.exitCode)

    # Existing-target refusal (never overwrite/replace/rollback).
    $existingTarget = Join-Path $script:P139WorkDir 'existing-target'
    [void][System.IO.Directory]::CreateDirectory($existingTarget)
    $existingResult = Invoke-P139ChildScript -ScriptPath $script:P139NewEvidencePath -Arguments @('-Root', $script:P139BaseDir, '-Out', $existingTarget)
    $existingOk = ($existingResult.exitCode -ne 0) -and (Test-Path -LiteralPath $existingTarget)
    Add-P139Check -Name 'new-evidence-refuses-existing-target' -Ok $existingOk -Detail ('exit=' + $existingResult.exitCode)

    # Positive archive flow: New-P139Evidence copies the synthetic fixture and
    # the archived result still verifies.
    $archiveTarget = Join-Path $script:P139WorkDir 'archive-out'
    $archiveResult = Invoke-P139ChildScript -ScriptPath $script:P139NewEvidencePath -Arguments @('-Root', $script:P139BaseDir, '-Out', $archiveTarget)
    Add-P139Check -Name 'new-evidence-archives-positive-fixture' -Ok ($archiveResult.exitCode -eq 0) -Detail ('exit=' + $archiveResult.exitCode + ' out=' + $archiveResult.stdout.Trim())
    $storeDirCount = 0
    if (Test-Path -LiteralPath $archiveTarget) {
        $storeDirCount = @(Get-ChildItem -LiteralPath $archiveTarget -Recurse -Force -Directory | Where-Object { $_.Name -eq 'store' }).Count
    }
    Add-P139Check -Name 'new-evidence-archive-has-no-store-dirs' -Ok ($archiveResult.exitCode -eq 0 -and $storeDirCount -eq 0) -Detail ('storeDirs=' + $storeDirCount)
    if ($archiveResult.exitCode -eq 0) {
        $archiveVerify = Invoke-P139ChildScript -ScriptPath $script:P139VerifierPath -Arguments @('-Root', $archiveTarget)
        Add-P139Check -Name 'new-evidence-archive-verifies' -Ok ($archiveVerify.exitCode -eq 0) -Detail ('exit=' + $archiveVerify.exitCode)
    } else {
        Add-P139Check -Name 'new-evidence-archive-verifies' -Ok $false -Detail 'archive did not succeed'
    }

    # Invoke-P139Matrix argument validation (without launching Go).
    $roundsTarget = Join-Path $script:P139WorkDir 'rounds-invalid-target'
    $roundsResult = Invoke-P139ChildScript -ScriptPath $script:P139InvokeMatrixPath -Arguments @('-Out', $roundsTarget, '-Rounds', '3')
    Add-P139Check -Name 'invoke-matrix-rejects-rounds-not-5' -Ok ($roundsResult.exitCode -ne 0) -Detail ('exit=' + $roundsResult.exitCode)

    $nonEmptyTarget = Join-Path $script:P139WorkDir 'non-empty-out'
    [void][System.IO.Directory]::CreateDirectory($nonEmptyTarget)
    $markerFile = Join-Path $nonEmptyTarget 'keep.txt'
    Write-P139TextFile -Path $markerFile -Text 'keep'
    $nonEmptyResult = Invoke-P139ChildScript -ScriptPath $script:P139InvokeMatrixPath -Arguments @('-Out', $nonEmptyTarget)
    $nonEmptyOk = ($nonEmptyResult.exitCode -ne 0) -and (Test-Path -LiteralPath $markerFile)
    Add-P139Check -Name 'invoke-matrix-refuses-non-empty-out' -Ok $nonEmptyOk -Detail ('exit=' + $nonEmptyResult.exitCode)

    $unsafeTestNameTarget = Join-Path $script:P139WorkDir 'unsafe-testname-out'
    $unsafeTestNameResult = Invoke-P139ChildScript -ScriptPath $script:P139InvokeMatrixPath -Arguments @('-Out', $unsafeTestNameTarget, '-TestName', 'bad name')
    $unsafeTestNameOk = ($unsafeTestNameResult.exitCode -ne 0) -and (-not (Test-Path -LiteralPath $unsafeTestNameTarget))
    Add-P139Check -Name 'invoke-matrix-rejects-unsafe-testname' -Ok $unsafeTestNameOk -Detail ('exit=' + $unsafeTestNameResult.exitCode)
} catch {
    Add-P139Check -Name 'selftest-exception' -Ok $false -Detail $_.Exception.Message
} finally {
    if (Test-Path -LiteralPath $script:P139WorkDir) {
        Remove-Item -LiteralPath $script:P139WorkDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

Write-Output ('CHECKS: ' + $script:P139ChecksPassed + '/' + $script:P139ChecksTotal)
if ($script:P139ChecksPassed -ne $script:P139ChecksTotal) {
    exit 1
}
exit 0
