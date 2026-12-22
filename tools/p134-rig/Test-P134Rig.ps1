# Test-P134Rig.ps1 - hermetic self-test for the P134 durability rig.
#
# Builds a synthetic positive evidence fixture (10 cells x N=5 rounds, hash
# chained journal, plan/cut/reconcile/verdict), runs Get-P134Verdict.ps1 and
# requires exit 0. Then derives negative fixtures (illegal state, corruption,
# missing mechanism evidence, journal chain break, verdict/round mismatch,
# allowed-set violation, orphan completion, matrix cross-check mismatch) and
# requires exit 1 for each. Static checks verify that every rig script is
# UTF-8 with BOM + LF, parses and carries no inline $(if ...) subexpression.
#
# Exit 0 when every check passes; exit 1 otherwise.
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.
# P134 fix round 6 + fix round 7 fixtures: strict JSON types/null handling,
# drive-relative path rejection, single-handle identity probes, and (fix round 7)
# archive -Replace/rollback surface removal, verifier raw-output declared-list
# checks and structured failures for out-of-int32 integers.

param(
    [string]$RigDir = ''
)

$ErrorActionPreference = 'Stop'

# Keep JSON date-like strings as strings in PowerShell 7 (see Get-P134Verdict);
# PowerShell 5.1 never coerces dates and uses the plain ConvertFrom-Json path.
$script:P134JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P134JsonSupportsDateKind = $true
} catch {
    $script:P134JsonSupportsDateKind = $false
}

function ConvertFrom-P134Json {
    param([Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text)
    if ($script:P134JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

if ([string]::IsNullOrEmpty($RigDir)) { $RigDir = $PSScriptRoot }
$RigDir = [System.IO.Path]::GetFullPath($RigDir)

$script:P134Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P134DecisionStages = @('slot-header-written', 'slot-header-synced')
$script:Checks = 0
$script:Failures = 0

function Assert-P134Check {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][bool]$Ok,
        [string]$Detail = ''
    )
    $script:Checks++
    if ($Ok) {
        Write-Output ('PASS  ' + $Name)
        return
    }
    $script:Failures++
    Write-Output ('FAIL  ' + $Name + ' :: ' + $Detail)
}

function Write-P134Text {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text
    )
    $parent = Split-Path -Parent $Path
    if ($parent -and (-not (Test-Path -LiteralPath $parent))) {
        [void](New-Item -ItemType Directory -Path $parent -Force)
    }
    $normalized = $Text.Replace("`r`n", "`n")
    [IO.File]::WriteAllText($Path, $normalized, [Text.UTF8Encoding]::new($false))
}

function Write-P134Json {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)]$Object
    )
    $text = ($Object | ConvertTo-Json -Depth 20) + "`n"
    Write-P134Text -Path $Path -Text $text
}

function Get-P134Sha256Hex {
    param([Parameter(Mandatory = $true)][byte[]]$Bytes)
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try { $digest = $sha.ComputeHash($Bytes) } finally { $sha.Dispose() }
    return ([System.BitConverter]::ToString($digest)).Replace('-', '').ToLowerInvariant()
}

function Get-P134LineHash {
    param(
        [Parameter(Mandatory = $true)][string]$HashedText,
        [Parameter(Mandatory = $true)][string]$PrevHash
    )
    $prefixBytes = [System.Text.Encoding]::UTF8.GetBytes($PrevHash)
    $bodyBytes = [System.Text.Encoding]::UTF8.GetBytes($HashedText)
    $all = New-Object byte[] ($prefixBytes.Length + $bodyBytes.Length)
    [Array]::Copy($prefixBytes, 0, $all, 0, $prefixBytes.Length)
    [Array]::Copy($bodyBytes, 0, $all, $prefixBytes.Length, $bodyBytes.Length)
    return (Get-P134Sha256Hex -Bytes $all)
}

function Get-P134DomainHashHex {
    param(
        [Parameter(Mandatory = $true)][string]$Domain,
        [Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text
    )
    $domainBytes = [Text.Encoding]::UTF8.GetBytes($Domain)
    $textBytes = [Text.Encoding]::UTF8.GetBytes($Text)
    $all = New-Object byte[] ($domainBytes.Length + $textBytes.Length)
    [Array]::Copy($domainBytes, 0, $all, 0, $domainBytes.Length)
    [Array]::Copy($textBytes, 0, $all, $domainBytes.Length, $textBytes.Length)
    return (Get-P134Sha256Hex -Bytes $all)
}

function New-P134FixturePayloads {
    param(
        [Parameter(Mandatory = $true)][string]$RequestId,
        [Parameter(Mandatory = $true)][string]$CompletionId,
        [Parameter(Mandatory = $true)][string]$RunId
    )
    $requestBody = '{"kind":"agent-runner-request","requestId":"' + $RequestId + '","runId":"' + $RunId + '"}'
    $requestHash = 'sha256:' + (Get-P134DomainHashHex -Domain "proofrail:agent-runner-request:1`n" -Text $requestBody)
    $requestLine = '{"recordHash":"' + $requestHash + '","request":' + $requestBody + ',"schemaVersion":"1.0.0"}'
    $requestText = $requestLine + "`n"
    $completionBody = '{"completionId":"' + $CompletionId + '","kind":"agent-runner-completion","requestHash":"' + $requestHash + '","requestId":"' + $RequestId + '","runId":"' + $RunId + '"}'
    $completionHash = 'sha256:' + (Get-P134DomainHashHex -Domain "proofrail:agent-runner-completion:1`n" -Text $completionBody)
    $completionLine = '{"completion":' + $completionBody + ',"recordHash":"' + $completionHash + '","schemaVersion":"1.0.0"}'
    $completionText = $completionLine + "`n"
    return [ordered]@{
        requestText             = $requestText
        requestPayloadDigest    = (Get-P134Sha256Hex -Bytes ([Text.Encoding]::UTF8.GetBytes($requestText)))
        requestRecordHash       = $requestHash
        completionText          = $completionText
        completionPayloadDigest = (Get-P134Sha256Hex -Bytes ([Text.Encoding]::UTF8.GetBytes($completionText)))
        completionRecordHash    = $completionHash
    }
}

function New-P134PrebuildSetText {
    param(
        [Parameter(Mandatory = $true)][string]$RequestId,
        [Parameter(Mandatory = $true)][string]$RunId
    )
    $body = '{"count":1,"createdAt":"2026-12-21T00:00:00Z","kind":"agent-runner-replay-prebuild-set","requestIds":["' + $RequestId + '"],"runId":"' + $RunId + '","schemaVersion":"1"}'
    $recordHash = 'sha256:' + (Get-P134DomainHashHex -Domain "proofrail:agent-runner-replay-prebuild-set:1`n" -Text $body)
    $line = '{"count":1,"createdAt":"2026-12-21T00:00:00Z","kind":"agent-runner-replay-prebuild-set","recordHash":"' + $recordHash + '","requestIds":["' + $RequestId + '"],"runId":"' + $RunId + '","schemaVersion":"1"}'
    return ($line + "`n")
}

function New-P134FixtureIdentity {
    param([Parameter(Mandatory = $true)][string]$Path)
    $digest = Get-P134Sha256Hex -Bytes ([Text.Encoding]::UTF8.GetBytes($Path))
    return [ordered]@{
        volumeSerial  = [int64]([Convert]::ToUInt32($digest.Substring(0, 8), 16))
        fileIndexHigh = [int64]([Convert]::ToUInt32($digest.Substring(8, 8), 16))
        fileIndexLow  = [int64]([Convert]::ToUInt32($digest.Substring(16, 8), 16))
        creationTime  = [int64](133500000000000000 + [Convert]::ToInt64($digest.Substring(24, 8), 16))
    }
}

function Get-P134FixtureFileDigest {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        return [ordered]@{
            exists   = $false
            size     = [int64]0
            sha256   = ''
            identity = [ordered]@{ volumeSerial = [int64]0; fileIndexHigh = [int64]0; fileIndexLow = [int64]0; creationTime = [int64]0 }
        }
    }
    $bytes = [IO.File]::ReadAllBytes($Path)
    return [ordered]@{
        exists   = $true
        size     = [int64]$bytes.Length
        sha256   = (Get-P134Sha256Hex -Bytes $bytes)
        identity = (New-P134FixtureIdentity -Path $Path)
    }
}

function Get-P134FixtureDirEntries {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return @() }
    $names = [string[]]@(Get-ChildItem -LiteralPath $Path -Force | ForEach-Object { [string]$_.Name })
    [Array]::Sort($names, [System.StringComparer]::Ordinal)
    return $names
}

function Update-P134FixtureJournal {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Rewrites the synthetic fixture journal under the self-test scratch directory owned by the caller.')]
    param([Parameter(Mandatory = $true)][string]$Root)
    $roundsDir = Join-Path $Root 'rounds'
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsDir -Directory | Sort-Object Name)
    $lines = New-Object System.Collections.Generic.List[string]
    $prev = 'null'
    $marker = ',"recordHash":"'
    foreach ($dir in $roundDirs) {
        $round = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $dir.FullName 'round.json'), [Text.Encoding]::UTF8))
        $body = [ordered]@{
            schema           = 'p134-journal'
            v                = 1
            roundId          = [string]$round.roundId
            class            = [string]$round.class
            stage            = [string]$round.stage
            round            = [int]$round.round
            requestId        = [string]$round.requestId
            stageHitAt       = [string]$round.stageHitAt
            cutAt            = [string]$round.cutAt
            exitConfirmedAt  = [string]$round.exitConfirmedAt
            roundCompletedAt = [string]$round.roundCompletedAt
            exitConfirmed    = [bool]$round.exitConfirmed
            markerDigest     = [string]$round.markerDigest
            slotState        = [string]$round.slotState
            replayState      = [string]$round.replayState
            result           = [string]$round.roundVerdict
            prevHash         = $null
        }
        if ($prev -ne 'null') { $body.prevHash = $prev }
        $hashedText = ($body | ConvertTo-Json -Compress -Depth 5)
        $hash = Get-P134LineHash -HashedText $hashedText -PrevHash $prev
        $line = $hashedText.Substring(0, $hashedText.Length - 1) + $marker + $hash + '"}'
        $lines.Add($line)
        $prev = $hash
    }
    Write-P134Text -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines.ToArray()) -join "`n") + "`n")
}

function Update-P134FixtureJournalRawRoundBool {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Rewrites the synthetic fixture journal under the self-test scratch directory owned by the caller.')]
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [Parameter(Mandatory = $true)][string]$RoundId,
        [Parameter(Mandatory = $true)][string]$RawValue
    )
    $roundsDir = Join-Path $Root 'rounds'
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsDir -Directory | Sort-Object Name)
    $lines = New-Object System.Collections.Generic.List[string]
    $prev = 'null'
    $marker = ',"recordHash":"'
    foreach ($dir in $roundDirs) {
        $round = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $dir.FullName 'round.json'), [Text.Encoding]::UTF8))
        $exitValue = [bool]$round.exitConfirmed
        if ([string]$round.roundId -eq $RoundId) { $exitValue = $RawValue }
        $body = [ordered]@{
            schema           = 'p134-journal'
            v                = 1
            roundId          = [string]$round.roundId
            class            = [string]$round.class
            stage            = [string]$round.stage
            round            = [int]$round.round
            requestId        = [string]$round.requestId
            stageHitAt       = [string]$round.stageHitAt
            cutAt            = [string]$round.cutAt
            exitConfirmedAt  = [string]$round.exitConfirmedAt
            roundCompletedAt = [string]$round.roundCompletedAt
            exitConfirmed    = $exitValue
            markerDigest     = [string]$round.markerDigest
            slotState        = [string]$round.slotState
            replayState      = [string]$round.replayState
            result           = [string]$round.roundVerdict
            prevHash         = $null
        }
        if ($prev -ne 'null') { $body.prevHash = $prev }
        $hashedText = ($body | ConvertTo-Json -Compress -Depth 5)
        $hash = Get-P134LineHash -HashedText $hashedText -PrevHash $prev
        $line = $hashedText.Substring(0, $hashedText.Length - 1) + $marker + $hash + '"}'
        $lines.Add($line)
        $prev = $hash
    }
    Write-P134Text -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines.ToArray()) -join "`n") + "`n")
}

