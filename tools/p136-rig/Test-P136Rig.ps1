# Test-P136Rig.ps1 - hermetic self-test for the P136 launch/terminal durability rig.
#
# Builds a synthetic positive evidence fixture (10 cells x N=5 rounds, hash
# chained journal, plan/cut/reconcile/verdict), runs Get-P136Verdict.ps1 and
# requires exit 0 with verdict=unresolved and decisionCellsMechanismOk=false.
# Then derives negative fixtures and requires exit 1 for each. Static checks
# verify that every rig script is UTF-8 with BOM + LF, parses and carries no
# inline $(if ...) subexpression. Archive checks verify the no-replace surface
# and the clean-target discipline of New-P136Evidence.ps1.
#
# Exit 0 when every check passes; exit 1 otherwise.
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$RigDir = ''
)

$ErrorActionPreference = 'Stop'

$script:P136JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P136JsonSupportsDateKind = $true
} catch {
    $script:P136JsonSupportsDateKind = $false
}

function ConvertFrom-P136Json {
    param([Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text)
    if ($script:P136JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

if ([string]::IsNullOrEmpty($RigDir)) { $RigDir = $PSScriptRoot }
$RigDir = [System.IO.Path]::GetFullPath($RigDir)

$script:P136Stages = @('temp-written', 'temp-synced', 'temp-closed', 'record-linked', 'parent-synced')
$script:P136StateAbsent = 'absent'
$script:P136StatePresent = 'present-complete'
$script:P136StateCorrupt = 'corrupt'
$script:P136MechanismReason = 'plain-link-not-contract-recognized-persistence-mechanism'
$script:Checks = 0
$script:Failures = 0

function Assert-P136Check {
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

function Write-P136Text {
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

function Write-P136Json {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)]$Object
    )
    $text = ($Object | ConvertTo-Json -Depth 20) + "`n"
    Write-P136Text -Path $Path -Text $text
}

function Get-P136Sha256Hex {
    param([Parameter(Mandatory = $true)][byte[]]$Bytes)
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try { $digest = $sha.ComputeHash($Bytes) } finally { $sha.Dispose() }
    return ([System.BitConverter]::ToString($digest)).Replace('-', '').ToLowerInvariant()
}

function Get-P136LineHash {
    param(
        [Parameter(Mandatory = $true)][string]$HashedText,
        [Parameter(Mandatory = $true)][string]$PrevHash
    )
    $prefixBytes = [System.Text.Encoding]::UTF8.GetBytes($PrevHash)
    $bodyBytes = [System.Text.Encoding]::UTF8.GetBytes($HashedText)
    $all = New-Object byte[] ($prefixBytes.Length + $bodyBytes.Length)
    [Array]::Copy($prefixBytes, 0, $all, 0, $prefixBytes.Length)
    [Array]::Copy($bodyBytes, 0, $all, $prefixBytes.Length, $bodyBytes.Length)
    return (Get-P136Sha256Hex -Bytes $all)
}

function Get-P136DomainHashHex {
    param(
        [Parameter(Mandatory = $true)][string]$Domain,
        [Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text
    )
    $domainBytes = [Text.Encoding]::UTF8.GetBytes($Domain)
    $textBytes = [Text.Encoding]::UTF8.GetBytes($Text)
    $all = New-Object byte[] ($domainBytes.Length + $textBytes.Length)
    [Array]::Copy($domainBytes, 0, $all, 0, $domainBytes.Length)
    [Array]::Copy($textBytes, 0, $all, $domainBytes.Length, $textBytes.Length)
    return (Get-P136Sha256Hex -Bytes $all)
}

function ConvertTo-P136CanonicalString {
    param([Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text)
    $builder = New-Object System.Text.StringBuilder
    [void]$builder.Append('"')
    foreach ($character in $Text.ToCharArray()) {
        $code = [int]$character
        if ($code -eq 0x22) { [void]$builder.Append('\"') }
        elseif ($code -eq 0x5C) { [void]$builder.Append('\\') }
        elseif ($code -eq 0x08) { [void]$builder.Append('\b') }
        elseif ($code -eq 0x09) { [void]$builder.Append('\t') }
        elseif ($code -eq 0x0A) { [void]$builder.Append('\n') }
        elseif ($code -eq 0x0C) { [void]$builder.Append('\f') }
        elseif ($code -eq 0x0D) { [void]$builder.Append('\r') }
        elseif ($code -lt 0x20) { [void]$builder.Append(('\u{0:x4}' -f $code)) }
        else { [void]$builder.Append($character) }
    }
    [void]$builder.Append('"')
    return $builder.ToString()
}

function ConvertTo-P136CanonicalJson {
    param($Value)
    if ($null -eq $Value) { return 'null' }
    if ($Value -is [bool]) {
        if ($Value) { return 'true' }
        return 'false'
    }
    if ($Value -is [string]) { return (ConvertTo-P136CanonicalString -Text $Value) }
    if ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [sbyte] -or $Value -is [uint16] -or $Value -is [uint32] -or $Value -is [uint64]) {
        return [System.Convert]::ToString($Value, [System.Globalization.CultureInfo]::InvariantCulture)
    }
    if ($Value -is [System.Collections.IDictionary]) {
        $keys = [string[]]@($Value.Keys | ForEach-Object { [string]$_ })
        [Array]::Sort($keys, [System.StringComparer]::Ordinal)
        $builder = New-Object System.Text.StringBuilder
        [void]$builder.Append('{')
        for ($i = 0; $i -lt $keys.Count; $i++) {
            if ($i -gt 0) { [void]$builder.Append(',') }
            [void]$builder.Append((ConvertTo-P136CanonicalString -Text $keys[$i]))
            [void]$builder.Append(':')
            [void]$builder.Append((ConvertTo-P136CanonicalJson -Value $Value[$keys[$i]]))
        }
        [void]$builder.Append('}')
        return $builder.ToString()
    }
    if ($Value -is [System.Collections.IEnumerable]) {
        $builder = New-Object System.Text.StringBuilder
        [void]$builder.Append('[')
        $first = $true
        foreach ($item in $Value) {
            if (-not $first) { [void]$builder.Append(',') }
            $first = $false
            [void]$builder.Append((ConvertTo-P136CanonicalJson -Value $item))
        }
        [void]$builder.Append(']')
        return $builder.ToString()
    }
    $names = New-Object System.Collections.Generic.List[string]
    $map = @{}
    foreach ($property in @($Value.PSObject.Properties)) {
        if ($property.MemberType -ne 'NoteProperty' -and $property.MemberType -ne 'Property') { continue }
        $names.Add([string]$property.Name)
        $map[[string]$property.Name] = $property.Value
    }
    $nameArray = $names.ToArray()
    [Array]::Sort($nameArray, [System.StringComparer]::Ordinal)
    $builder = New-Object System.Text.StringBuilder
    [void]$builder.Append('{')
    for ($i = 0; $i -lt $nameArray.Count; $i++) {
        if ($i -gt 0) { [void]$builder.Append(',') }
        [void]$builder.Append((ConvertTo-P136CanonicalString -Text $nameArray[$i]))
        [void]$builder.Append(':')
        [void]$builder.Append((ConvertTo-P136CanonicalJson -Value $map[$nameArray[$i]]))
    }
    [void]$builder.Append('}')
    return $builder.ToString()
}

function New-P136FixtureIdentity {
    param([Parameter(Mandatory = $true)][string]$Path)
    $digest = Get-P136Sha256Hex -Bytes ([Text.Encoding]::UTF8.GetBytes($Path))
    return [ordered]@{
        volumeSerial  = [int64]([Convert]::ToUInt32($digest.Substring(0, 8), 16))
        fileIndexHigh = [int64]([Convert]::ToUInt32($digest.Substring(8, 8), 16))
        fileIndexLow  = [int64]([Convert]::ToUInt32($digest.Substring(16, 8), 16))
        creationTime  = [int64](133500000000000000 + [Convert]::ToInt64($digest.Substring(24, 8), 16))
    }
}

function Get-P136FixtureFileDigest {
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
        sha256   = (Get-P136Sha256Hex -Bytes $bytes)
        identity = (New-P136FixtureIdentity -Path $Path)
    }
}

function Get-P136FixtureDirEntries {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return @() }
    $names = [string[]]@(Get-ChildItem -LiteralPath $Path -Force | ForEach-Object { [string]$_.Name })
    [Array]::Sort($names, [System.StringComparer]::Ordinal)
    return $names
}

function New-P136SlotBlob {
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

function Read-P136GoRecordFile {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { throw ('Go-built record file missing: ' + $Path) }
    $bytes = [IO.File]::ReadAllBytes($Path)
    return [ordered]@{ text = ([Text.Encoding]::UTF8.GetString($bytes)); bytes = $bytes; digest = (Get-P136Sha256Hex -Bytes $bytes) }
}

function New-P136InventoryEntry {
    param($Digest)
    $read = [ordered]@{
        exists   = [bool]$Digest.exists
        size     = [int64]$Digest.size
        sha256   = [string]$Digest.sha256
        identity = [ordered]@{
            volumeSerial  = [int64]$Digest.identity.volumeSerial
            fileIndexHigh = [int64]$Digest.identity.fileIndexHigh
            fileIndexLow  = [int64]$Digest.identity.fileIndexLow
            creationTime  = [int64]$Digest.identity.creationTime
        }
    }
    return [ordered]@{ reads = 2; converged = $true; readsLog = @($read, $read) }
}

function New-P136PrebuildSetText {
    param([Parameter(Mandatory = $true)][string]$RequestId, [Parameter(Mandatory = $true)][string]$RunId)
    $body = '{"count":1,"createdAt":"2026-12-22T00:00:00Z","kind":"agent-runner-replay-prebuild-set","requestIds":["' + $RequestId + '"],"runId":"' + $RunId + '","schemaVersion":"1"}'
    $recordHash = 'sha256:' + (Get-P136DomainHashHex -Domain "proofrail:agent-runner-replay-prebuild-set:1`n" -Text $body)
    $line = '{"count":1,"createdAt":"2026-12-22T00:00:00Z","kind":"agent-runner-replay-prebuild-set","recordHash":"' + $recordHash + '","requestIds":["' + $RequestId + '"],"runId":"' + $RunId + '","schemaVersion":"1"}'
    return ($line + "`n")
}

function Update-P136FixtureJournal {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Rewrites the synthetic fixture journal under the self-test scratch directory owned by the caller.')]
    param([Parameter(Mandatory = $true)][string]$Root)
    $roundsDir = Join-Path $Root 'rounds'
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsDir -Directory | Sort-Object Name)
    $lines = New-Object System.Collections.Generic.List[string]
    $prev = 'null'
    $marker = ',"recordHash":"'
    foreach ($dir in $roundDirs) {
        $round = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $dir.FullName 'round.json'), [Text.Encoding]::UTF8))
        $body = [ordered]@{
            schema           = 'p136-journal'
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
            recordState      = [string]$round.recordState
            reopenState      = [string]$round.reopenState
            result           = [string]$round.roundVerdict
            prevHash         = $null
        }
        if ($prev -ne 'null') { $body.prevHash = $prev }
        $hashedText = ($body | ConvertTo-Json -Compress -Depth 5)
        $hash = Get-P136LineHash -HashedText $hashedText -PrevHash $prev
        $line = $hashedText.Substring(0, $hashedText.Length - 1) + $marker + $hash + '"}'
        $lines.Add($line)
        $prev = $hash
    }
    Write-P136Text -Path (Join-Path $Root 'journal.jsonl') -Text ((($lines.ToArray()) -join "`n") + "`n")
}

