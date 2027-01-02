# Get-P149Verdict.ps1 - independent recomputer/verifier for the P149
# launch-identity / terminal-closure C6 slot process-kill durability evidence
# directory.
#
# It does NOT trust matrix\verdict.json as a source of truth. It recomputes the
# whole verdict from premise.json, payload\*.bin, matrix\plan.json,
# rounds\*\round.json, rounds\*\marker.json, rounds\*\slot.bin and journal.jsonl,
# cross-checks matrix\cut.json and matrix\reconcile.json, and only then compares
# the stored matrix\verdict.json against the recomputed semantic fields. Any
# mismatch, missing artifact, corruption, out-of-set state, orphan, hash/chain
# break or cross-class mixing prints FAIL lines and exits 1.
#
# P149 classification order (fail-closed, matching the Go verifier):
#   1. header magic PRSLOT1\0 and the 16-byte header length;
#   2. uint64le payloadLen class: 0 is absent, even when the file carries an
#      uncommitted payload tail (size > 16) - an uncommitted intermediate state
#      is never corruption;
#   3. payload length bound and exact total length;
#   4. strict JSON object only for a committed slot (payloadLen > 0);
#   5. class-specific binding fields (launch-identity: launchId, requestId,
#      intentRecordHash, recordHash; terminal-closure: requestId, recordHash,
#      intentRecordHash, completionHash) and exact payload fixture bytes/sha;
#      a failure here is corruption;
#   6. cross-record prerequisite binding (the seeded launch-intent or
#      terminal-intent record behind the committed slot) is counted as orphan
#      when missing or mismatched, never as corruption.
#
# The verifier is read-only: it never writes or overwrites verdict.json.
#
# Encoding: UTF-8 with BOM + LF. All comments and messages are English.
#
# JSON parsing limitation: payload objects are parsed with PowerShell
# ConvertFrom-Json, which does NOT reject duplicate object keys (unlike Go
# evidence.Canonicalize strict decoding). This parity limitation is registered
# in the P149 report; the Go verifier is authoritative for strict canonical
# decoding.
#
# Host compatibility: the -DateKind String detection used to keep ISO timestamps
# as strings requires Windows PowerShell 5.1 or PowerShell 7.5+. PowerShell
# 7.0-7.4 lacks -DateKind and will fail closed on timestamp coercion (the
# timestamp fields are validated as strings). Current environments PS 5.1 and
# pwsh 7.7.1 pass. No custom JSON parser is attempted.

[CmdletBinding()]
param(
    [string]$Root = ''
)

$ErrorActionPreference = 'Stop'

$script:P149PremiseName = 'windows-local-ntfs-fixed-c6slot-process-kill-identity-closure'
$script:P149Classes = @('launch-identity', 'terminal-closure')
$script:P149Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P149TotalRounds = 50
$script:P149ClassRounds = 25
$script:P149CellRounds = 5
$script:P149RecordBound = [uint64]1048576
$script:P149PrebuildShape = 'six-slot-contract-prebuild-rig'
$script:P149ProductionWiring = 'not-wired-evidence-only'
$script:P149Failures = New-Object System.Collections.ArrayList

# Fixed out-of-package baseline anchors for the P149 slice. A fixture/premise
# that is internally self-consistent but deviates from these frozen payload and
# record-hash values must fail closed: the verifier never trusts the package
# alone to define its own payload identity.
$script:P149BaselineLaunchIdentityPayloadBytes = 390
$script:P149BaselineLaunchIdentityPayloadSha256 = '80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10'
$script:P149BaselineTerminalClosurePayloadBytes = 519
$script:P149BaselineTerminalClosurePayloadSha256 = 'a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca'
$script:P149BaselineLaunchIdentityIntentRecordHash = 'sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e'
$script:P149BaselineTerminalClosureIntentRecordHash = 'sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824'
$script:P149BaselineTerminalClosureCompletionHash = 'sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c'

# True when a required raw input is missing or unparseable (premise, payload
# fixture, plan, journal, rounds, round.json, marker.json or slot.bin). In that
# case the verifier reports VERDICT: FAIL (input insufficient / cannot
# recompute). Otherwise a completed recomputation whose verdict is unresolved
# prints the failure diagnostics plus the canonical VERDICT unresolved report.
$script:P149InputIncomplete = $false

$script:P149JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P149JsonSupportsDateKind = $true
} catch {
    $script:P149JsonSupportsDateKind = $false
}

$script:P149JsonSupportsNoEnumerate = $false
try {
    $null = ConvertFrom-Json -InputObject '[1]' -NoEnumerate
    $script:P149JsonSupportsNoEnumerate = $true
} catch {
    $script:P149JsonSupportsNoEnumerate = $false
}