function New-P134SlotBlob {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Self-test fixture helper returning an in-memory byte array; it creates no system state.')]
    param(
        [Parameter(Mandatory = $true)][string]$PayloadText,
        [bool]$Published = $true
    )
    $payloadBytes = [Text.Encoding]::UTF8.GetBytes($PayloadText)
    $header = New-Object byte[] 16
    $magic = [byte[]](0x50, 0x52, 0x53, 0x4C, 0x4F, 0x54, 0x31, 0x00)
    [Array]::Copy($magic, 0, $header, 0, 8)
    $payloadLen = 0
    if ($Published) { $payloadLen = $payloadBytes.Length }
    $lenBytes = [BitConverter]::GetBytes([uint64]$payloadLen)
    [Array]::Copy($lenBytes, 0, $header, 8, 8)
    if (-not $Published) { return ,$header }
    $all = New-Object byte[] (16 + $payloadBytes.Length)
    [Array]::Copy($header, 0, $all, 0, 16)
    [Array]::Copy($payloadBytes, 0, $all, 16, $payloadBytes.Length)
    return ,$all
}

function New-P134Fixture {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Builds a throwaway synthetic fixture under the self-test scratch directory owned by the caller.')]
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [int]$Rounds = 5
    )
    if (Test-Path -LiteralPath $Root) { Remove-Item -LiteralPath $Root -Recurse -Force }
    [void](New-Item -ItemType Directory -Path $Root -Force)
    $premiseText = 'Windows host; local NTFS volume; windows && c6slot build with C6 prebuilt slots active (PrebuildReplaySlots); injection = process kill (TerminateProcess via os.Process.Kill, page cache retained), NOT power loss; record-level ~1 KiB payload; single host; N=' + $Rounds + ' rounds per cell; 10 cells (R/C record class x 5 slot stages) = ' + (10 * $Rounds) + ' rounds; does not cover power loss, physical hardware/firmware, other platforms, other filesystems, SMB/shared volumes, elevated runs, launch/terminal record classes, or long-term guarantees.'
    $claimScope = 'within premise P (fixture): no counterexample observed in the allowed set; not a long-term guarantee, not power-loss durability, not a claim about other platforms, filesystems, payload sizes or record classes (launch/terminal not covered)'
    $fixtureRootFull = [System.IO.Path]::GetFullPath($Root)
    $fixtureVolumeRoot = [System.IO.Path]::GetPathRoot($fixtureRootFull).ToUpperInvariant()
    $premise = [ordered]@{
        schema                 = 'p134-premise'
        v                      = 1
        premiseId              = 'P134-C6-WINDOWS-PROCESS-KILL'
        premiseText            = $premiseText
        host                   = 'fixture-host'
        os                     = 'windows'
        goos                   = 'windows'
        goarch                 = 'amd64'
        goVersion              = 'go1.22-fixture'
        osVersion              = 'fixture'
        volumeRoot             = $fixtureVolumeRoot
        driveType              = 'fixed'
        fileSystem             = 'NTFS'
        buildTags              = @('p134native', 'c6slot')
        mechanism              = 'C6 prebuilt slot (windows && c6slot; PrebuildReplaySlots active)'
        injectionMethod        = 'process-kill'
        injectionDetail        = 'fixture: TerminateProcess via os.Process.Kill; page cache retained; NOT power loss'
        recordClass            = 'request-completion'
        cells                  = 10
        roundsPerCell          = $Rounds
        rounds                 = (10 * $Rounds)
        singleHost             = $true
        probes                 = 0
        requestPayloadBytes    = 1100
        completionPayloadBytes = 1150
        payloadBytes           = 1150
        boundary               = 'fixture boundary: does not cover power loss, other platforms or filesystems'
    }
    Write-P134Json -Path (Join-Path $Root 'premise.json') -Object $premise

    $runId = 'p134-round-run'
    $stageHitAt = '2026-12-21T00:00:01Z'
    $cutAtValue = '2026-12-21T00:00:02Z'
    $exitConfirmedAtValue = '2026-12-21T00:00:03Z'
    $roundCompletedAtValue = '2026-12-21T00:00:04Z'
    $planEntries = New-Object System.Collections.Generic.List[object]
    $cutEntries = New-Object System.Collections.Generic.List[object]
    $reconcileRounds = New-Object System.Collections.Generic.List[object]
    $index = 0
    foreach ($class in @('R', 'C')) {
        foreach ($stage in $script:P134Stages) {
            for ($roundNumber = 1; $roundNumber -le $Rounds; $roundNumber++) {
                $index++
                $roundId = ('r{0:D3}' -f $index)
                $requestId = 'p134-' + $roundId
                $completionId = 'p134-c' + $roundId.Substring(1)
                $roundDir = Join-Path (Join-Path $Root 'rounds') $roundId
                [void](New-Item -ItemType Directory -Path $roundDir -Force)
                $stageIndex = [array]::IndexOf($script:P134Stages, $stage)
                $trace = @($script:P134Stages[0..$stageIndex])
                $slotState = 'absent'
                if ($stageIndex -ge 3) { $slotState = 'published' }
                $replayState = 'absent'
                if ($class -eq 'R') {
                    if ($slotState -eq 'published') { $replayState = 'dispatched-unknown' }
                } else {
                    if ($slotState -eq 'absent') { $replayState = 'dispatched-unknown' } else { $replayState = 'terminal-receipt-present' }
                }
                $requestSlotState = $slotState
                $completionSlotState = 'absent'
                $targetSlot = 'requests/request.' + $requestId + '.jsonl'
                if ($class -eq 'C') {
                    $requestSlotState = 'published'
                    $completionSlotState = $slotState
                    $targetSlot = 'completions/completion.' + $requestId + '.jsonl'
                }
                $roundRootDir = Join-Path $roundDir 'root'
                $markerObject = [ordered]@{
                    round     = $roundId
                    class     = $class
                    stage     = $stage
                    path      = (Join-Path $roundRootDir $targetSlot.Replace('/', '\'))
                    trace     = $trace
                    timestamp = $stageHitAt
                }
                $markerText = ($markerObject | ConvertTo-Json -Compress -Depth 5) + "`n"
                $markerBytes = [Text.Encoding]::UTF8.GetBytes($markerText)
                [IO.File]::WriteAllBytes((Join-Path $roundDir 'marker.json'), $markerBytes)
                $markerDigest = Get-P134Sha256Hex -Bytes $markerBytes
                $payloads = New-P134FixturePayloads -RequestId $requestId -CompletionId $completionId -RunId $runId
                $requestPayloadText = [string]$payloads.requestText
                $completionPayloadText = [string]$payloads.completionText
                $targetPayloadText = $requestPayloadText
                if ($class -eq 'C') { $targetPayloadText = $completionPayloadText }
                $payloadDigest = [string]$payloads.requestPayloadDigest
                if ($class -eq 'C') { $payloadDigest = [string]$payloads.completionPayloadDigest }
                $observedDigest = ''
                if ($slotState -eq 'published') { $observedDigest = $payloadDigest }
                $requestDir = Join-Path $roundRootDir 'requests'
                $completionDir = Join-Path $roundRootDir 'completions'
                [void](New-Item -ItemType Directory -Path $requestDir -Force)
                [void](New-Item -ItemType Directory -Path $completionDir -Force)
                $requestPublished = ($requestSlotState -eq 'published')
                $completionPublished = ($completionSlotState -eq 'published')
                $requestSlotPath = Join-Path $requestDir ('request.' + $requestId + '.jsonl')
                $completionSlotPath = Join-Path $completionDir ('completion.' + $requestId + '.jsonl')
                $prebuildSetPath = Join-Path $roundRootDir 'prebuild-set.jsonl'
                [IO.File]::WriteAllBytes($requestSlotPath, (New-P134SlotBlob -PayloadText $requestPayloadText -Published $requestPublished))
                [IO.File]::WriteAllBytes($completionSlotPath, (New-P134SlotBlob -PayloadText $completionPayloadText -Published $completionPublished))
                Write-P134Text -Path $prebuildSetPath -Text (New-P134PrebuildSetText -RequestId $requestId -RunId $runId)
                $snapshot = [ordered]@{
                    requestSlot       = (Get-P134FixtureFileDigest -Path $requestSlotPath)
                    completionSlot    = (Get-P134FixtureFileDigest -Path $completionSlotPath)
                    prebuildSet       = (Get-P134FixtureFileDigest -Path $prebuildSetPath)
                    requestEntries    = @(Get-P134FixtureDirEntries -Path $requestDir)
                    completionEntries = @(Get-P134FixtureDirEntries -Path $completionDir)
                    rootEntries       = @(Get-P134FixtureDirEntries -Path $roundRootDir)
                }
                $roundObject = [ordered]@{
                    schema                 = 'p134-round'
                    v                      = 1
                    roundId                = $roundId
                    class                  = $class
                    stage                  = $stage
                    round                  = $roundNumber
                    runId                  = $runId
                    requestId              = $requestId
                    completionId           = $completionId
                    root                   = ('rounds/' + $roundId + '/root')
                    targetSlot             = $targetSlot
                    stageHitAt             = $stageHitAt
                    cutAt                  = $cutAtValue
                    exitConfirmedAt        = $exitConfirmedAtValue
                    roundCompletedAt       = $roundCompletedAtValue
                    exitConfirmed          = $true
                    markerFile             = 'marker.json'
                    markerDigest           = $markerDigest
                    markerStage            = $stage
                    stageHit               = $true
                    stageTrace             = $trace
                    mechanismEvidence      = $true
                    mechanismRequired      = ($script:P134DecisionStages -contains $stage)
                    slotState              = $slotState
                    replayState            = $replayState
                    requestSlotState       = $requestSlotState
                    completionSlotState    = $completionSlotState
                    expectedSlotState      = $slotState
                    expectedReplayState    = $replayState
                    allowedSetOk           = $true
                    stateInspectConsistent = $true
                    orphanCompletion       = $false
                    corruption             = $false
                    payloadBytes           = [Text.Encoding]::UTF8.GetByteCount($targetPayloadText)
                    payloadDigest          = $payloadDigest
                    requestPayloadBytes    = [Text.Encoding]::UTF8.GetByteCount($requestPayloadText)
                    requestPayloadDigest   = [string]$payloads.requestPayloadDigest
                    requestRecordHash      = [string]$payloads.requestRecordHash
                    completionRecordHash   = ''
                    observedPayloadDigest  = $observedDigest
                    payloadMatched         = $true
                    invariants             = [ordered]@{
                        prebuildReopenOk          = $true
                        slotBytesUnchanged        = $true
                        prebuildSetUnchanged      = $true
                        directoryEntriesUnchanged = $true
                    }
                    reopenBefore           = $snapshot
                    reopenAfter            = $snapshot
                    roundVerdict           = 'ok'
                    error                  = ''
                }
                if ($class -eq 'C') { $roundObject.completionRecordHash = [string]$payloads.completionRecordHash }
                Write-P134Json -Path (Join-Path $roundDir 'round.json') -Object $roundObject
                $planEntries.Add([ordered]@{
                        roundId      = $roundId
                        class        = $class
                        stage        = $stage
                        round        = $roundNumber
                        requestId    = $requestId
                        completionId = $completionId
                        root         = ('rounds/' + $roundId + '/root')
                    })
                $cutEntries.Add([ordered]@{
                        roundId          = $roundId
                        class            = $class
                        stage            = $stage
                        round            = $roundNumber
                        childPid         = (1000 + $index)
                        stageHitAt       = $stageHitAt
                        cutAt            = $cutAtValue
                        exitConfirmedAt  = $exitConfirmedAtValue
                        roundCompletedAt = $roundCompletedAtValue
                        exitConfirmed    = $true
                        markerDigest     = $markerDigest
                        markerStage      = $stage
                        stageHit         = $true
                        targetSlot       = $targetSlot
                    })
                $reconcileRounds.Add([ordered]@{
                        roundId           = $roundId
                        class             = $class
                        stage             = $stage
                        round             = $roundNumber
                        slotState         = $slotState
                        replayState       = $replayState
                        mechanismEvidence = $true
                        allowedSetOk      = $true
                        roundVerdict      = 'ok'
                    })
            }
        }
    }

    $planCells = New-Object System.Collections.Generic.List[object]
    foreach ($class in @('R', 'C')) {
        foreach ($stage in $script:P134Stages) {
            $planCells.Add([ordered]@{ class = $class; stage = $stage; rounds = $Rounds })
        }
    }
    $plan = [ordered]@{
        schema        = 'p134-matrix-plan'
        v             = 1
        roundsPerCell = $Rounds
        rounds        = $planEntries.Count
        cells         = $planCells.ToArray()
        entries       = $planEntries.ToArray()
    }
    Write-P134Json -Path (Join-Path $Root 'matrix\plan.json') -Object $plan
    $cut = [ordered]@{ schema = 'p134-matrix-cut'; v = 1; entries = $cutEntries.ToArray() }
    Write-P134Json -Path (Join-Path $Root 'matrix\cut.json') -Object $cut
    $reconcile = [ordered]@{
        schema  = 'p134-matrix-reconcile'
        v       = 1
        rounds  = $reconcileRounds.ToArray()
        summary = [ordered]@{
            rounds                   = $planEntries.Count
            allowedSetOk             = $true
            decisionCellsMechanismOk = $true
            discriminationGateOk     = $true
            corruption               = 0
            orphanCompletion         = 0
            prebuildReopenOk         = $true
            slotBytesUnchanged       = $true
            journalChainOk           = $true
        }
    }
    Write-P134Json -Path (Join-Path $Root 'matrix\reconcile.json') -Object $reconcile
    $verdict = [ordered]@{
        schema                   = 'p134-matrix-verdict'
        v                        = 1
        verdict                  = 'proven'
        premise                  = $premiseText
        claimScope               = $claimScope
        rounds                   = $planEntries.Count
        cells                    = 10
        roundsPerCell            = $Rounds
        allowedSetOk             = $true
        decisionCellsMechanismOk = $true
        discriminationGate       = [ordered]@{
            ok                         = $true
            negativeControlTotal       = (4 * $Rounds)
            negativeControlLost        = (4 * $Rounds)
            negativeControlRequiredMin = 1
            positiveControlTotal       = (2 * $Rounds)
            positiveControlSurvived    = (2 * $Rounds)
            note                       = 'fixture: negative control loses every round; positive control survives every round'
        }
        globalInvariants         = [ordered]@{
            corruption             = 0
            orphanCompletion       = 0
            prebuildReopenOk       = $true
            slotBytesUnchanged     = $true
            stateInspectConsistent = $true
        }
        journalChainOk           = $true
        counterexamples          = 0
        failures                 = @()
    }
    Write-P134Json -Path (Join-Path $Root 'matrix\verdict.json') -Object $verdict
    $verifierDir = Join-Path $Root 'verifier'
    [void](New-Item -ItemType Directory -Path $verifierDir -Force)
    Write-P134Text -Path (Join-Path $verifierDir 'invoke-matrix.stdout.txt') -Text ("fixture matrix stdout`n")
    Write-P134Text -Path (Join-Path $verifierDir 'invoke-matrix.stderr.txt') -Text ''
    Write-P134Text -Path (Join-Path $verifierDir 'invoke-matrix.exit.txt') -Text ('exitCode=0 rounds=' + $Rounds + ' out=' + $Root + "`n")
    Update-P134FixtureJournal -Root $Root
}

function Update-P134FixtureRound {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Mutates one synthetic fixture round under the self-test scratch directory owned by the caller.')]
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [Parameter(Mandatory = $true)][string]$RoundId,
        [Parameter(Mandatory = $true)][scriptblock]$Mutate
    )
    $path = Join-Path (Join-Path (Join-Path $Root 'rounds') $RoundId) 'round.json'
    $round = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($path, [Text.Encoding]::UTF8))
    & $Mutate $round
    Write-P134Json -Path $path -Object $round
    Update-P134FixtureJournal -Root $Root
}