function New-P136Fixture {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Builds a throwaway synthetic fixture under the self-test scratch directory owned by the caller.')]
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [int]$Rounds = 5,
        [Parameter(Mandatory = $true)][string]$RepoRoot
    )
    if (Test-Path -LiteralPath $Root) { Remove-Item -LiteralPath $Root -Recurse -Force }
    [void](New-Item -ItemType Directory -Path $Root -Force)
    $recordRoot = $Root + '-records'
    if (Test-Path -LiteralPath $recordRoot) { Remove-Item -LiteralPath $recordRoot -Recurse -Force }
    [void](New-Item -ItemType Directory -Path $recordRoot -Force)
    $runId = 'p136-round-run'

    # Build the positive record fixtures with the production constructors via
    # the read-only Go codec probe, so every fixture record is decodable by
    # the production decoders (07-r1 H4 positive fixtures).
    $buildItems = New-Object System.Collections.Generic.List[object]
    $buildIndex = 0
    $recordHashByFile = @{}
    $requestFileByRound = @{}
    $targetFileByRound = @{}
    $index = 0
    foreach ($class in @('L', 'T')) {
        foreach ($stage in $script:P136Stages) {
            for ($roundNumber = 1; $roundNumber -le $Rounds; $roundNumber++) {
                $index++
                $roundId = ('r{0:D3}' -f $index)
                $requestId = 'p136-' + $roundId
                $completionId = 'p136-c' + $roundId.Substring(1)
                $requestFile = Join-Path $recordRoot ('request.' + $requestId + '.jsonl')
                $buildItems.Add([ordered]@{ index = $buildIndex; kind = 'request'; file = $requestFile; requestId = $requestId; completionId = $completionId })
                $recordHashByFile[[string]$requestFile] = ''
                $requestFileByRound[$roundId] = $requestFile
                $buildIndex++
                $kind = 'receipt'
                if ($class -eq 'T') { $kind = 'intent' }
                $targetFile = Join-Path $recordRoot ($kind + '.' + $requestId + '.jsonl')
                $buildItems.Add([ordered]@{ index = $buildIndex; kind = $kind; file = $targetFile; requestId = $requestId; completionId = $completionId })
                $recordHashByFile[[string]$targetFile] = ''
                $targetFileByRound[$roundId] = $targetFile
                $buildIndex++
            }
        }
    }
    $buildProbe = Invoke-P136GoCodecBuild -Items $buildItems -RepoRoot $RepoRoot
    if (-not $buildProbe.ok) {
        throw ('codec build probe failed: ' + $buildProbe.error)
    }
    if ($buildProbe.results.Count -ne $buildItems.Count) {
        throw ('codec build probe returned ' + $buildProbe.results.Count + ' results, want ' + $buildItems.Count)
    }
    foreach ($buildResult in $buildProbe.results) {
        $item = $buildItems[[int]$buildResult.index]
        if (-not ([bool]$buildResult.ok)) {
            throw ('codec build failed for ' + $item.kind + ': ' + [string]$buildResult.error)
        }
        $recordHashByFile[[string]$item.file] = [string]$buildResult.recordHash
    }
    $firstRequestFile = $requestFileByRound['r001']
    $firstTargetFile = $targetFileByRound['r001']
    $requestBytes = [int]([IO.File]::ReadAllBytes($firstRequestFile)).Length
    $launchBytes = [int]([IO.File]::ReadAllBytes($firstTargetFile)).Length
    $terminalFile = $targetFileByRound[('r{0:D3}' -f (5 * $Rounds + 1))]
    $terminalBytes = [int]([IO.File]::ReadAllBytes($terminalFile)).Length
    $payloadBytes = $requestBytes
    if ($launchBytes -gt $payloadBytes) { $payloadBytes = $launchBytes }
    if ($terminalBytes -gt $payloadBytes) { $payloadBytes = $terminalBytes }

    $premiseText = 'Windows host; local NTFS volume; windows && c6slot build; plain no-replace link path for launch-intent and terminal-intent; process kill with page cache retained, NOT power loss; payload sizes measured per record class: request R = ' + $requestBytes + ' B; launch-intent L = ' + $launchBytes + ' B; terminal-intent T = ' + $terminalBytes + ' B (reported per class from the production-constructed fixtures); N=' + $Rounds + ' rounds per cell; 10 cells (L/T x 5 plain-link stages) = ' + (10 * $Rounds) + ' rounds; launch-identity and terminal-closure explicitly UNCOVERED; fixture'
    $mechanismNote = 'plain no-replace link path is not a persistence mechanism recognized by CONTRACTS.md; mechanism evidence is missing (decisionCellsMechanismOk=false), so the verdict is unresolved; record-linked visibility is an observation fact only and is not a durability grade'
    $claimScope = 'within premise P (fixture): no counterexample observed in the slice device allowed set; no contract-recognized persistence mechanism was exercised, so the verdict is honestly unresolved and record-linked visibility is not a durability grade'
    $fixtureRootFull = [System.IO.Path]::GetFullPath($Root)
    $fixtureVolumeRoot = [System.IO.Path]::GetPathRoot($fixtureRootFull).ToUpperInvariant()
    $premise = [ordered]@{
        schema                     = 'p136-premise'
        v                          = 1
        premiseId                  = 'P136-LT-WINDOWS-PROCESS-KILL'
        premiseText                = $premiseText
        host                       = 'fixture-host'
        os                         = 'windows'
        goos                       = 'windows'
        goarch                     = 'amd64'
        goVersion                  = 'go1.22-fixture'
        osVersion                  = 'fixture'
        volumeRoot                 = $fixtureVolumeRoot
        driveType                  = 'fixed'
        fileSystem                 = 'NTFS'
        buildTags                  = @('p136native', 'c6slot')
        mechanism                  = 'plain no-replace link path (writeReplayRecordNoReplace); Windows parent-directory durability step is a no-op; no contract-recognized persistence mechanism executed'
        mechanismNote              = $mechanismNote
        injectionMethod            = 'process-kill'
        injectionDetail            = 'fixture: TerminateProcess via os.Process.Kill; page cache retained; NOT power loss'
        recordClass                = 'launch-terminal'
        cells                      = 10
        roundsPerCell              = $Rounds
        rounds                     = (10 * $Rounds)
        singleHost                 = $true
        probes                     = 0
        requestPayloadBytes        = $requestBytes
        launchReceiptPayloadBytes  = $launchBytes
        terminalIntentPayloadBytes = $terminalBytes
        payloadBytes               = $payloadBytes
        uncoveredRecordKinds       = @('launch-identity', 'terminal-closure')
        boundary                   = 'fixture boundary: does not cover power loss, other platforms or filesystems; verdict unresolved'
    }
    Write-P136Json -Path (Join-Path $Root 'premise.json') -Object $premise

    $stageHitAt = '2026-12-22T00:00:01Z'
    $cutAtValue = '2026-12-22T00:00:02Z'
    $exitConfirmedAtValue = '2026-12-22T00:00:03Z'
    $roundCompletedAtValue = '2026-12-22T00:00:04Z'
    $planEntries = New-Object System.Collections.Generic.List[object]
    $cutEntries = New-Object System.Collections.Generic.List[object]
    $reconcileRounds = New-Object System.Collections.Generic.List[object]
    $stdoutLines = New-Object System.Collections.Generic.List[string]
    $index = 0
    foreach ($class in @('L', 'T')) {
        foreach ($stage in $script:P136Stages) {
            for ($roundNumber = 1; $roundNumber -le $Rounds; $roundNumber++) {
                $index++
                $roundId = ('r{0:D3}' -f $index)
                $requestId = 'p136-' + $roundId
                $completionId = 'p136-c' + $roundId.Substring(1)
                $roundDir = Join-Path (Join-Path $Root 'rounds') $roundId
                [void](New-Item -ItemType Directory -Path $roundDir -Force)
                $stageIndex = [array]::IndexOf($script:P136Stages, $stage)
                $trace = @($script:P136Stages[0..$stageIndex])
                $state = $script:P136StateAbsent
                if ($stageIndex -ge 3) { $state = $script:P136StatePresent }
                $targetDirName = 'launches'
                $targetFileBase = 'intent.' + $requestId + '.jsonl'
                if ($class -eq 'T') {
                    $targetDirName = 'terminals'
                    $targetFileBase = 'terminal-intent.' + $requestId + '.jsonl'
                }
                $targetRecord = $targetDirName + '/' + $targetFileBase
                $roundRootDir = Join-Path $roundDir 'root'
                $targetPath = Join-Path (Join-Path $roundRootDir $targetDirName) $targetFileBase
                $markerObject = [ordered]@{
                    round     = $roundId
                    class     = $class
                    stage     = $stage
                    path      = $targetPath
                    trace     = $trace
                    timestamp = $stageHitAt
                    pid       = (1000 + $index)
                }
                $markerText = ($markerObject | ConvertTo-Json -Compress -Depth 5) + "`n"
                $markerBytes = [Text.Encoding]::UTF8.GetBytes($markerText)
                [IO.File]::WriteAllBytes((Join-Path $roundDir 'marker.json'), $markerBytes)
                $markerDigest = Get-P136Sha256Hex -Bytes $markerBytes

                $requestFile = [string]$requestFileByRound[$roundId]
                $targetFile = [string]$targetFileByRound[$roundId]
                $requestPayload = Read-P136GoRecordFile -Path $requestFile
                $targetPayload = Read-P136GoRecordFile -Path $targetFile
                $requestRecordHash = [string]$recordHashByFile[$requestFile]
                $targetRecordHash = [string]$recordHashByFile[$targetFile]
                $targetText = [string]$targetPayload.text
                $targetDigest = [string]$targetPayload.digest
                $observedDigest = ''
                if ($state -eq $script:P136StatePresent) {
                    [void](New-Item -ItemType Directory -Path (Split-Path -Parent $targetPath) -Force)
                    [IO.File]::WriteAllBytes($targetPath, [byte[]]$targetPayload.bytes)
                    $observedDigest = $targetDigest
                } else {
                    [void](New-Item -ItemType Directory -Path (Split-Path -Parent $targetPath) -Force)
                    $tempName = '.' + $targetFileBase + '.fixture.tmp'
                    Write-P136Text -Path (Join-Path (Split-Path -Parent $targetPath) $tempName) -Text $targetText
                }
                $requestSlotDir = Join-Path $roundRootDir 'requests'
                $completionSlotDir = Join-Path $roundRootDir 'completions'
                [void](New-Item -ItemType Directory -Path $requestSlotDir -Force)
                [void](New-Item -ItemType Directory -Path $completionSlotDir -Force)
                $requestSlotPath = Join-Path $requestSlotDir ('request.' + $requestId + '.jsonl')
                $completionSlotPath = Join-Path $completionSlotDir ('completion.' + $requestId + '.jsonl')
                $prebuildSetPath = Join-Path $roundRootDir 'prebuild-set.jsonl'
                [IO.File]::WriteAllBytes($requestSlotPath, (New-P136SlotBlob -PayloadText ([string]$requestPayload.text) -Published $true))
                [IO.File]::WriteAllBytes($completionSlotPath, (New-P136SlotBlob -PayloadText $targetText -Published $false))
                Write-P136Text -Path $prebuildSetPath -Text (New-P136PrebuildSetText -RequestId $requestId -RunId $runId)

                $snapshot = [ordered]@{
                    requestSlot       = (Get-P136FixtureFileDigest -Path $requestSlotPath)
                    completionSlot    = (Get-P136FixtureFileDigest -Path $completionSlotPath)
                    prebuildSet       = (Get-P136FixtureFileDigest -Path $prebuildSetPath)
                    targetRecord      = (Get-P136FixtureFileDigest -Path $targetPath)
                    requestEntries    = @(Get-P136FixtureDirEntries -Path $requestSlotDir)
                    completionEntries = @(Get-P136FixtureDirEntries -Path $completionSlotDir)
                    targetEntries     = @(Get-P136FixtureDirEntries -Path (Split-Path -Parent $targetPath))
                    rootEntries       = @(Get-P136FixtureDirEntries -Path $roundRootDir)
                }
                $inventoryReads = [ordered]@{
                    before = [ordered]@{
                        requestSlot    = (New-P136InventoryEntry -Digest $snapshot.requestSlot)
                        completionSlot = (New-P136InventoryEntry -Digest $snapshot.completionSlot)
                        prebuildSet    = (New-P136InventoryEntry -Digest $snapshot.prebuildSet)
                        targetRecord   = (New-P136InventoryEntry -Digest $snapshot.targetRecord)
                    }
                    after = [ordered]@{
                        requestSlot    = (New-P136InventoryEntry -Digest $snapshot.requestSlot)
                        completionSlot = (New-P136InventoryEntry -Digest $snapshot.completionSlot)
                        prebuildSet    = (New-P136InventoryEntry -Digest $snapshot.prebuildSet)
                        targetRecord   = (New-P136InventoryEntry -Digest $snapshot.targetRecord)
                    }
                }
                $roundObject = [ordered]@{
                    schema                      = 'p136-round'
                    v                           = 1
                    roundId                     = $roundId
                    class                       = $class
                    stage                       = $stage
                    round                       = $roundNumber
                    runId                       = $runId
                    requestId                   = $requestId
                    completionId                = $completionId
                    root                        = ('rounds/' + $roundId + '/root')
                    targetRecord                = $targetRecord
                    stageHitAt                  = $stageHitAt
                    cutAt                       = $cutAtValue
                    exitConfirmedAt             = $exitConfirmedAtValue
                    roundCompletedAt            = $roundCompletedAtValue
                    exitConfirmed               = $true
                    childPid                    = (1000 + $index)
                    markerFile                  = 'marker.json'
                    markerDigest                = $markerDigest
                    markerStage                 = $stage
                    stageHit                    = $true
                    sessionBlock                = $false
                    stageTrace                  = $trace
                    stageTraceOk                = $true
                    mechanismEvidence           = $false
                    mechanismRequired           = ($stageIndex -ge 3)
                    mechanismReason             = $script:P136MechanismReason
                    recordState                 = $state
                    reopenState                 = $state
                    expectedRecordState         = $state
                    allowedSetOk                = $true
                    stateInspectConsistent      = $true
                    corruption                  = $false
                    partialReadable             = $false
                    payloadBytes                = [int]($targetPayload.bytes.Length)
                    payloadDigest               = $targetDigest
                    observedPayloadDigest       = $observedDigest
                    payloadMatched              = $true
                    requestPayloadBytes         = [int]($requestPayload.bytes.Length)
                    requestPayloadDigest        = [string]$requestPayload.digest
                    requestRecordHash           = $requestRecordHash
                    targetRecordHash            = $targetRecordHash
                    requestSlotState            = $script:P136StatePresent
                    completionSlotState         = $script:P136StateAbsent
                    reopenPublicationDurability = 'proven'
                    reopenLaunchDurability      = 'unproven'
                    reopenTerminalDurability    = 'unproven'
                    invariants                  = [ordered]@{
                        prebuildReopenOk          = $true
                        requestSlotUnchanged      = $true
                        completionSlotUnchanged   = $true
                        prebuildSetUnchanged      = $true
                        targetRecordUnchanged     = $true
                        directoryEntriesUnchanged = $true
                    }
                    reopenBefore                = $snapshot
                    reopenAfter                 = $snapshot
                    inventoryReads              = $inventoryReads
                    roundVerdict                = 'ok'
                    error                       = ''
                }
                Write-P136Json -Path (Join-Path $roundDir 'round.json') -Object $roundObject
                $stdoutLines.Add('    p136_fixture: P136 round ' + $roundId + ' class=' + $class + ' stage=' + $stage + ' record=' + $state + ' reopen=' + $state + ' trace=true mechanism=false verdict=ok')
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
                        targetRecord     = $targetRecord
                    })
                $reconcileRounds.Add([ordered]@{
                        roundId           = $roundId
                        class             = $class
                        stage             = $stage
                        round             = $roundNumber
                        recordState       = $state
                        reopenState       = $state
                        mechanismEvidence = $false
                        allowedSetOk      = $true
                        roundVerdict      = 'ok'
                    })
            }
        }
    }

    $planCells = New-Object System.Collections.Generic.List[object]
    foreach ($class in @('L', 'T')) {
        foreach ($stage in $script:P136Stages) {
            $planCells.Add([ordered]@{ class = $class; stage = $stage; rounds = $Rounds })
        }
    }
    $plan = [ordered]@{
        schema        = 'p136-matrix-plan'
        v             = 1
        roundsPerCell = $Rounds
        rounds        = $planEntries.Count
        cells         = $planCells.ToArray()
        entries       = $planEntries.ToArray()
    }
    Write-P136Json -Path (Join-Path $Root 'matrix\plan.json') -Object $plan
    $cut = [ordered]@{ schema = 'p136-matrix-cut'; v = 1; entries = $cutEntries.ToArray() }
    Write-P136Json -Path (Join-Path $Root 'matrix\cut.json') -Object $cut
    $reconcile = [ordered]@{
        schema  = 'p136-matrix-reconcile'
        v       = 1
        rounds  = $reconcileRounds.ToArray()
        summary = [ordered]@{
            rounds                   = $planEntries.Count
            allowedSetOk             = $true
            decisionCellsMechanismOk = $false
            discriminationGateOk     = $false
            corruption               = 0
            partialReadable          = 0
            prebuildReopenOk         = $true
            requestSlotUnchanged     = $true
            journalChainOk           = $true
        }
    }
    Write-P136Json -Path (Join-Path $Root 'matrix\reconcile.json') -Object $reconcile
    $verdict = [ordered]@{
        schema                   = 'p136-matrix-verdict'
        v                        = 1
        verdict                  = 'unresolved'
        premise                  = $premiseText
        claimScope               = $claimScope
        mechanismNote            = $mechanismNote
        rounds                   = $planEntries.Count
        cells                    = 10
        roundsPerCell            = $Rounds
        allowedSetOk             = $true
        decisionCellsMechanismOk = $false
        discriminationGate       = [ordered]@{
            ok                    = $false
            established           = $false
            visibilityObservation = [ordered]@{
                negativeControlStage       = 'temp-written'
                negativeControlTotal       = (2 * $Rounds)
                negativeControlLost        = (2 * $Rounds)
                negativeControlRequiredMin = 1
                positiveControlStage       = 'record-linked'
                positiveControlTotal       = (2 * $Rounds)
                positiveControlSurvived    = (2 * $Rounds)
                note                       = 'fixture visibility observation: negative control loses every round; positive control survives every round; visibility never labels durability and the A7 discrimination gate is NOT established'
            }
        }
        globalInvariants         = [ordered]@{
            corruption                = 0
            partialReadable           = 0
            prebuildReopenOk          = $true
            requestSlotUnchanged      = $true
            prebuildSetUnchanged      = $true
            directoryEntriesUnchanged = $true
            stateInspectConsistent    = $true
            reopenLaunchDurability    = 'unproven'
            reopenTerminalDurability  = 'unproven'
        }
        journalChainOk           = $true
        counterexamples          = 0
        visibilityAnomalies      = @()
        invalidRounds            = @()
        failures                 = @()
    }
    Write-P136Json -Path (Join-Path $Root 'matrix\verdict.json') -Object $verdict
    $verifierDir = Join-Path $Root 'verifier'
    [void](New-Item -ItemType Directory -Path $verifierDir -Force)
    $stdoutLines.Add('--- PASS: TestP136NativeDurabilityMatrix (fixture)')
    $stdoutLines.Add('PASS')
    $stdoutLines.Add('ok  ' + [char]9 + 'github.com/larsonzh/prfrail/internal/adapters' + [char]9 + 'fixture')
    Write-P136Text -Path (Join-Path $verifierDir 'invoke-matrix.stdout.txt') -Text ((($stdoutLines.ToArray()) -join "`n") + "`n")
    Write-P136Text -Path (Join-Path $verifierDir 'invoke-matrix.stderr.txt') -Text ''
    Write-P136Text -Path (Join-Path $verifierDir 'invoke-matrix.exit.txt') -Text ('exitCode=0 rounds=' + $Rounds + ' out=' + $Root + "`n")
    Update-P136FixtureJournal -Root $Root
}