# ConvertFrom-P149Json parses JSON with PowerShell ConvertFrom-Json only. It
# does not reject duplicate keys; see the header note for the Go-side strict
# canonical decoding authority.
function ConvertFrom-P149Json {
    param([Parameter(Mandatory = $true)][string]$Text)
    if ($script:P149JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

function Add-P149Failure {
    param([string]$Message)
    [void]$script:P149Failures.Add($Message)
}

function Add-P149RoundFailure {
    param([string]$RoundId, [string]$Message)
    Add-P149Failure ('round ' + $RoundId + ': ' + $Message)
}

function New-P149OrdinalMap {
    return [System.Collections.Hashtable]::new([System.StringComparer]::Ordinal)
}

function Get-P149RequestIdForClass {
    param([string]$Class)
    if ($Class -ceq 'launch-identity') { return 'request-p149-li' }
    if ($Class -ceq 'terminal-closure') { return 'request-p149-tc' }
    return ''
}

function Get-P149LaunchIdForRequest {
    param([string]$RequestId)
    return ('launch-' + $RequestId)
}

function Get-P149ExpectedMechanisms {
    param([string]$Stage)
    if ($Stage -ceq 'slot-created' -or $Stage -ceq 'slot-written') { return @('slot-create-executed') }
    if ($Stage -ceq 'slot-data-synced') { return @('slot-create-executed', 'flush-1-executed') }
    if ($Stage -ceq 'slot-header-written') { return @('slot-create-executed', 'flush-1-executed', 'header-write-executed') }
    if ($Stage -ceq 'slot-header-synced') { return @('slot-create-executed', 'flush-1-executed', 'header-write-executed', 'flush-2-executed') }
    return @()
}

function Test-P149ByteArrayEquals {
    param([byte[]]$Left, [byte[]]$Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    if ($Left.Length -ne $Right.Length) { return $false }
    for ($i = 0; $i -lt $Left.Length; $i++) {
        if ($Left[$i] -ne $Right[$i]) { return $false }
    }
    return $true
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

function Test-P149IsInteger {
    param($Value)
    if ($null -eq $Value) { return $false }
    if ($Value -is [bool]) { return $false }
    return ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [uint32] -or $Value -is [uint64])
}

function Test-P149IsBool {
    param($Value)
    return ($Value -is [bool])
}

function Test-P149IsString {
    param($Value)
    return ($Value -is [string])
}

function Get-P149Prop {
    param($Object, [string]$Name)
    if ($null -eq $Object) { return $null }
    # Property names are matched ordinal case-sensitively, matching Go's exact
    # JSON field/key comparisons.
    foreach ($prop in $Object.PSObject.Properties) {
        if ([string]::Equals([string]$prop.Name, $Name, [System.StringComparison]::Ordinal)) {
            # The comma keeps array values from being unrolled into the pipeline.
            return ,$prop.Value
        }
    }
    return $null
}

function Test-P149HasProp {
    param($Object, [string]$Name)
    if ($null -eq $Object) { return $false }
    foreach ($prop in $Object.PSObject.Properties) {
        if ([string]::Equals([string]$prop.Name, $Name, [System.StringComparison]::Ordinal)) { return $true }
    }
    return $false
}

# Test-P149ExactObjectKeys enforces exact case-sensitive key names: every
# required key must be present and every present key must be required or
# optional. This mirrors the Go verifier's raw key-set checks and makes
# case-mismatched keys fail with an explicit diagnostic.
function Test-P149ExactObjectKeys {
    param($Object, [string[]]$Required, [string[]]$Optional = @(), [string]$Label)
    if ($null -eq $Object -or ($Object -isnot [System.Management.Automation.PSCustomObject])) {
        Add-P149Failure ($Label + ' must be a JSON object')
        return $false
    }
    $allowed = New-P149OrdinalMap
    $missing = New-Object System.Collections.ArrayList
    foreach ($name in $Required) {
        $allowed[$name] = $true
        if (-not (Test-P149HasProp -Object $Object -Name $name)) {
            [void]$missing.Add($name)
        }
    }
    foreach ($name in $Optional) {
        $allowed[$name] = $true
    }
    $unexpected = New-Object System.Collections.ArrayList
    foreach ($prop in $Object.PSObject.Properties) {
        $propName = [string]$prop.Name
        if (-not $allowed.ContainsKey($propName)) {
            [void]$unexpected.Add($propName)
        }
    }
    if ($missing.Count -eq 0 -and $unexpected.Count -eq 0) { return $true }
    $missingText = (@($missing) -join ', ')
    $unexpectedText = (@($unexpected) -join ', ')
    Add-P149Failure ($Label + ' keys mismatch: missing [' + $missingText + '], unexpected [' + $unexpectedText + ']')
    return $false
}

function Test-P149Hex64 {
    param($Value)
    if (-not (Test-P149IsString $Value)) { return $false }
    return ([string]$Value -cmatch '^[0-9a-f]{64}$')
}

function Test-P149HashRef {
    param($Value)
    if (-not (Test-P149IsString $Value)) { return $false }
    return ([string]$Value -cmatch '^sha256:[0-9a-f]{64}$')
}

# Get-P149JsonRootKind classifies the JSON root from the raw trimmed text,
# before any parser can unroll a single-element array into an object or flatten
# a wrapped array.
function Get-P149JsonRootKind {
    param([string]$Text)
    if ($null -eq $Text) { return 'empty' }
    $trimmed = $Text.Trim()
    if ($trimmed.Length -eq 0) { return 'empty' }
    if ($trimmed -ceq 'null') { return 'null' }
    $first = $trimmed[0]
    $last = $trimmed[$trimmed.Length - 1]
    if ($first -eq '{' -and $last -eq '}') { return 'object' }
    if ($first -eq '[' -and $last -eq ']') { return 'array' }
    return 'other'
}

function Read-P149JsonFile {
    param([string]$Path, [string]$Label, [string]$RootShape = 'object')
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        Add-P149Failure ($Label + ' is missing')
        return $null
    }
    try {
        $bytes = [System.IO.File]::ReadAllBytes($Path)
        if ($bytes.Length -eq 0) {
            Add-P149Failure ($Label + ' is empty')
            return $null
        }
        $text = [System.Text.Encoding]::UTF8.GetString($bytes)
        if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
        $trimmedText = $text.Trim()
        if ($trimmedText.Length -eq 0) {
            Add-P149Failure ($Label + ' is empty')
            return $null
        }
        $rootKind = Get-P149JsonRootKind -Text $trimmedText
        if ($rootKind -eq 'null') {
            Add-P149Failure ($Label + ' is JSON null')
            return $null
        }
        if ($RootShape -eq 'object') {
            if ($rootKind -ne 'object') {
                Add-P149Failure ($Label + ' root must be a JSON object')
                return $null
            }
            $parsedObject = ConvertFrom-P149Json -Text $trimmedText
            if ($null -eq $parsedObject) {
                Add-P149Failure ($Label + ' is JSON null')
                return $null
            }
            if ($parsedObject -isnot [System.Management.Automation.PSCustomObject]) {
                Add-P149Failure ($Label + ' must be a JSON object')
                return $null
            }
            return $parsedObject
        }
        if ($RootShape -eq 'array') {
            if ($rootKind -ne 'array') {
                Add-P149Failure ($Label + ' root must be a JSON array')
                return $null
            }
            $inner = $trimmedText.Substring(1, $trimmedText.Length - 2).Trim()
            if ($inner.Length -gt 0 -and $inner[0] -ne '{') {
                Add-P149Failure ($Label + ' root must be a JSON array of objects')
                return $null
            }
            $parsedArray = $null
            if ($script:P149JsonSupportsDateKind -and $script:P149JsonSupportsNoEnumerate) {
                $parsedArray = ConvertFrom-Json -InputObject $trimmedText -DateKind String -NoEnumerate
            } elseif ($script:P149JsonSupportsDateKind) {
                $parsedArray = $trimmedText | ConvertFrom-Json -DateKind String
            } elseif ($script:P149JsonSupportsNoEnumerate) {
                $parsedArray = ConvertFrom-Json -InputObject $trimmedText -NoEnumerate
            } else {
                $parsedArray = $trimmedText | ConvertFrom-Json
            }
            if ($null -eq $parsedArray) {
                Add-P149Failure ($Label + ' is JSON null')
                return $null
            }
            if (-not ($parsedArray -is [System.Array])) {
                Add-P149Failure ($Label + ' root must be a JSON array')
                return $null
            }
            foreach ($item in @($parsedArray)) {
                if ($null -eq $item -or ($item -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P149Failure ($Label + ' root must be a JSON array of objects')
                    return $null
                }
            }
            return ,$parsedArray
        }
        Add-P149Failure ($Label + ' root shape is not supported')
        return $null
    } catch {
        Add-P149Failure ($Label + ' could not be parsed as JSON: ' + $_.Exception.Message)
        return $null
    }
}

function Get-P149StageIndex {
    param([string]$Stage)
    for ($i = 0; $i -lt $script:P149Stages.Length; $i++) {
        if ($script:P149Stages[$i] -ceq $Stage) { return $i }
    }
    return -1
}

function Get-P149AllowedState {
    param([string]$Stage)
    if ($Stage -ceq 'slot-created' -or $Stage -ceq 'slot-written' -or $Stage -ceq 'slot-data-synced') { return 'absent' }
    if ($Stage -ceq 'slot-header-written' -or $Stage -ceq 'slot-header-synced') { return 'dispatched-unknown' }
    return ''
}

function Test-P149StringArrayEquals {
    param($Value, [string[]]$Expected, [string]$Label)
    if ($null -eq $Value -or -not ($Value -is [System.Array])) {
        Add-P149Failure ($Label + ' must be a JSON array')
        return $false
    }
    $items = @($Value)
    if ($items.Count -ne $Expected.Length) {
        Add-P149Failure ($Label + ' length = ' + $items.Count + ', want ' + $Expected.Length)
        return $false
    }
    $allOk = $true
    for ($i = 0; $i -lt $Expected.Length; $i++) {
        if (-not (Test-P149IsString $items[$i])) {
            Add-P149Failure ($Label + ' item ' + $i + ' must be a JSON string')
            $allOk = $false
        } elseif (-not [string]::Equals([string]$items[$i], [string]$Expected[$i], [System.StringComparison]::Ordinal)) {
            Add-P149Failure ($Label + ' item ' + $i + ' = ' + $items[$i] + ', want ' + $Expected[$i])
            $allOk = $false
        }
    }
    return $allOk
}

# Test-P149TraceBinding requires an exact contiguous prefix: the trace length
# must be cutIndex+1 and every item must equal stages[i]. Skipping a stage is
# never a valid prefix.
function Test-P149TraceBinding {
    param($Trace, [string]$Cut)
    if ($null -eq $Trace -or -not ($Trace -is [System.Array])) { return $false }
    $items = @($Trace)
    $cutIndex = Get-P149StageIndex -Stage $Cut
    if ($cutIndex -lt 0) { return $false }
    if ($items.Count -ne ($cutIndex + 1)) { return $false }
    for ($i = 0; $i -le $cutIndex; $i++) {
        if (-not (Test-P149IsString $items[$i])) { return $false }
        if (-not [string]::Equals([string]$items[$i], $script:P149Stages[$i], [System.StringComparison]::Ordinal)) { return $false }
    }
    return $true
}

function Test-P149SameStringArray {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    if (-not ($Left -is [System.Array]) -or -not ($Right -is [System.Array])) { return $false }
    $leftItems = @($Left)
    $rightItems = @($Right)
    if ($leftItems.Count -ne $rightItems.Count) { return $false }
    for ($i = 0; $i -lt $leftItems.Count; $i++) {
        if (-not (Test-P149IsString $leftItems[$i]) -or -not (Test-P149IsString $rightItems[$i])) { return $false }
        if (-not [string]::Equals([string]$leftItems[$i], [string]$rightItems[$i], [System.StringComparison]::Ordinal)) { return $false }
    }
    return $true
}

function Test-P149MechanismEvidenceOK {
    param($Stage, $Trace, $Mechanisms)
    if (-not (Test-P149TraceBinding -Trace $Trace -Cut ([string]$Stage))) { return $false }
    $expected = @(Get-P149ExpectedMechanisms -Stage ([string]$Stage))
    return (Test-P149SameStringArray -Left $Mechanisms -Right $expected)
}

# Get-P149FixtureFields parses one frozen payload fixture (payload\<class>.bin)
# and returns its class-specific binding fields. It is the PowerShell mirror of
# the Go p149ParseFixture helper.
function Get-P149FixtureFields {
    param([string]$Class, [byte[]]$Payload)
    if ($null -eq $Payload -or $Payload.Length -eq 0) { return $null }
    $strictUtf8 = New-Object System.Text.UTF8Encoding($false, $true)
    try {
        $text = $strictUtf8.GetString($Payload)
    } catch {
        return $null
    }
    if ((Get-P149JsonRootKind -Text $text) -ne 'object') { return $null }
    $parsed = $null
    try {
        $parsed = ConvertFrom-P149Json -Text $text
    } catch {
        return $null
    }
    if ($null -eq $parsed -or ($parsed -isnot [System.Management.Automation.PSCustomObject])) { return $null }
    $recordHash = Get-P149Prop $parsed 'recordHash'
    if (-not (Test-P149HashRef $recordHash)) { return $null }
    $fields = [ordered]@{
        recordHash       = [string]$recordHash
        launchId         = ''
        requestId        = ''
        intentRecordHash = ''
        completionHash   = ''
    }
    if ($Class -ceq 'launch-identity') {
        $identity = Get-P149Prop $parsed 'identity'
        if ($null -eq $identity -or ($identity -isnot [System.Management.Automation.PSCustomObject])) { return $null }
        $launchId = Get-P149Prop $identity 'launchId'
        $requestId = Get-P149Prop $identity 'requestId'
        $intentHash = Get-P149Prop $identity 'intentRecordHash'
        if (-not (Test-P149IsString $launchId) -or ([string]$launchId).Length -eq 0) { return $null }
        if (-not (Test-P149IsString $requestId) -or ([string]$requestId).Length -eq 0) { return $null }
        if (-not (Test-P149HashRef $intentHash)) { return $null }
        $fields.launchId = [string]$launchId
        $fields.requestId = [string]$requestId
        $fields.intentRecordHash = [string]$intentHash
    } else {
        $closure = Get-P149Prop $parsed 'closure'
        if ($null -eq $closure -or ($closure -isnot [System.Management.Automation.PSCustomObject])) { return $null }
        $requestId = Get-P149Prop $closure 'requestId'
        $intentHash = Get-P149Prop $closure 'intentRecordHash'
        $completionHash = Get-P149Prop $closure 'completionHash'
        if (-not (Test-P149IsString $requestId) -or ([string]$requestId).Length -eq 0) { return $null }
        if (-not (Test-P149HashRef $intentHash)) { return $null }
        if (-not (Test-P149HashRef $completionHash)) { return $null }
        $fields.requestId = [string]$requestId
        $fields.intentRecordHash = [string]$intentHash
        $fields.completionHash = [string]$completionHash
    }
    return [pscustomobject]$fields
}

# Set-P149FixtureUnavailable marks a class whose frozen payload fixture is
# missing or unparseable. The class recomputation is input-incomplete, and the
# fixture comparison basis is unavailable; a structurally valid committed slot
# must never be counted as corruption merely because it cannot be compared to
# the missing fixture. The premise record-hash bindings remain the basis for
# the remaining binding/orphan checks.
function Set-P149FixtureUnavailable {
    param($Entry, [string]$Class, $PremiseObject)
    $Entry.fixtureUnavailable = $true
    if ($Class -ceq 'launch-identity') {
        $premiseIntent = Get-P149Prop $PremiseObject 'launchIdentityIntentRecordHash'
        if (Test-P149HashRef $premiseIntent) { $Entry.intentHash = [string]$premiseIntent }
    } else {
        $premiseIntent = Get-P149Prop $PremiseObject 'terminalClosureIntentRecordHash'
        if (Test-P149HashRef $premiseIntent) { $Entry.intentHash = [string]$premiseIntent }
        $premiseCompletion = Get-P149Prop $PremiseObject 'terminalClosureCompletionHash'
        if (Test-P149HashRef $premiseCompletion) { $Entry.completionHash = [string]$premiseCompletion }
    }
}

# Get-P149SlotClassification is the independent raw slot validator. It derives
# the observed state from the exact slot.bin bytes in the frozen order: magic,
# length class, total length, strict JSON only for a committed slot, then the
# class-specific field binding and the frozen payload fixture bytes/sha.
# payloadLen 0 is absent even when the file carries an uncommitted payload tail
# (size > 16); a committed slot must match the class fixture byte for byte.
# When the fixture is unavailable (missing or unparseable -> input incomplete),
# all intrinsic slot checks still run, the unavailable fixture-original byte
# comparison is skipped, and the committed slot payload is still checked
# against the fixed out-of-package P149 baseline bytes/SHA-256; a baseline
# mismatch is provable corruption.
function Get-P149SlotClassification {
    param(
        [byte[]]$Raw,
        [string]$Class,
        [string]$RequestId,
        [byte[]]$PayloadFixture,
        [string]$IntentHash,
        [string]$CompletionHash,
        [string]$PayloadSha256,
        $FixtureFields,
        [bool]$FixtureUnavailable = $false
    )
    $result = [ordered]@{
        headerMagicOk    = $false
        headerPayloadLen = [uint64]0
        state            = 'corruption'
        found            = $false
        decodeOk         = $false
        corruption       = $true
        detail           = ''
    }
    if ($null -eq $Raw) { $Raw = New-Object byte[] 0 }
    if ($Raw.Length -lt 16) {
        $result.detail = 'slot.bin is shorter than the 16-byte header'
        return [pscustomobject]$result
    }
    $magic = [byte[]](0x50, 0x52, 0x53, 0x4C, 0x4F, 0x54, 0x31, 0x00)
    $magicOk = $true
    for ($i = 0; $i -lt 8; $i++) {
        if ($Raw[$i] -ne $magic[$i]) { $magicOk = $false }
    }
    $result.headerMagicOk = $magicOk
    $payloadLen = [System.BitConverter]::ToUInt64($Raw, 8)
    $result.headerPayloadLen = $payloadLen
    if (-not $magicOk) {
        $result.detail = 'slot magic mismatch'
        return [pscustomobject]$result
    }
    if ($payloadLen -eq [uint64]0) {
        $result.state = 'absent'
        $result.found = $false
        $result.decodeOk = $false
        $result.corruption = $false
        return [pscustomobject]$result
    }
    if ($payloadLen -gt $script:P149RecordBound) {
        $result.detail = 'slot payload length exceeds the record bound'
        return [pscustomobject]$result
    }
    $expectedTotal = [int64]16 + [int64]$payloadLen
    if ([int64]$Raw.Length -ne $expectedTotal) {
        $result.detail = ('slot size ' + $Raw.Length + ' does not match header payload length ' + $payloadLen)
        return [pscustomobject]$result
    }
    $length = [int]$payloadLen
    $payload = New-Object byte[] $length
    [System.Array]::Copy($Raw, 16, $payload, 0, $length)
    $strictUtf8 = New-Object System.Text.UTF8Encoding($false, $true)
    try {
        $text = $strictUtf8.GetString($payload)
    } catch {
        $result.detail = 'slot payload is not valid UTF-8'
        return [pscustomobject]$result
    }
    if ((Get-P149JsonRootKind -Text $text) -ne 'object') {
        $result.detail = 'slot payload is not a JSON object'
        return [pscustomobject]$result
    }
    $parsed = $null
    try {
        $parsed = ConvertFrom-P149Json -Text $text
    } catch {
        $result.detail = ('slot payload is not a parseable JSON object: ' + $_.Exception.Message)
        return [pscustomobject]$result
    }
    if ($null -eq $parsed -or ($parsed -isnot [System.Management.Automation.PSCustomObject])) {
        $result.detail = 'slot payload is not a JSON object'
        return [pscustomobject]$result
    }
    if (($null -eq $FixtureFields) -and (-not $FixtureUnavailable)) {
        $result.detail = 'frozen class payload fixture is invalid'
        return [pscustomobject]$result
    }
    $recordHash = Get-P149Prop $parsed 'recordHash'
    if (-not (Test-P149HashRef $recordHash)) {
        $result.detail = 'slot payload recordHash is not a valid hash reference'
        return [pscustomobject]$result
    }
    if (-not $FixtureUnavailable) {
        if (-not [string]::Equals([string]$recordHash, [string]$FixtureFields.recordHash, [System.StringComparison]::Ordinal)) {
            $result.detail = 'slot payload recordHash does not match the frozen fixture recordHash'
            return [pscustomobject]$result
        }
    }
    if ($Class -ceq 'launch-identity') {
        $identity = Get-P149Prop $parsed 'identity'
        if ($null -eq $identity -or ($identity -isnot [System.Management.Automation.PSCustomObject])) {
            $result.detail = 'slot payload identity is not a JSON object'
            return [pscustomobject]$result
        }
        $launchId = Get-P149Prop $identity 'launchId'
        if (-not (Test-P149IsString $launchId) -or (-not [string]::Equals([string]$launchId, (Get-P149LaunchIdForRequest -RequestId $RequestId), [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload launchId does not bind the derived launchId'
            return [pscustomobject]$result
        }
        $boundRequestId = Get-P149Prop $identity 'requestId'
        if (-not (Test-P149IsString $boundRequestId) -or (-not [string]::Equals([string]$boundRequestId, $RequestId, [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload identity requestId does not bind the round requestId'
            return [pscustomobject]$result
        }
        $payloadIntentRecordHash = Get-P149Prop $identity 'intentRecordHash'
        if ($FixtureUnavailable -and [string]::IsNullOrEmpty($IntentHash)) {
            if (-not (Test-P149HashRef $payloadIntentRecordHash)) {
                $result.detail = 'slot payload identity intentRecordHash is not a valid hash reference'
                return [pscustomobject]$result
            }
        } elseif (-not (Test-P149IsString $payloadIntentRecordHash) -or (-not [string]::Equals([string]$payloadIntentRecordHash, $IntentHash, [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload identity intentRecordHash does not match the premise intent record hash'
            return [pscustomobject]$result
        }
    } else {
        $closure = Get-P149Prop $parsed 'closure'
        if ($null -eq $closure -or ($closure -isnot [System.Management.Automation.PSCustomObject])) {
            $result.detail = 'slot payload closure is not a JSON object'
            return [pscustomobject]$result
        }
        $boundRequestId = Get-P149Prop $closure 'requestId'
        if (-not (Test-P149IsString $boundRequestId) -or (-not [string]::Equals([string]$boundRequestId, $RequestId, [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload closure requestId does not bind the round requestId'
            return [pscustomobject]$result
        }
        $payloadIntentRecordHash = Get-P149Prop $closure 'intentRecordHash'
        if ($FixtureUnavailable -and [string]::IsNullOrEmpty($IntentHash)) {
            if (-not (Test-P149HashRef $payloadIntentRecordHash)) {
                $result.detail = 'slot payload closure intentRecordHash is not a valid hash reference'
                return [pscustomobject]$result
            }
        } elseif (-not (Test-P149IsString $payloadIntentRecordHash) -or (-not [string]::Equals([string]$payloadIntentRecordHash, $IntentHash, [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload closure intentRecordHash does not match the premise intent record hash'
            return [pscustomobject]$result
        }
        $payloadCompletionHash = Get-P149Prop $closure 'completionHash'
        if ($FixtureUnavailable -and [string]::IsNullOrEmpty($CompletionHash)) {
            if (-not (Test-P149HashRef $payloadCompletionHash)) {
                $result.detail = 'slot payload closure completionHash is not a valid hash reference'
                return [pscustomobject]$result
            }
        } elseif (-not (Test-P149IsString $payloadCompletionHash) -or (-not [string]::Equals([string]$payloadCompletionHash, $CompletionHash, [System.StringComparison]::Ordinal))) {
            $result.detail = 'slot payload closure completionHash does not match the premise completion hash'
            return [pscustomobject]$result
        }
    }
    if ($FixtureUnavailable) {
        # The package payload fixture is missing or unparseable (input
        # incomplete), so the fixture-original byte comparison is skipped.
        # The fixed out-of-package baseline anchors (length and SHA-256) are
        # still authoritative for a committed slot: a payload that deviates
        # from the fixed per-class baseline is provable corruption.
        $baselineBytes = [int64]$script:P149BaselineTerminalClosurePayloadBytes
        $baselineSha = [string]$script:P149BaselineTerminalClosurePayloadSha256
        if ($Class -ceq 'launch-identity') {
            $baselineBytes = [int64]$script:P149BaselineLaunchIdentityPayloadBytes
            $baselineSha = [string]$script:P149BaselineLaunchIdentityPayloadSha256
        }
        if ([int64]$payload.Length -ne $baselineBytes) {
            $result.detail = 'slot payload bytes do not match the fixed P149 baseline'
            return [pscustomobject]$result
        }
        if (-not [string]::Equals((Get-P149Sha256Hex -Bytes $payload), $baselineSha, [System.StringComparison]::Ordinal)) {
            $result.detail = 'slot payload sha256 does not match the fixed P149 baseline'
            return [pscustomobject]$result
        }
        # The slot is structurally valid, matches the fixed baseline, and is
        # committed; an unavailable fixture comparison basis must not be
        # classified as slot corruption.
        $result.state = 'dispatched-unknown'
        $result.found = $true
        $result.decodeOk = $true
        $result.corruption = $false
        return [pscustomobject]$result
    }
    if ($null -eq $PayloadFixture -or $PayloadFixture.Length -le 16) {
        $result.detail = 'frozen class payload fixture is invalid'
        return [pscustomobject]$result
    }
    if (-not (Test-P149ByteArrayEquals -Left $payload -Right $PayloadFixture)) {
        $result.detail = 'slot payload bytes do not match the frozen class payload fixture'
        return [pscustomobject]$result
    }
    if (-not [string]::Equals((Get-P149Sha256Hex -Bytes $payload), $PayloadSha256, [System.StringComparison]::Ordinal)) {
        $result.detail = 'slot payload sha256 does not match the premise payload sha256'
        return [pscustomobject]$result
    }
    $result.state = 'dispatched-unknown'
    $result.found = $true
    $result.decodeOk = $true
    $result.corruption = $false
    return [pscustomobject]$result
}

# Test-P149IndependentSlotCorruption classifies slot.bin bytes for corruption
# even when round.json is missing or not an object. It returns $true and
# records the failure when the slot exists and classifies as corruption.
function Test-P149IndependentSlotCorruption {
    param([string]$RoundDir, [string]$RoundId, [string]$Class, $PayloadInfo)
    $slotPath = Join-Path $RoundDir 'slot.bin'
    if (-not (Test-Path -LiteralPath $slotPath -PathType Leaf)) { return $false }
    $slotBytes = [System.IO.File]::ReadAllBytes($slotPath)
    $requestId = Get-P149RequestIdForClass -Class $Class
    $classification = Get-P149SlotClassification -Raw $slotBytes -Class $Class -RequestId $requestId -PayloadFixture $PayloadInfo.fixture -IntentHash $PayloadInfo.intentHash -CompletionHash $PayloadInfo.completionHash -PayloadSha256 $PayloadInfo.sha -FixtureFields $PayloadInfo.fixtureFields -FixtureUnavailable ([bool]$PayloadInfo.fixtureUnavailable)
    if (-not [bool]$classification.corruption) { return $false }
    Add-P149RoundFailure $RoundId ('slot.bin classified corruption fail-closed: ' + [string]$classification.detail)
    return $true
}

function Read-P149Journal {
    param([string]$Path)
    $result = [ordered]@{
        entries = (New-Object System.Collections.ArrayList)
        count   = 0
        inputOk = $true
    }
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        Add-P149Failure 'journal.jsonl is missing'
        $result.inputOk = $false
        return $result
    }
    $raw = [System.IO.File]::ReadAllBytes($Path)
    if ($raw.Length -eq 0) {
        Add-P149Failure 'journal.jsonl is empty'
        $result.inputOk = $false
        return $result
    }
    if ($raw[$raw.Length - 1] -ne 10) {
        Add-P149Failure 'journal.jsonl must end with LF'
    }
    $lines = New-Object System.Collections.ArrayList
    $start = 0
    for ($i = 0; $i -lt $raw.Length; $i++) {
        if ($raw[$i] -eq 10) {
            $length = $i - $start
            $line = New-Object byte[] $length
            if ($length -gt 0) { [System.Array]::Copy($raw, $start, $line, 0, $length) }
            [void]$lines.Add($line)
            $start = $i + 1
        }
    }
    if ($start -lt $raw.Length) {
        $length = $raw.Length - $start
        $line = New-Object byte[] $length
        [System.Array]::Copy($raw, $start, $line, 0, $length)
        [void]$lines.Add($line)
    }
    $result.count = $lines.Count
    if ($lines.Count -ne $script:P149TotalRounds) {
        Add-P149Failure ('journal.jsonl must contain exactly ' + $script:P149TotalRounds + ' lines, got ' + $lines.Count)
    }
    $prevHash = ('0' * 64)
    for ($i = 0; $i -lt $lines.Count; $i++) {
        $lineBytes = $lines[$i]
        $lineNumber = $i + 1
        if ($lineBytes.Length -eq 0) {
            Add-P149Failure ('journal line ' + $lineNumber + ' is empty')
            $prevHash = Get-P149Sha256Hex -Bytes $lineBytes
            continue
        }
        $text = [System.Text.Encoding]::UTF8.GetString($lineBytes)
        if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
        if ((Get-P149JsonRootKind -Text $text) -ne 'object') {
            Add-P149Failure ('journal line ' + $lineNumber + ' is not a JSON object')
            $result.inputOk = $false
            $prevHash = Get-P149Sha256Hex -Bytes $lineBytes
            continue
        }
        $entry = $null
        try {
            $entry = ConvertFrom-P149Json -Text $text
        } catch {
            Add-P149Failure ('journal line ' + $lineNumber + ' is not valid JSON: ' + $_.Exception.Message)
            $result.inputOk = $false
            $prevHash = Get-P149Sha256Hex -Bytes $lineBytes
            continue
        }
        if ($null -eq $entry -or ($entry -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149Failure ('journal line ' + $lineNumber + ' is not a JSON object')
            $result.inputOk = $false
            $prevHash = Get-P149Sha256Hex -Bytes $lineBytes
            continue
        }
        [void](Test-P149ExactObjectKeys -Object $entry -Required @('seq', 'roundId', 'class', 'stage', 'pid', 'markerSha256', 'slotSha256', 'roundSha256', 'prev') -Label ('journal line ' + $lineNumber))
        $seq = Get-P149Prop $entry 'seq'
        if (-not (Test-P149IsInteger $seq)) {
            Add-P149Failure ('journal line ' + $lineNumber + ' seq must be a JSON integer')
        } elseif ([int64]$seq -ne [int64]$lineNumber) {
            Add-P149Failure ('journal line ' + $lineNumber + ' seq must be ' + $lineNumber)
        }
        $prev = Get-P149Prop $entry 'prev'
        if (-not (Test-P149Hex64 $prev)) {
            Add-P149Failure ('journal line ' + $lineNumber + ' prev is not a 64-char lowercase hex string')
        } elseif (-not [string]::Equals([string]$prev, $prevHash, [System.StringComparison]::Ordinal)) {
            Add-P149Failure ('journal line ' + $lineNumber + ' prev hash chain break')
        }
        foreach ($field in @('roundId', 'class', 'stage')) {
            $value = Get-P149Prop $entry $field
            if (-not (Test-P149IsString $value)) {
                Add-P149Failure ('journal line ' + $lineNumber + ' ' + $field + ' must be a non-empty string')
            } elseif (([string]$value).Length -eq 0) {
                Add-P149Failure ('journal line ' + $lineNumber + ' ' + $field + ' must be a non-empty string')
            }
        }
        $pidValue = Get-P149Prop $entry 'pid'
        if (-not (Test-P149IsInteger $pidValue)) {
            Add-P149Failure ('journal line ' + $lineNumber + ' pid must be a JSON integer')
        } elseif ([int64]$pidValue -le 0) {
            Add-P149Failure ('journal line ' + $lineNumber + ' pid must be a positive integer')
        }
        foreach ($field in @('markerSha256', 'slotSha256', 'roundSha256')) {
            $value = Get-P149Prop $entry $field
            if (-not (Test-P149Hex64 $value)) {
                Add-P149Failure ('journal line ' + $lineNumber + ' ' + $field + ' is not a 64-char lowercase hex string')
            }
        }
        [void]$result.entries.Add([pscustomobject]@{ entry = $entry; raw = $lineBytes; index = $i })
        $prevHash = Get-P149Sha256Hex -Bytes $lineBytes
    }
    return $result
}

function Assert-P149Field {
    param($Object, [string]$Name, $Expected, [string]$Kind, [string]$Label)
    if ($null -eq $Object -or -not (Test-P149HasProp $Object $Name)) {
        Add-P149Failure ($Label + '.' + $Name + ' is missing')
        return
    }
    $value = Get-P149Prop $Object $Name
    if ($Kind -eq 'int') {
        if (-not (Test-P149IsInteger $value)) {
            Add-P149Failure ($Label + '.' + $Name + ' must be a JSON integer')
            return
        }
        if ([int64]$value -ne [int64]$Expected) {
            Add-P149Failure ($Label + '.' + $Name + ' = ' + $value + ', recomputed ' + $Expected)
        }
        return
    }
    if ($Kind -eq 'bool') {
        if (-not (Test-P149IsBool $value)) {
            Add-P149Failure ($Label + '.' + $Name + ' must be a JSON boolean')
            return
        }
        if ([bool]$value -ne [bool]$Expected) {
            Add-P149Failure ($Label + '.' + $Name + ' = ' + $value.ToString().ToLowerInvariant() + ', recomputed ' + ([bool]$Expected).ToString().ToLowerInvariant())
        }
        return
    }
    if ($Kind -eq 'string') {
        if (-not (Test-P149IsString $value)) {
            Add-P149Failure ($Label + '.' + $Name + ' must be a JSON string')
            return
        }
        if (-not [string]::Equals([string]$value, [string]$Expected, [System.StringComparison]::Ordinal)) {
            Add-P149Failure ($Label + '.' + $Name + ' = ' + $value + ', recomputed ' + $Expected)
        }
        return
    }
    Add-P149Failure ($Label + '.' + $Name + ' has unknown expected kind ' + $Kind)
}

function Assert-P149ClassField {
    param($ClassObject, [string]$ClassName, [string]$Name, $Expected, [string]$Kind)
    if ($null -eq $ClassObject -or ($ClassObject -isnot [System.Management.Automation.PSCustomObject])) {
        Add-P149Failure ('verdict.classes.' + $ClassName + ' must be a JSON object')
        return
    }
    Assert-P149Field -Object $ClassObject -Name $Name -Expected $Expected -Kind $Kind -Label ('verdict.classes.' + $ClassName)
}

function Format-P149Bool {
    param([bool]$Value)
    if ($Value) { return 'true' }
    return 'false'
}

function Write-P149VerdictReport {
    param($VerdictClasses, $ClassStats, [bool]$DiscriminationGateValue, $GlobalChecks, [string]$TopVerdictValue)
    foreach ($class in $script:P149Classes) {
        $vc = $VerdictClasses[$class]
        Write-Output ('CLASS ' + $class + ': rounds=' + $vc.roundsObserved + '/' + $vc.roundsPlanned +
            ' A=' + (Format-P149Bool -Value $vc.requirementA) +
            ' B=' + (Format-P149Bool -Value $vc.requirementB) +
            ' C=' + (Format-P149Bool -Value $vc.requirementC) +
            ' neg=' + $vc.negativeControlsPassed + '/' + $vc.negativeControlsTotal +
            ' pos=' + $vc.positiveControlsPassed + '/' + $vc.positiveControlsTotal +
            ' mech=' + $vc.mechanismHeaderWritten + '/' + $vc.mechanismHeaderSynced +
            ' counterexamples=' + [int]$ClassStats[$class].counterexamples +
            ' verdict=' + $vc.verdict)
    }
    Write-Output ('GATE discriminationGate=' + (Format-P149Bool -Value $DiscriminationGateValue) +
        ' totalRounds=' + $GlobalChecks.totalRounds +
        ' corruption=' + $GlobalChecks.corruption +
        ' orphans=' + $GlobalChecks.orphans +
        ' journalBindings=' + $GlobalChecks.journalBindings +
        ' premiseSatisfied=' + (Format-P149Bool -Value $GlobalChecks.premiseSatisfied))
    Write-Output ('VERDICT ' + $TopVerdictValue)
}

function Exit-P149WithFailures {
    foreach ($failure in $script:P149Failures) {
        Write-Output ('FAIL: ' + $failure)
    }
    Write-Output ('VERDICT: FAIL (' + $script:P149Failures.Count + ' failures)')
    exit 1
}

try {
    if ([string]::IsNullOrWhiteSpace($Root)) {
        Add-P149Failure '-Root is required'
        Exit-P149WithFailures
    }
    if (-not (Test-Path -LiteralPath $Root -PathType Container)) {
        Add-P149Failure ('-Root directory does not exist: ' + $Root)
        Exit-P149WithFailures
    }
    $rootFull = [System.IO.Path]::GetFullPath($Root)

    # ------------------------------------------------------------------
    # premise.json (hardcoded expected constants, never trusted blindly)
    # ------------------------------------------------------------------
    $premiseSatisfied = $true
    $premisePayloadByClass = New-P149OrdinalMap
    foreach ($class in $script:P149Classes) {
        $premisePayloadByClass[$class] = @{
            ok                 = $false
            bytes              = [int64]0
            sha                = ''
            fixture            = $null
            fixtureFields      = $null
            intentHash         = ''
            completionHash     = ''
            fixtureUnavailable = $false
        }
    }
    $premise = Read-P149JsonFile -Path (Join-Path $rootFull 'premise.json') -Label 'premise.json'
    if ($null -eq $premise) {
        $premiseSatisfied = $false
        $script:P149InputIncomplete = $true
    } elseif ($premise -isnot [System.Management.Automation.PSCustomObject]) {
        Add-P149Failure 'premise.json must be a JSON object'
        $premiseSatisfied = $false
        $script:P149InputIncomplete = $true
    } else {
        if (-not (Test-P149ExactObjectKeys -Object $premise -Required @('schema', 'platform', 'premise', 'buildTags', 'volume', 'injection', 'powerLossCovered', 'roundsPerCell', 'classes', 'stages', 'prebuildShape', 'productionWiring', 'launchIdentityPayloadBytes', 'launchIdentityPayloadSha256', 'terminalClosurePayloadBytes', 'terminalClosurePayloadSha256', 'launchIdentityIntentRecordHash', 'terminalClosureIntentRecordHash', 'terminalClosureCompletionHash') -Label 'premise.json')) {
            $premiseSatisfied = $false
        }
        $schema = Get-P149Prop $premise 'schema'
        if (-not (Test-P149IsString $schema)) {
            Add-P149Failure 'premise.json schema must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$schema, 'proofrail.p149.premise.v1', [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json schema must be proofrail.p149.premise.v1'
            $premiseSatisfied = $false
        }
        $platform = Get-P149Prop $premise 'platform'
        if (-not (Test-P149IsString $platform)) {
            Add-P149Failure 'premise.json platform must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$platform, 'windows', [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json platform must be windows'
            $premiseSatisfied = $false
        }
        $premiseName = Get-P149Prop $premise 'premise'
        if (-not (Test-P149IsString $premiseName)) {
            Add-P149Failure 'premise.json premise must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$premiseName, $script:P149PremiseName, [System.StringComparison]::Ordinal)) {
            Add-P149Failure ('premise.json premise must be ' + $script:P149PremiseName)
            $premiseSatisfied = $false
        }
        $injection = Get-P149Prop $premise 'injection'
        if (-not (Test-P149IsString $injection)) {
            Add-P149Failure 'premise.json injection must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$injection, 'process-kill', [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json injection must be process-kill'
            $premiseSatisfied = $false
        }
        $powerLoss = Get-P149Prop $premise 'powerLossCovered'
        if (-not (Test-P149IsBool $powerLoss)) {
            Add-P149Failure 'premise.json powerLossCovered must be a JSON boolean'
            $premiseSatisfied = $false
        } elseif ([bool]$powerLoss -ne $false) {
            Add-P149Failure 'premise.json powerLossCovered must be false'
            $premiseSatisfied = $false
        }
        $roundsPerCell = Get-P149Prop $premise 'roundsPerCell'
        if (-not (Test-P149IsInteger $roundsPerCell)) {
            Add-P149Failure 'premise.json roundsPerCell must be a JSON integer'
            $premiseSatisfied = $false
        } elseif ([int64]$roundsPerCell -ne [int64]$script:P149CellRounds) {
            Add-P149Failure 'premise.json roundsPerCell must be 5'
            $premiseSatisfied = $false
        }
        $prebuildShape = Get-P149Prop $premise 'prebuildShape'
        if (-not (Test-P149IsString $prebuildShape)) {
            Add-P149Failure 'premise.json prebuildShape must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$prebuildShape, $script:P149PrebuildShape, [System.StringComparison]::Ordinal)) {
            Add-P149Failure ('premise.json prebuildShape must be ' + $script:P149PrebuildShape)
            $premiseSatisfied = $false
        }
        $productionWiring = Get-P149Prop $premise 'productionWiring'
        if (-not (Test-P149IsString $productionWiring)) {
            Add-P149Failure 'premise.json productionWiring must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$productionWiring, $script:P149ProductionWiring, [System.StringComparison]::Ordinal)) {
            Add-P149Failure ('premise.json productionWiring must be ' + $script:P149ProductionWiring)
            $premiseSatisfied = $false
        }
        if (-not (Test-P149StringArrayEquals -Value (Get-P149Prop $premise 'buildTags') -Expected @('p149native', 'c6slot') -Label 'premise.json buildTags')) {
            $premiseSatisfied = $false
        }
        if (-not (Test-P149StringArrayEquals -Value (Get-P149Prop $premise 'classes') -Expected $script:P149Classes -Label 'premise.json classes')) {
            $premiseSatisfied = $false
        }
        if (-not (Test-P149StringArrayEquals -Value (Get-P149Prop $premise 'stages') -Expected $script:P149Stages -Label 'premise.json stages')) {
            $premiseSatisfied = $false
        }
        $volume = Get-P149Prop $premise 'volume'
        if ($null -eq $volume -or ($volume -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149Failure 'premise.json volume must be a JSON object'
            $premiseSatisfied = $false
        } else {
            if (-not (Test-P149ExactObjectKeys -Object $volume -Required @('satisfied', 'driveType', 'filesystem', 'local') -Label 'premise.json volume')) {
                $premiseSatisfied = $false
            }
            $satisfied = Get-P149Prop $volume 'satisfied'
            $driveType = Get-P149Prop $volume 'driveType'
            $filesystem = Get-P149Prop $volume 'filesystem'
            $local = Get-P149Prop $volume 'local'
            if (-not (Test-P149IsBool $satisfied)) {
                Add-P149Failure 'premise.json volume.satisfied must be a JSON boolean'
                $premiseSatisfied = $false
            } elseif ([bool]$satisfied -ne $true) {
                Add-P149Failure 'premise.json volume.satisfied must be true'
                $premiseSatisfied = $false
            }
            if (-not (Test-P149IsString $driveType)) {
                Add-P149Failure 'premise.json volume.driveType must be a JSON string'
                $premiseSatisfied = $false
            } elseif (-not [string]::Equals([string]$driveType, 'fixed', [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json volume.driveType must be fixed'
                $premiseSatisfied = $false
            }
            if (-not (Test-P149IsString $filesystem)) {
                Add-P149Failure 'premise.json volume.filesystem must be a JSON string'
                $premiseSatisfied = $false
            } elseif (-not ([string]$filesystem).Equals('NTFS', [System.StringComparison]::OrdinalIgnoreCase)) {
                Add-P149Failure 'premise.json volume.filesystem must be NTFS'
                $premiseSatisfied = $false
            }
            if (-not (Test-P149IsBool $local)) {
                Add-P149Failure 'premise.json volume.local must be a JSON boolean'
                $premiseSatisfied = $false
            } elseif ([bool]$local -ne $true) {
                Add-P149Failure 'premise.json volume.local must be true'
                $premiseSatisfied = $false
            }
        }

        # Frozen payload fixtures (payload\<class>.bin): each fixture is parsed
        # for its class bindings and anchored to the premise freeze fields.
        foreach ($class in $script:P149Classes) {
            $fixtureRel = 'payload/' + $class + '.bin'
            $fixturePath = Join-Path $rootFull ('payload\' + $class + '.bin')
            if (-not (Test-Path -LiteralPath $fixturePath -PathType Leaf)) {
                Add-P149Failure ($fixtureRel + ' is missing')
                $premiseSatisfied = $false
                $script:P149InputIncomplete = $true
                Set-P149FixtureUnavailable -Entry ($premisePayloadByClass[$class]) -Class $class -PremiseObject $premise
                continue
            }
            $fixtureBytes = [System.IO.File]::ReadAllBytes($fixturePath)
            $fixtureSha = Get-P149Sha256Hex -Bytes $fixtureBytes
            $fixtureFields = Get-P149FixtureFields -Class $class -Payload $fixtureBytes
            if ($null -eq $fixtureFields) {
                Add-P149Failure ($fixtureRel + ' is not a valid class payload fixture')
                $premiseSatisfied = $false
                $script:P149InputIncomplete = $true
                Set-P149FixtureUnavailable -Entry ($premisePayloadByClass[$class]) -Class $class -PremiseObject $premise
                continue
            }
            $entry = $premisePayloadByClass[$class]
            $entry.fixture = $fixtureBytes
            $entry.sha = $fixtureSha
            $entry.bytes = [int64]$fixtureBytes.Length
            $entry.fixtureFields = $fixtureFields
            $entry.intentHash = [string]$fixtureFields.intentRecordHash
            $entry.completionHash = [string]$fixtureFields.completionHash
            if ([int64]$fixtureBytes.Length -le 16) {
                Add-P149Failure ($fixtureRel + ' must be larger than the 16-byte slot header')
                $premiseSatisfied = $false
            }
            if ($class -ceq 'launch-identity') {
                $expectedLaunchId = Get-P149LaunchIdForRequest -RequestId 'request-p149-li'
                if (-not [string]::Equals([string]$fixtureFields.launchId, $expectedLaunchId, [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ($fixtureRel + ' launchId does not match the derived launchId ' + $expectedLaunchId)
                    $premiseSatisfied = $false
                }
                if (-not [string]::Equals([string]$fixtureFields.requestId, 'request-p149-li', [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ($fixtureRel + ' requestId does not match the fixed launch-identity requestId')
                    $premiseSatisfied = $false
                }
            } else {
                if (-not [string]::Equals([string]$fixtureFields.requestId, 'request-p149-tc', [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ($fixtureRel + ' requestId does not match the fixed terminal-closure requestId')
                    $premiseSatisfied = $false
                }
            }
            # Fixed out-of-package baseline anchor: a fixture that only agrees
            # with the package premise but deviates from the frozen baseline
            # must fail closed.
            $baselineBytes = [int64]$script:P149BaselineTerminalClosurePayloadBytes
            $baselineSha = $script:P149BaselineTerminalClosurePayloadSha256
            $baselineIntentHash = $script:P149BaselineTerminalClosureIntentRecordHash
            $baselineCompletionHash = $script:P149BaselineTerminalClosureCompletionHash
            if ($class -ceq 'launch-identity') {
                $baselineBytes = [int64]$script:P149BaselineLaunchIdentityPayloadBytes
                $baselineSha = $script:P149BaselineLaunchIdentityPayloadSha256
                $baselineIntentHash = $script:P149BaselineLaunchIdentityIntentRecordHash
                $baselineCompletionHash = ''
            }
            if ([int64]$fixtureBytes.Length -ne $baselineBytes) {
                Add-P149Failure ($fixtureRel + ' bytes = ' + $fixtureBytes.Length + ' do not match the fixed P149 baseline ' + $baselineBytes)
                $premiseSatisfied = $false
            }
            if (-not [string]::Equals([string]$fixtureSha, [string]$baselineSha, [System.StringComparison]::Ordinal)) {
                Add-P149Failure ($fixtureRel + ' sha256 does not match the fixed P149 baseline')
                $premiseSatisfied = $false
            }
            if (-not [string]::Equals([string]$fixtureFields.intentRecordHash, [string]$baselineIntentHash, [System.StringComparison]::Ordinal)) {
                Add-P149Failure ($fixtureRel + ' intentRecordHash does not match the fixed P149 baseline')
                $premiseSatisfied = $false
            }
            if ($class -ceq 'terminal-closure' -and (-not [string]::Equals([string]$fixtureFields.completionHash, [string]$baselineCompletionHash, [System.StringComparison]::Ordinal))) {
                Add-P149Failure ($fixtureRel + ' completionHash does not match the fixed P149 baseline')
                $premiseSatisfied = $false
            }
            $entry.ok = $true
        }
        $launchEntry = $premisePayloadByClass['launch-identity']
        $terminalEntry = $premisePayloadByClass['terminal-closure']
        if ([bool]$launchEntry.ok -and [bool]$terminalEntry.ok) {
            if ([int64]$launchEntry.bytes -eq [int64]$terminalEntry.bytes) {
                Add-P149Failure 'premise.json class payload fixtures must differ in length'
                $premiseSatisfied = $false
            }
            if (Test-P149ByteArrayEquals -Left $launchEntry.fixture -Right $terminalEntry.fixture) {
                Add-P149Failure 'premise.json class payload fixtures must carry different bytes'
                $premiseSatisfied = $false
            }
            if ([string]::Equals([string]$launchEntry.sha, [string]$terminalEntry.sha, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json class payload fixtures must carry different sha256 digests'
                $premiseSatisfied = $false
            }
        }

        # Premise payload freeze: per-class payload bytes and SHA-256.
        $launchPayloadBytes = Get-P149Prop $premise 'launchIdentityPayloadBytes'
        $terminalPayloadBytes = Get-P149Prop $premise 'terminalClosurePayloadBytes'
        $launchPayloadSha = Get-P149Prop $premise 'launchIdentityPayloadSha256'
        $terminalPayloadSha = Get-P149Prop $premise 'terminalClosurePayloadSha256'
        if (-not (Test-P149IsInteger $launchPayloadBytes)) {
            Add-P149Failure 'premise.json launchIdentityPayloadBytes must be a JSON integer'
            $premiseSatisfied = $false
        } elseif ([int64]$launchPayloadBytes -le 16 -or [uint64]$launchPayloadBytes -gt $script:P149RecordBound) {
            Add-P149Failure 'premise.json launchIdentityPayloadBytes must be an integer > 16 and <= record bound'
            $premiseSatisfied = $false
        } elseif ([bool]$launchEntry.ok -and [int64]$launchPayloadBytes -ne [int64]$launchEntry.bytes) {
            Add-P149Failure 'premise.json launchIdentityPayloadBytes does not match the payload fixture bytes'
            $premiseSatisfied = $false
        }
        if (-not (Test-P149IsInteger $terminalPayloadBytes)) {
            Add-P149Failure 'premise.json terminalClosurePayloadBytes must be a JSON integer'
            $premiseSatisfied = $false
        } elseif ([int64]$terminalPayloadBytes -le 16 -or [uint64]$terminalPayloadBytes -gt $script:P149RecordBound) {
            Add-P149Failure 'premise.json terminalClosurePayloadBytes must be an integer > 16 and <= record bound'
            $premiseSatisfied = $false
        } elseif ([bool]$terminalEntry.ok -and [int64]$terminalPayloadBytes -ne [int64]$terminalEntry.bytes) {
            Add-P149Failure 'premise.json terminalClosurePayloadBytes does not match the payload fixture bytes'
            $premiseSatisfied = $false
        }
        if (-not (Test-P149Hex64 $launchPayloadSha)) {
            Add-P149Failure 'premise.json launchIdentityPayloadSha256 must be a 64-char lowercase hex string'
            $premiseSatisfied = $false
        } elseif ([bool]$launchEntry.ok -and -not [string]::Equals([string]$launchPayloadSha, [string]$launchEntry.sha, [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json launchIdentityPayloadSha256 does not match the payload fixture sha256'
            $premiseSatisfied = $false
        }
        if (-not (Test-P149Hex64 $terminalPayloadSha)) {
            Add-P149Failure 'premise.json terminalClosurePayloadSha256 must be a 64-char lowercase hex string'
            $premiseSatisfied = $false
        } elseif ([bool]$terminalEntry.ok -and -not [string]::Equals([string]$terminalPayloadSha, [string]$terminalEntry.sha, [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json terminalClosurePayloadSha256 does not match the payload fixture sha256'
            $premiseSatisfied = $false
        }
        # Fixed baseline anchors on the premise payload freeze fields.
        if (Test-P149IsInteger $launchPayloadBytes) {
            if ([int64]$launchPayloadBytes -ne [int64]$script:P149BaselineLaunchIdentityPayloadBytes) {
                Add-P149Failure ('premise.json launchIdentityPayloadBytes does not match the fixed P149 baseline ' + $script:P149BaselineLaunchIdentityPayloadBytes)
                $premiseSatisfied = $false
            }
        }
        if (Test-P149IsInteger $terminalPayloadBytes) {
            if ([int64]$terminalPayloadBytes -ne [int64]$script:P149BaselineTerminalClosurePayloadBytes) {
                Add-P149Failure ('premise.json terminalClosurePayloadBytes does not match the fixed P149 baseline ' + $script:P149BaselineTerminalClosurePayloadBytes)
                $premiseSatisfied = $false
            }
        }
        if (Test-P149Hex64 $launchPayloadSha) {
            if (-not [string]::Equals([string]$launchPayloadSha, $script:P149BaselineLaunchIdentityPayloadSha256, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json launchIdentityPayloadSha256 does not match the fixed P149 baseline'
                $premiseSatisfied = $false
            }
        }
        if (Test-P149Hex64 $terminalPayloadSha) {
            if (-not [string]::Equals([string]$terminalPayloadSha, $script:P149BaselineTerminalClosurePayloadSha256, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json terminalClosurePayloadSha256 does not match the fixed P149 baseline'
                $premiseSatisfied = $false
            }
        }

        # Premise fixed record-hash bindings: the three intent/completion
        # record references must be hash references and match the fixtures.
        $launchIntentHashValue = Get-P149Prop $premise 'launchIdentityIntentRecordHash'
        if (-not (Test-P149HashRef $launchIntentHashValue)) {
            Add-P149Failure 'premise.json launchIdentityIntentRecordHash must be a sha256:<64 hex> reference'
            $premiseSatisfied = $false
        } elseif ([bool]$launchEntry.ok -and -not [string]::Equals([string]$launchIntentHashValue, [string]$launchEntry.intentHash, [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json launchIdentityIntentRecordHash does not match the launch-identity fixture intentRecordHash'
            $premiseSatisfied = $false
        }
        $terminalIntentHashValue = Get-P149Prop $premise 'terminalClosureIntentRecordHash'
        if (-not (Test-P149HashRef $terminalIntentHashValue)) {
            Add-P149Failure 'premise.json terminalClosureIntentRecordHash must be a sha256:<64 hex> reference'
            $premiseSatisfied = $false
        } elseif ([bool]$terminalEntry.ok -and -not [string]::Equals([string]$terminalIntentHashValue, [string]$terminalEntry.intentHash, [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json terminalClosureIntentRecordHash does not match the terminal-closure fixture intentRecordHash'
            $premiseSatisfied = $false
        }
        $terminalCompletionHashValue = Get-P149Prop $premise 'terminalClosureCompletionHash'
        if (-not (Test-P149HashRef $terminalCompletionHashValue)) {
            Add-P149Failure 'premise.json terminalClosureCompletionHash must be a sha256:<64 hex> reference'
            $premiseSatisfied = $false
        } elseif ([bool]$terminalEntry.ok -and -not [string]::Equals([string]$terminalCompletionHashValue, [string]$terminalEntry.completionHash, [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'premise.json terminalClosureCompletionHash does not match the terminal-closure fixture completionHash'
            $premiseSatisfied = $false
        }
        # Fixed baseline anchors on the three record hash bindings.
        if (Test-P149HashRef $launchIntentHashValue) {
            if (-not [string]::Equals([string]$launchIntentHashValue, $script:P149BaselineLaunchIdentityIntentRecordHash, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json launchIdentityIntentRecordHash does not match the fixed P149 baseline'
                $premiseSatisfied = $false
            }
        }
        if (Test-P149HashRef $terminalIntentHashValue) {
            if (-not [string]::Equals([string]$terminalIntentHashValue, $script:P149BaselineTerminalClosureIntentRecordHash, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json terminalClosureIntentRecordHash does not match the fixed P149 baseline'
                $premiseSatisfied = $false
            }
        }
        if (Test-P149HashRef $terminalCompletionHashValue) {
            if (-not [string]::Equals([string]$terminalCompletionHashValue, $script:P149BaselineTerminalClosureCompletionHash, [System.StringComparison]::Ordinal)) {
                Add-P149Failure 'premise.json terminalClosureCompletionHash does not match the fixed P149 baseline'
                $premiseSatisfied = $false
            }
        }
    }
    if (-not $premiseSatisfied) {
        Add-P149Failure 'premise.json failed the pinned premise checks'
    }

    # ------------------------------------------------------------------
    # matrix/plan.json (50 deterministic entries, launch-identity then
    # terminal-closure, five stages x N=5)
    # ------------------------------------------------------------------
    $expectedPlan = New-Object System.Collections.ArrayList
    foreach ($class in $script:P149Classes) {
        foreach ($stage in $script:P149Stages) {
            for ($index = 1; $index -le $script:P149CellRounds; $index++) {
                $roundId = $class + '-' + $stage + '-' + $index
                [void]$expectedPlan.Add([pscustomobject][ordered]@{
                    roundId = $roundId
                    class   = $class
                    stage   = $stage
                    index   = $index
                })
            }
        }
    }
    $planRaw = Read-P149JsonFile -Path (Join-Path $rootFull 'matrix\plan.json') -Label 'matrix/plan.json' -RootShape array
    $planOk = $true
    if ($null -eq $planRaw) {
        Add-P149Failure 'matrix/plan.json must be a JSON array of 50 entries'
        $planOk = $false
    } elseif (-not ($planRaw -is [System.Array])) {
        Add-P149Failure 'matrix/plan.json must be a JSON array of 50 entries'
        $planOk = $false
    } else {
        $planItems = @($planRaw)
        if ($planItems.Count -ne $script:P149TotalRounds) {
            Add-P149Failure ('matrix/plan.json must contain exactly ' + $script:P149TotalRounds + ' entries, got ' + $planItems.Count)
            $planOk = $false
        } elseif ($planItems.Count -eq $expectedPlan.Count) {
            for ($i = 0; $i -lt $expectedPlan.Count; $i++) {
                $expected = $expectedPlan[$i]
                $actual = $planItems[$i]
                if ($null -eq $actual -or ($actual -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' must be a JSON object')
                    $planOk = $false
                    continue
                }
                if (-not (Test-P149ExactObjectKeys -Object $actual -Required @('roundId', 'class', 'stage', 'index') -Label ('matrix/plan.json entry ' + $i))) {
                    $planOk = $false
                    continue
                }
                $idValue = Get-P149Prop $actual 'roundId'
                $classValue = Get-P149Prop $actual 'class'
                $stageValue = Get-P149Prop $actual 'stage'
                $indexValue = Get-P149Prop $actual 'index'
                if (-not (Test-P149IsString $idValue)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' roundId must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$idValue, [string]$expected.roundId, [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' roundId mismatch')
                    $planOk = $false
                }
                if (-not (Test-P149IsString $classValue)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' class must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$classValue, [string]$expected.class, [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' class mismatch')
                    $planOk = $false
                }
                if (-not (Test-P149IsString $stageValue)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' stage must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$stageValue, [string]$expected.stage, [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' stage mismatch')
                    $planOk = $false
                }
                if (-not (Test-P149IsInteger $indexValue)) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' index must be a JSON integer')
                    $planOk = $false
                } elseif ([int64]$indexValue -ne [int64]$expected.index) {
                    Add-P149Failure ('matrix/plan.json entry ' + $i + ' index mismatch')
                    $planOk = $false
                }
            }
        }
    }
    if (-not $planOk) {
        Exit-P149WithFailures
    }

    # ------------------------------------------------------------------
    # journal.jsonl
    # ------------------------------------------------------------------
    $journalFailureBefore = $script:P149Failures.Count
    $journal = Read-P149Journal -Path (Join-Path $rootFull 'journal.jsonl')
    if (-not [bool]$journal.inputOk) {
        $script:P149InputIncomplete = $true
    }
    $journalByRound = New-P149OrdinalMap
    $journalOrder = New-P149OrdinalMap
    $journalIndex = 0
    foreach ($item in $journal.entries) {
        $journalIndex++
        $entry = $item.entry
        $rid = [string](Get-P149Prop $entry 'roundId')
        if ($journalByRound.ContainsKey($rid)) {
            Add-P149Failure ('journal.jsonl has a duplicate roundId: ' + $rid)
            continue
        }
        $journalByRound[$rid] = $item
        $journalOrder[$rid] = $journalIndex
    }
    $journalStructOk = ($script:P149Failures.Count -eq $journalFailureBefore)

    # ------------------------------------------------------------------
    # rounds directory inventory
    # ------------------------------------------------------------------
    $roundsDir = Join-Path $rootFull 'rounds'
    $expectedIds = New-P149OrdinalMap
    foreach ($entry in $expectedPlan) { $expectedIds[$entry.roundId] = $true }
    $inventoryFailureBefore = $script:P149Failures.Count
    if (-not (Test-Path -LiteralPath $roundsDir -PathType Container)) {
        Add-P149Failure 'rounds directory is missing'
        $script:P149InputIncomplete = $true
    } else {
        $actualDirs = @(Get-ChildItem -LiteralPath $roundsDir -Force)
        $actualDirCount = 0
        foreach ($dirItem in $actualDirs) {
            $actualDirCount++
            if (-not $dirItem.PSIsContainer) {
                Add-P149Failure ('rounds contains a non-directory entry: ' + $dirItem.Name)
                continue
            }
            if (-not $expectedIds.ContainsKey($dirItem.Name)) {
                Add-P149Failure ('rounds contains an extra entry: ' + $dirItem.Name)
            }
        }
        if ($actualDirCount -ne $script:P149TotalRounds) {
            Add-P149Failure ('rounds directory must contain exactly ' + $script:P149TotalRounds + ' entries, got ' + $actualDirCount)
        }
    }
    $inventoryStructOk = ($script:P149Failures.Count -eq $inventoryFailureBefore)

    # ------------------------------------------------------------------
    # per-round independent recomputation
    # ------------------------------------------------------------------
    $classStats = New-P149OrdinalMap
    $observedCells = New-P149OrdinalMap
    $reconcileStates = New-P149OrdinalMap
    $reconcileRounds = New-P149OrdinalMap
    foreach ($class in $script:P149Classes) {
        $classStats[$class] = [ordered]@{
            planned         = 0
            observed        = 0
            validAll        = $true
            structOk        = $true
            corruption      = 0
            orphans         = 0
            counterexamples = 0
            journalBindings = 0
            negPassed       = 0
            negTotal        = 0
            posPassed       = 0
            posTotal        = 0
            mechWritten     = 0
            mechSynced      = 0
        }
        $observedCells[$class] = New-P149OrdinalMap
        foreach ($stage in $script:P149Stages) {
            $observedCells[$class][$stage] = 0
        }
        $reconcileStates[$class] = New-P149OrdinalMap
        $reconcileStates[$class]['absent'] = 0
        $reconcileStates[$class]['dispatched-unknown'] = 0
        $reconcileStates[$class]['corruption'] = 0
        $reconcileRounds[$class] = 0
    }
    $recomputedCut = New-P149OrdinalMap
    $totalObserved = 0
    $totalCorruption = 0
    $totalOrphans = 0
    $totalJournalBindings = 0

    foreach ($planEntry in $expectedPlan) {
        $sid = $planEntry.roundId
        $class = $planEntry.class
        $stage = $planEntry.stage
        $planIndex = $planEntry.index
        $stats = $classStats[$class]
        $stats.planned = $stats.planned + 1
        $failBefore = $script:P149Failures.Count
        $allowedViolationCount = 0
        $payloadInfo = $premisePayloadByClass[$class]
        $expectedRequestId = Get-P149RequestIdForClass -Class $class
        $expectedIntentHash = [string]$payloadInfo.intentHash
        $expectedCompletionHash = [string]$payloadInfo.completionHash

        $roundDir = Join-Path $roundsDir $sid
        $roundPath = Join-Path $roundDir 'round.json'
        $markerPath = Join-Path $roundDir 'marker.json'
        $slotPath = Join-Path $roundDir 'slot.bin'

        if (-not (Test-Path -LiteralPath $roundDir -PathType Container)) {
            Add-P149RoundFailure $sid 'round directory is missing'
            $script:P149InputIncomplete = $true
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        if (-not (Test-Path -LiteralPath $roundPath -PathType Leaf)) {
            Add-P149RoundFailure $sid 'round.json is missing'
            $script:P149InputIncomplete = $true
            if (Test-P149IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class -PayloadInfo $payloadInfo) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $roundBytes = [System.IO.File]::ReadAllBytes($roundPath)
        if ($roundBytes.Length -eq 0) {
            Add-P149RoundFailure $sid 'round.json is empty'
            $script:P149InputIncomplete = $true
            if (Test-P149IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class -PayloadInfo $payloadInfo) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $roundText = [System.Text.Encoding]::UTF8.GetString($roundBytes)
        if ($roundText.Length -gt 0 -and $roundText[0] -eq [char]0xFEFF) { $roundText = $roundText.Substring(1) }
        if ((Get-P149JsonRootKind -Text $roundText) -ne 'object') {
            Add-P149RoundFailure $sid 'round.json is not a JSON object'
            $script:P149InputIncomplete = $true
            if (Test-P149IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class -PayloadInfo $payloadInfo) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $round = $null
        try {
            $round = ConvertFrom-P149Json -Text $roundText
        } catch {
            Add-P149RoundFailure $sid ('round.json is not valid JSON: ' + $_.Exception.Message)
            $script:P149InputIncomplete = $true
            if (Test-P149IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class -PayloadInfo $payloadInfo) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        if ($null -eq $round -or ($round -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149RoundFailure $sid 'round.json is not a JSON object'
            $script:P149InputIncomplete = $true
            if (Test-P149IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class -PayloadInfo $payloadInfo) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $stats.observed = $stats.observed + 1
        $totalObserved = $totalObserved + 1
        $reconcileRounds[$class] = $reconcileRounds[$class] + 1
        $observedCells[$class][$stage] = $observedCells[$class][$stage] + 1

        if (-not (Test-P149ExactObjectKeys -Object $round -Required @('schema', 'roundId', 'class', 'stage', 'cut', 'roundIndex', 'requestId', 'pid', 'killed', 'exitCode', 'markerFile', 'markerSha256', 'slotFile', 'slotSize', 'slotSha256', 'headerMagicOk', 'headerPayloadLen', 'reopen', 'recordedAt') -Optional @('error', 'killError', 'reapError') -Label ('round ' + $sid + ': round.json'))) {
            $stats.validAll = $false
            $stats.structOk = $false
        }

        $roundSchema = Get-P149Prop $round 'schema'
        if (-not (Test-P149IsString $roundSchema)) {
            Add-P149RoundFailure $sid 'schema must be a JSON string'
        } elseif (-not [string]::Equals([string]$roundSchema, 'proofrail.p149.round.v1', [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'schema must be proofrail.p149.round.v1'
        }
        $roundIdValue = Get-P149Prop $round 'roundId'
        $classValue = Get-P149Prop $round 'class'
        $stageValue = Get-P149Prop $round 'stage'
        $cutValue = Get-P149Prop $round 'cut'
        $requestIdValue = Get-P149Prop $round 'requestId'
        if (-not (Test-P149IsString $roundIdValue)) {
            Add-P149RoundFailure $sid 'roundId must be a JSON string'
        } elseif (-not [string]::Equals([string]$roundIdValue, $sid, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'roundId does not match the plan'
        }
        if (-not (Test-P149IsString $classValue)) {
            Add-P149RoundFailure $sid 'class must be a JSON string'
        } elseif (-not [string]::Equals([string]$classValue, $class, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid ('class ' + $classValue + ' does not match the plan class ' + $class)
        }
        if (-not (Test-P149IsString $stageValue)) {
            Add-P149RoundFailure $sid 'stage must be a JSON string'
        } elseif (-not [string]::Equals([string]$stageValue, $stage, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid ('stage ' + $stageValue + ' does not match the plan stage ' + $stage)
        }
        if (-not (Test-P149IsString $cutValue)) {
            Add-P149RoundFailure $sid 'cut must be a JSON string'
        } elseif (-not [string]::Equals([string]$cutValue, $stage, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid ('cut ' + $cutValue + ' does not match the planned stage ' + $stage)
        }
        $roundIndexValue = Get-P149Prop $round 'roundIndex'
        if (-not (Test-P149IsInteger $roundIndexValue)) {
            Add-P149RoundFailure $sid 'roundIndex must be a JSON integer'
        } elseif ([int64]$roundIndexValue -ne [int64]$planIndex) {
            Add-P149RoundFailure $sid 'roundIndex does not match the plan index'
        }
        # Pin the derived requestId exactly as Go p149RequestIDForClass does:
        # a fixed per-class id (request-p149-li / request-p149-tc) shared by all
        # 25 rounds of a class. A rewritten round.requestId is rejected and the
        # slot payload binding uses the derived value, never the round field.
        if ([string]::IsNullOrEmpty($expectedRequestId)) {
            Add-P149RoundFailure $sid ('class ' + $class + ' has no fixed requestId')
        } elseif (-not (Test-P149IsString $requestIdValue)) {
            Add-P149RoundFailure $sid 'requestId must be a JSON string'
        } elseif (-not [string]::Equals([string]$requestIdValue, $expectedRequestId, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid ('requestId ' + $requestIdValue + ' does not match the derived requestId ' + $expectedRequestId)
        }
        $requestId = $expectedRequestId

        $pidValue = Get-P149Prop $round 'pid'
        if (-not (Test-P149IsInteger $pidValue) -or [int64]$pidValue -le 0) {
            Add-P149RoundFailure $sid 'pid must be a positive integer'
        }
        $killedValue = Get-P149Prop $round 'killed'
        if (-not (Test-P149IsBool $killedValue)) {
            Add-P149RoundFailure $sid 'killed must be a JSON boolean'
        } elseif ([bool]$killedValue -ne $true) {
            Add-P149RoundFailure $sid 'killed must be true'
        }
        $exitCodeValue = Get-P149Prop $round 'exitCode'
        if (-not (Test-P149IsInteger $exitCodeValue)) {
            Add-P149RoundFailure $sid 'exitCode must be an integer'
        } elseif ([int64]$exitCodeValue -eq 0) {
            Add-P149RoundFailure $sid 'exitCode must be non-zero after kill'
        }
        foreach ($optionalField in @('error', 'killError', 'reapError')) {
            if (-not (Test-P149HasProp -Object $round -Name $optionalField)) { continue }
            $optionalValue = Get-P149Prop $round $optionalField
            if (-not (Test-P149IsString $optionalValue)) {
                Add-P149RoundFailure $sid ('round ' + $optionalField + ' must be a JSON string when present')
            } elseif (([string]$optionalValue).Length -gt 0) {
                Add-P149RoundFailure $sid ('round ' + $optionalField + ' must be empty')
            }
        }
        $markerFileValue = Get-P149Prop $round 'markerFile'
        if (-not (Test-P149IsString $markerFileValue)) {
            Add-P149RoundFailure $sid 'markerFile must be a JSON string'
        } elseif (-not [string]::Equals([string]$markerFileValue, 'marker.json', [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'markerFile must be marker.json'
        }
        $slotFileValue = Get-P149Prop $round 'slotFile'
        if (-not (Test-P149IsString $slotFileValue)) {
            Add-P149RoundFailure $sid 'slotFile must be a JSON string'
        } elseif (-not [string]::Equals([string]$slotFileValue, 'slot.bin', [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'slotFile must be slot.bin'
        }
        $recordedAtValue = Get-P149Prop $round 'recordedAt'
        if (-not (Test-P149IsString $recordedAtValue)) {
            Add-P149RoundFailure $sid 'recordedAt must be a JSON string'
        }
        $reopen = Get-P149Prop $round 'reopen'
        $reopenOk = ($null -ne $reopen) -and ($reopen -is [System.Management.Automation.PSCustomObject])
        if (-not $reopenOk) {
            Add-P149RoundFailure $sid 'reopen must be a JSON object'
            $reopen = $null
        }
        $recordedReopenState = ''
        $prereqPresentValue = $null
        $prereqHashValue = $null
        if ($reopenOk) {
            if (-not (Test-P149ExactObjectKeys -Object $reopen -Required @('prebuildSetConsistent', 'sixSlotPrebuildComplete', 'prerequisiteIntentPresent', 'prerequisiteIntentRecordHash', 'state', 'found', 'decodeOk', 'corruption') -Label ('round ' + $sid + ': round.json reopen'))) {
                $stats.validAll = $false
                $stats.structOk = $false
            }
            $prebuildValue = Get-P149Prop $reopen 'prebuildSetConsistent'
            if (-not (Test-P149IsBool $prebuildValue)) {
                Add-P149RoundFailure $sid 'reopen.prebuildSetConsistent must be a JSON boolean'
            } elseif ([bool]$prebuildValue -ne $true) {
                Add-P149RoundFailure $sid 'reopen.prebuildSetConsistent must be true'
            }
            $sixSlotValue = Get-P149Prop $reopen 'sixSlotPrebuildComplete'
            if (-not (Test-P149IsBool $sixSlotValue)) {
                Add-P149RoundFailure $sid 'reopen.sixSlotPrebuildComplete must be a JSON boolean'
            } elseif ([bool]$sixSlotValue -ne $true) {
                Add-P149RoundFailure $sid 'reopen.sixSlotPrebuildComplete must be true'
            }
            $prereqPresentValue = Get-P149Prop $reopen 'prerequisiteIntentPresent'
            if (-not (Test-P149IsBool $prereqPresentValue)) {
                Add-P149RoundFailure $sid 'reopen.prerequisiteIntentPresent must be a JSON boolean'
            } elseif ([bool]$prereqPresentValue -ne $true) {
                Add-P149RoundFailure $sid 'reopen.prerequisiteIntentPresent must be true'
            }
            $prereqHashValue = Get-P149Prop $reopen 'prerequisiteIntentRecordHash'
            if (-not (Test-P149IsString $prereqHashValue)) {
                Add-P149RoundFailure $sid 'reopen.prerequisiteIntentRecordHash must be a JSON string'
            } elseif (-not [string]::Equals([string]$prereqHashValue, $expectedIntentHash, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'reopen prerequisiteIntentRecordHash does not match the fixed intent record hash'
            }
            # Go compares round.Reopen.State == rawState unconditionally, so an
            # empty string can never match; reject it explicitly here instead of
            # letting the empty-string short-circuit skip the state comparison.
            $stateValue = Get-P149Prop $reopen 'state'
            if (-not (Test-P149IsString $stateValue)) {
                Add-P149RoundFailure $sid 'reopen.state must be a string'
            } elseif (([string]$stateValue).Length -eq 0) {
                Add-P149RoundFailure $sid 'reopen.state must be a non-empty string'
            } else {
                $recordedReopenState = [string]$stateValue
            }
            foreach ($field in @('found', 'decodeOk', 'corruption')) {
                $flag = Get-P149Prop $reopen $field
                if (-not (Test-P149IsBool $flag)) {
                    Add-P149RoundFailure $sid ('reopen.' + $field + ' must be a boolean')
                }
            }
        }

        # Marker validation.
        $markerOk = $false
        $marker = $null
        $markerBytes = New-Object byte[] 0
        $markerHashActual = Get-P149Sha256Hex -Bytes $markerBytes
        if (-not (Test-Path -LiteralPath $markerPath -PathType Leaf)) {
            Add-P149RoundFailure $sid 'marker.json is missing'
            $script:P149InputIncomplete = $true
        } else {
            $markerBytes = [System.IO.File]::ReadAllBytes($markerPath)
            $markerHashActual = Get-P149Sha256Hex -Bytes $markerBytes
            if ($markerBytes.Length -eq 0) {
                Add-P149RoundFailure $sid 'marker.json is empty'
                $script:P149InputIncomplete = $true
            } else {
                $markerText = [System.Text.Encoding]::UTF8.GetString($markerBytes)
                if ($markerText.Length -gt 0 -and $markerText[0] -eq [char]0xFEFF) { $markerText = $markerText.Substring(1) }
                if ((Get-P149JsonRootKind -Text $markerText) -ne 'object') {
                    Add-P149RoundFailure $sid 'marker.json is not a JSON object'
                    $script:P149InputIncomplete = $true
                } else {
                    try {
                        $marker = ConvertFrom-P149Json -Text $markerText
                        if ($null -eq $marker -or ($marker -isnot [System.Management.Automation.PSCustomObject])) {
                            Add-P149RoundFailure $sid 'marker.json is not a JSON object'
                            $script:P149InputIncomplete = $true
                        } else {
                            $markerOk = $true
                        }
                    } catch {
                        Add-P149RoundFailure $sid ('marker.json is not valid JSON: ' + $_.Exception.Message)
                        $script:P149InputIncomplete = $true
                    }
                }
            }
        }
        if ($markerOk) {
            if (-not (Test-P149ExactObjectKeys -Object $marker -Required @('schema', 'roundId', 'class', 'stage', 'cut', 'pid', 'trace', 'mechanisms', 'cutAt') -Label ('round ' + $sid + ': marker.json'))) {
                $markerOk = $false
            }
        }
        $trace = $null
        $mechanisms = $null
        $markerPidValue = 0
        if ($markerOk) {
            $mSchema = Get-P149Prop $marker 'schema'
            if (-not (Test-P149IsString $mSchema)) {
                Add-P149RoundFailure $sid 'marker schema must be a JSON string'
            } elseif (-not [string]::Equals([string]$mSchema, 'proofrail.p149.marker.v1', [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'marker schema must be proofrail.p149.marker.v1'
            }
            $mRoundId = Get-P149Prop $marker 'roundId'
            $mClass = Get-P149Prop $marker 'class'
            $mStage = Get-P149Prop $marker 'stage'
            $mCut = Get-P149Prop $marker 'cut'
            if (-not (Test-P149IsString $mRoundId)) {
                Add-P149RoundFailure $sid 'marker roundId must be a JSON string'
            } elseif (-not [string]::Equals([string]$mRoundId, $sid, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'marker roundId does not match the plan'
            }
            if (-not (Test-P149IsString $mClass)) {
                Add-P149RoundFailure $sid 'marker class must be a JSON string'
            } elseif (-not [string]::Equals([string]$mClass, $class, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'marker class does not match the plan'
            }
            if (-not (Test-P149IsString $mStage)) {
                Add-P149RoundFailure $sid 'marker stage must be a JSON string'
            } elseif (-not [string]::Equals([string]$mStage, $stage, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'marker stage does not match the plan'
            }
            if (-not (Test-P149IsString $mCut)) {
                Add-P149RoundFailure $sid 'marker cut must be a JSON string'
            } elseif (-not [string]::Equals([string]$mCut, $stage, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'marker cut does not match the planned stage'
            }
            $markerPid = Get-P149Prop $marker 'pid'
            if (-not (Test-P149IsInteger $markerPid)) {
                Add-P149RoundFailure $sid 'marker pid must be a JSON integer'
            } elseif ([int64]$markerPid -le 0) {
                Add-P149RoundFailure $sid 'marker pid must be a positive integer'
            } else {
                $markerPidValue = [int64]$markerPid
                if ((Test-P149IsInteger $pidValue) -and ($markerPidValue -ne [int64]$pidValue)) {
                    Add-P149RoundFailure $sid ('marker pid ' + $markerPidValue + ' is not bound to round pid ' + $pidValue)
                }
            }
            $cutAt = Get-P149Prop $marker 'cutAt'
            if (-not (Test-P149IsString $cutAt)) {
                Add-P149RoundFailure $sid 'marker cutAt must be a JSON string'
            } elseif (([string]$cutAt).Length -eq 0) {
                Add-P149RoundFailure $sid 'marker cutAt must be a non-empty string'
            }
            $trace = Get-P149Prop $marker 'trace'
            if ($null -eq $trace -or -not ($trace -is [System.Array])) {
                Add-P149RoundFailure $sid 'marker trace must be a JSON array'
            } elseif (-not (Test-P149TraceBinding -Trace $trace -Cut $stage)) {
                Add-P149RoundFailure $sid 'marker trace is not a valid canonical prefix ending at the cut stage'
            }
            $mechanisms = Get-P149Prop $marker 'mechanisms'
            if ($null -eq $mechanisms -or -not ($mechanisms -is [System.Array])) {
                Add-P149RoundFailure $sid 'marker mechanisms must be a JSON array'
            } else {
                $expectedMechanisms = @(Get-P149ExpectedMechanisms -Stage $stage)
                if (-not (Test-P149SameStringArray -Left $mechanisms -Right $expectedMechanisms)) {
                    Add-P149RoundFailure $sid 'marker mechanisms do not match the expected stage mechanism tokens'
                }
            }
        }

        # Raw slot validation from slot.bin (independent classification).
        $slotBytes = New-Object byte[] 0
        if (-not (Test-Path -LiteralPath $slotPath -PathType Leaf)) {
            Add-P149RoundFailure $sid 'slot.bin is missing'
            $script:P149InputIncomplete = $true
        } else {
            $slotBytes = [System.IO.File]::ReadAllBytes($slotPath)
        }
        $slotHashActual = Get-P149Sha256Hex -Bytes $slotBytes
        $slotClass = Get-P149SlotClassification -Raw $slotBytes -Class $class -RequestId $expectedRequestId -PayloadFixture $payloadInfo.fixture -IntentHash $expectedIntentHash -CompletionHash $expectedCompletionHash -PayloadSha256 ([string]$payloadInfo.sha) -FixtureFields $payloadInfo.fixtureFields -FixtureUnavailable ([bool]$payloadInfo.fixtureUnavailable)
        $rawState = [string]$slotClass.state
        $rawCorruption = [bool]$slotClass.corruption

        $roundMarkerHash = Get-P149Prop $round 'markerSha256'
        if (-not (Test-P149IsString $roundMarkerHash)) {
            Add-P149RoundFailure $sid 'markerSha256 must be a JSON string'
        } elseif (-not (Test-P149Hex64 $roundMarkerHash)) {
            Add-P149RoundFailure $sid 'markerSha256 must be a 64-char lowercase hex string'
        } elseif (-not [string]::Equals([string]$roundMarkerHash, $markerHashActual, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'round markerSha256 does not match marker.json bytes'
        }
        $roundSlotSize = Get-P149Prop $round 'slotSize'
        if (-not (Test-P149IsInteger $roundSlotSize)) {
            Add-P149RoundFailure $sid 'slotSize must be a JSON integer'
        } elseif ([int64]$roundSlotSize -ne [int64]$slotBytes.Length) {
            Add-P149RoundFailure $sid 'round slotSize does not match slot.bin bytes'
        }
        $roundSlotHash = Get-P149Prop $round 'slotSha256'
        if (-not (Test-P149IsString $roundSlotHash)) {
            Add-P149RoundFailure $sid 'slotSha256 must be a JSON string'
        } elseif (-not (Test-P149Hex64 $roundSlotHash)) {
            Add-P149RoundFailure $sid 'slotSha256 must be a 64-char lowercase hex string'
        } elseif (-not [string]::Equals([string]$roundSlotHash, $slotHashActual, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid 'round slotSha256 does not match slot.bin bytes'
        }
        $roundHeaderMagic = Get-P149Prop $round 'headerMagicOk'
        if (-not (Test-P149IsBool $roundHeaderMagic)) {
            Add-P149RoundFailure $sid 'headerMagicOk must be a JSON boolean'
        } elseif ([bool]$roundHeaderMagic -ne [bool]$slotClass.headerMagicOk) {
            Add-P149RoundFailure $sid 'round headerMagicOk does not match raw slot.bin header'
        }
        $roundHeaderLen = Get-P149Prop $round 'headerPayloadLen'
        if (-not (Test-P149IsInteger $roundHeaderLen)) {
            Add-P149RoundFailure $sid 'round headerPayloadLen must be a JSON integer'
        } elseif ([int64]$roundHeaderLen -lt 0) {
            Add-P149RoundFailure $sid 'round headerPayloadLen must be a non-negative integer'
        } elseif ([uint64]$roundHeaderLen -ne [uint64]$slotClass.headerPayloadLen) {
            Add-P149RoundFailure $sid ('round headerPayloadLen ' + $roundHeaderLen + ' does not match raw slot.bin header ' + $slotClass.headerPayloadLen)
        }

        if ($rawCorruption) {
            Add-P149RoundFailure $sid ('slot.bin classified corruption fail-closed: ' + [string]$slotClass.detail)
            $stats.corruption = $stats.corruption + 1
            $totalCorruption = $totalCorruption + 1
        }
        # Orphan: the target slot is committed and decoded cleanly, but its
        # bound prerequisite intent record is missing or its recorded hash does
        # not match the fixed premise/fixture intent hash. Decode or binding
        # failures were already counted as corruption and are never orphans.
        # A null or wrong-typed prerequisite field is a structural field error,
        # not an orphan: both fields must decode with their declared type before
        # orphan accounting (parity with the Go verifier).
        $prereqFieldsValid = (Test-P149IsBool $prereqPresentValue) -and (Test-P149IsString $prereqHashValue)
        $prereqGap = $false
        if ($prereqFieldsValid) {
            if (-not [bool]$prereqPresentValue) { $prereqGap = $true }
            if (-not [string]::Equals([string]$prereqHashValue, $expectedIntentHash, [System.StringComparison]::Ordinal)) { $prereqGap = $true }
        }
        if (($rawState -ceq 'dispatched-unknown') -and $prereqFieldsValid -and $prereqGap) {
            Add-P149RoundFailure $sid 'orphan: committed slot prerequisite intent binding is missing or mismatched'
            $stats.orphans = $stats.orphans + 1
            $totalOrphans = $totalOrphans + 1
        }
        if (-not [string]::IsNullOrEmpty($recordedReopenState) -and -not [string]::Equals($recordedReopenState, $rawState, [System.StringComparison]::Ordinal)) {
            Add-P149RoundFailure $sid ('round reopen.state ' + $recordedReopenState + ' differs from recomputed raw state ' + $rawState)
        }
        if ($reopenOk) {
            $reopenCorruption = Get-P149Prop $reopen 'corruption'
            if ((Test-P149IsBool $reopenCorruption) -and ([bool]$reopenCorruption -ne $rawCorruption)) {
                Add-P149RoundFailure $sid 'round reopen.corruption differs from recomputed raw classification'
            }
            $reopenFound = Get-P149Prop $reopen 'found'
            $reopenDecode = Get-P149Prop $reopen 'decodeOk'
            if ($rawState -ceq 'absent') {
                if (((Test-P149IsBool $reopenFound) -and [bool]$reopenFound) -or ((Test-P149IsBool $reopenDecode) -and [bool]$reopenDecode)) {
                    Add-P149RoundFailure $sid 'absent round must record found=false decodeOk=false'
                }
            }
            if ($rawState -ceq 'dispatched-unknown') {
                if ((-not (Test-P149IsBool $reopenFound)) -or ([bool]$reopenFound -ne $true) -or (-not (Test-P149IsBool $reopenDecode)) -or ([bool]$reopenDecode -ne $true)) {
                    Add-P149RoundFailure $sid 'dispatched-unknown round must record found=true decodeOk=true'
                }
            }
        }

        # Stage shape validation against the frozen class payload fixture.
        if ([bool]$payloadInfo.ok) {
            $expectedBytes = [int64]$payloadInfo.bytes
            $expectedSha = [string]$payloadInfo.sha
            $shapeProblem = ''
            if ($stage -ceq 'slot-created') {
                if ($slotBytes.Length -ne 16) {
                    $shapeProblem = 'slot-created slot.bin size ' + $slotBytes.Length + ', want exactly 16'
                }
            } elseif ($stage -ceq 'slot-written' -or $stage -ceq 'slot-data-synced') {
                if ([uint64]$slotClass.headerPayloadLen -ne [uint64]0) {
                    $shapeProblem = $stage + ' header payloadLen must be 0 (uncommitted payload stage)'
                } elseif ($slotBytes.Length -le 16) {
                    $shapeProblem = $stage + ' slot.bin must carry the uncommitted class payload tail (size > 16)'
                } elseif ([int64]$slotBytes.Length -ne (16 + $expectedBytes)) {
                    $shapeProblem = $stage + ' slot.bin size ' + $slotBytes.Length + ' does not match 16 + class payload bytes ' + $expectedBytes
                } else {
                    $tailLen = [int]$expectedBytes
                    $tail = New-Object byte[] $tailLen
                    [System.Array]::Copy($slotBytes, 16, $tail, 0, $tailLen)
                    if (-not (Test-P149ByteArrayEquals -Left $tail -Right ([byte[]]$payloadInfo.fixture))) {
                        $shapeProblem = $stage + ' payload tail bytes do not match the frozen class payload fixture'
                    }
                    $tailSha = Get-P149Sha256Hex -Bytes $tail
                    if ([string]::IsNullOrEmpty($shapeProblem) -and (-not [string]::Equals($tailSha, $expectedSha, [System.StringComparison]::Ordinal))) {
                        $shapeProblem = $stage + ' payload tail sha256 does not match the frozen class payload sha256'
                    }
                }
            } elseif ($stage -ceq 'slot-header-written' -or $stage -ceq 'slot-header-synced') {
                $headerLenValue = [uint64]$slotClass.headerPayloadLen
                if ($headerLenValue -eq [uint64]0) {
                    if ($slotBytes.Length -eq 16) {
                        # Canonical absent shape: attributable-counterexample candidate.
                    } elseif ([int64]$slotBytes.Length -eq (16 + $expectedBytes)) {
                        $tailLen = [int]$expectedBytes
                        $tail = New-Object byte[] $tailLen
                        [System.Array]::Copy($slotBytes, 16, $tail, 0, $tailLen)
                        if (-not (Test-P149ByteArrayEquals -Left $tail -Right ([byte[]]$payloadInfo.fixture))) {
                            $shapeProblem = $stage + ' absent slot payload tail bytes do not match the frozen class payload fixture'
                        }
                        $tailSha = Get-P149Sha256Hex -Bytes $tail
                        if ([string]::IsNullOrEmpty($shapeProblem) -and (-not [string]::Equals($tailSha, $expectedSha, [System.StringComparison]::Ordinal))) {
                            $shapeProblem = $stage + ' absent slot payload tail sha256 does not match the frozen class payload sha256'
                        }
                    } else {
                        $shapeProblem = $stage + ' absent slot.bin size ' + $slotBytes.Length + ' is not 16 or 16 + class payload bytes ' + $expectedBytes
                    }
                } else {
                    if ($headerLenValue -ne [uint64]$expectedBytes) {
                        $shapeProblem = $stage + ' header payloadLen ' + $headerLenValue + ' does not match frozen class payload bytes ' + $expectedBytes
                    } elseif ([int64]$slotBytes.Length -ne (16 + $expectedBytes)) {
                        $shapeProblem = $stage + ' slot.bin size ' + $slotBytes.Length + ' does not match 16 + class payload bytes ' + $expectedBytes
                    } else {
                        $payloadLenInt = [int]$expectedBytes
                        $payload = New-Object byte[] $payloadLenInt
                        [System.Array]::Copy($slotBytes, 16, $payload, 0, $payloadLenInt)
                        if (-not (Test-P149ByteArrayEquals -Left $payload -Right ([byte[]]$payloadInfo.fixture))) {
                            $shapeProblem = $stage + ' payload bytes do not match the frozen class payload fixture'
                        }
                        $payloadSha = Get-P149Sha256Hex -Bytes $payload
                        if ([string]::IsNullOrEmpty($shapeProblem) -and (-not [string]::Equals($payloadSha, $expectedSha, [System.StringComparison]::Ordinal))) {
                            $shapeProblem = $stage + ' payload sha256 does not match the frozen class payload sha256'
                        }
                    }
                }
            } else {
                $shapeProblem = 'unknown stage ' + $stage
            }
            if (-not [string]::IsNullOrEmpty($shapeProblem)) {
                Add-P149RoundFailure $sid ('slot payload shape: ' + $shapeProblem)
            }
        }

        $allowedState = Get-P149AllowedState -Stage $stage
        $inAllowed = [string]::Equals($rawState, $allowedState, [System.StringComparison]::Ordinal)
        if (-not $inAllowed) {
            Add-P149RoundFailure $sid ('observed state ' + $rawState + ' is outside the allowed set {' + $allowedState + '} for ' + $stage)
            $allowedViolationCount = 1
        }

        # Journal binding for this round.
        $journalBindingOk = $false
        if (-not $journalByRound.ContainsKey($sid)) {
            Add-P149RoundFailure $sid 'journal entry is missing'
        } else {
            $journalItem = $journalByRound[$sid]
            $journalEntry = $journalItem.entry
            $journalBindingOk = $true
            $jClass = Get-P149Prop $journalEntry 'class'
            $jStage = Get-P149Prop $journalEntry 'stage'
            $jPid = Get-P149Prop $journalEntry 'pid'
            $jMarker = Get-P149Prop $journalEntry 'markerSha256'
            $jSlot = Get-P149Prop $journalEntry 'slotSha256'
            $jRound = Get-P149Prop $journalEntry 'roundSha256'
            if (-not (Test-P149IsString $jClass) -or -not [string]::Equals([string]$jClass, $class, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'journal class does not match the plan'
                $journalBindingOk = $false
            }
            if (-not (Test-P149IsString $jStage) -or -not [string]::Equals([string]$jStage, $stage, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'journal stage does not match the plan'
                $journalBindingOk = $false
            }
            if (-not (Test-P149IsInteger $jPid) -or -not (Test-P149IsInteger $pidValue) -or [int64]$jPid -ne [int64]$pidValue) {
                Add-P149RoundFailure $sid 'journal pid does not match round pid'
                $journalBindingOk = $false
            }
            if (-not (Test-P149Hex64 $jMarker) -or -not [string]::Equals([string]$jMarker, $markerHashActual, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'journal markerSha256 does not match marker.json bytes'
                $journalBindingOk = $false
            }
            if (-not (Test-P149Hex64 $jSlot) -or -not [string]::Equals([string]$jSlot, $slotHashActual, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'journal slotSha256 does not match slot.bin bytes'
                $journalBindingOk = $false
            }
            $roundHashActual = Get-P149Sha256Hex -Bytes $roundBytes
            if (-not (Test-P149Hex64 $jRound) -or -not [string]::Equals([string]$jRound, $roundHashActual, [System.StringComparison]::Ordinal)) {
                Add-P149RoundFailure $sid 'journal roundSha256 does not match round.json bytes'
                $journalBindingOk = $false
            }
            $expectedSeq = $expectedPlan.IndexOf($planEntry) + 1
            $actualSeq = -1
            if ($journalOrder.ContainsKey($sid)) { $actualSeq = [int]$journalOrder[$sid] }
            if ($actualSeq -ne $expectedSeq) {
                Add-P149RoundFailure $sid 'journal entry sequence does not match the deterministic plan order'
                $journalBindingOk = $false
            }
        }
        if ($journalBindingOk) {
            $stats.journalBindings = $stats.journalBindings + 1
            $totalJournalBindings = $totalJournalBindings + 1
        }

        # Control and mechanism statistics (class-isolated). Mechanism evidence
        # derives only from the marker trace + mechanism tokens, never from
        # post-kill slot state.
        if ($stage -ceq 'slot-written' -or $stage -ceq 'slot-data-synced') {
            $stats.negTotal = $stats.negTotal + 1
            if ($rawState -ceq 'absent') { $stats.negPassed = $stats.negPassed + 1 }
        }
        if ($stage -ceq 'slot-header-synced') {
            $stats.posTotal = $stats.posTotal + 1
            if ($rawState -ceq 'dispatched-unknown') { $stats.posPassed = $stats.posPassed + 1 }
        }
        $mechanismExecuted = $false
        if ($markerOk) {
            $mechanismOk = Test-P149MechanismEvidenceOK -Stage $stage -Trace $trace -Mechanisms $mechanisms
            if ($stage -ceq 'slot-header-written' -and $mechanismOk) {
                $stats.mechWritten = $stats.mechWritten + 1
                $mechanismExecuted = $true
            }
            if ($stage -ceq 'slot-header-synced' -and $mechanismOk) {
                $stats.mechSynced = $stats.mechSynced + 1
                $mechanismExecuted = $true
            }
        }
        # Attributable counterexample: a header-commit stage whose mechanism
        # trace and tokens confirm execution but whose independently computed
        # slot state is absent. Computed corruption is global fail-closed, never
        # a disproven counterexample (rawState would be 'corruption', not 'absent').
        if ((($stage -ceq 'slot-header-written') -or ($stage -ceq 'slot-header-synced')) -and $mechanismExecuted -and ($rawState -ceq 'absent')) {
            $stats.counterexamples = $stats.counterexamples + 1
        }

        # Reconcile state counts (observed raw state; the P149 state set is
        # exactly absent / dispatched-unknown / corruption).
        if ($reconcileStates[$class].ContainsKey($rawState)) {
            $reconcileStates[$class][$rawState] = $reconcileStates[$class][$rawState] + 1
        } else {
            $reconcileStates[$class]['corruption'] = $reconcileStates[$class]['corruption'] + 1
        }

        # Recomputed cut entry.
        $cutTrace = @()
        if ($markerOk -and ($trace -is [System.Array])) { $cutTrace = @($trace) }
        $cutPid = 0
        if (Test-P149IsInteger $pidValue) { $cutPid = [int64]$pidValue }
        $recomputedCut[$sid] = [pscustomobject][ordered]@{
            roundId      = $sid
            class        = $class
            stage        = $stage
            cut          = $stage
            pid          = $cutPid
            trace        = $cutTrace
            markerSha256 = $markerHashActual
        }

        $roundFailureDelta = $script:P149Failures.Count - $failBefore
        if ($roundFailureDelta -gt 0) {
            $stats.validAll = $false
            # The allowed-state violation is the attributable-counterexample
            # signal, not a structural defect; every other round failure is
            # structural (binding, hashes, journal, marker, corruption, orphan).
            if (($roundFailureDelta - $allowedViolationCount) -gt 0) {
                $stats.structOk = $false
            }
        }
    }

    # ------------------------------------------------------------------
    # per-class requirements (A, B, C), structural validity, counterexamples
    # and gate
    # ------------------------------------------------------------------
    $planStructOk = ($expectedPlan.Count -eq $script:P149TotalRounds)
    foreach ($class in $script:P149Classes) {
        $classPlanCount = 0
        foreach ($entry in $expectedPlan) {
            if ($entry.class -ceq $class) { $classPlanCount = $classPlanCount + 1 }
        }
        if ($classPlanCount -ne $script:P149ClassRounds) { $planStructOk = $false }
        foreach ($stage in $script:P149Stages) {
            $cellPlanCount = 0
            foreach ($entry in $expectedPlan) {
                if ($entry.class -ceq $class -and $entry.stage -ceq $stage) { $cellPlanCount = $cellPlanCount + 1 }
            }
            if ($cellPlanCount -ne $script:P149CellRounds) { $planStructOk = $false }
        }
    }
    # Global corruption fail-closes both classes. An orphan only invalidates its
    # own class (per-class orphans == 0 stays below and in requirement A) and
    # blocks top-level proven through globalChecks.orphans == 0; it must not
    # drag the other structurally valid class into structural invalidity.
    $globalStructOk = [bool]($planStructOk -and $premiseSatisfied -and $journalStructOk -and $inventoryStructOk -and ($totalCorruption -eq 0))
    $classStructurallyValid = New-P149OrdinalMap
    $verdictClasses = [ordered]@{}
    foreach ($class in $script:P149Classes) {
        $stats = $classStats[$class]
        $requirementA = ($stats.planned -eq $script:P149ClassRounds) -and
            ($stats.observed -eq $script:P149ClassRounds) -and
            [bool]$stats.validAll -and
            ($stats.corruption -eq 0) -and
            ($stats.orphans -eq 0) -and
            ($stats.journalBindings -eq $script:P149ClassRounds)
        $requirementB = ($stats.negTotal -eq 10) -and ($stats.negPassed -eq 10) -and
            ($stats.posTotal -eq 5) -and ($stats.posPassed -eq 5)
        $requirementC = ($stats.mechWritten -eq 5) -and ($stats.mechSynced -eq 5)
        $classCellsOk = $true
        foreach ($stage in $script:P149Stages) {
            if ([int]$observedCells[$class][$stage] -ne $script:P149CellRounds) { $classCellsOk = $false }
        }
        $structurallyValid = [bool](
            $globalStructOk -and
            [bool]$stats.structOk -and
            ($stats.planned -eq $script:P149ClassRounds) -and
            ($stats.observed -eq $script:P149ClassRounds) -and
            $classCellsOk -and
            ($stats.corruption -eq 0) -and
            ($stats.orphans -eq 0) -and
            ($stats.journalBindings -eq $script:P149ClassRounds)
        )
        $classStructurallyValid[$class] = $structurallyValid
        $classVerdict = 'unresolved'
        if ($structurallyValid -and ($stats.counterexamples -gt 0)) {
            $classVerdict = 'disproven'
        } elseif ($structurallyValid -and $requirementA -and $requirementB -and $requirementC) {
            $classVerdict = 'proven'
        }
        $verdictClasses[$class] = [ordered]@{
            roundsPlanned          = [int]$stats.planned
            roundsObserved         = [int]$stats.observed
            requirementA           = [bool]$requirementA
            requirementB           = [bool]$requirementB
            requirementC           = [bool]$requirementC
            negativeControlsPassed = [int]$stats.negPassed
            negativeControlsTotal  = [int]$stats.negTotal
            positiveControlsPassed = [int]$stats.posPassed
            positiveControlsTotal  = [int]$stats.posTotal
            mechanismHeaderWritten = [int]$stats.mechWritten
            mechanismHeaderSynced  = [int]$stats.mechSynced
            verdict                = $classVerdict
        }
    }
    $discriminationGate = [bool]($verdictClasses['launch-identity'].requirementB -and $verdictClasses['terminal-closure'].requirementB)
    $globalChecks = [ordered]@{
        totalRounds      = [int]$totalObserved
        corruption       = [int]$totalCorruption
        orphans          = [int]$totalOrphans
        journalBindings  = [int]$totalJournalBindings
        premiseSatisfied = [bool]$premiseSatisfied
    }
    $anyCounterexample = $false
    foreach ($class in $script:P149Classes) {
        if ([bool]$classStructurallyValid[$class] -and ([int]$classStats[$class].counterexamples -gt 0)) {
            $anyCounterexample = $true
        }
    }
    $topVerdict = 'unresolved'
    if ($totalCorruption -gt 0) {
        $topVerdict = 'unresolved'
    } elseif ($anyCounterexample) {
        $topVerdict = 'disproven'
    } elseif ($discriminationGate -and
        [bool]$classStructurallyValid['launch-identity'] -and
        [bool]$classStructurallyValid['terminal-closure'] -and
        ($verdictClasses['launch-identity'].verdict -ceq 'proven') -and
        ($verdictClasses['terminal-closure'].verdict -ceq 'proven') -and
        ($totalObserved -eq $script:P149TotalRounds) -and
        ($totalCorruption -eq 0) -and
        ($totalOrphans -eq 0) -and
        ($totalJournalBindings -eq $script:P149TotalRounds) -and
        [bool]$premiseSatisfied) {
        $topVerdict = 'proven'
    }

    # ------------------------------------------------------------------
    # cross-check matrix/cut.json
    # ------------------------------------------------------------------
    $cutFile = Read-P149JsonFile -Path (Join-Path $rootFull 'matrix\cut.json') -Label 'matrix/cut.json' -RootShape array
    if ($null -eq $cutFile) {
        Add-P149Failure 'matrix/cut.json must be a JSON array'
    } elseif (-not ($cutFile -is [System.Array])) {
        Add-P149Failure 'matrix/cut.json must be a JSON array'
    } else {
        $cutItems = @($cutFile)
        if ($cutItems.Count -ne $script:P149TotalRounds) {
            Add-P149Failure ('matrix/cut.json must contain exactly ' + $script:P149TotalRounds + ' entries, got ' + $cutItems.Count)
        }
        $seenCut = New-P149OrdinalMap
        for ($cutIndex = 0; $cutIndex -lt $cutItems.Count; $cutIndex++) {
            $cutItem = $cutItems[$cutIndex]
            if ($null -eq $cutItem -or ($cutItem -isnot [System.Management.Automation.PSCustomObject])) {
                Add-P149Failure 'matrix/cut.json contains a non-object entry'
                continue
            }
            if (-not (Test-P149ExactObjectKeys -Object $cutItem -Required @('roundId', 'class', 'stage', 'cut', 'pid', 'trace', 'markerSha256') -Label ('matrix/cut.json entry ' + $cutIndex))) {
                continue
            }
            $cutId = Get-P149Prop $cutItem 'roundId'
            if (-not (Test-P149IsString $cutId)) {
                Add-P149Failure ('matrix/cut.json entry ' + $cutIndex + ' roundId must be a JSON string')
                continue
            }
            if (-not $recomputedCut.ContainsKey([string]$cutId)) {
                Add-P149Failure ('matrix/cut.json contains an unknown roundId: ' + $cutId)
                continue
            }
            $cutId = [string]$cutId
            if ($seenCut.ContainsKey($cutId)) {
                Add-P149Failure ('matrix/cut.json contains a duplicate roundId: ' + $cutId)
                continue
            }
            $seenCut[$cutId] = $true
            $expectedCut = $recomputedCut[$cutId]
            foreach ($field in @('class', 'stage', 'cut')) {
                $value = Get-P149Prop $cutItem $field
                if (-not (Test-P149IsString $value)) {
                    Add-P149Failure ('matrix/cut.json ' + $cutId + ' ' + $field + ' must be a JSON string')
                } elseif (-not [string]::Equals([string]$value, [string]$expectedCut.$field, [System.StringComparison]::Ordinal)) {
                    Add-P149Failure ('matrix/cut.json ' + $cutId + ' ' + $field + ' mismatch')
                }
            }
            $cutPidValue = Get-P149Prop $cutItem 'pid'
            if (-not (Test-P149IsInteger $cutPidValue)) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' pid must be a JSON integer')
            } elseif ([int64]$cutPidValue -ne [int64]$expectedCut.pid) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' pid mismatch')
            }
            $cutMarkerHash = Get-P149Prop $cutItem 'markerSha256'
            if (-not (Test-P149IsString $cutMarkerHash)) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' markerSha256 must be a JSON string')
            } elseif (-not (Test-P149Hex64 $cutMarkerHash)) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' markerSha256 must be a 64-char lowercase hex string')
            } elseif (-not [string]::Equals([string]$cutMarkerHash, [string]$expectedCut.markerSha256, [System.StringComparison]::Ordinal)) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' markerSha256 mismatch')
            }
            $cutTraceValue = Get-P149Prop $cutItem 'trace'
            if ($null -eq $cutTraceValue -or -not ($cutTraceValue -is [System.Array])) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' trace must be a JSON array')
            } elseif (-not (Test-P149SameStringArray -Left $cutTraceValue -Right $expectedCut.trace)) {
                Add-P149Failure ('matrix/cut.json ' + $cutId + ' trace mismatch')
            }
        }
        foreach ($cutId in $recomputedCut.Keys) {
            if (-not $seenCut.ContainsKey($cutId)) {
                Add-P149Failure ('matrix/cut.json is missing roundId: ' + $cutId)
            }
        }
    }

    # ------------------------------------------------------------------
    # cross-check matrix/reconcile.json
    # ------------------------------------------------------------------
    $reconcileFile = Read-P149JsonFile -Path (Join-Path $rootFull 'matrix\reconcile.json') -Label 'matrix/reconcile.json'
    if ($null -eq $reconcileFile) {
        Add-P149Failure 'matrix/reconcile.json must be a JSON object'
    } elseif ($reconcileFile -isnot [System.Management.Automation.PSCustomObject]) {
        Add-P149Failure 'matrix/reconcile.json must be a JSON object'
    } else {
        [void](Test-P149ExactObjectKeys -Object $reconcileFile -Required @('schema', 'total', 'classes') -Label 'matrix/reconcile.json')
        $reSchema = Get-P149Prop $reconcileFile 'schema'
        if (-not (Test-P149IsString $reSchema)) {
            Add-P149Failure 'matrix/reconcile.json schema must be a JSON string'
        } elseif (-not [string]::Equals([string]$reSchema, 'proofrail.p149.reconcile.v1', [System.StringComparison]::Ordinal)) {
            Add-P149Failure 'matrix/reconcile.json schema must be proofrail.p149.reconcile.v1'
        }
        $reTotal = Get-P149Prop $reconcileFile 'total'
        if (-not (Test-P149IsInteger $reTotal)) {
            Add-P149Failure 'matrix/reconcile.json total must be a JSON integer'
        } elseif ([int64]$reTotal -ne [int64]$totalObserved) {
            Add-P149Failure ('matrix/reconcile.json total = ' + $reTotal + ', recomputed ' + $totalObserved)
        }
        $reClasses = Get-P149Prop $reconcileFile 'classes'
        if ($null -eq $reClasses -or ($reClasses -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149Failure 'matrix/reconcile.json classes must be a JSON object'
        } else {
            [void](Test-P149ExactObjectKeys -Object $reClasses -Required $script:P149Classes -Label 'matrix/reconcile.json classes')
            foreach ($class in $script:P149Classes) {
                $classObj = Get-P149Prop $reClasses $class
                if ($null -eq $classObj -or ($classObj -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P149Failure ('matrix/reconcile.json classes.' + $class + ' must be a JSON object')
                    continue
                }
                [void](Test-P149ExactObjectKeys -Object $classObj -Required @('rounds', 'states') -Label ('matrix/reconcile.json classes.' + $class))
                $roundsValue = Get-P149Prop $classObj 'rounds'
                $expectedRounds = [int]$reconcileRounds[$class]
                if (-not (Test-P149IsInteger $roundsValue)) {
                    Add-P149Failure ('matrix/reconcile.json classes.' + $class + '.rounds must be a JSON integer')
                } elseif ([int64]$roundsValue -ne [int64]$expectedRounds) {
                    Add-P149Failure ('matrix/reconcile.json classes.' + $class + '.rounds = ' + $roundsValue + ', recomputed ' + $expectedRounds)
                }
                $statesObj = Get-P149Prop $classObj 'states'
                if ($null -eq $statesObj -or ($statesObj -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P149Failure ('matrix/reconcile.json classes.' + $class + '.states must be a JSON object')
                    continue
                }
                [void](Test-P149ExactObjectKeys -Object $statesObj -Required @('absent', 'dispatched-unknown', 'corruption') -Label ('matrix/reconcile.json classes.' + $class + '.states'))
                foreach ($stateKey in @('absent', 'dispatched-unknown', 'corruption')) {
                    $stateValue = Get-P149Prop $statesObj $stateKey
                    $expectedCount = [int]$reconcileStates[$class][$stateKey]
                    if (-not (Test-P149IsInteger $stateValue)) {
                        Add-P149Failure ('matrix/reconcile.json classes.' + $class + '.states.' + $stateKey + ' must be a JSON integer')
                    } elseif ([int64]$stateValue -ne [int64]$expectedCount) {
                        Add-P149Failure ('matrix/reconcile.json classes.' + $class + '.states.' + $stateKey + ' = ' + $stateValue + ', recomputed ' + $expectedCount)
                    }
                }
            }
        }
    }

    # ------------------------------------------------------------------
    # compare stored matrix/verdict.json against the recomputed verdict
    # ------------------------------------------------------------------
    $verdictPath = Join-Path $rootFull 'matrix\verdict.json'
    $storedVerdict = Read-P149JsonFile -Path $verdictPath -Label 'matrix/verdict.json' -RootShape object
    if ($null -ne $storedVerdict) {
        [void](Test-P149ExactObjectKeys -Object $storedVerdict -Required @('schema', 'premise', 'classes', 'discriminationGate', 'globalChecks', 'verdict') -Label 'verdict')
        Assert-P149Field -Object $storedVerdict -Name 'schema' -Expected 'proofrail.p149.verdict.v1' -Kind 'string' -Label 'verdict'
        Assert-P149Field -Object $storedVerdict -Name 'premise' -Expected $script:P149PremiseName -Kind 'string' -Label 'verdict'
        $storedClasses = Get-P149Prop $storedVerdict 'classes'
        if ($null -eq $storedClasses -or ($storedClasses -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149Failure 'verdict.classes must be a JSON object'
        } else {
            [void](Test-P149ExactObjectKeys -Object $storedClasses -Required $script:P149Classes -Label 'verdict.classes')
            foreach ($class in $script:P149Classes) {
                $classObject = Get-P149Prop $storedClasses $class
                if ($null -eq $classObject -or ($classObject -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P149Failure ('verdict.classes.' + $class + ' must be a JSON object')
                    continue
                }
                [void](Test-P149ExactObjectKeys -Object $classObject -Required @('roundsPlanned', 'roundsObserved', 'requirementA', 'requirementB', 'requirementC', 'negativeControlsPassed', 'negativeControlsTotal', 'positiveControlsPassed', 'positiveControlsTotal', 'mechanismHeaderWritten', 'mechanismHeaderSynced', 'verdict') -Label ('verdict.classes.' + $class))
                $expectedClass = $verdictClasses[$class]
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'roundsPlanned' -Expected $expectedClass.roundsPlanned -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'roundsObserved' -Expected $expectedClass.roundsObserved -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'requirementA' -Expected $expectedClass.requirementA -Kind 'bool'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'requirementB' -Expected $expectedClass.requirementB -Kind 'bool'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'requirementC' -Expected $expectedClass.requirementC -Kind 'bool'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'negativeControlsPassed' -Expected $expectedClass.negativeControlsPassed -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'negativeControlsTotal' -Expected $expectedClass.negativeControlsTotal -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'positiveControlsPassed' -Expected $expectedClass.positiveControlsPassed -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'positiveControlsTotal' -Expected $expectedClass.positiveControlsTotal -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'mechanismHeaderWritten' -Expected $expectedClass.mechanismHeaderWritten -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'mechanismHeaderSynced' -Expected $expectedClass.mechanismHeaderSynced -Kind 'int'
                Assert-P149ClassField -ClassObject $classObject -ClassName $class -Name 'verdict' -Expected $expectedClass.verdict -Kind 'string'
            }
        }
        Assert-P149Field -Object $storedVerdict -Name 'discriminationGate' -Expected $discriminationGate -Kind 'bool' -Label 'verdict'
        $storedGlobal = Get-P149Prop $storedVerdict 'globalChecks'
        if ($null -eq $storedGlobal -or ($storedGlobal -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P149Failure 'verdict.globalChecks must be a JSON object'
        } else {
            [void](Test-P149ExactObjectKeys -Object $storedGlobal -Required @('totalRounds', 'corruption', 'orphans', 'journalBindings', 'premiseSatisfied') -Label 'verdict.globalChecks')
            Assert-P149Field -Object $storedGlobal -Name 'totalRounds' -Expected $globalChecks.totalRounds -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P149Field -Object $storedGlobal -Name 'corruption' -Expected $globalChecks.corruption -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P149Field -Object $storedGlobal -Name 'orphans' -Expected $globalChecks.orphans -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P149Field -Object $storedGlobal -Name 'journalBindings' -Expected $globalChecks.journalBindings -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P149Field -Object $storedGlobal -Name 'premiseSatisfied' -Expected $globalChecks.premiseSatisfied -Kind 'bool' -Label 'verdict.globalChecks'
        }
        Assert-P149Field -Object $storedVerdict -Name 'verdict' -Expected $topVerdict -Kind 'string' -Label 'verdict'
    }

    if ($script:P149Failures.Count -gt 0) {
        foreach ($failure in $script:P149Failures) {
            Write-Output ('FAIL: ' + $failure)
        }
    }

    # A structurally valid attributable counterexample must surface as
    # VERDICT disproven even though it also produces out-of-set raw failures;
    # it is never hidden behind the generic failure summary.
    if ($topVerdict -eq 'disproven') {
        Write-P149VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
        exit 1
    }
    # A completed recomputation that lands on unresolved prints the VERDICT
    # unresolved report (failures already printed above) and exits 1. Missing or
    # unparseable inputs still fall through to the generic VERDICT: FAIL branch.
    if (($topVerdict -eq 'unresolved') -and (-not $script:P149InputIncomplete)) {
        Write-P149VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
        exit 1
    }
    if ($script:P149Failures.Count -gt 0) {
        Write-Output ('VERDICT: FAIL (' + $script:P149Failures.Count + ' failures)')
        exit 1
    }
    if ($topVerdict -ne 'proven') {
        Write-P149VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
        exit 1
    }

    Write-Output 'P149 VERDICT OK'
    Write-P149VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
    exit 0
} catch {
    Write-Output ('FAIL: verifier exception: ' + $_.Exception.Message)
    exit 1
}