function Find-P134FixtureRoundId {
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [Parameter(Mandatory = $true)][string]$Class,
        [Parameter(Mandatory = $true)][string]$Stage
    )
    foreach ($dir in @(Get-ChildItem -LiteralPath (Join-Path $Root 'rounds') -Directory | Sort-Object Name)) {
        $round = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $dir.FullName 'round.json'), [Text.Encoding]::UTF8))
        if ([string]$round.class -eq $Class -and [string]$round.stage -eq $Stage) {
            return [string]$round.roundId
        }
    }
    throw ('fixture round not found for ' + $Class + '/' + $Stage)
}

function Get-P134ShellList {
    $shells = New-Object System.Collections.Generic.List[string]
    $ps5 = Get-Command powershell.exe -ErrorAction SilentlyContinue
    if ($null -ne $ps5) { $shells.Add([string]$ps5.Source) }
    $pwsh = Get-Command pwsh -ErrorAction SilentlyContinue
    if ($null -ne $pwsh) { $shells.Add([string]$pwsh.Source) }
    return $shells.ToArray()
}

function Invoke-P134VerifierProbe {
    param(
        [Parameter(Mandatory = $true)][string]$Shell,
        [Parameter(Mandatory = $true)][string]$Root,
        [string]$WorkingDirectory = ''
    )
    $verifier = Join-Path $RigDir 'Get-P134Verdict.ps1'
    $arguments = '-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "' + $verifier + '" -Root "' + $Root + '"'
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Shell
    $psi.Arguments = $arguments
    if (-not [string]::IsNullOrEmpty($WorkingDirectory)) { $psi.WorkingDirectory = $WorkingDirectory }
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
    $process = [System.Diagnostics.Process]::Start($psi)
    $outTask = $process.StandardOutput.ReadToEndAsync()
    $errTask = $process.StandardError.ReadToEndAsync()
    $process.WaitForExit()
    return [ordered]@{
        exitCode = $process.ExitCode
        stdout   = $outTask.Result
        stderr   = $errTask.Result
    }
}

function Invoke-P134ScriptProbe {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Runs a rig script in a probe process to observe its exit code; the script path and arguments decide any state change.')]
    param(
        [Parameter(Mandatory = $true)][string]$Shell,
        [Parameter(Mandatory = $true)][string]$ScriptPath,
        [string]$Arguments = ''
    )
    $line = '-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "' + $ScriptPath + '"'
    if (-not [string]::IsNullOrEmpty($Arguments)) { $line = $line + ' ' + $Arguments }
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Shell
    $psi.Arguments = $line
    $psi.UseShellExecute = $false
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
    $process = [System.Diagnostics.Process]::Start($psi)
    $outTask = $process.StandardOutput.ReadToEndAsync()
    $errTask = $process.StandardError.ReadToEndAsync()
    $process.WaitForExit()
    return [ordered]@{
        exitCode = $process.ExitCode
        stdout   = $outTask.Result
        stderr   = $errTask.Result
    }
}

function Get-P134AliasPath {
    param([Parameter(Mandatory = $true)][string]$Path)
    $output = & cmd.exe /c ('for %I in ("' + $Path + '") do @echo %~sI')
    $short = ([string]($output | Select-Object -First 1)).Trim()
    if (-not [string]::IsNullOrEmpty($short) -and $short -ne $Path) { return $short }
    return $Path.ToUpperInvariant()
}