function Update-P136FixtureRound {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Mutates one synthetic fixture round under the self-test scratch directory owned by the caller.')]
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [Parameter(Mandatory = $true)][string]$RoundId,
        [Parameter(Mandatory = $true)][scriptblock]$Mutate
    )
    $path = Join-Path (Join-Path (Join-Path $Root 'rounds') $RoundId) 'round.json'
    $round = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($path, [Text.Encoding]::UTF8))
    & $Mutate $round
    Write-P136Json -Path $path -Object $round
    Update-P136FixtureJournal -Root $Root
}

function Find-P136FixtureRoundId {
    param(
        [Parameter(Mandatory = $true)][string]$Root,
        [Parameter(Mandatory = $true)][string]$Class,
        [Parameter(Mandatory = $true)][string]$Stage
    )
    foreach ($dir in @(Get-ChildItem -LiteralPath (Join-Path $Root 'rounds') -Directory | Sort-Object Name)) {
        $round = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $dir.FullName 'round.json'), [Text.Encoding]::UTF8))
        if ([string]$round.class -eq $Class -and [string]$round.stage -eq $Stage) {
            return [string]$round.roundId
        }
    }
    throw ('fixture round not found for ' + $Class + '/' + $Stage)
}

function Get-P136ShellList {
    $shells = New-Object System.Collections.Generic.List[string]
    $ps5 = Get-Command powershell.exe -ErrorAction SilentlyContinue
    if ($null -ne $ps5) { $shells.Add([string]$ps5.Source) }
    $pwsh = Get-Command pwsh -ErrorAction SilentlyContinue
    if ($null -ne $pwsh) { $shells.Add([string]$pwsh.Source) }
    return $shells.ToArray()
}