function Get-P134RecursiveItems {
    # Recursive enumeration of a tree that does not follow reparse points
    # (junctions/symlinks), so leftover scans over the self-test scratch tree
    # cannot loop through the junctions created by the negative fixtures.
    param([Parameter(Mandatory = $true)][string]$Path)
    $items = New-Object System.Collections.Generic.List[object]
    $pending = New-Object System.Collections.Queue
    $pending.Enqueue($Path)
    while ($pending.Count -gt 0) {
        $current = $pending.Dequeue()
        foreach ($entry in @(Get-ChildItem -LiteralPath $current -Force -ErrorAction SilentlyContinue)) {
            $items.Add($entry)
            if ($entry.PSIsContainer -and (($entry.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -eq 0)) {
                $pending.Enqueue($entry.FullName)
            }
        }
    }
    return $items.ToArray()
}

$work = Join-Path $env:TEMP ('p134-rig-selftest-' + [guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Path $work -Force)
$junctionLink = ''
$createdJunctions = New-Object System.Collections.Generic.List[string]
$extraCleanupDirs = New-Object System.Collections.Generic.List[string]

try {
    # --- static checks ------------------------------------------------------
    $scripts = @(Get-ChildItem -LiteralPath $RigDir -Filter *.ps1 -File | Sort-Object Name)
    Assert-P134Check -Name 'scripts-present' -Ok ($scripts.Count -ge 4) -Detail ('found ' + $scripts.Count)
    $encodingBad = New-Object System.Collections.Generic.List[string]
    $parseBad = New-Object System.Collections.Generic.List[string]
    $inlineIfBad = New-Object System.Collections.Generic.List[string]
    foreach ($script in $scripts) {
        $bytes = [IO.File]::ReadAllBytes($script.FullName)
        $encodingOk = $true
        if ($bytes.Length -lt 3) { $encodingOk = $false }
        elseif ($bytes[0] -ne 0xEF -or $bytes[1] -ne 0xBB -or $bytes[2] -ne 0xBF) { $encodingOk = $false }
        if ($encodingOk) {
            for ($i = 0; $i -lt $bytes.Length; $i++) {
                if ($bytes[$i] -eq 0x0D) { $encodingOk = $false; break }
            }
        }
        if (-not $encodingOk) { $encodingBad.Add($script.Name) }
        $parseErrors = $null
        [void][System.Management.Automation.Language.Parser]::ParseFile($script.FullName, [ref]$null, [ref]$parseErrors)
        if ($parseErrors.Count -gt 0) { $parseBad.Add(($script.Name + ':' + $parseErrors.Count)) }
        $sourceText = [IO.File]::ReadAllText($script.FullName, [Text.Encoding]::UTF8)
        if ($sourceText -match '\$\(\s*if\s*\(') { $inlineIfBad.Add($script.Name) }
    }
    Assert-P134Check -Name 'ps1-encoding-bom-lf' -Ok ($encodingBad.Count -eq 0) -Detail (($encodingBad) -join ',')
    Assert-P134Check -Name 'parse-all-scripts' -Ok ($parseBad.Count -eq 0) -Detail (($parseBad) -join ',')
    Assert-P134Check -Name 'no-inline-if-subexpression' -Ok ($inlineIfBad.Count -eq 0) -Detail (($inlineIfBad) -join ',')
    $archiveSource = [IO.File]::ReadAllText((Join-Path $RigDir 'New-P134Evidence.ps1'), [Text.Encoding]::UTF8)
    $archiveSurfaceBad = New-Object System.Collections.Generic.List[string]
    foreach ($removedToken in @(
            'P134BoundDirectory',
            'OpenForReplace',
            'SetRename',
            'SetDeleteDisposition',
            'FileRenameInfo',
            'FileDispositionInfo',
            'SetFileInformationByHandle',
            'Test-P134ReplaceWhitelistedTarget',
            'Test-P134SameCanonicalPath',
            '[switch]',
            '[switch]$Replace',
            '$Replace',
            '$rollbackError',
            '$switchDone',
            'MarkForDeletion')) {
        if ($archiveSource.Contains($removedToken)) { $archiveSurfaceBad.Add($removedToken) }
    }
    Assert-P134Check -Name 'archive-replace-surface-removed' -Ok ($archiveSurfaceBad.Count -eq 0) -Detail ($archiveSurfaceBad -join ',')

    # --- positive fixture ---------------------------------------------------
    $positiveRoot = Join-Path $work 'fixture-positive'
    New-P134Fixture -Root $positiveRoot -Rounds 5
    $shells = @(Get-P134ShellList)
    Assert-P134Check -Name 'verifier-shell-available' -Ok ($shells.Count -ge 1) -Detail 'no PowerShell shell found'
    foreach ($shell in $shells) {
        $probe = Invoke-P134VerifierProbe -Shell $shell -Root $positiveRoot
        $shellLabel = [System.IO.Path]::GetFileNameWithoutExtension($shell)
        Assert-P134Check -Name ('positive-fixture-passes-' + $shellLabel) -Ok ($probe.exitCode -eq 0 -and $probe.stdout -match 'GET-P134-VERDICT: PASS') `
            -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 300))))
    }
    $primaryShell = $shells[0]

    # --- negative fixtures --------------------------------------------------
    function New-P134NegativeCopy {
        [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Builds one synthetic fixture inside the self-test scratch directory owned by the caller.')]
        param([Parameter(Mandatory = $true)][string]$Name)
        $target = Join-Path $work ('fixture-' + $Name)
        # A fresh fixture keeps every marker path absolute and scoped to this
        # fixture root, so a negative case fails only for its injected mutation.
        New-P134Fixture -Root $target -Rounds 5
        return $target
    }

    # 1. illegal state
    $illegalRoot = New-P134NegativeCopy -Name 'illegal-state'
    $illegalRound = Find-P134FixtureRoundId -Root $illegalRoot -Class 'R' -Stage 'slot-written'
    Update-P134FixtureRound -Root $illegalRoot -RoundId $illegalRound -Mutate {
        param($r)
        $r.slotState = 'weird-state'
    }
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $illegalRoot
    Assert-P134Check -Name 'negative-illegal-state-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 2. corruption
    $corruptRoot = New-P134NegativeCopy -Name 'corruption'
    $corruptRound = Find-P134FixtureRoundId -Root $corruptRoot -Class 'R' -Stage 'slot-header-written'
    Update-P134FixtureRound -Root $corruptRoot -RoundId $corruptRound -Mutate {
        param($r)
        $r.slotState = 'corruption'
        $r.replayState = 'corruption'
        $r.requestSlotState = 'corruption'
        $r.corruption = $true
    }
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $corruptRoot
    Assert-P134Check -Name 'negative-corruption-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 3. missing mechanism evidence (decision cell trace loses the header stage)
    $mechanismRoot = New-P134NegativeCopy -Name 'missing-mechanism'
    $mechanismRound = Find-P134FixtureRoundId -Root $mechanismRoot -Class 'C' -Stage 'slot-header-synced'
    Update-P134FixtureRound -Root $mechanismRoot -RoundId $mechanismRound -Mutate {
        param($r)
        $r.stageTrace = @('slot-created')
    }
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $mechanismRoot
    Assert-P134Check -Name 'negative-missing-mechanism-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 4. journal chain break
    $journalRoot = New-P134NegativeCopy -Name 'journal-chain'
    $journalPath = Join-Path $journalRoot 'journal.jsonl'
    $journalText = [IO.File]::ReadAllText($journalPath, [Text.Encoding]::UTF8)
    $tampered = $journalText.Replace('"result":"ok"', '"result":"ok-tampered"')
    if ($tampered -eq $journalText) { throw 'journal tamper fixture did not change bytes' }
    Write-P134Text -Path $journalPath -Text $tampered
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $journalRoot
    Assert-P134Check -Name 'negative-journal-chain-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 5. verdict.json disagrees with rounds
    $verdictRoot = New-P134NegativeCopy -Name 'verdict-mismatch'
    $verdictPath = Join-Path $verdictRoot 'matrix\verdict.json'
    $verdictDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($verdictPath, [Text.Encoding]::UTF8))
    $verdictDoc.verdict = 'unresolved'
    Write-P134Json -Path $verdictPath -Object $verdictDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $verdictRoot
    Assert-P134Check -Name 'negative-verdict-mismatch-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 6. allowed-set violation: only the recorded allowedSetOk flips to false
    # while the slot/replay states stay in the allowed set. The disk slots,
    # markers, journal and reconcile stay self-consistent, and matrix/verdict.json
    # records the unresolved verdict the verifier computes whenever any guard
    # fails; the sole rejection line is therefore the allowed-set recomputation
    # guard itself (exit 1, exactly one FAIL line).
    $allowedRoot = New-P134NegativeCopy -Name 'allowed-violation'
    $allowedRound = Find-P134FixtureRoundId -Root $allowedRoot -Class 'R' -Stage 'slot-header-written'
    Update-P134FixtureRound -Root $allowedRoot -RoundId $allowedRound -Mutate {
        param($r)
        $r.allowedSetOk = $false
    }
    $allowedVerdictPath = Join-Path $allowedRoot 'matrix\verdict.json'
    $allowedVerdictDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($allowedVerdictPath, [Text.Encoding]::UTF8))
    $allowedVerdictDoc.verdict = 'unresolved'
    Write-P134Json -Path $allowedVerdictPath -Object $allowedVerdictDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $allowedRoot
    $allowedFailLines = ([regex]::Matches($probe.stdout, '(?m)^FAIL ')).Count
    $allowedReasonOk = ($probe.stdout -match 'FAIL round \S+ recorded allowedSetOk disagrees with recomputation')
    $allowedTail = $probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 300))
    Assert-P134Check -Name 'negative-allowed-set-violation-rejected' -Ok ($probe.exitCode -eq 1 -and $allowedReasonOk -and $allowedFailLines -eq 1) `
        -Detail ('exit=' + $probe.exitCode + ' fail-lines=' + $allowedFailLines + ' reason-ok=' + $allowedReasonOk + ' stdout-tail=' + $allowedTail)

    # 7. orphan completion
    $orphanRoot = New-P134NegativeCopy -Name 'orphan-completion'
    $orphanRound = Find-P134FixtureRoundId -Root $orphanRoot -Class 'R' -Stage 'slot-header-written'
    Update-P134FixtureRound -Root $orphanRoot -RoundId $orphanRound -Mutate {
        param($r)
        $r.completionSlotState = 'published'
        $r.orphanCompletion = $true
    }
    $orphanRoundDir = Join-Path (Join-Path $orphanRoot 'rounds') $orphanRound
    $orphanRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $orphanRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $orphanCompletionPayloadText = '{"fixture":"completion.' + $orphanRound + '"}' + "`n"
    $orphanCompletionPath = Join-Path (Join-Path (Join-Path $orphanRoundDir 'root') 'completions') ('completion.' + [string]$orphanRoundDoc.requestId + '.jsonl')
    [IO.File]::WriteAllBytes($orphanCompletionPath, (New-P134SlotBlob -PayloadText $orphanCompletionPayloadText -Published $true))
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $orphanRoot
    Assert-P134Check -Name 'negative-orphan-completion-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 8. matrix reconcile summary disagrees with recomputation
    $matrixRoot = New-P134NegativeCopy -Name 'matrix-crosscheck'
    $reconcilePath = Join-Path $matrixRoot 'matrix\reconcile.json'
    $reconcileDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($reconcilePath, [Text.Encoding]::UTF8))
    $reconcileDoc.summary.rounds = 999
    Write-P134Json -Path $reconcilePath -Object $reconcileDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $matrixRoot
    Assert-P134Check -Name 'negative-matrix-crosscheck-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    # 9. marker path is absolute but lands on the wrong slot (completion slot of
    # an R round); the marker digest, cut entry and journal chain stay consistent
    # so only the independent marker path recomputation rejects it.
    $wrongPathRoot = New-P134NegativeCopy -Name 'wrong-marker-path'
    $wrongPathRound = Find-P134FixtureRoundId -Root $wrongPathRoot -Class 'R' -Stage 'slot-header-written'
    $wrongPathRoundDir = Join-Path (Join-Path $wrongPathRoot 'rounds') $wrongPathRound
    $wrongPathRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $wrongPathRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $wrongPathMarkerDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $wrongPathRoundDir 'marker.json'), [Text.Encoding]::UTF8))
    $wrongPathMarkerDoc.path = Join-Path (Join-Path $wrongPathRoundDir 'root') ('completions\completion.' + [string]$wrongPathRoundDoc.requestId + '.jsonl')
    $wrongPathMarkerText = ($wrongPathMarkerDoc | ConvertTo-Json -Compress -Depth 5) + "`n"
    $wrongPathMarkerBytes = [Text.Encoding]::UTF8.GetBytes($wrongPathMarkerText)
    [IO.File]::WriteAllBytes((Join-Path $wrongPathRoundDir 'marker.json'), $wrongPathMarkerBytes)
    $wrongPathMarkerDigest = Get-P134Sha256Hex -Bytes $wrongPathMarkerBytes
    $wrongPathRoundDoc.markerDigest = $wrongPathMarkerDigest
    Write-P134Json -Path (Join-Path $wrongPathRoundDir 'round.json') -Object $wrongPathRoundDoc
    $wrongPathCutPath = Join-Path $wrongPathRoot 'matrix\cut.json'
    $wrongPathCutDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($wrongPathCutPath, [Text.Encoding]::UTF8))
    foreach ($wrongPathCutEntry in @($wrongPathCutDoc.entries)) {
        if ([string]$wrongPathCutEntry.roundId -eq $wrongPathRound) {
            $wrongPathCutEntry.markerDigest = $wrongPathMarkerDigest
        }
    }
    Write-P134Json -Path $wrongPathCutPath -Object $wrongPathCutDoc
    Update-P134FixtureJournal -Root $wrongPathRoot
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $wrongPathRoot
    $wrongPathReasonOk = ($probe.stdout -match 'marker path does not land on the target slot')
    Assert-P134Check -Name 'negative-wrong-marker-path-rejected' -Ok ($probe.exitCode -eq 1 -and $wrongPathReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $wrongPathReasonOk)

    # 10. disk slot payload no longer matches the expected canonical payload
    # digest while round.json still records payloadMatched=true and an updated
    # observedPayloadDigest: only the independent disk re-hash rejects it.
    $payloadRoot = New-P134NegativeCopy -Name 'payload-mismatch'
    $payloadRound = Find-P134FixtureRoundId -Root $payloadRoot -Class 'R' -Stage 'slot-header-synced'
    $payloadRoundDir = Join-Path (Join-Path $payloadRoot 'rounds') $payloadRound
    $payloadRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $payloadRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $tamperedPayloadText = '{"fixture":"tampered.' + $payloadRound + '"}' + "`n"
    $tamperedPayloadBytes = [Text.Encoding]::UTF8.GetBytes($tamperedPayloadText)
    $payloadSlotPath = Join-Path (Join-Path $payloadRoundDir 'root') ('requests\request.' + [string]$payloadRoundDoc.requestId + '.jsonl')
    [IO.File]::WriteAllBytes($payloadSlotPath, (New-P134SlotBlob -PayloadText $tamperedPayloadText -Published $true))
    $payloadRoundDoc.observedPayloadDigest = Get-P134Sha256Hex -Bytes $tamperedPayloadBytes
    $payloadRoundDoc.payloadMatched = $true
    Write-P134Json -Path (Join-Path $payloadRoundDir 'round.json') -Object $payloadRoundDoc
    Update-P134FixtureJournal -Root $payloadRoot
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $payloadRoot
    $payloadReasonOk = ($probe.stdout -match 'target slot disk payload digest disagrees with expected payloadDigest')
    Assert-P134Check -Name 'negative-payload-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $payloadReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $payloadReasonOk)

    # 11. single disk artifact tampering with journal.jsonl byte-identical
    # (P134 fix round 4, HIGH). Each case changes one artifact and leaves the
    # journal untouched; the independent recomputer must still exit 1.
    $prebuildTamperRoot = New-P134NegativeCopy -Name 'prebuild-set-tamper'
    $prebuildTamperRound = Find-P134FixtureRoundId -Root $prebuildTamperRoot -Class 'R' -Stage 'slot-created'
    $prebuildTamperDir = Join-Path (Join-Path $prebuildTamperRoot 'rounds') $prebuildTamperRound
    $prebuildTamperPath = Join-Path (Join-Path $prebuildTamperDir 'root') 'prebuild-set.jsonl'
    $prebuildTamperText = [IO.File]::ReadAllText($prebuildTamperPath, [Text.Encoding]::UTF8)
    $prebuildTamperChanged = $prebuildTamperText.Replace('2026-12-21T00:00:00Z', '2026-12-22T00:00:00Z')
    if ($prebuildTamperChanged -eq $prebuildTamperText) { throw 'prebuild-set tamper fixture did not change bytes' }
    Write-P134Text -Path $prebuildTamperPath -Text $prebuildTamperChanged
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $prebuildTamperRoot
    $prebuildTamperReasonOk = ($probe.stdout -match 'prebuild-set')
    Assert-P134Check -Name 'negative-prebuild-set-tamper-rejected' -Ok ($probe.exitCode -eq 1 -and $prebuildTamperReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $prebuildTamperReasonOk)

    $cSlotTamperRoot = New-P134NegativeCopy -Name 'c-round-request-slot-tamper'
    $cSlotTamperRound = Find-P134FixtureRoundId -Root $cSlotTamperRoot -Class 'C' -Stage 'slot-created'
    $cSlotTamperDir = Join-Path (Join-Path $cSlotTamperRoot 'rounds') $cSlotTamperRound
    $cSlotRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $cSlotTamperDir 'round.json'), [Text.Encoding]::UTF8))
    $cSlotRequestId = [string]$cSlotRoundDoc.requestId
    $cSlotRunId = [string]$cSlotRoundDoc.runId
    $cSlotTamperedBody = '{"attempt":7,"kind":"agent-runner-request","requestId":"' + $cSlotRequestId + '","runId":"' + $cSlotRunId + '"}'
    $cSlotTamperedHash = 'sha256:' + (Get-P134DomainHashHex -Domain "proofrail:agent-runner-request:1`n" -Text $cSlotTamperedBody)
    $cSlotTamperedLine = '{"recordHash":"' + $cSlotTamperedHash + '","request":' + $cSlotTamperedBody + ',"schemaVersion":"1.0.0"}'
    $cSlotTamperedText = $cSlotTamperedLine + "`n"
    $cSlotRequestSlotPath = Join-Path (Join-Path $cSlotTamperDir 'root') ('requests\request.' + $cSlotRequestId + '.jsonl')
    [IO.File]::WriteAllBytes($cSlotRequestSlotPath, (New-P134SlotBlob -PayloadText $cSlotTamperedText -Published $true))
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $cSlotTamperRoot
    $cSlotTamperReasonOk = ($probe.stdout -match 'request slot payload digest disagrees with recorded requestPayloadDigest')
    Assert-P134Check -Name 'negative-c-round-request-slot-tamper-rejected' -Ok ($probe.exitCode -eq 1 -and $cSlotTamperReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $cSlotTamperReasonOk)

    $reopenTamperRoot = New-P134NegativeCopy -Name 'reopen-slot-bytes-tamper'
    $reopenTamperRound = Find-P134FixtureRoundId -Root $reopenTamperRoot -Class 'R' -Stage 'slot-header-synced'
    $reopenTamperDir = Join-Path (Join-Path $reopenTamperRoot 'rounds') $reopenTamperRound
    $reopenRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText((Join-Path $reopenTamperDir 'round.json'), [Text.Encoding]::UTF8))
    $reopenSlotPath = Join-Path (Join-Path $reopenTamperDir 'root') ('requests\request.' + [string]$reopenRoundDoc.requestId + '.jsonl')
    $reopenSlotBytes = [IO.File]::ReadAllBytes($reopenSlotPath)
    if ($reopenSlotBytes.Length -le 16) { throw 'reopen slot fixture slot is too short' }
    $reopenSlotBytes[$reopenSlotBytes.Length - 1] = [byte]0x20
    [IO.File]::WriteAllBytes($reopenSlotPath, $reopenSlotBytes)
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $reopenTamperRoot
    $reopenTamperReasonOk = ($probe.stdout -match 'current request slot vs reopen snapshot')
    Assert-P134Check -Name 'negative-reopen-slot-bytes-tamper-rejected' -Ok ($probe.exitCode -eq 1 -and $reopenTamperReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $reopenTamperReasonOk)

    # 12. kill timing negatives (P134 fix round 4, MEDIUM): timestamp disorder,
    # an unconfirmed process exit, and a journal/round timing mismatch.
    $orderRoot = New-P134NegativeCopy -Name 'timestamp-order'
    $orderRound = Find-P134FixtureRoundId -Root $orderRoot -Class 'R' -Stage 'slot-header-written'
    Update-P134FixtureRound -Root $orderRoot -RoundId $orderRound -Mutate {
        param($r)
        $r.cutAt = '2026-12-21T00:00:00Z'
    }
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $orderRoot
    $orderReasonOk = ($probe.stdout -match 'timestamp order invalid')
    Assert-P134Check -Name 'negative-timestamp-order-rejected' -Ok ($probe.exitCode -eq 1 -and $orderReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $orderReasonOk)

    $unconfirmedRoot = New-P134NegativeCopy -Name 'exit-unconfirmed'
    $unconfirmedRound = Find-P134FixtureRoundId -Root $unconfirmedRoot -Class 'R' -Stage 'slot-header-written'
    Update-P134FixtureRound -Root $unconfirmedRoot -RoundId $unconfirmedRound -Mutate {
        param($r)
        $r.exitConfirmed = $false
        $r.exitConfirmedAt = ''
        $r.roundCompletedAt = ''
    }
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $unconfirmedRoot
    $unconfirmedReasonOk = ($probe.stdout -match 'exitConfirmed is false')
    Assert-P134Check -Name 'negative-exit-unconfirmed-rejected' -Ok ($probe.exitCode -eq 1 -and $unconfirmedReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $unconfirmedReasonOk)

    $journalTimingRoot = New-P134NegativeCopy -Name 'journal-round-timing-mismatch'
    $journalTimingRound = Find-P134FixtureRoundId -Root $journalTimingRoot -Class 'R' -Stage 'slot-created'
    $journalTimingRoundPath = Join-Path (Join-Path (Join-Path $journalTimingRoot 'rounds') $journalTimingRound) 'round.json'
    $journalTimingDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($journalTimingRoundPath, [Text.Encoding]::UTF8))
    $journalTimingDoc.roundCompletedAt = '2026-12-21T00:00:04.500Z'
    Write-P134Json -Path $journalTimingRoundPath -Object $journalTimingDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $journalTimingRoot
    $journalTimingReasonOk = ($probe.stdout -match 'journal record for \S+ disagrees with round\.json')
    Assert-P134Check -Name 'negative-round-journal-timing-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $journalTimingReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $journalTimingReasonOk)

    # 12b. reopen file identity negatives (P134 fix round 5, HIGH). The verifier
    # must reject a changed file index (with identical bytes/size/name/creation
    # time) and a missing identity object in the before/after snapshots.
    $identityTamperRoot = New-P134NegativeCopy -Name 'reopen-identity-tamper'
    $identityTamperRound = Find-P134FixtureRoundId -Root $identityTamperRoot -Class 'R' -Stage 'slot-header-synced'
    $identityTamperPath = Join-Path (Join-Path (Join-Path $identityTamperRoot 'rounds') $identityTamperRound) 'round.json'
    $identityTamperDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($identityTamperPath, [Text.Encoding]::UTF8))
    $identityTamperDoc.reopenAfter.requestSlot.identity.fileIndexLow = [int64]$identityTamperDoc.reopenAfter.requestSlot.identity.fileIndexLow + 1
    Write-P134Json -Path $identityTamperPath -Object $identityTamperDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $identityTamperRoot
    $identityTamperReasonOk = ($probe.stdout -match 'reopen before/after requestSlot disagrees on identity')
    Assert-P134Check -Name 'negative-reopen-identity-tamper-rejected' -Ok ($probe.exitCode -eq 1 -and $identityTamperReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $identityTamperReasonOk)

    $missingIdentityRoot = New-P134NegativeCopy -Name 'reopen-identity-missing'
    $missingIdentityRound = Find-P134FixtureRoundId -Root $missingIdentityRoot -Class 'R' -Stage 'slot-header-synced'
    $missingIdentityPath = Join-Path (Join-Path (Join-Path $missingIdentityRoot 'rounds') $missingIdentityRound) 'round.json'
    $missingIdentityDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($missingIdentityPath, [Text.Encoding]::UTF8))
    $missingIdentityDoc.reopenAfter.prebuildSet.PSObject.Properties.Remove('identity')
    Write-P134Json -Path $missingIdentityPath -Object $missingIdentityDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $missingIdentityRoot
    $missingIdentityReasonOk = ($probe.stdout -match 'reopenAfter\.prebuildSet is missing identity')
    Assert-P134Check -Name 'negative-reopen-identity-missing-rejected' -Ok ($probe.exitCode -eq 1 -and $missingIdentityReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $missingIdentityReasonOk)

    # An existing file's before/after identity must be non-zero: equal all-zero
    # identities must not satisfy the reopen identity check (P134 fix round 5).
    $zeroIdentityRoot = New-P134NegativeCopy -Name 'reopen-identity-zero'
    $zeroIdentityRound = Find-P134FixtureRoundId -Root $zeroIdentityRoot -Class 'R' -Stage 'slot-header-synced'
    $zeroIdentityPath = Join-Path (Join-Path (Join-Path $zeroIdentityRoot 'rounds') $zeroIdentityRound) 'round.json'
    $zeroIdentityDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($zeroIdentityPath, [Text.Encoding]::UTF8))
    $zeroIdentityDoc.reopenBefore.requestSlot.identity.volumeSerial = 0
    $zeroIdentityDoc.reopenBefore.requestSlot.identity.fileIndexHigh = 0
    $zeroIdentityDoc.reopenBefore.requestSlot.identity.fileIndexLow = 0
    $zeroIdentityDoc.reopenBefore.requestSlot.identity.creationTime = 0
    $zeroIdentityDoc.reopenAfter.requestSlot.identity.volumeSerial = 0
    $zeroIdentityDoc.reopenAfter.requestSlot.identity.fileIndexHigh = 0
    $zeroIdentityDoc.reopenAfter.requestSlot.identity.fileIndexLow = 0
    $zeroIdentityDoc.reopenAfter.requestSlot.identity.creationTime = 0
    Write-P134Json -Path $zeroIdentityPath -Object $zeroIdentityDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $zeroIdentityRoot
    $zeroIdentityReasonOk = ($probe.stdout -match 'identity is incomplete for an existing file')
    Assert-P134Check -Name 'negative-reopen-identity-zero-rejected' -Ok ($probe.exitCode -eq 1 -and $zeroIdentityReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $zeroIdentityReasonOk)

    # 12c. strict JSON boolean negatives (P134 fix round 5, MEDIUM): string
    # "false" must never coerce to true in round, cut or journal reconciliation.
    $strictRoundRoot = New-P134NegativeCopy -Name 'strict-bool-round'
    $strictRound = Find-P134FixtureRoundId -Root $strictRoundRoot -Class 'R' -Stage 'slot-created'
    $strictRoundPath = Join-Path (Join-Path (Join-Path $strictRoundRoot 'rounds') $strictRound) 'round.json'
    $strictRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($strictRoundPath, [Text.Encoding]::UTF8))
    $strictRoundDoc.exitConfirmed = 'false'
    Write-P134Json -Path $strictRoundPath -Object $strictRoundDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $strictRoundRoot
    $strictRoundReasonOk = ($probe.stdout -match 'exitConfirmed must be a JSON boolean')
    Assert-P134Check -Name 'negative-strict-bool-round-exit-confirmed-rejected' -Ok ($probe.exitCode -eq 1 -and $strictRoundReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $strictRoundReasonOk)

    $strictCutRoot = New-P134NegativeCopy -Name 'strict-bool-cut'
    $strictCutPath = Join-Path $strictCutRoot 'matrix\cut.json'
    $strictCutDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($strictCutPath, [Text.Encoding]::UTF8))
    $strictCutDoc.entries[0].exitConfirmed = 'false'
    Write-P134Json -Path $strictCutPath -Object $strictCutDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $strictCutRoot
    $strictCutReasonOk = ($probe.stdout -match 'cut\.json entry \S+ exitConfirmed must be a JSON boolean')
    Assert-P134Check -Name 'negative-strict-bool-cut-exit-confirmed-rejected' -Ok ($probe.exitCode -eq 1 -and $strictCutReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $strictCutReasonOk)

    $strictJournalRoot = New-P134NegativeCopy -Name 'strict-bool-journal'
    $strictJournalRound = Find-P134FixtureRoundId -Root $strictJournalRoot -Class 'R' -Stage 'slot-created'
    Update-P134FixtureJournalRawRoundBool -Root $strictJournalRoot -RoundId $strictJournalRound -RawValue 'false'
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $strictJournalRoot
    $strictJournalReasonOk = ($probe.stdout -match 'journal record for \S+ exitConfirmed must be a JSON boolean')
    Assert-P134Check -Name 'negative-strict-bool-journal-exit-confirmed-rejected' -Ok ($probe.exitCode -eq 1 -and $strictJournalReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $strictJournalReasonOk)

    # 12d. premise volumeRoot reconciliation negatives (P134 fix round 5, MEDIUM).
    $fixtureDriveRoot = ([System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath($positiveRoot))).ToUpperInvariant()
    $otherDriveRoot = ''
    foreach ($drive in [System.IO.DriveInfo]::GetDrives()) {
        try {
            if ($drive.DriveType -eq [System.IO.DriveType]::Fixed) {
                $candidateDrive = $drive.Name.ToUpperInvariant()
                if ($candidateDrive -ne $fixtureDriveRoot) { $otherDriveRoot = $candidateDrive; break }
            }
        } catch {
        }
    }
    if ([string]::IsNullOrEmpty($otherDriveRoot)) {
        if ($fixtureDriveRoot -ne 'Z:\') { $otherDriveRoot = 'Z:\' } else { $otherDriveRoot = 'Y:\' }
    }

    $volumeMismatchRoot = New-P134NegativeCopy -Name 'volume-root-mismatch'
    $volumeMismatchPremisePath = Join-Path $volumeMismatchRoot 'premise.json'
    $volumeMismatchPremise = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($volumeMismatchPremisePath, [Text.Encoding]::UTF8))
    $volumeMismatchPremise.volumeRoot = $otherDriveRoot
    Write-P134Json -Path $volumeMismatchPremisePath -Object $volumeMismatchPremise
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $volumeMismatchRoot
    $volumeMismatchReasonOk = ($probe.stdout -match 'volumeRoot')
    Assert-P134Check -Name 'negative-premise-volume-root-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $volumeMismatchReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $volumeMismatchReasonOk)

    $markerDriveRoot = New-P134NegativeCopy -Name 'marker-drive-mismatch'
    $markerDriveRound = Find-P134FixtureRoundId -Root $markerDriveRoot -Class 'R' -Stage 'slot-created'
    $markerDriveRoundDir = Join-Path (Join-Path $markerDriveRoot 'rounds') $markerDriveRound
    $markerDriveRoundPath = Join-Path $markerDriveRoundDir 'round.json'
    $markerDriveMarkerPath = Join-Path $markerDriveRoundDir 'marker.json'
    $markerDriveRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($markerDriveRoundPath, [Text.Encoding]::UTF8))
    $markerDriveMarkerDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($markerDriveMarkerPath, [Text.Encoding]::UTF8))
    $markerOldPath = [string]$markerDriveMarkerDoc.path
    $markerOldRoot = [System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath($markerOldPath))
    $markerDriveMarkerDoc.path = $otherDriveRoot + $markerOldPath.Substring($markerOldRoot.Length)
    $markerDriveMarkerText = ($markerDriveMarkerDoc | ConvertTo-Json -Compress -Depth 5) + "`n"
    $markerDriveMarkerBytes = [Text.Encoding]::UTF8.GetBytes($markerDriveMarkerText)
    [IO.File]::WriteAllBytes($markerDriveMarkerPath, $markerDriveMarkerBytes)
    $markerDriveDigest = Get-P134Sha256Hex -Bytes $markerDriveMarkerBytes
    $markerDriveRoundDoc.markerDigest = $markerDriveDigest
    Write-P134Json -Path $markerDriveRoundPath -Object $markerDriveRoundDoc
    $markerDriveCutPath = Join-Path $markerDriveRoot 'matrix\cut.json'
    $markerDriveCutDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($markerDriveCutPath, [Text.Encoding]::UTF8))
    foreach ($markerDriveCutEntry in @($markerDriveCutDoc.entries)) {
        if ([string]$markerDriveCutEntry.roundId -eq $markerDriveRound) {
            $markerDriveCutEntry.markerDigest = $markerDriveDigest
        }
    }
    Write-P134Json -Path $markerDriveCutPath -Object $markerDriveCutDoc
    Update-P134FixtureJournal -Root $markerDriveRoot
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $markerDriveRoot
    $markerDriveReasonOk = ($probe.stdout -match 'marker path root \S+ disagrees with premise volumeRoot')
    Assert-P134Check -Name 'negative-marker-path-drive-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $markerDriveReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $markerDriveReasonOk)

    # 12e. required document null / missing field negatives (P134 fix round 6,
    # HIGH): JSON null in any required matrix document or premise, a null
    # round.json or marker.json, and a missing required field must all record a
    # failure and exit 1 instead of silently skipping reconciliation.
    foreach ($nullCase in @(
            @{ name = 'cut'; relative = 'matrix\cut.json'; label = 'matrix/cut.json' },
            @{ name = 'verdict'; relative = 'matrix\verdict.json'; label = 'matrix/verdict.json' },
            @{ name = 'plan'; relative = 'matrix\plan.json'; label = 'matrix/plan.json' },
            @{ name = 'reconcile'; relative = 'matrix\reconcile.json'; label = 'matrix/reconcile.json' },
            @{ name = 'premise'; relative = 'premise.json'; label = 'premise.json' })) {
        $nullRoot = New-P134NegativeCopy -Name ('null-doc-' + $nullCase.name)
        Write-P134Text -Path (Join-Path $nullRoot $nullCase.relative) -Text ("null`n")
        $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $nullRoot
        $nullReasonOk = ($probe.stdout -match [regex]::Escape([string]$nullCase.label + ' content is null'))
        Assert-P134Check -Name ('negative-null-' + $nullCase.name + '-rejected') -Ok ($probe.exitCode -eq 1 -and $nullReasonOk) `
            -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $nullReasonOk + ' stderr=' + $probe.stderr)
    }

    $nullRoundRoot = New-P134NegativeCopy -Name 'null-round-doc'
    $nullRoundId = Find-P134FixtureRoundId -Root $nullRoundRoot -Class 'R' -Stage 'slot-created'
    Write-P134Text -Path (Join-Path (Join-Path (Join-Path $nullRoundRoot 'rounds') $nullRoundId) 'round.json') -Text ("null`n")
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $nullRoundRoot
    $nullRoundReasonOk = ($probe.stdout -match 'content is null')
    Assert-P134Check -Name 'negative-null-round-doc-rejected' -Ok ($probe.exitCode -eq 1 -and $nullRoundReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $nullRoundReasonOk + ' stderr=' + $probe.stderr)

    $nullMarkerRoot = New-P134NegativeCopy -Name 'null-marker-doc'
    $nullMarkerRound = Find-P134FixtureRoundId -Root $nullMarkerRoot -Class 'R' -Stage 'slot-created'
    Write-P134Text -Path (Join-Path (Join-Path (Join-Path $nullMarkerRoot 'rounds') $nullMarkerRound) 'marker.json') -Text ("null`n")
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $nullMarkerRoot
    $nullMarkerReasonOk = ($probe.stdout -match 'marker content is null')
    Assert-P134Check -Name 'negative-null-marker-doc-rejected' -Ok ($probe.exitCode -eq 1 -and $nullMarkerReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $nullMarkerReasonOk + ' stderr=' + $probe.stderr)

    $missingFieldRoot = New-P134NegativeCopy -Name 'missing-plan-field'
    $missingFieldPath = Join-Path $missingFieldRoot 'matrix\plan.json'
    $missingFieldDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($missingFieldPath, [Text.Encoding]::UTF8))
    $missingFieldDoc.PSObject.Properties.Remove('roundsPerCell')
    Write-P134Json -Path $missingFieldPath -Object $missingFieldDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $missingFieldRoot
    $missingFieldReasonOk = ($probe.stdout -match 'matrix/plan\.json is missing integer roundsPerCell')
    Assert-P134Check -Name 'negative-missing-plan-field-rejected' -Ok ($probe.exitCode -eq 1 -and $missingFieldReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $missingFieldReasonOk + ' stderr=' + $probe.stderr)

    $missingVerifierRoot = New-P134NegativeCopy -Name 'missing-verifier-output-dir'
    Remove-Item -LiteralPath (Join-Path $missingVerifierRoot 'verifier') -Recurse -Force
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $missingVerifierRoot
    $missingVerifierReasonOk = ($probe.stdout -match 'verifier directory missing')
    Assert-P134Check -Name 'negative-missing-verifier-output-dir-rejected' -Ok ($probe.exitCode -eq 1 -and $missingVerifierReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $missingVerifierReasonOk + ' stderr=' + $probe.stderr)

    $emptyVerifierRoot = New-P134NegativeCopy -Name 'verifier-replaced-by-unrelated-file'
    Remove-Item -LiteralPath (Join-Path (Join-Path $emptyVerifierRoot 'verifier') 'invoke-matrix.stdout.txt') -Force
    Write-P134Text -Path (Join-Path (Join-Path $emptyVerifierRoot 'verifier') 'unrelated.txt') -Text 'unrelated'
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $emptyVerifierRoot
    $emptyVerifierReasonOk = ($probe.stdout -match 'verifier raw output missing: invoke-matrix\.stdout\.txt')
    Assert-P134Check -Name 'negative-verifier-unrelated-replacement-rejected' -Ok ($probe.exitCode -eq 1 -and $emptyVerifierReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $emptyVerifierReasonOk + ' stderr=' + $probe.stderr)

    $badExitVerifierRoot = New-P134NegativeCopy -Name 'verifier-exit-record-tampered'
    Write-P134Text -Path (Join-Path (Join-Path $badExitVerifierRoot 'verifier') 'invoke-matrix.exit.txt') -Text "exitCode=1 rounds=5 out=fixture`n"
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $badExitVerifierRoot
    $badExitReasonOk = ($probe.stdout -match 'invoke-matrix\.exit\.txt must start with exitCode=0')
    Assert-P134Check -Name 'negative-verifier-exit-record-tampered-rejected' -Ok ($probe.exitCode -eq 1 -and $badExitReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $badExitReasonOk + ' stderr=' + $probe.stderr)

    $nullEntriesRoot = New-P134NegativeCopy -Name 'null-reconcile-rounds'
    $nullEntriesPath = Join-Path $nullEntriesRoot 'matrix\reconcile.json'
    $nullEntriesDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($nullEntriesPath, [Text.Encoding]::UTF8))
    $nullEntriesDoc.rounds = $null
    Write-P134Json -Path $nullEntriesPath -Object $nullEntriesDoc
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $nullEntriesRoot
    $nullEntriesReasonOk = ($probe.stdout -match 'reconcile\.json.*(must be a JSON array, got null|cannot be skipped)')
    Assert-P134Check -Name 'negative-null-reconcile-rounds-rejected' -Ok ($probe.exitCode -eq 1 -and $nullEntriesReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $nullEntriesReasonOk + ' stderr=' + $probe.stderr)

    # 12f. FILETIME integer-type negatives (P134 fix round 6, MEDIUM): a JSON
    # float or scientific-notation creationTime (even when integer-valued) must
    # be rejected with an integer-type failure so a FILETIME above 2^53 cannot
    # be rounded into a different value and compare false-green.
    foreach ($floatCase in @(
            @{ name = 'scientific'; literal = '1.344232541998352e+17' },
            @{ name = 'decimal-point'; literal = '134423254199835212.0' })) {
        $floatIdentityRoot = New-P134NegativeCopy -Name ('float-identity-' + $floatCase.name)
        $floatIdentityRound = Find-P134FixtureRoundId -Root $floatIdentityRoot -Class 'R' -Stage 'slot-header-synced'
        $floatIdentityPath = Join-Path (Join-Path (Join-Path $floatIdentityRoot 'rounds') $floatIdentityRound) 'round.json'
        $floatIdentityText = [IO.File]::ReadAllText($floatIdentityPath, [Text.Encoding]::UTF8)
        $floatIdentityChanged = [regex]::Replace($floatIdentityText, '("creationTime"\s*:\s*)[0-9]+', '${1}' + [string]$floatCase.literal)
        if ($floatIdentityChanged -eq $floatIdentityText) { throw 'float identity tamper fixture did not change bytes' }
        Write-P134Text -Path $floatIdentityPath -Text $floatIdentityChanged
        $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $floatIdentityRoot
        $floatIdentityReasonOk = ($probe.stdout -match 'identity creationTime must be a JSON integer, got (Double|Decimal)')
        Assert-P134Check -Name ('negative-float-identity-' + $floatCase.name + '-rejected') -Ok ($probe.exitCode -eq 1 -and $floatIdentityReasonOk) `
            -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $floatIdentityReasonOk + ' stderr=' + $probe.stderr)
    }

    # 12f-bis. out-of-int32 integer field negative (P134 fix round 7, LOW): a
    # wide integer must produce a structured out-of-range failure instead of an
    # unhandled cast exception at the [int] call site.
    $wideIntRoot = New-P134NegativeCopy -Name 'wide-int-rounds-per-cell'
    $wideIntPath = Join-Path $wideIntRoot 'premise.json'
    $wideIntText = [IO.File]::ReadAllText($wideIntPath, [Text.Encoding]::UTF8)
    $wideIntChanged = [regex]::Replace($wideIntText, '("roundsPerCell"\s*:\s*)[0-9]+', '${1}2147483648')
    if ($wideIntChanged -eq $wideIntText) { throw 'wide int tamper fixture did not change bytes' }
    Write-P134Text -Path $wideIntPath -Text $wideIntChanged
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $wideIntRoot
    $wideIntReasonOk = ($probe.stdout -match 'premise roundsPerCell is out of range: 2147483648')
    $wideIntStructuredOk = ($probe.stderr -notmatch 'Cannot convert value|OverflowException')
    Assert-P134Check -Name 'negative-wide-int-structured-failure' -Ok ($probe.exitCode -eq 1 -and $wideIntReasonOk -and $wideIntStructuredOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $wideIntReasonOk + ' structured-ok=' + $wideIntStructuredOk + ' stderr=' + $probe.stderr)

    # 12g. drive-relative marker path negative (P134 fix round 6, MEDIUM):
    # C:relative passes IsPathRooted and resolves against the per-drive cwd.
    # Rewrite the marker path to the drive-relative form that resolves to the
    # same expected target slot when the verifier runs with the fixture root as
    # its working directory; the strict absolute-path check must reject it.
    $driveRelativeRoot = New-P134NegativeCopy -Name 'drive-relative-marker-path'
    $driveRelativeRound = Find-P134FixtureRoundId -Root $driveRelativeRoot -Class 'R' -Stage 'slot-header-written'
    $driveRelativeRoundDir = Join-Path (Join-Path $driveRelativeRoot 'rounds') $driveRelativeRound
    $driveRelativeRoundPath = Join-Path $driveRelativeRoundDir 'round.json'
    $driveRelativeMarkerPath = Join-Path $driveRelativeRoundDir 'marker.json'
    $driveRelativeRoundDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($driveRelativeRoundPath, [Text.Encoding]::UTF8))
    $driveRelativeMarkerDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($driveRelativeMarkerPath, [Text.Encoding]::UTF8))
    $driveRelativeFixtureFull = [IO.Path]::GetFullPath($driveRelativeRoot)
    $driveRelativePrefix = $driveRelativeFixtureFull.Substring(0, 2)
    $driveRelativeTargetSlot = ([string]$driveRelativeRoundDoc.targetSlot).Replace('/', '\')
    $driveRelativeMarkerDoc.path = $driveRelativePrefix + 'rounds\' + $driveRelativeRound + '\root\' + $driveRelativeTargetSlot
    $driveRelativeMarkerText = ($driveRelativeMarkerDoc | ConvertTo-Json -Compress -Depth 5) + "`n"
    $driveRelativeMarkerBytes = [Text.Encoding]::UTF8.GetBytes($driveRelativeMarkerText)
    [IO.File]::WriteAllBytes($driveRelativeMarkerPath, $driveRelativeMarkerBytes)
    $driveRelativeMarkerDigest = Get-P134Sha256Hex -Bytes $driveRelativeMarkerBytes
    $driveRelativeRoundDoc.markerDigest = $driveRelativeMarkerDigest
    Write-P134Json -Path $driveRelativeRoundPath -Object $driveRelativeRoundDoc
    $driveRelativeCutPath = Join-Path $driveRelativeRoot 'matrix\cut.json'
    $driveRelativeCutDoc = ConvertFrom-P134Json -Text ([IO.File]::ReadAllText($driveRelativeCutPath, [Text.Encoding]::UTF8))
    foreach ($driveRelativeCutEntry in @($driveRelativeCutDoc.entries)) {
        if ([string]$driveRelativeCutEntry.roundId -eq $driveRelativeRound) {
            $driveRelativeCutEntry.markerDigest = $driveRelativeMarkerDigest
        }
    }
    Write-P134Json -Path $driveRelativeCutPath -Object $driveRelativeCutDoc
    Update-P134FixtureJournal -Root $driveRelativeRoot
    $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $driveRelativeRoot -WorkingDirectory $driveRelativeRoot
    $driveRelativeReasonOk = ($probe.stdout -match 'marker path is not absolute')
    Assert-P134Check -Name 'negative-drive-relative-marker-path-rejected' -Ok ($probe.exitCode -eq 1 -and $driveRelativeReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $driveRelativeReasonOk + ' path=' + [string]$driveRelativeMarkerDoc.path)

    # 13. output directory protections (P134 fix round 4, Critical). Every
    # unsafe target must exit 1 before any deletion or matrix launch.
    $repoRoot = [System.IO.Path]::GetFullPath((Join-Path $RigDir '..\..'))
    $matrixScript = Join-Path $RigDir 'Invoke-P134Matrix.ps1'
    $archiveScript = Join-Path $RigDir 'New-P134Evidence.ps1'
    $nonEmptyDir = Join-Path $work 'nonempty-dir'
    [void](New-Item -ItemType Directory -Path $nonEmptyDir -Force)
    Write-P134Text -Path (Join-Path $nonEmptyDir 'keep.txt') -Text 'keep'
    $junctionRoot = Join-Path $work 'junction-root'
    $junctionTarget = Join-Path $work 'junction-target'
    $junctionLink = Join-Path $junctionRoot 'link'
    [void](New-Item -ItemType Directory -Path $junctionRoot -Force)
    [void](New-Item -ItemType Directory -Path $junctionTarget -Force)
    [void](New-Item -ItemType Junction -Path $junctionLink -Target $junctionTarget)
    $createdJunctions.Add($junctionLink)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $repoRoot + '"')
    Assert-P134Check -Name 'negative-matrix-out-repo-root-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $repoAncestor = Split-Path -Parent $repoRoot
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $repoAncestor + '"')
    Assert-P134Check -Name 'negative-matrix-out-repo-ancestor-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $RigDir + '"')
    Assert-P134Check -Name 'negative-matrix-out-rig-dir-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $nonEmptyDir + '"')
    Assert-P134Check -Name 'negative-matrix-out-nonempty-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $junctionLink + '"')
    Assert-P134Check -Name 'negative-matrix-out-reparse-point-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $positiveRoot + '"')
    Assert-P134Check -Name 'negative-archive-equal-root-out-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $containedOut = Join-Path $positiveRoot 'nested-out'
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $containedOut + '"')
    $containedOutUntouched = -not (Test-Path -LiteralPath $containedOut)
    Assert-P134Check -Name 'negative-archive-out-inside-root-rejected' -Ok ($probe.exitCode -eq 1 -and $containedOutUntouched) `
        -Detail ('exit=' + $probe.exitCode + ' untouched=' + $containedOutUntouched + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $work + '"')
    Assert-P134Check -Name 'negative-archive-root-inside-out-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $aliasOut = Get-P134AliasPath -Path $positiveRoot
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $aliasOut + '"')
    Assert-P134Check -Name 'negative-archive-alias-out-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' alias=' + $aliasOut + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $junctionLink + '"')
    Assert-P134Check -Name 'negative-archive-reparse-point-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $nonEmptyDir + '"')
    $nonEmptyKept = Test-Path -LiteralPath (Join-Path $nonEmptyDir 'keep.txt')
    Assert-P134Check -Name 'negative-archive-nonempty-target-rejected' -Ok ($probe.exitCode -eq 1 -and $nonEmptyKept) `
        -Detail ('exit=' + $probe.exitCode + ' kept=' + $nonEmptyKept + ' stderr=' + $probe.stderr)

    $sourceJournalPath = Join-Path $positiveRoot 'journal.jsonl'
    $sourceJournalBefore = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $archiveOut = Join-Path $work 'archive-out'
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $archiveOut + '"')
    $sourceJournalAfter = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $archivePositiveOk = ($probe.exitCode -eq 0 -and
        $probe.stdout -match 'NEW-P134-EVIDENCE' -and
        $sourceJournalAfter -eq $sourceJournalBefore -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'premise.json')) -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'rounds\r001\round.json')) -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'journal.jsonl')))
    Assert-P134Check -Name 'archive-positive-copy-ok' -Ok $archivePositiveOk `
        -Detail ('exit=' + $probe.exitCode + ' source-intact=' + ($sourceJournalAfter -eq $sourceJournalBefore) + ' stderr=' + $probe.stderr)

    # 14. identity-based path overlap and pre-existing target protection (P134
    # fix round 5 + fix round 7). Junctions, short-name aliases, pre-existing
    # recognized P134 evidence targets and arbitrary existing targets must be
    # refused with exit 1 and leave source/target untouched. The former replace
    # mode and its handle-bound rename/rollback/delete surface are removed.
    $nonEmptyKeepPath = Join-Path $nonEmptyDir 'keep.txt'
    $nonEmptyKeepHash = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($nonEmptyKeepPath))
    $nonEmptyEntriesBefore = @(Get-ChildItem -LiteralPath $nonEmptyDir -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $emptyExistingDir = Join-Path $work 'empty-existing-target'
    [void](New-Item -ItemType Directory -Path $emptyExistingDir -Force)
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $emptyExistingDir + '"')
    $emptyExistingOk = (Test-Path -LiteralPath $emptyExistingDir) -and (@(Get-ChildItem -LiteralPath $emptyExistingDir -Force).Count -eq 0)
    Assert-P134Check -Name 'negative-archive-existing-empty-target-rejected' -Ok ($probe.exitCode -eq 1 -and $emptyExistingOk) `
        -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $emptyExistingOk + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $nonEmptyDir + '"')
    $nonEmptyAfterHash = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($nonEmptyKeepPath))
    $nonEmptyEntriesAfter = @(Get-ChildItem -LiteralPath $nonEmptyDir -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $nonEmptyUnchanged = ($nonEmptyAfterHash -eq $nonEmptyKeepHash) -and ($nonEmptyEntriesAfter -eq $nonEmptyEntriesBefore)
    Assert-P134Check -Name 'negative-archive-preexisting-target-unmodified' -Ok ($probe.exitCode -eq 1 -and $nonEmptyUnchanged) `
        -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $nonEmptyUnchanged + ' stderr=' + $probe.stderr)

    $sourceJournalBaseline = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $sourceJunction = Join-Path $work 'source-junction'
    [void](New-Item -ItemType Junction -Path $sourceJunction -Target $positiveRoot)
    $createdJunctions.Add($sourceJunction)
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $sourceJunction + '"')
    $sourceAfterJunction = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $junctionStillThere = (Test-Path -LiteralPath $sourceJunction) -and (Test-Path -LiteralPath (Join-Path $sourceJunction 'premise.json'))
    Assert-P134Check -Name 'negative-archive-junction-to-source-out-rejected' -Ok ($probe.exitCode -eq 1 -and ($sourceAfterJunction -eq $sourceJournalBaseline) -and $junctionStillThere) `
        -Detail ('exit=' + $probe.exitCode + ' source-intact=' + ($sourceAfterJunction -eq $sourceJournalBaseline) + ' junction-intact=' + $junctionStillThere + ' stderr=' + $probe.stderr)

    $junctionHolder = Join-Path $env:TEMP ('p134-rig-junction-holder-' + [guid]::NewGuid().ToString('N'))
    [void](New-Item -ItemType Directory -Path $junctionHolder -Force)
    $extraCleanupDirs.Add($junctionHolder)
    $ancestorJunction = Join-Path $junctionHolder 'ancestor-link'
    [void](New-Item -ItemType Junction -Path $ancestorJunction -Target $work)
    $createdJunctions.Add($ancestorJunction)
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $ancestorJunction + '"')
    $sourceAfterAncestorJunction = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    Assert-P134Check -Name 'negative-archive-junction-to-ancestor-out-rejected' -Ok ($probe.exitCode -eq 1 -and ($sourceAfterAncestorJunction -eq $sourceJournalBaseline)) `
        -Detail ('exit=' + $probe.exitCode + ' source-intact=' + ($sourceAfterAncestorJunction -eq $sourceJournalBaseline) + ' stderr=' + $probe.stderr)

    $workAlias = Get-P134AliasPath -Path $work
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $workAlias + '"')
    $sourceAfterAncestorAlias = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    Assert-P134Check -Name 'negative-archive-alias-ancestor-out-rejected' -Ok ($probe.exitCode -eq 1 -and ($sourceAfterAncestorAlias -eq $sourceJournalBaseline)) `
        -Detail ('exit=' + $probe.exitCode + ' source-intact=' + ($sourceAfterAncestorAlias -eq $sourceJournalBaseline) + ' alias=' + $workAlias + ' stderr=' + $probe.stderr)

        # P134 fix round 7: the replace mode and its handle-bound rename/rollback
    # surface are removed. A pre-existing target is always rejected with exit 1
    # and byte-identical content, and the removed -Replace parameter is rejected
    # by parameter binding instead of executing any operation.
    $recognizedRoot = Join-Path $work 'P134-S2-DURABILITY-EVIDENCE-PRODUCTION'
    $recognizedOut = Join-Path $recognizedRoot '05-evidence'
    [void](New-Item -ItemType Directory -Path $recognizedOut -Force)
    $recognizedKeepPath = Join-Path $recognizedOut 'old.txt'
    Write-P134Text -Path $recognizedKeepPath -Text 'old-evidence'
    $recognizedKeepHash = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($recognizedKeepPath))
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $recognizedOut + '"')
    $recognizedEntriesAfter = @(Get-ChildItem -LiteralPath $recognizedOut -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $recognizedOk = ($probe.exitCode -eq 1) -and ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($recognizedKeepPath))) -eq $recognizedKeepHash) -and ($recognizedEntriesAfter -eq 'old.txt') -and ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))) -eq $sourceJournalBaseline) -and (-not (Test-Path -LiteralPath (Join-Path $recognizedOut 'premise.json')))
    Assert-P134Check -Name 'negative-archive-recognized-p134-preexisting-rejected' -Ok $recognizedOk -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $recognizedOk + ' stderr=' + $probe.stderr)

    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $recognizedOut + '" -Replace')
    $recognizedAfterReplaceParam = @(Get-ChildItem -LiteralPath $recognizedOut -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $replaceParamRejectedOk = ($probe.exitCode -eq 1) -and ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($recognizedKeepPath))) -eq $recognizedKeepHash) -and ($recognizedAfterReplaceParam -eq 'old.txt') -and ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))) -eq $sourceJournalBaseline)
    Assert-P134Check -Name 'negative-archive-replace-parameter-removed-rejected' -Ok $replaceParamRejectedOk -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $replaceParamRejectedOk + ' stderr=' + $probe.stderr)

    $reviewsRoot = Join-Path $work 'P134-S2-DURABILITY-EVIDENCE-PRODUCTION\04-reviews'
    [void](New-Item -ItemType Directory -Path $reviewsRoot -Force)
    $reviewsKeepPath = Join-Path $reviewsRoot 'keep.txt'
    Write-P134Text -Path $reviewsKeepPath -Text 'review-keep'
    $reviewsKeepHash = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($reviewsKeepPath))
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $reviewsRoot + '"')
    $reviewsEntriesAfter = @(Get-ChildItem -LiteralPath $reviewsRoot -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $reviewsSourceAfter = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $reviewsOk = ($reviewsKeepHash -eq (Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($reviewsKeepPath)))) -and ($reviewsEntriesAfter -eq 'keep.txt') -and ($reviewsSourceAfter -eq $sourceJournalBaseline)
    Assert-P134Check -Name 'negative-archive-04-reviews-preexisting-rejected' -Ok ($probe.exitCode -eq 1 -and $reviewsOk) -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $reviewsOk + ' stderr=' + $probe.stderr)

    $unrelatedDir = Join-Path $work 'unrelated-preexisting-target'
    [void](New-Item -ItemType Directory -Path $unrelatedDir -Force)
    Write-P134Text -Path (Join-Path $unrelatedDir 'canary.txt') -Text 'unrelated-canary'
    $unrelatedHashBefore = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes((Join-Path $unrelatedDir 'canary.txt')))
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $unrelatedDir + '"')
    $unrelatedHashAfter = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes((Join-Path $unrelatedDir 'canary.txt')))
    $unrelatedEntriesAfter = @(Get-ChildItem -LiteralPath $unrelatedDir -Force | Sort-Object Name | ForEach-Object { $_.Name }) -join '|'
    $unrelatedSourceAfter = Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $unrelatedOk = ($unrelatedHashAfter -eq $unrelatedHashBefore) -and ($unrelatedEntriesAfter -eq 'canary.txt') -and ($unrelatedSourceAfter -eq $sourceJournalBaseline)
    Assert-P134Check -Name 'negative-archive-unrelated-preexisting-target-rejected' -Ok ($probe.exitCode -eq 1 -and $unrelatedOk) -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $unrelatedOk + ' stderr=' + $probe.stderr)

    # 15. removed-switch argument guard and verifier raw-output read robustness
    # (P134 fix round 8). A removed switch on a FRESH -Out must be rejected by
    # the New-P134Evidence argument guard before any path resolution or
    # filesystem change (exit 1, target never created, source unchanged). A
    # verifier raw-output file held open exclusively must produce a structured
    # failure instead of an unhandled exception.
    $freshReplaceOut = Join-Path $work 'fresh-out-with-replace-switch'
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $freshReplaceOut + '" -Replace')
    $freshReplaceGuardHit = ($probe.stderr -match 'unexpected arguments or switch parameters are not accepted')
    $freshReplaceSourceIntact = ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))) -eq $sourceJournalBaseline)
    $freshReplaceRejected = ($probe.exitCode -eq 1) -and (-not (Test-Path -LiteralPath $freshReplaceOut)) -and $freshReplaceSourceIntact -and $freshReplaceGuardHit
    Assert-P134Check -Name 'negative-archive-replace-switch-fresh-target-rejected' -Ok $freshReplaceRejected -Detail ('exit=' + $probe.exitCode + ' not-created=' + (-not (Test-Path -LiteralPath $freshReplaceOut)) + ' source-intact=' + $freshReplaceSourceIntact + ' guard-msg=' + $freshReplaceGuardHit + ' stderr=' + $probe.stderr)

    $freshUnknownSwitchOut = Join-Path $work 'fresh-out-with-unknown-switch'
    $probe = Invoke-P134ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $freshUnknownSwitchOut + '" -BogusSwitch')
    $freshUnknownSwitchGuardHit = ($probe.stderr -match 'unexpected arguments or switch parameters are not accepted')
    $freshUnknownSwitchSourceIntact = ((Get-P134Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))) -eq $sourceJournalBaseline)
    $freshUnknownSwitchRejected = ($probe.exitCode -eq 1) -and (-not (Test-Path -LiteralPath $freshUnknownSwitchOut)) -and $freshUnknownSwitchSourceIntact -and $freshUnknownSwitchGuardHit
    Assert-P134Check -Name 'negative-archive-unknown-switch-fresh-target-rejected' -Ok $freshUnknownSwitchRejected -Detail ('exit=' + $probe.exitCode + ' not-created=' + (-not (Test-Path -LiteralPath $freshUnknownSwitchOut)) + ' source-intact=' + $freshUnknownSwitchSourceIntact + ' guard-msg=' + $freshUnknownSwitchGuardHit + ' stderr=' + $probe.stderr)

    $lockedFixtureRoot = Join-Path $work 'fixture-locked-raw-outputs'
    New-P134Fixture -Root $lockedFixtureRoot -Rounds 5
    $lockedStdoutStream = [System.IO.File]::Open((Join-Path $lockedFixtureRoot 'verifier\invoke-matrix.stdout.txt'), [System.IO.FileMode]::Open, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::None)
    try {
        $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $lockedFixtureRoot
    } finally {
        $lockedStdoutStream.Dispose()
    }
    $lockedStdoutStructured = ($probe.exitCode -eq 1) -and ($probe.stdout -match 'verifier raw output invoke-matrix\.stdout\.txt could not be read') -and ($probe.stdout -match 'GET-P134-VERDICT: FAIL')
    Assert-P134Check -Name 'negative-verifier-locked-stdout-structured-failure' -Ok $lockedStdoutStructured -Detail ('exit=' + $probe.exitCode + ' structured=' + $lockedStdoutStructured + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 300))))

    $lockedExitStream = [System.IO.File]::Open((Join-Path $lockedFixtureRoot 'verifier\invoke-matrix.exit.txt'), [System.IO.FileMode]::Open, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::None)
    try {
        $probe = Invoke-P134VerifierProbe -Shell $primaryShell -Root $lockedFixtureRoot
    } finally {
        $lockedExitStream.Dispose()
    }
    $lockedExitStructured = ($probe.exitCode -eq 1) -and ($probe.stdout -match 'verifier raw output invoke-matrix\.exit\.txt could not be read') -and ($probe.stdout -match 'GET-P134-VERDICT: FAIL')
    Assert-P134Check -Name 'negative-verifier-locked-exit-structured-failure' -Ok $lockedExitStructured -Detail ('exit=' + $probe.exitCode + ' structured=' + $lockedExitStructured + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 300))))

    # M2 coverage: a staging directory left under the recognized target's parent
    # (not at the top level) must be caught by the recursive leftover scan, then
    # removed so the final archive assertion stays clean.
    $nestedStaging = Join-Path $recognizedRoot '.05-evidence.p134-staging-fixture'
    [void](New-Item -ItemType Directory -Path $nestedStaging -Force)
    $nestedScan = @(Get-P134RecursiveItems -Path $work | Where-Object { $_.Name -match '\.p134-(backup|staging)-' })
    $nestedDetected = (@($nestedScan | Where-Object { $_.FullName -eq ([System.IO.Path]::GetFullPath($nestedStaging)) }).Count -eq 1)
    Assert-P134Check -Name 'archive-leftover-scan-recursive-detects-nested-staging' -Ok $nestedDetected -Detail ('detected=' + $nestedDetected + ' scan-count=' + $nestedScan.Count)
    Remove-Item -LiteralPath $nestedStaging -Recurse -Force -ErrorAction SilentlyContinue

    $workLeftovers = @(Get-P134RecursiveItems -Path $work | Where-Object { $_.Name -match '\.p134-(backup|staging)-' })
    Assert-P134Check -Name 'archive-rejected-leaves-no-staging-or-backup' -Ok ($workLeftovers.Count -eq 0) -Detail ('work-leftovers=' + $workLeftovers.Count)
} finally {
    foreach ($createdJunction in $createdJunctions) {
        if ((-not [string]::IsNullOrEmpty($createdJunction)) -and (Test-Path -LiteralPath $createdJunction)) {
            & cmd.exe /c ('rmdir "' + $createdJunction + '"') | Out-Null
        }
    }
    if (Test-Path -LiteralPath $work) {
        Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
    }
    foreach ($cleanupDir in $extraCleanupDirs) {
        if ((-not [string]::IsNullOrEmpty($cleanupDir)) -and (Test-Path -LiteralPath $cleanupDir)) {
            Remove-Item -LiteralPath $cleanupDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
}

Write-Output ('checks=' + $script:Checks + ' failures=' + $script:Failures)
if ($script:Failures -gt 0) { exit 1 }
exit 0