function Invoke-P136ScriptProbe {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Runs a rig script in a probe process to observe its exit code; the script path and arguments decide any state change.')]
    param(
        [Parameter(Mandatory = $true)][string]$Shell,
        [Parameter(Mandatory = $true)][string]$ScriptPath,
        [string]$Arguments = '',
        [string]$WorkingDirectory = ''
    )
    $line = '-NoProfile -NonInteractive -ExecutionPolicy Bypass -File "' + $ScriptPath + '"'
    if (-not [string]::IsNullOrEmpty($Arguments)) { $line = $line + ' ' + $Arguments }
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Shell
    $psi.Arguments = $line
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

function Invoke-P136GoCodecBuild {
    [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Invokes the read-only Go codec probe (build mode) so the self-test fixtures carry records produced by the production constructors; the item list decides the files written.')]
    param(
        [Parameter(Mandatory = $true)]$Items,
        [Parameter(Mandatory = $true)][string]$RepoRoot
    )
    $scratchDir = Join-Path $RepoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\selftest'
    [void](New-Item -ItemType Directory -Path $scratchDir -Force)
    $tempList = Join-Path $scratchDir ('codec-build-' + [guid]::NewGuid().ToString('N') + '.json')
    try {
        $json = ConvertTo-P136CanonicalJson -Value $Items
        [System.IO.File]::WriteAllText($tempList, $json, (New-Object System.Text.UTF8Encoding($false)))
        $psi = New-Object System.Diagnostics.ProcessStartInfo
        $psi.FileName = 'go'
        # -v is required: without it the test framework swallows the probe's
        # stdout and the P136-CODEC markers never reach the caller.
        $psi.Arguments = 'test -tags p136native,c6slot -count=1 -run ^TestP136RecordCodecProbe$ ./internal/adapters/ -v'
        $psi.WorkingDirectory = $RepoRoot
        $psi.UseShellExecute = $false
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
        $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
        $psi.EnvironmentVariables['PROOFRAIL_P136_CODEC'] = 'build'
        $psi.EnvironmentVariables['PROOFRAIL_P136_CODEC_BUILD'] = $tempList
        $process = [System.Diagnostics.Process]::Start($psi)
        $outTask = $process.StandardOutput.ReadToEndAsync()
        $errTask = $process.StandardError.ReadToEndAsync()
        $process.WaitForExit()
        $stdout = $outTask.Result
        $stderr = $errTask.Result
        if ($process.ExitCode -ne 0) {
            return [ordered]@{ ok = $false; error = ('codec build probe exited ' + $process.ExitCode + ': ' + $stderr); results = @() }
        }
        $beginMarker = 'P136-CODEC-BEGIN'
        $endMarker = 'P136-CODEC-END'
        $begin = $stdout.IndexOf($beginMarker, [System.StringComparison]::Ordinal)
        $end = $stdout.IndexOf($endMarker, [System.StringComparison]::Ordinal)
        if ($begin -lt 0 -or $end -le $begin) {
            return [ordered]@{ ok = $false; error = 'codec build probe produced no marked JSON output'; results = @() }
        }
        $jsonStart = $begin + $beginMarker.Length
        $jsonText = $stdout.Substring($jsonStart, $end - $jsonStart).Trim()
        try {
            $parsed = ConvertFrom-P136Json -Text $jsonText
        } catch {
            return [ordered]@{ ok = $false; error = ('codec build probe JSON parse failed: ' + $_.Exception.Message); results = @() }
        }
        return [ordered]@{ ok = $true; error = ''; results = @($parsed) }
    } finally {
        Remove-Item -LiteralPath $tempList -Force -ErrorAction SilentlyContinue
    }
}

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $RigDir '..\..'))
$work = Join-Path $repoRoot ('tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\selftest-' + [guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Path $work -Force)

try {
    # --- static checks ------------------------------------------------------
    $scripts = @(Get-ChildItem -LiteralPath $RigDir -Filter *.ps1 -File | Sort-Object Name)
    Assert-P136Check -Name 'scripts-present' -Ok ($scripts.Count -ge 4) -Detail ('found ' + $scripts.Count)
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
    Assert-P136Check -Name 'ps1-encoding-bom-lf' -Ok ($encodingBad.Count -eq 0) -Detail (($encodingBad) -join ',')
    Assert-P136Check -Name 'parse-all-scripts' -Ok ($parseBad.Count -eq 0) -Detail (($parseBad) -join ',')
    Assert-P136Check -Name 'no-inline-if-subexpression' -Ok ($inlineIfBad.Count -eq 0) -Detail (($inlineIfBad) -join ',')
    $archiveSource = [IO.File]::ReadAllText((Join-Path $RigDir 'New-P136Evidence.ps1'), [Text.Encoding]::UTF8)
    $archiveSurfaceBad = New-Object System.Collections.Generic.List[string]
    foreach ($removedToken in @(
            'P136BoundDirectory',
            'OpenForReplace',
            'SetRename',
            'SetDeleteDisposition',
            'FileRenameInfo',
            'FileDispositionInfo',
            'SetFileInformationByHandle',
            'Test-P136ReplaceWhitelistedTarget',
            '[switch]',
            '[switch]$Replace',
            '$Replace',
            '$rollbackError',
            'MarkForDeletion')) {
        if ($archiveSource.Contains($removedToken)) { $archiveSurfaceBad.Add($removedToken) }
    }
    Assert-P136Check -Name 'archive-replace-surface-removed' -Ok ($archiveSurfaceBad.Count -eq 0) -Detail (($archiveSurfaceBad) -join ',')

    # --- positive fixture ---------------------------------------------------
    $positiveRoot = Join-Path $work 'fixture-positive'
    New-P136Fixture -Root $positiveRoot -Rounds 5 -RepoRoot $repoRoot
    $shells = @(Get-P136ShellList)
    Assert-P136Check -Name 'verifier-shell-available' -Ok ($shells.Count -ge 1) -Detail 'no PowerShell shell found'
    $verifierScript = Join-Path $RigDir 'Get-P136Verdict.ps1'
    foreach ($shell in $shells) {
        $probe = Invoke-P136ScriptProbe -Shell $shell -ScriptPath $verifierScript -Arguments ('-Root "' + $positiveRoot + '"')
        $shellLabel = [System.IO.Path]::GetFileNameWithoutExtension($shell)
        $passOk = ($probe.exitCode -eq 0 -and $probe.stdout -match 'GET-P136-VERDICT: PASS' -and $probe.stdout -match 'verdict=unresolved' -and $probe.stdout -match 'decisionCellsMechanismOk=False')
        Assert-P136Check -Name ('positive-fixture-passes-' + $shellLabel) -Ok $passOk `
            -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 300))))
    }
    $primaryShell = $shells[0]

    # --- negative fixtures --------------------------------------------------
    function New-P136NegativeCopy {
        [Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSUseShouldProcessForStateChangingFunctions', '', Justification = 'Builds one synthetic fixture inside the self-test scratch directory owned by the caller.')]
        param([Parameter(Mandatory = $true)][string]$Name)
        $target = Join-Path $work ('fixture-' + $Name)
        New-P136Fixture -Root $target -Rounds 5 -RepoRoot $repoRoot
        return $target
    }

    $mechanismRoot = New-P136NegativeCopy -Name 'mechanism-claimed'
    $mechanismRound = Find-P136FixtureRoundId -Root $mechanismRoot -Class 'L' -Stage 'record-linked'
    Update-P136FixtureRound -Root $mechanismRoot -RoundId $mechanismRound -Mutate {
        param($r)
        $r.mechanismEvidence = $true
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $mechanismRoot + '"')
    $reasonOk = ($probe.stdout -match 'mechanismEvidence must be false')
    Assert-P136Check -Name 'negative-mechanism-claim-rejected' -Ok ($probe.exitCode -eq 1 -and $reasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $reasonOk)

    # 07-r3 H3: a round that claims mechanism evidence AND is outside the
    # allowed set is a real counterexample under the corrected classification
    # (ok round + mechanism + outside), but the archive is invalid (mechanism
    # evidence is rejected by construction), so the report must never print
    # disproven on this invalid input.
    $counterRoot = New-P136NegativeCopy -Name 'mechanism-counterexample'
    $counterRound = Find-P136FixtureRoundId -Root $counterRoot -Class 'L' -Stage 'record-linked'
    Update-P136FixtureRound -Root $counterRoot -RoundId $counterRound -Mutate {
        param($r)
        $r.mechanismEvidence = $true
        $r.recordState = 'absent'
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $counterRoot + '"')
    $counterClassifiedOk = ($probe.stdout -match 'counterexamples=1' -and $probe.stdout -notmatch 'verdict=disproven' -and $probe.stdout -match 'mechanismEvidence must be false')
    Assert-P136Check -Name 'negative-mechanism-counterexample-not-disproven' -Ok ($probe.exitCode -eq 1 -and $counterClassifiedOk) -Detail ('exit=' + $probe.exitCode + ' classified=' + $counterClassifiedOk + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 400))))

    $allowedRoot = New-P136NegativeCopy -Name 'allowed-violation'
    $allowedRound = Find-P136FixtureRoundId -Root $allowedRoot -Class 'T' -Stage 'record-linked'
    Update-P136FixtureRound -Root $allowedRoot -RoundId $allowedRound -Mutate {
        param($r)
        $r.recordState = 'absent'
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $allowedRoot + '"')
    # Falsifiable three-way classification (07-r2 F-2): the tampered round
    # carries no mechanism evidence, so it must land in visibilityAnomalies
    # (never in counterexamples) and the verdict must stay unresolved.
    # Reverting to the old disproven-on-any-anomaly logic turns this red.
    $allowedClassifiedOk = ($probe.stdout -match 'verdict=unresolved' -and $probe.stdout -match 'counterexamples=0' -and $probe.stdout -match 'visibilityAnomalies=1')
    Assert-P136Check -Name 'negative-allowed-set-violation-rejected' -Ok ($probe.exitCode -eq 1 -and $allowedClassifiedOk) `
        -Detail ('exit=' + $probe.exitCode + ' classified=' + $allowedClassifiedOk + ' stdout-tail=' + ($probe.stdout.Substring([Math]::Max(0, $probe.stdout.Length - 400))))

    $stdoutFieldRoot = New-P136NegativeCopy -Name 'stdout-field-mismatch'
    $stdoutFieldRound = Find-P136FixtureRoundId -Root $stdoutFieldRoot -Class 'L' -Stage 'record-linked'
    $stdoutFieldPath = Join-Path $stdoutFieldRoot 'verifier\invoke-matrix.stdout.txt'
    $stdoutFieldText = [IO.File]::ReadAllText($stdoutFieldPath, [Text.Encoding]::UTF8)
    $stdoutFieldChanged = [regex]::Replace($stdoutFieldText, ('(?m)^(\s*(?:p136_fixture:\s*)?P136 round ' + $stdoutFieldRound + '\b[^\r\n]*?mechanism=)false(\s+verdict=)'), '$1true$2')
    if ($stdoutFieldChanged -eq $stdoutFieldText) { throw 'stdout field mismatch fixture did not change bytes' }
    Write-P136Text -Path $stdoutFieldPath -Text $stdoutFieldChanged
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $stdoutFieldRoot + '"')
    $stdoutFieldReasonOk = ($probe.stdout -match 'stdout round line mechanism=true disagrees with round.json mechanism=false')
    Assert-P136Check -Name 'negative-stdout-field-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $stdoutFieldReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $stdoutFieldReasonOk)

    # 07-r3 M1: a round may own exactly one P136 round line in the raw
    # stdout; a duplicated line must be rejected.
    $dupStdoutRoot = New-P136NegativeCopy -Name 'stdout-duplicate-round-line'
    $dupStdoutPath = Join-Path $dupStdoutRoot 'verifier\invoke-matrix.stdout.txt'
    $dupStdoutText = [IO.File]::ReadAllText($dupStdoutPath, [Text.Encoding]::UTF8)
    $dupLineMatch = [regex]::Match($dupStdoutText, '(?m)P136 round\s+r001\b[^\r\n]*$')
    if (-not $dupLineMatch.Success) { throw 'stdout duplicate fixture did not find the r001 round line' }
    $dupStdoutChanged = $dupStdoutText.Insert($dupLineMatch.Index, ($dupLineMatch.Value + "`n"))
    if ($dupStdoutChanged -eq $dupStdoutText) { throw 'stdout duplicate fixture did not change bytes' }
    Write-P136Text -Path $dupStdoutPath -Text $dupStdoutChanged
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $dupStdoutRoot + '"')
    $dupStdoutReasonOk = ($probe.stdout -match 'has 2 P136 round lines in invoke-matrix.stdout.txt')
    Assert-P136Check -Name 'negative-stdout-duplicate-round-line-rejected' -Ok ($probe.exitCode -eq 1 -and $dupStdoutReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $dupStdoutReasonOk)

    # 07-r3 M2: an unlinked no-replace temp file must carry the full payload
    # bytes on disk, not just a plausible file name.
    $tmpLenRoot = New-P136NegativeCopy -Name 'target-temp-length'
    $tmpLenRound = Find-P136FixtureRoundId -Root $tmpLenRoot -Class 'L' -Stage 'temp-written'
    $tmpLenRoundDir = Join-Path (Join-Path $tmpLenRoot 'rounds') $tmpLenRound
    $tmpLenRoundDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $tmpLenRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $tmpLenTmpPath = Join-Path (Join-Path $tmpLenRoundDir 'root\launches') ('.intent.' + [string]$tmpLenRoundDoc.requestId + '.jsonl.fixture.tmp')
    [IO.File]::WriteAllBytes($tmpLenTmpPath, [Text.Encoding]::UTF8.GetBytes('x'))
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $tmpLenRoot + '"')
    $tmpLenReasonOk = ($probe.stdout -match 'target temp file .* length 1 disagrees with recorded payloadBytes')
    Assert-P136Check -Name 'negative-target-temp-length-rejected' -Ok ($probe.exitCode -eq 1 -and $tmpLenReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $tmpLenReasonOk)

    $inventoryRoot = New-P136NegativeCopy -Name 'inventory-overread'
    $inventoryRound = Find-P136FixtureRoundId -Root $inventoryRoot -Class 'L' -Stage 'record-linked'
    Update-P136FixtureRound -Root $inventoryRoot -RoundId $inventoryRound -Mutate {
        param($r)
        # M4 bounded stable-pair (07-r2 F-5): more than 4 inventory reads is
        # the non-convergence path the verifier must reject.
        $r.inventoryReads.after.targetRecord.reads = 5
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $inventoryRoot + '"')
    $inventoryReasonOk = ($probe.stdout -match 'reads must be 2..4')
    Assert-P136Check -Name 'negative-inventory-overread-rejected' -Ok ($probe.exitCode -eq 1 -and $inventoryReasonOk) `
        -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $inventoryReasonOk)

    $corruptRoot = New-P136NegativeCopy -Name 'corruption'
    $corruptRound = Find-P136FixtureRoundId -Root $corruptRoot -Class 'L' -Stage 'parent-synced'
    Update-P136FixtureRound -Root $corruptRoot -RoundId $corruptRound -Mutate {
        param($r)
        $r.recordState = 'corrupt'
        $r.reopenState = 'corrupt'
        $r.corruption = $true
        $r.partialReadable = $true
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $corruptRoot + '"')
    Assert-P136Check -Name 'negative-corruption-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    $journalRoot = New-P136NegativeCopy -Name 'journal-chain'
    $journalPath = Join-Path $journalRoot 'journal.jsonl'
    $journalText = [IO.File]::ReadAllText($journalPath, [Text.Encoding]::UTF8)
    $tampered = $journalText.Replace('"result":"ok"', '"result":"ok-tampered"')
    if ($tampered -eq $journalText) { throw 'journal tamper fixture did not change bytes' }
    Write-P136Text -Path $journalPath -Text $tampered
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $journalRoot + '"')
    Assert-P136Check -Name 'negative-journal-chain-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    $verdictRoot = New-P136NegativeCopy -Name 'verdict-mismatch'
    $verdictPath = Join-Path $verdictRoot 'matrix\verdict.json'
    $verdictDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($verdictPath, [Text.Encoding]::UTF8))
    $verdictDoc.verdict = 'proven'
    Write-P136Json -Path $verdictPath -Object $verdictDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $verdictRoot + '"')
    Assert-P136Check -Name 'negative-verdict-mismatch-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    $reconcileRoot = New-P136NegativeCopy -Name 'matrix-crosscheck'
    $reconcilePath = Join-Path $reconcileRoot 'matrix\reconcile.json'
    $reconcileDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($reconcilePath, [Text.Encoding]::UTF8))
    $reconcileDoc.summary.rounds = 999
    Write-P136Json -Path $reconcilePath -Object $reconcileDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $reconcileRoot + '"')
    Assert-P136Check -Name 'negative-matrix-crosscheck-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    $payloadRoot = New-P136NegativeCopy -Name 'payload-mismatch'
    $payloadRound = Find-P136FixtureRoundId -Root $payloadRoot -Class 'L' -Stage 'record-linked'
    $payloadRoundDir = Join-Path (Join-Path $payloadRoot 'rounds') $payloadRound
    $payloadRoundDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $payloadRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $payloadTargetPath = Join-Path $payloadRoundDir ('root\launches\intent.' + [string]$payloadRoundDoc.requestId + '.jsonl')
    [IO.File]::WriteAllBytes($payloadTargetPath, [Text.Encoding]::UTF8.GetBytes('{"fixture":"tampered"}' + "`n"))
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $payloadRoot + '"')
    Assert-P136Check -Name 'negative-target-payload-tamper-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode)

    $wrongPathRoot = New-P136NegativeCopy -Name 'wrong-marker-path'
    $wrongPathRound = Find-P136FixtureRoundId -Root $wrongPathRoot -Class 'L' -Stage 'record-linked'
    $wrongPathRoundDir = Join-Path (Join-Path $wrongPathRoot 'rounds') $wrongPathRound
    $wrongPathRoundDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $wrongPathRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $wrongPathMarkerDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $wrongPathRoundDir 'marker.json'), [Text.Encoding]::UTF8))
    $wrongPathMarkerDoc.path = Join-Path (Join-Path $wrongPathRoundDir 'root') ('launches\intent.' + [string]$wrongPathRoundDoc.requestId + '.jsonl.tampered')
    $wrongPathMarkerText = ($wrongPathMarkerDoc | ConvertTo-Json -Compress -Depth 5) + "`n"
    $wrongPathMarkerBytes = [Text.Encoding]::UTF8.GetBytes($wrongPathMarkerText)
    [IO.File]::WriteAllBytes((Join-Path $wrongPathRoundDir 'marker.json'), $wrongPathMarkerBytes)
    $wrongPathRoundDoc.markerDigest = Get-P136Sha256Hex -Bytes $wrongPathMarkerBytes
    Write-P136Json -Path (Join-Path $wrongPathRoundDir 'round.json') -Object $wrongPathRoundDoc
    $wrongPathCutPath = Join-Path $wrongPathRoot 'matrix\cut.json'
    $wrongPathCutDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($wrongPathCutPath, [Text.Encoding]::UTF8))
    foreach ($cutEntry in @($wrongPathCutDoc.entries)) {
        if ([string]$cutEntry.roundId -eq $wrongPathRound) { $cutEntry.markerDigest = Get-P136Sha256Hex -Bytes $wrongPathMarkerBytes }
    }
    Write-P136Json -Path $wrongPathCutPath -Object $wrongPathCutDoc
    Update-P136FixtureJournal -Root $wrongPathRoot
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $wrongPathRoot + '"')
    $wrongPathReasonOk = ($probe.stdout -match 'marker path does not land on the target record')
    Assert-P136Check -Name 'negative-wrong-marker-path-rejected' -Ok ($probe.exitCode -eq 1 -and $wrongPathReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $wrongPathReasonOk)

    $missingVerifierRoot = New-P136NegativeCopy -Name 'missing-verifier-output'
    Remove-Item -LiteralPath (Join-Path $missingVerifierRoot 'verifier') -Recurse -Force
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $missingVerifierRoot + '"')
    $reasonOk = ($probe.stdout -match 'verifier directory missing')
    Assert-P136Check -Name 'negative-missing-verifier-output-rejected' -Ok ($probe.exitCode -eq 1 -and $reasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $reasonOk)

    $premiseRoot = New-P136NegativeCopy -Name 'premise-note-empty'
    $premisePath = Join-Path $premiseRoot 'premise.json'
    $premiseDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($premisePath, [Text.Encoding]::UTF8))
    $premiseDoc.mechanismNote = ''
    Write-P136Json -Path $premisePath -Object $premiseDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $premiseRoot + '"')
    $reasonOk = ($probe.stdout -match 'premise mechanismNote must be non-empty')
    Assert-P136Check -Name 'negative-premise-mechanism-note-empty-rejected' -Ok ($probe.exitCode -eq 1 -and $reasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $reasonOk)

    $timestampRoot = New-P136NegativeCopy -Name 'timestamp-order'
    $timestampRound = Find-P136FixtureRoundId -Root $timestampRoot -Class 'T' -Stage 'temp-written'
    Update-P136FixtureRound -Root $timestampRoot -RoundId $timestampRound -Mutate {
        param($r)
        $r.cutAt = '2026-12-22T00:00:00Z'
    }
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $timestampRoot + '"')
    $reasonOk = ($probe.stdout -match 'timestamp order invalid')
    Assert-P136Check -Name 'negative-timestamp-order-rejected' -Ok ($probe.exitCode -eq 1 -and $reasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $reasonOk)

    $childPidRoot = New-P136NegativeCopy -Name 'child-pid-zero'
    $childPidCutPath = Join-Path $childPidRoot 'matrix\cut.json'
    $childPidCutDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($childPidCutPath, [Text.Encoding]::UTF8))
    $childPidCutDoc.entries[0].childPid = 0
    Write-P136Json -Path $childPidCutPath -Object $childPidCutDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $childPidRoot + '"')
    $childPidReasonOk = ($probe.stdout -match 'childPid must be a positive process id')
    Assert-P136Check -Name 'negative-cut-child-pid-zero-rejected' -Ok ($probe.exitCode -eq 1 -and $childPidReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $childPidReasonOk)

    # 07-r3 M1 r4: a positive unique pid that does not match the marker pid
    # and the round childPid must be rejected by the pid binding alone. The
    # marker digest stays intact, so this negative can only pass through the
    # pid binding check.
    $pidUnboundRoot = New-P136NegativeCopy -Name 'cut-child-pid-unbound'
    $pidUnboundCutPath = Join-Path $pidUnboundRoot 'matrix\cut.json'
    $pidUnboundCutDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($pidUnboundCutPath, [Text.Encoding]::UTF8))
    $pidUnboundCutDoc.entries[0].childPid = 999999
    Write-P136Json -Path $pidUnboundCutPath -Object $pidUnboundCutDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $pidUnboundRoot + '"')
    $pidUnboundReasonOk = ($probe.stdout -match 'childPid is not bound to the round marker and exit evidence')
    Assert-P136Check -Name 'negative-cut-child-pid-unbound-rejected' -Ok ($probe.exitCode -eq 1 -and $pidUnboundReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $pidUnboundReasonOk)

    # 07-r3 M1: cut.json markerStage must bind the marker stage evidence of
    # the same round.
    $markerStageRoot = New-P136NegativeCopy -Name 'cut-marker-stage-mismatch'
    $markerStageRound = Find-P136FixtureRoundId -Root $markerStageRoot -Class 'L' -Stage 'record-linked'
    $markerStageCutPath = Join-Path $markerStageRoot 'matrix\cut.json'
    $markerStageCutDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($markerStageCutPath, [Text.Encoding]::UTF8))
    foreach ($markerStageEntry in @($markerStageCutDoc.entries)) {
        if ([string]$markerStageEntry.roundId -eq $markerStageRound) { $markerStageEntry.markerStage = 'temp-written' }
    }
    Write-P136Json -Path $markerStageCutPath -Object $markerStageCutDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $markerStageRoot + '"')
    $markerStageReasonOk = ($probe.stdout -match 'markerStage temp-written disagrees with round stage')
    Assert-P136Check -Name 'negative-cut-marker-stage-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $markerStageReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $markerStageReasonOk)

    $planBindRoot = New-P136NegativeCopy -Name 'plan-requestid-mismatch'
    $planBindPath = Join-Path $planBindRoot 'matrix\plan.json'
    $planBindDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($planBindPath, [Text.Encoding]::UTF8))
    $planBindDoc.entries[0].requestId = 'p136-other'
    Write-P136Json -Path $planBindPath -Object $planBindDoc
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $planBindRoot + '"')
    $planBindReasonOk = ($probe.stdout -match 'plan.json entry .* disagrees with round.json')
    Assert-P136Check -Name 'negative-plan-requestid-mismatch-rejected' -Ok ($probe.exitCode -eq 1 -and $planBindReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $planBindReasonOk)

    # H4 semantic-invalid-but-hash-consistent negative fixture: break exactly
    # one required field of a production-encoded launch receipt (a field the
    # PS-side reconciliation does not bind, so only the production decoder can
    # catch it), recompute the recordHash so the digests stay self-consistent,
    # and require the verifier to reject it through the production decoder
    # with a specific reason. The invalid value keeps the SAME length as a
    # valid hash, so every size reconciliation still passes and the rejection
    # can only come from the production decoder semantics.
    $semanticRoot = New-P136NegativeCopy -Name 'semantic-invalid-receipt'
    $semanticRound = Find-P136FixtureRoundId -Root $semanticRoot -Class 'L' -Stage 'record-linked'
    $semanticRoundDir = Join-Path (Join-Path $semanticRoot 'rounds') $semanticRound
    $semanticRoundDoc = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText((Join-Path $semanticRoundDir 'round.json'), [Text.Encoding]::UTF8))
    $semanticRequestId = [string]$semanticRoundDoc.requestId
    $semanticTargetPath = Join-Path $semanticRoundDir ('root\launches\intent.' + $semanticRequestId + '.jsonl')
    $semanticRecord = ConvertFrom-P136Json -Text ([IO.File]::ReadAllText($semanticTargetPath, [Text.Encoding]::UTF8))
    $semanticRecord.receipt.authorizationHash = ('sha256:' + ('x' * 64))
    $semanticNewHash = 'sha256:' + (Get-P136DomainHashHex -Domain "proofrail:agent-runner-launch-receipt:1`n" -Text (ConvertTo-P136CanonicalJson -Value $semanticRecord.receipt))
    $semanticRecord.recordHash = $semanticNewHash
    $semanticLine = ConvertTo-P136CanonicalJson -Value $semanticRecord
    $semanticBytes = [Text.Encoding]::UTF8.GetBytes($semanticLine + "`n")
    [IO.File]::WriteAllBytes($semanticTargetPath, $semanticBytes)
    $semanticDigest = Get-P136Sha256Hex -Bytes $semanticBytes
    $semanticRoundDoc.payloadDigest = $semanticDigest
    $semanticRoundDoc.observedPayloadDigest = $semanticDigest
    $semanticRoundDoc.targetRecordHash = $semanticNewHash
    $semanticRoundDoc.payloadBytes = [int]$semanticBytes.Length
    foreach ($sideName in @('reopenBefore', 'reopenAfter')) {
        $semanticRoundDoc.$sideName.targetRecord.sha256 = $semanticDigest
        $semanticRoundDoc.$sideName.targetRecord.size = [int64]$semanticBytes.Length
    }
    foreach ($sideName in @('before', 'after')) {
        foreach ($readEntry in @($semanticRoundDoc.inventoryReads.$sideName.targetRecord.readsLog)) {
            $readEntry.sha256 = $semanticDigest
            $readEntry.size = [int64]$semanticBytes.Length
        }
    }
    Write-P136Json -Path (Join-Path $semanticRoundDir 'round.json') -Object $semanticRoundDoc
    Update-P136FixtureJournal -Root $semanticRoot
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $verifierScript -Arguments ('-Root "' + $semanticRoot + '"')
    $semanticReasonOk = ($probe.stdout -match 'rejected by the production decoder' -and $probe.stdout -match 'invalid digest binding' -and $probe.stdout -notmatch 'disagrees with premise launchReceiptPayloadBytes')
    Assert-P136Check -Name 'negative-semantic-invalid-receipt-rejected' -Ok ($probe.exitCode -eq 1 -and $semanticReasonOk) -Detail ('exit=' + $probe.exitCode + ' reason-ok=' + $semanticReasonOk)

    # --- archive and matrix output guards -----------------------------------
    $repoRoot = [System.IO.Path]::GetFullPath((Join-Path $RigDir '..\..'))
    $matrixScript = Join-Path $RigDir 'Invoke-P136Matrix.ps1'
    $archiveScript = Join-Path $RigDir 'New-P136Evidence.ps1'
    $nonEmptyDir = Join-Path $work 'nonempty-dir'
    [void](New-Item -ItemType Directory -Path $nonEmptyDir -Force)
    Write-P136Text -Path (Join-Path $nonEmptyDir 'keep.txt') -Text 'keep'

    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $repoRoot + '"')
    Assert-P136Check -Name 'negative-matrix-out-repo-root-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $RigDir + '"')
    Assert-P136Check -Name 'negative-matrix-out-rig-dir-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $nonEmptyDir + '"')
    Assert-P136Check -Name 'negative-matrix-out-nonempty-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    # Low r4: the premise is pinned at N=5 rounds per cell; -Rounds must not
    # exceed the pinned value.
    $roundsProbeOut = Join-Path $work 'matrix-rounds-probe-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $matrixScript -Arguments ('-Out "' + $roundsProbeOut + '" -Rounds 6')
    $roundsProbeAbsent = -not (Test-Path -LiteralPath $roundsProbeOut)
    Assert-P136Check -Name 'negative-matrix-rounds-above-premise-rejected' -Ok ($probe.exitCode -eq 1 -and $roundsProbeAbsent -and ($probe.stderr -match 'must be exactly 5')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $roundsProbeAbsent + ' stderr=' + $probe.stderr)

    $sourceJournalPath = Join-Path $positiveRoot 'journal.jsonl'
    $sourceJournalBefore = Get-P136Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))

    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $positiveRoot + '"')
    Assert-P136Check -Name 'negative-archive-equal-root-out-rejected' -Ok ($probe.exitCode -eq 1) -Detail ('exit=' + $probe.exitCode + ' stderr=' + $probe.stderr)

    $containedOut = Join-Path $positiveRoot 'nested-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $containedOut + '"')
    $untouched = -not (Test-Path -LiteralPath $containedOut)
    Assert-P136Check -Name 'negative-archive-out-inside-root-rejected' -Ok ($probe.exitCode -eq 1 -and $untouched) -Detail ('exit=' + $probe.exitCode + ' untouched=' + $untouched)

    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $nonEmptyDir + '"')
    $kept = Test-Path -LiteralPath (Join-Path $nonEmptyDir 'keep.txt')
    Assert-P136Check -Name 'negative-archive-nonempty-target-rejected' -Ok ($probe.exitCode -eq 1 -and $kept) -Detail ('exit=' + $probe.exitCode + ' kept=' + $kept)

    $emptyExistingDir = Join-Path $work 'empty-existing-target'
    [void](New-Item -ItemType Directory -Path $emptyExistingDir -Force)
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $emptyExistingDir + '"')
    $emptyUnchanged = (Test-Path -LiteralPath $emptyExistingDir) -and (@(Get-ChildItem -LiteralPath $emptyExistingDir -Force).Count -eq 0)
    Assert-P136Check -Name 'negative-archive-existing-empty-target-rejected' -Ok ($probe.exitCode -eq 1 -and $emptyUnchanged) -Detail ('exit=' + $probe.exitCode + ' unchanged=' + $emptyUnchanged)

    $freshOut = Join-Path $work 'fresh-replace-probe'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $freshOut + '" -Replace')
    $freshAbsent = -not (Test-Path -LiteralPath $freshOut)
    Assert-P136Check -Name 'negative-archive-unknown-switch-rejected' -Ok ($probe.exitCode -eq 1 -and $freshAbsent) -Detail ('exit=' + $probe.exitCode + ' absent=' + $freshAbsent + ' stderr=' + $probe.stderr)

    $archiveOut = Join-Path $work 'archive-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $archiveOut + '"')
    $sourceJournalAfter = Get-P136Sha256Hex -Bytes ([IO.File]::ReadAllBytes($sourceJournalPath))
    $archiveOk = ($probe.exitCode -eq 0 -and
        $probe.stdout -match 'NEW-P136-EVIDENCE' -and
        $sourceJournalAfter -eq $sourceJournalBefore -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'premise.json')) -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'rounds\r001\round.json')) -and
        (Test-Path -LiteralPath (Join-Path $archiveOut 'journal.jsonl')))
    Assert-P136Check -Name 'archive-positive-copy-ok' -Ok $archiveOk -Detail ('exit=' + $probe.exitCode + ' source-intact=' + ($sourceJournalAfter -eq $sourceJournalBefore) + ' stderr=' + $probe.stderr)

    # --- H1 archive completeness gates (07-r3) ------------------------------
    # A blocked matrix (non-zero verifier exit), an incomplete round set and a
    # missing verdict must each be refused as an archive source.
    $blockedExitRoot = New-P136NegativeCopy -Name 'archive-nonzero-exit'
    Write-P136Text -Path (Join-Path $blockedExitRoot 'verifier\invoke-matrix.exit.txt') -Text ('exitCode=1 rounds=5 out=' + $blockedExitRoot + "`n")
    $blockedExitOut = Join-Path $work 'archive-nonzero-exit-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $blockedExitRoot + '" -Out "' + $blockedExitOut + '"')
    $blockedExitAbsent = -not (Test-Path -LiteralPath $blockedExitOut)
    Assert-P136Check -Name 'negative-archive-nonzero-exit-rejected' -Ok ($probe.exitCode -eq 1 -and $blockedExitAbsent -and ($probe.stderr -match 'failed or blocked matrix must not be archived')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $blockedExitAbsent + ' stderr=' + $probe.stderr)

    $shortRoundsRoot = New-P136NegativeCopy -Name 'archive-incomplete-rounds'
    Remove-Item -LiteralPath (Join-Path $shortRoundsRoot 'rounds\r050') -Recurse -Force
    $shortRoundsOut = Join-Path $work 'archive-incomplete-rounds-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $shortRoundsRoot + '" -Out "' + $shortRoundsOut + '"')
    $shortRoundsAbsent = -not (Test-Path -LiteralPath $shortRoundsOut)
    Assert-P136Check -Name 'negative-archive-incomplete-rounds-rejected' -Ok ($probe.exitCode -eq 1 -and $shortRoundsAbsent -and ($probe.stderr -match 'incomplete round set')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $shortRoundsAbsent + ' stderr=' + $probe.stderr)

    $noVerdictRoot = New-P136NegativeCopy -Name 'archive-missing-verdict'
    Remove-Item -LiteralPath (Join-Path $noVerdictRoot 'matrix\verdict.json') -Force
    $noVerdictOut = Join-Path $work 'archive-missing-verdict-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $noVerdictRoot + '" -Out "' + $noVerdictOut + '"')
    $noVerdictAbsent = -not (Test-Path -LiteralPath $noVerdictOut)
    Assert-P136Check -Name 'negative-archive-missing-verdict-rejected' -Ok ($probe.exitCode -eq 1 -and $noVerdictAbsent -and ($probe.stderr -match 'matrix/verdict.json is missing')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $noVerdictAbsent + ' stderr=' + $probe.stderr)

    # H1 r4: a round directory whose round.json record is missing must be
    # refused before anything is copied.
    $noRecordRoot = New-P136NegativeCopy -Name 'archive-missing-round-record'
    Remove-Item -LiteralPath (Join-Path $noRecordRoot 'rounds\r050\round.json') -Force
    $noRecordOut = Join-Path $work 'archive-missing-round-record-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $noRecordRoot + '" -Out "' + $noRecordOut + '"')
    $noRecordAbsent = -not (Test-Path -LiteralPath $noRecordOut)
    Assert-P136Check -Name 'negative-archive-missing-round-record-rejected' -Ok ($probe.exitCode -eq 1 -and $noRecordAbsent -and ($probe.stderr -match 'missing round.json')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $noRecordAbsent + ' stderr=' + $probe.stderr)

    # H1 r4: an empty matrix/verdict.json must be refused before anything is
    # copied.
    $emptyVerdictRoot = New-P136NegativeCopy -Name 'archive-empty-verdict'
    [IO.File]::WriteAllBytes((Join-Path $emptyVerdictRoot 'matrix\verdict.json'), (New-Object byte[] 0))
    $emptyVerdictOut = Join-Path $work 'archive-empty-verdict-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $emptyVerdictRoot + '" -Out "' + $emptyVerdictOut + '"')
    $emptyVerdictAbsent = -not (Test-Path -LiteralPath $emptyVerdictOut)
    Assert-P136Check -Name 'negative-archive-empty-verdict-rejected' -Ok ($probe.exitCode -eq 1 -and $emptyVerdictAbsent -and ($probe.stderr -match 'empty verdict')) `
        -Detail ('exit=' + $probe.exitCode + ' absent=' + $emptyVerdictAbsent + ' stderr=' + $probe.stderr)

    # --- reparse point guards inside the source tree (07-r1 M3) -------------
    $junctionTarget = Join-Path $work 'junction-target'
    [void](New-Item -ItemType Directory -Path $junctionTarget -Force)
    $junctionLink = Join-Path (Join-Path $positiveRoot 'rounds\r001\root') 'link-out'
    & cmd.exe /c mklink /J ('"' + $junctionLink + '"') ('"' + $junctionTarget + '"') | Out-Null
    $junctionCreated = ((Get-Item -LiteralPath $junctionLink -Force).Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0
    $innerJunctionOut = Join-Path $work 'inner-junction-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $positiveRoot + '" -Out "' + $innerJunctionOut + '"')
    $innerJunctionAbsent = -not (Test-Path -LiteralPath $innerJunctionOut)
    Assert-P136Check -Name 'negative-archive-inner-reparse-rejected' -Ok ($junctionCreated -and $probe.exitCode -eq 1 -and $innerJunctionAbsent) -Detail ('exit=' + $probe.exitCode + ' junction=' + $junctionCreated + ' target-unchanged=' + $innerJunctionAbsent + ' stderr=' + $probe.stderr)

    $rootAliasLink = Join-Path $work 'root-alias-link'
    & cmd.exe /c mklink /J ('"' + $rootAliasLink + '"') ('"' + $positiveRoot + '"') | Out-Null
    $rootAliasCreated = ((Get-Item -LiteralPath $rootAliasLink -Force).Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0
    $rootAliasOut = Join-Path $work 'root-alias-out'
    $probe = Invoke-P136ScriptProbe -Shell $primaryShell -ScriptPath $archiveScript -Arguments ('-Root "' + $rootAliasLink + '" -Out "' + $rootAliasOut + '"')
    $rootAliasAbsent = -not (Test-Path -LiteralPath $rootAliasOut)
    Assert-P136Check -Name 'negative-archive-root-alias-rejected' -Ok ($rootAliasCreated -and $probe.exitCode -eq 1 -and $rootAliasAbsent) -Detail ('exit=' + $probe.exitCode + ' alias=' + $rootAliasCreated + ' target-unchanged=' + $rootAliasAbsent + ' stderr=' + $probe.stderr)
} finally {
    if (Test-Path -LiteralPath $work) {
        if ($env:P136_SELFTEST_KEEP_WORK -eq '1') {
            Write-Output ('P136-RIG-SELFTEST-SCRATCH-KEPT root=' + $work)
        } else {
            $removedFiles = 0
            try { $removedFiles = @(Get-ChildItem -LiteralPath $work -Recurse -Force -File -ErrorAction SilentlyContinue).Count } catch { }
            Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
            Write-Output ('P136-RIG-SELFTEST-SCRATCH-CLEANUP root=' + $work + ' removedFiles=' + $removedFiles + ' existsAfter=' + (Test-Path -LiteralPath $work))
        }
    }
}

Write-Output ('P136-RIG-SELFTEST checks=' + $script:Checks + ' failures=' + $script:Failures)
if ($script:Failures -eq 0) {
    Write-Output 'P136-RIG-SELFTEST: PASS'
    exit 0
}
Write-Output 'P136-RIG-SELFTEST: FAIL'
exit 1
