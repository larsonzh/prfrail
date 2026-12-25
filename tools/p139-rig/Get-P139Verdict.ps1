# Get-P139Verdict.ps1 - independent recomputer/verifier for the P139 L/T C6 slot
# process-kill durability evidence directory.
#
# It does NOT trust matrix\verdict.json as a source of truth. It recomputes the
# whole verdict from premise.json, matrix\plan.json, rounds\*\round.json,
# rounds\*\marker.json, rounds\*\slot.bin and journal.jsonl, cross-checks
# matrix\cut.json and matrix\reconcile.json, and only then compares the stored
# matrix\verdict.json against the recomputed semantic fields. Any mismatch,
# missing artifact, corruption, out-of-set state, hash/chain break or
# cross-class mixing prints FAIL lines and exits 1.
#
# P139 fix3 hardening:
#   - requestId is fixed per class (request-p139-l / request-p139-t) and every
#     round's payload bytes/digest are pinned to the premise freeze fields;
#   - the marker trace must be an exact contiguous stage prefix and the marker
#     mechanisms array must match the expected tokens for the cut stage;
#   - stage slot shapes are validated independently from each slot.bin
#     (slot-created 16B, negative controls carry the real payload tail, header
#     stages carry the committed payload bytes);
#   - required JSON artifacts must be present, non-null and of the right shape;
#   - all IDs/classes/stages/hashes/requestIds are compared ordinal
#     case-sensitively, matching the Go verifier.
#
# The verifier is read-only: it never writes or overwrites verdict.json.
#
# Encoding: UTF-8 with BOM + LF. All comments and messages are English.
#
# JSON parsing limitation: payload objects are parsed with PowerShell
# ConvertFrom-Json, which does NOT reject duplicate object keys (unlike Go
# evidence.Canonicalize strict decoding). This parity limitation is registered
# in the P139 report; the Go verifier is authoritative for strict canonical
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

$script:P139PremiseName = 'windows-local-ntfs-fixed-c6slot-process-kill'
$script:P139Classes = @('L', 'T')
$script:P139Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P139TotalRounds = 50
$script:P139ClassRounds = 25
$script:P139CellRounds = 5
$script:P139RecordBound = [uint64]1048576
$script:P139Failures = New-Object System.Collections.ArrayList

$script:P139JsonSupportsDateKind = $false
try {
    $null = '{"d":"2026-01-01T00:00:00Z"}' | ConvertFrom-Json -DateKind String
    $script:P139JsonSupportsDateKind = $true
} catch {
    $script:P139JsonSupportsDateKind = $false
}

$script:P139JsonSupportsNoEnumerate = $false
try {
    $null = ConvertFrom-Json -InputObject '[1]' -NoEnumerate
    $script:P139JsonSupportsNoEnumerate = $true
} catch {
    $script:P139JsonSupportsNoEnumerate = $false
}

# ConvertFrom-P139Json parses JSON with PowerShell ConvertFrom-Json only. It
# does not reject duplicate keys; see the header note for the Go-side strict
# canonical decoding authority.
function ConvertFrom-P139Json {
    param([Parameter(Mandatory = $true)][string]$Text)
    if ($script:P139JsonSupportsDateKind) {
        return ($Text | ConvertFrom-Json -DateKind String)
    }
    return ($Text | ConvertFrom-Json)
}

function Add-P139Failure {
    param([string]$Message)
    [void]$script:P139Failures.Add($Message)
}

function Add-P139RoundFailure {
    param([string]$RoundId, [string]$Message)
    Add-P139Failure ('round ' + $RoundId + ': ' + $Message)
}

function New-P139OrdinalMap {
    return [System.Collections.Hashtable]::new([System.StringComparer]::Ordinal)
}

function Get-P139RequestIdForClass {
    param([string]$Class)
    if ($Class -ceq 'L') { return 'request-p139-l' }
    if ($Class -ceq 'T') { return 'request-p139-t' }
    return ''
}

function Get-P139ExpectedMechanisms {
    param([string]$Stage)
    if ($Stage -ceq 'slot-data-synced') { return @('flush-1-executed') }
    if ($Stage -ceq 'slot-header-written') { return @('flush-1-executed', 'header-write-executed') }
    if ($Stage -ceq 'slot-header-synced') { return @('flush-1-executed', 'header-write-executed', 'flush-2-executed') }
    return @()
}

function Test-P139ByteArrayEquals {
    param([byte[]]$Left, [byte[]]$Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    if ($Left.Length -ne $Right.Length) { return $false }
    for ($i = 0; $i -lt $Left.Length; $i++) {
        if ($Left[$i] -ne $Right[$i]) { return $false }
    }
    return $true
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

function Test-P139IsInteger {
    param($Value)
    if ($null -eq $Value) { return $false }
    if ($Value -is [bool]) { return $false }
    return ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [uint32] -or $Value -is [uint64])
}

function Test-P139IsBool {
    param($Value)
    return ($Value -is [bool])
}

function Test-P139IsString {
    param($Value)
    return ($Value -is [string])
}

function Get-P139Prop {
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

function Test-P139HasProp {
    param($Object, [string]$Name)
    if ($null -eq $Object) { return $false }
    foreach ($prop in $Object.PSObject.Properties) {
        if ([string]::Equals([string]$prop.Name, $Name, [System.StringComparison]::Ordinal)) { return $true }
    }
    return $false
}

# Test-P139ExactObjectKeys enforces exact case-sensitive key names: every
# required key must be present and every present key must be required or
# optional. This mirrors the Go verifier's raw key-set checks and makes
# case-mismatched keys fail with an explicit diagnostic.
function Test-P139ExactObjectKeys {
    param($Object, [string[]]$Required, [string[]]$Optional = @(), [string]$Label)
    if ($null -eq $Object -or ($Object -isnot [System.Management.Automation.PSCustomObject])) {
        Add-P139Failure ($Label + ' must be a JSON object')
        return $false
    }
    $allowed = New-P139OrdinalMap
    $missing = New-Object System.Collections.ArrayList
    foreach ($name in $Required) {
        $allowed[$name] = $true
        if (-not (Test-P139HasProp -Object $Object -Name $name)) {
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
    Add-P139Failure ($Label + ' keys mismatch: missing [' + $missingText + '], unexpected [' + $unexpectedText + ']')
    return $false
}

function Test-P139Hex64 {
    param($Value)
    if (-not (Test-P139IsString $Value)) { return $false }
    return ([string]$Value -cmatch '^[0-9a-f]{64}$')
}

# Get-P139JsonRootKind classifies the JSON root from the raw trimmed text,
# before any parser can unroll a single-element array into an object or flatten
# a wrapped array.
function Get-P139JsonRootKind {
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

function Read-P139JsonFile {
    param([string]$Path, [string]$Label, [string]$RootShape = 'object')
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        Add-P139Failure ($Label + ' is missing')
        return $null
    }
    try {
        $bytes = [System.IO.File]::ReadAllBytes($Path)
        if ($bytes.Length -eq 0) {
            Add-P139Failure ($Label + ' is empty')
            return $null
        }
        $text = [System.Text.Encoding]::UTF8.GetString($bytes)
        if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
        $trimmedText = $text.Trim()
        if ($trimmedText.Length -eq 0) {
            Add-P139Failure ($Label + ' is empty')
            return $null
        }
        $rootKind = Get-P139JsonRootKind -Text $trimmedText
        if ($rootKind -eq 'null') {
            Add-P139Failure ($Label + ' is JSON null')
            return $null
        }
        if ($RootShape -eq 'object') {
            if ($rootKind -ne 'object') {
                Add-P139Failure ($Label + ' root must be a JSON object')
                return $null
            }
            $parsedObject = ConvertFrom-P139Json -Text $trimmedText
            if ($null -eq $parsedObject) {
                Add-P139Failure ($Label + ' is JSON null')
                return $null
            }
            if ($parsedObject -isnot [System.Management.Automation.PSCustomObject]) {
                Add-P139Failure ($Label + ' must be a JSON object')
                return $null
            }
            return $parsedObject
        }
        if ($RootShape -eq 'array') {
            if ($rootKind -ne 'array') {
                Add-P139Failure ($Label + ' root must be a JSON array')
                return $null
            }
            $inner = $trimmedText.Substring(1, $trimmedText.Length - 2).Trim()
            if ($inner.Length -gt 0 -and $inner[0] -ne '{') {
                Add-P139Failure ($Label + ' root must be a JSON array of objects')
                return $null
            }
            $parsedArray = $null
            if ($script:P139JsonSupportsDateKind -and $script:P139JsonSupportsNoEnumerate) {
                $parsedArray = ConvertFrom-Json -InputObject $trimmedText -DateKind String -NoEnumerate
            } elseif ($script:P139JsonSupportsDateKind) {
                $parsedArray = $trimmedText | ConvertFrom-Json -DateKind String
            } elseif ($script:P139JsonSupportsNoEnumerate) {
                $parsedArray = ConvertFrom-Json -InputObject $trimmedText -NoEnumerate
            } else {
                $parsedArray = $trimmedText | ConvertFrom-Json
            }
            if ($null -eq $parsedArray) {
                Add-P139Failure ($Label + ' is JSON null')
                return $null
            }
            if (-not ($parsedArray -is [System.Array])) {
                Add-P139Failure ($Label + ' root must be a JSON array')
                return $null
            }
            foreach ($item in @($parsedArray)) {
                if ($null -eq $item -or ($item -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P139Failure ($Label + ' root must be a JSON array of objects')
                    return $null
                }
            }
            return ,$parsedArray
        }
        Add-P139Failure ($Label + ' root shape is not supported')
        return $null
    } catch {
        Add-P139Failure ($Label + ' could not be parsed as JSON: ' + $_.Exception.Message)
        return $null
    }
}

function Get-P139StageIndex {
    param([string]$Stage)
    for ($i = 0; $i -lt $script:P139Stages.Length; $i++) {
        if ($script:P139Stages[$i] -ceq $Stage) { return $i }
    }
    return -1
}

function Get-P139AllowedState {
    param([string]$Stage)
    if ($Stage -ceq 'slot-created' -or $Stage -ceq 'slot-written' -or $Stage -ceq 'slot-data-synced') { return 'absent' }
    if ($Stage -ceq 'slot-header-written' -or $Stage -ceq 'slot-header-synced') { return 'dispatched-unknown' }
    return ''
}

function Test-P139StringArrayEquals {
    param($Value, [string[]]$Expected, [string]$Label)
    if ($null -eq $Value -or -not ($Value -is [System.Array])) {
        Add-P139Failure ($Label + ' must be a JSON array')
        return $false
    }
    $items = @($Value)
    if ($items.Count -ne $Expected.Length) {
        Add-P139Failure ($Label + ' length = ' + $items.Count + ', want ' + $Expected.Length)
        return $false
    }
    $allOk = $true
    for ($i = 0; $i -lt $Expected.Length; $i++) {
        if (-not (Test-P139IsString $items[$i])) {
            Add-P139Failure ($Label + ' item ' + $i + ' must be a JSON string')
            $allOk = $false
        } elseif (-not [string]::Equals([string]$items[$i], [string]$Expected[$i], [System.StringComparison]::Ordinal)) {
            Add-P139Failure ($Label + ' item ' + $i + ' = ' + $items[$i] + ', want ' + $Expected[$i])
            $allOk = $false
        }
    }
    return $allOk
}

# Test-P139TraceBinding requires an exact contiguous prefix: the trace length
# must be cutIndex+1 and every item must equal stages[i]. Skipping a stage is
# never a valid prefix.
function Test-P139TraceBinding {
    param($Trace, [string]$Cut)
    if ($null -eq $Trace -or -not ($Trace -is [System.Array])) { return $false }
    $items = @($Trace)
    $cutIndex = Get-P139StageIndex -Stage $Cut
    if ($cutIndex -lt 0) { return $false }
    if ($items.Count -ne ($cutIndex + 1)) { return $false }
    for ($i = 0; $i -le $cutIndex; $i++) {
        if (-not (Test-P139IsString $items[$i])) { return $false }
        if (-not [string]::Equals([string]$items[$i], $script:P139Stages[$i], [System.StringComparison]::Ordinal)) { return $false }
    }
    return $true
}

function Test-P139TracePrefix {
    param($Trace, [string[]]$Prefix)
    if ($null -eq $Trace -or -not ($Trace -is [System.Array])) { return $false }
    $items = @($Trace)
    if ($items.Count -lt $Prefix.Length) { return $false }
    for ($i = 0; $i -lt $Prefix.Length; $i++) {
        if (-not (Test-P139IsString $items[$i])) { return $false }
        if (-not [string]::Equals([string]$items[$i], [string]$Prefix[$i], [System.StringComparison]::Ordinal)) { return $false }
    }
    return $true
}

function Test-P139SameStringArray {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    if (-not ($Left -is [System.Array]) -or -not ($Right -is [System.Array])) { return $false }
    $leftItems = @($Left)
    $rightItems = @($Right)
    if ($leftItems.Count -ne $rightItems.Count) { return $false }
    for ($i = 0; $i -lt $leftItems.Count; $i++) {
        if (-not (Test-P139IsString $leftItems[$i]) -or -not (Test-P139IsString $rightItems[$i])) { return $false }
        if (-not [string]::Equals([string]$leftItems[$i], [string]$rightItems[$i], [System.StringComparison]::Ordinal)) { return $false }
    }
    return $true
}

function Test-P139MechanismEvidenceOK {
    param($Stage, $Trace, $Mechanisms)
    if (-not (Test-P139TraceBinding -Trace $Trace -Cut ([string]$Stage))) { return $false }
    $expected = @(Get-P139ExpectedMechanisms -Stage ([string]$Stage))
    return (Test-P139SameStringArray -Left $Mechanisms -Right $expected)
}

# Get-P139SlotClassification is the independent raw slot validator. It derives
# the observed state from the exact slot.bin bytes: magic first, then the length
# class. payloadLen 0 is absent even when the file carries an uncommitted
# payload tail (size > 16); payloadLen > 0 requires an exact total length, JSON
# object decoding (ConvertFrom-Json, which does not reject duplicate keys) and
# the class-specific requestId binding.
function Get-P139SlotClassification {
    param([byte[]]$Raw, [string]$Class, [string]$RequestId)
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
    if ($payloadLen -gt $script:P139RecordBound) {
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
    if ((Get-P139JsonRootKind -Text $text) -ne 'object') {
        $result.detail = 'slot payload is not a JSON object'
        return [pscustomobject]$result
    }
    $parsed = $null
    try {
        $parsed = ConvertFrom-P139Json -Text $text
    } catch {
        $result.detail = ('slot payload is not a parseable JSON object: ' + $_.Exception.Message)
        return [pscustomobject]$result
    }
    if ($null -eq $parsed -or ($parsed -isnot [System.Management.Automation.PSCustomObject])) {
        $result.detail = 'slot payload is not a JSON object'
        return [pscustomobject]$result
    }
    $bound = $null
    if ($Class -ceq 'L') {
        $receipt = Get-P139Prop -Object $parsed -Name 'receipt'
        $bound = Get-P139Prop -Object $receipt -Name 'requestId'
    } else {
        $intent = Get-P139Prop -Object $parsed -Name 'intent'
        $bound = Get-P139Prop -Object $intent -Name 'requestId'
    }
    if (-not (Test-P139IsString $bound) -or (-not [string]::Equals([string]$bound, $RequestId, [System.StringComparison]::Ordinal))) {
        $result.detail = 'slot payload requestId does not bind the round requestId'
        return [pscustomobject]$result
    }
    $result.state = 'dispatched-unknown'
    $result.found = $true
    $result.decodeOk = $true
    $result.corruption = $false
    return [pscustomobject]$result
}

# Test-P139IndependentSlotCorruption classifies slot.bin bytes for corruption
# even when round.json is missing or not an object. It returns $true and
# records the failure when the slot exists and classifies as corruption.
function Test-P139IndependentSlotCorruption {
    param([string]$RoundDir, [string]$RoundId, [string]$Class)
    $slotPath = Join-Path $RoundDir 'slot.bin'
    if (-not (Test-Path -LiteralPath $slotPath -PathType Leaf)) { return $false }
    $slotBytes = [System.IO.File]::ReadAllBytes($slotPath)
    $requestId = Get-P139RequestIdForClass -Class $Class
    $classification = Get-P139SlotClassification -Raw $slotBytes -Class $Class -RequestId $requestId
    if (-not [bool]$classification.corruption) { return $false }
    Add-P139RoundFailure $RoundId ('slot.bin classified corruption fail-closed: ' + [string]$classification.detail)
    return $true
}

function Read-P139Journal {
    param([string]$Path)
    $result = [ordered]@{
        entries = (New-Object System.Collections.ArrayList)
        count   = 0
    }
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        Add-P139Failure 'journal.jsonl is missing'
        return $result
    }
    $raw = [System.IO.File]::ReadAllBytes($Path)
    if ($raw.Length -eq 0) {
        Add-P139Failure 'journal.jsonl is empty'
        return $result
    }
    if ($raw[$raw.Length - 1] -ne 10) {
        Add-P139Failure 'journal.jsonl must end with LF'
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
    if ($lines.Count -ne $script:P139TotalRounds) {
        Add-P139Failure ('journal.jsonl must contain exactly ' + $script:P139TotalRounds + ' lines, got ' + $lines.Count)
    }
    $prevHash = ('0' * 64)
    for ($i = 0; $i -lt $lines.Count; $i++) {
        $lineBytes = $lines[$i]
        $lineNumber = $i + 1
        if ($lineBytes.Length -eq 0) {
            Add-P139Failure ('journal line ' + $lineNumber + ' is empty')
            $prevHash = Get-P139Sha256Hex -Bytes $lineBytes
            continue
        }
        $text = [System.Text.Encoding]::UTF8.GetString($lineBytes)
        if ($text.Length -gt 0 -and $text[0] -eq [char]0xFEFF) { $text = $text.Substring(1) }
        if ((Get-P139JsonRootKind -Text $text) -ne 'object') {
            Add-P139Failure ('journal line ' + $lineNumber + ' is not a JSON object')
            $prevHash = Get-P139Sha256Hex -Bytes $lineBytes
            continue
        }
        $entry = $null
        try {
            $entry = ConvertFrom-P139Json -Text $text
        } catch {
            Add-P139Failure ('journal line ' + $lineNumber + ' is not valid JSON: ' + $_.Exception.Message)
            $prevHash = Get-P139Sha256Hex -Bytes $lineBytes
            continue
        }
        if ($null -eq $entry -or ($entry -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139Failure ('journal line ' + $lineNumber + ' is not a JSON object')
            $prevHash = Get-P139Sha256Hex -Bytes $lineBytes
            continue
        }
        [void](Test-P139ExactObjectKeys -Object $entry -Required @('seq', 'roundId', 'class', 'stage', 'pid', 'markerSha256', 'slotSha256', 'roundSha256', 'prev') -Label ('journal line ' + $lineNumber))
        $seq = Get-P139Prop $entry 'seq'
        if (-not (Test-P139IsInteger $seq)) {
            Add-P139Failure ('journal line ' + $lineNumber + ' seq must be a JSON integer')
        } elseif ([int64]$seq -ne [int64]$lineNumber) {
            Add-P139Failure ('journal line ' + $lineNumber + ' seq must be ' + $lineNumber)
        }
        $prev = Get-P139Prop $entry 'prev'
        if (-not (Test-P139Hex64 $prev)) {
            Add-P139Failure ('journal line ' + $lineNumber + ' prev is not a 64-char lowercase hex string')
        } elseif (-not [string]::Equals([string]$prev, $prevHash, [System.StringComparison]::Ordinal)) {
            Add-P139Failure ('journal line ' + $lineNumber + ' prev hash chain break')
        }
        foreach ($field in @('roundId', 'class', 'stage')) {
            $value = Get-P139Prop $entry $field
            if (-not (Test-P139IsString $value)) {
                Add-P139Failure ('journal line ' + $lineNumber + ' ' + $field + ' must be a non-empty string')
            } elseif (([string]$value).Length -eq 0) {
                Add-P139Failure ('journal line ' + $lineNumber + ' ' + $field + ' must be a non-empty string')
            }
        }
        $pidValue = Get-P139Prop $entry 'pid'
        if (-not (Test-P139IsInteger $pidValue)) {
            Add-P139Failure ('journal line ' + $lineNumber + ' pid must be a JSON integer')
        } elseif ([int64]$pidValue -le 0) {
            Add-P139Failure ('journal line ' + $lineNumber + ' pid must be a positive integer')
        }
        foreach ($field in @('markerSha256', 'slotSha256', 'roundSha256')) {
            $value = Get-P139Prop $entry $field
            if (-not (Test-P139Hex64 $value)) {
                Add-P139Failure ('journal line ' + $lineNumber + ' ' + $field + ' is not a 64-char lowercase hex string')
            }
        }
        [void]$result.entries.Add([pscustomobject]@{ entry = $entry; raw = $lineBytes; index = $i })
        $prevHash = Get-P139Sha256Hex -Bytes $lineBytes
    }
    return $result
}

function Assert-P139Field {
    param($Object, [string]$Name, $Expected, [string]$Kind, [string]$Label)
    if ($null -eq $Object -or -not (Test-P139HasProp $Object $Name)) {
        Add-P139Failure ($Label + '.' + $Name + ' is missing')
        return
    }
    $value = Get-P139Prop $Object $Name
    if ($Kind -eq 'int') {
        if (-not (Test-P139IsInteger $value)) {
            Add-P139Failure ($Label + '.' + $Name + ' must be a JSON integer')
            return
        }
        if ([int64]$value -ne [int64]$Expected) {
            Add-P139Failure ($Label + '.' + $Name + ' = ' + $value + ', recomputed ' + $Expected)
        }
        return
    }
    if ($Kind -eq 'bool') {
        if (-not (Test-P139IsBool $value)) {
            Add-P139Failure ($Label + '.' + $Name + ' must be a JSON boolean')
            return
        }
        if ([bool]$value -ne [bool]$Expected) {
            Add-P139Failure ($Label + '.' + $Name + ' = ' + $value.ToString().ToLowerInvariant() + ', recomputed ' + ([bool]$Expected).ToString().ToLowerInvariant())
        }
        return
    }
    if ($Kind -eq 'string') {
        if (-not (Test-P139IsString $value)) {
            Add-P139Failure ($Label + '.' + $Name + ' must be a JSON string')
            return
        }
        if (-not [string]::Equals([string]$value, [string]$Expected, [System.StringComparison]::Ordinal)) {
            Add-P139Failure ($Label + '.' + $Name + ' = ' + $value + ', recomputed ' + $Expected)
        }
        return
    }
    Add-P139Failure ($Label + '.' + $Name + ' has unknown expected kind ' + $Kind)
}

function Assert-P139ClassField {
    param($ClassObject, [string]$ClassName, [string]$Name, $Expected, [string]$Kind)
    if ($null -eq $ClassObject -or ($ClassObject -isnot [System.Management.Automation.PSCustomObject])) {
        Add-P139Failure ('verdict.classes.' + $ClassName + ' must be a JSON object')
        return
    }
    Assert-P139Field -Object $ClassObject -Name $Name -Expected $Expected -Kind $Kind -Label ('verdict.classes.' + $ClassName)
}

function Format-P139Bool {
    param([bool]$Value)
    if ($Value) { return 'true' }
    return 'false'
}

function Write-P139VerdictReport {
    param($VerdictClasses, $ClassStats, [bool]$DiscriminationGateValue, $GlobalChecks, [string]$TopVerdictValue)
    foreach ($class in $script:P139Classes) {
        $vc = $VerdictClasses[$class]
        Write-Output ('CLASS ' + $class + ': rounds=' + $vc.roundsObserved + '/' + $vc.roundsPlanned +
            ' A=' + (Format-P139Bool -Value $vc.requirementA) +
            ' B=' + (Format-P139Bool -Value $vc.requirementB) +
            ' C=' + (Format-P139Bool -Value $vc.requirementC) +
            ' neg=' + $vc.negativeControlsPassed + '/' + $vc.negativeControlsTotal +
            ' pos=' + $vc.positiveControlsPassed + '/' + $vc.positiveControlsTotal +
            ' mech=' + $vc.mechanismHeaderWritten + '/' + $vc.mechanismHeaderSynced +
            ' counterexamples=' + [int]$ClassStats[$class].counterexamples +
            ' verdict=' + $vc.verdict)
    }
    Write-Output ('GATE discriminationGate=' + (Format-P139Bool -Value $DiscriminationGateValue) +
        ' totalRounds=' + $GlobalChecks.totalRounds +
        ' corruption=' + $GlobalChecks.corruption +
        ' orphans=' + $GlobalChecks.orphans +
        ' journalBindings=' + $GlobalChecks.journalBindings +
        ' premiseSatisfied=' + (Format-P139Bool -Value $GlobalChecks.premiseSatisfied))
    Write-Output ('VERDICT ' + $TopVerdictValue)
}

function Exit-P139WithFailures {
    foreach ($failure in $script:P139Failures) {
        Write-Output ('FAIL: ' + $failure)
    }
    Write-Output ('VERDICT: FAIL (' + $script:P139Failures.Count + ' failures)')
    exit 1
}

try {
    if ([string]::IsNullOrWhiteSpace($Root)) {
        Add-P139Failure '-Root is required'
        Exit-P139WithFailures
    }
    if (-not (Test-Path -LiteralPath $Root -PathType Container)) {
        Add-P139Failure ('-Root directory does not exist: ' + $Root)
        Exit-P139WithFailures
    }
    $rootFull = [System.IO.Path]::GetFullPath($Root)

    # ------------------------------------------------------------------
    # premise.json (hardcoded expected constants, never trusted blindly)
    # ------------------------------------------------------------------
    $premiseSatisfied = $true
    $premisePayloadByClass = New-P139OrdinalMap
    $premisePayloadByClass['L'] = @{ ok = $false; bytes = [int64]0; sha = ''; seen = $null; seenSet = $false }
    $premisePayloadByClass['T'] = @{ ok = $false; bytes = [int64]0; sha = ''; seen = $null; seenSet = $false }
    $premise = Read-P139JsonFile -Path (Join-Path $rootFull 'premise.json') -Label 'premise.json'
    if ($null -eq $premise) {
        $premiseSatisfied = $false
    } elseif ($premise -isnot [System.Management.Automation.PSCustomObject]) {
        Add-P139Failure 'premise.json must be a JSON object'
        $premiseSatisfied = $false
    } else {
        if (-not (Test-P139ExactObjectKeys -Object $premise -Required @('schema', 'platform', 'premise', 'buildTags', 'volume', 'injection', 'powerLossCovered', 'roundsPerCell', 'classes', 'stages', 'launchIntentPayloadBytes', 'terminalIntentPayloadBytes', 'launchIntentPayloadSha256', 'terminalIntentPayloadSha256') -Label 'premise.json')) {
            $premiseSatisfied = $false
        }
        $schema = Get-P139Prop $premise 'schema'
        if (-not (Test-P139IsString $schema)) {
            Add-P139Failure 'premise.json schema must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$schema, 'proofrail.p139.premise.v1', [System.StringComparison]::Ordinal)) {
            Add-P139Failure 'premise.json schema must be proofrail.p139.premise.v1'
            $premiseSatisfied = $false
        }
        $platform = Get-P139Prop $premise 'platform'
        if (-not (Test-P139IsString $platform)) {
            Add-P139Failure 'premise.json platform must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$platform, 'windows', [System.StringComparison]::Ordinal)) {
            Add-P139Failure 'premise.json platform must be windows'
            $premiseSatisfied = $false
        }
        $premiseName = Get-P139Prop $premise 'premise'
        if (-not (Test-P139IsString $premiseName)) {
            Add-P139Failure 'premise.json premise must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$premiseName, $script:P139PremiseName, [System.StringComparison]::Ordinal)) {
            Add-P139Failure ('premise.json premise must be ' + $script:P139PremiseName)
            $premiseSatisfied = $false
        }
        $injection = Get-P139Prop $premise 'injection'
        if (-not (Test-P139IsString $injection)) {
            Add-P139Failure 'premise.json injection must be a JSON string'
            $premiseSatisfied = $false
        } elseif (-not [string]::Equals([string]$injection, 'process-kill', [System.StringComparison]::Ordinal)) {
            Add-P139Failure 'premise.json injection must be process-kill'
            $premiseSatisfied = $false
        }
        $powerLoss = Get-P139Prop $premise 'powerLossCovered'
        if (-not (Test-P139IsBool $powerLoss)) {
            Add-P139Failure 'premise.json powerLossCovered must be a JSON boolean'
            $premiseSatisfied = $false
        } elseif ([bool]$powerLoss -ne $false) {
            Add-P139Failure 'premise.json powerLossCovered must be false'
            $premiseSatisfied = $false
        }
        $roundsPerCell = Get-P139Prop $premise 'roundsPerCell'
        if (-not (Test-P139IsInteger $roundsPerCell)) {
            Add-P139Failure 'premise.json roundsPerCell must be a JSON integer'
            $premiseSatisfied = $false
        } elseif ([int64]$roundsPerCell -ne [int64]$script:P139CellRounds) {
            Add-P139Failure 'premise.json roundsPerCell must be 5'
            $premiseSatisfied = $false
        }
        if (-not (Test-P139StringArrayEquals -Value (Get-P139Prop $premise 'buildTags') -Expected @('p139native', 'c6slot') -Label 'premise.json buildTags')) {
            $premiseSatisfied = $false
        }
        if (-not (Test-P139StringArrayEquals -Value (Get-P139Prop $premise 'classes') -Expected $script:P139Classes -Label 'premise.json classes')) {
            $premiseSatisfied = $false
        }
        if (-not (Test-P139StringArrayEquals -Value (Get-P139Prop $premise 'stages') -Expected $script:P139Stages -Label 'premise.json stages')) {
            $premiseSatisfied = $false
        }
        $volume = Get-P139Prop $premise 'volume'
        if ($null -eq $volume -or ($volume -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139Failure 'premise.json volume must be a JSON object'
            $premiseSatisfied = $false
        } else {
            if (-not (Test-P139ExactObjectKeys -Object $volume -Required @('satisfied', 'driveType', 'filesystem', 'local') -Label 'premise.json volume')) {
                $premiseSatisfied = $false
            }
            $satisfied = Get-P139Prop $volume 'satisfied'
            $driveType = Get-P139Prop $volume 'driveType'
            $filesystem = Get-P139Prop $volume 'filesystem'
            $local = Get-P139Prop $volume 'local'
            if (-not (Test-P139IsBool $satisfied)) {
                Add-P139Failure 'premise.json volume.satisfied must be a JSON boolean'
                $premiseSatisfied = $false
            } elseif ([bool]$satisfied -ne $true) {
                Add-P139Failure 'premise.json volume.satisfied must be true'
                $premiseSatisfied = $false
            }
            if (-not (Test-P139IsString $driveType)) {
                Add-P139Failure 'premise.json volume.driveType must be a JSON string'
                $premiseSatisfied = $false
            } elseif (-not [string]::Equals([string]$driveType, 'fixed', [System.StringComparison]::Ordinal)) {
                Add-P139Failure 'premise.json volume.driveType must be fixed'
                $premiseSatisfied = $false
            }
            if (-not (Test-P139IsString $filesystem)) {
                Add-P139Failure 'premise.json volume.filesystem must be a JSON string'
                $premiseSatisfied = $false
            } elseif (-not ([string]$filesystem).Equals('NTFS', [System.StringComparison]::OrdinalIgnoreCase)) {
                Add-P139Failure 'premise.json volume.filesystem must be NTFS'
                $premiseSatisfied = $false
            }
            if (-not (Test-P139IsBool $local)) {
                Add-P139Failure 'premise.json volume.local must be a JSON boolean'
                $premiseSatisfied = $false
            } elseif ([bool]$local -ne $true) {
                Add-P139Failure 'premise.json volume.local must be true'
                $premiseSatisfied = $false
            }
        }

        # F-1 premise payload freeze: per-class payload bytes and SHA-256.
        $launchPayloadBytes = Get-P139Prop $premise 'launchIntentPayloadBytes'
        $terminalPayloadBytes = Get-P139Prop $premise 'terminalIntentPayloadBytes'
        $launchPayloadSha = Get-P139Prop $premise 'launchIntentPayloadSha256'
        $terminalPayloadSha = Get-P139Prop $premise 'terminalIntentPayloadSha256'
        $payloadPremiseOk = $true
        if (-not (Test-P139IsInteger $launchPayloadBytes)) {
            Add-P139Failure 'premise.json launchIntentPayloadBytes must be a JSON integer'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        } elseif ([int64]$launchPayloadBytes -le 16 -or [uint64]$launchPayloadBytes -gt $script:P139RecordBound) {
            Add-P139Failure 'premise.json launchIntentPayloadBytes must be an integer > 16 and <= record bound'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        }
        if (-not (Test-P139IsInteger $terminalPayloadBytes)) {
            Add-P139Failure 'premise.json terminalIntentPayloadBytes must be a JSON integer'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        } elseif ([int64]$terminalPayloadBytes -le 16 -or [uint64]$terminalPayloadBytes -gt $script:P139RecordBound) {
            Add-P139Failure 'premise.json terminalIntentPayloadBytes must be an integer > 16 and <= record bound'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        }
        if (-not (Test-P139Hex64 $launchPayloadSha)) {
            Add-P139Failure 'premise.json launchIntentPayloadSha256 must be a 64-char lowercase hex string'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        }
        if (-not (Test-P139Hex64 $terminalPayloadSha)) {
            Add-P139Failure 'premise.json terminalIntentPayloadSha256 must be a 64-char lowercase hex string'
            $premiseSatisfied = $false
            $payloadPremiseOk = $false
        }
        if ($payloadPremiseOk) {
            if ([int64]$launchPayloadBytes -eq [int64]$terminalPayloadBytes) {
                Add-P139Failure 'premise.json launchIntentPayloadBytes and terminalIntentPayloadBytes must differ'
                $premiseSatisfied = $false
                $payloadPremiseOk = $false
            }
            if ([string]::Equals([string]$launchPayloadSha, [string]$terminalPayloadSha, [System.StringComparison]::Ordinal)) {
                Add-P139Failure 'premise.json launchIntentPayloadSha256 and terminalIntentPayloadSha256 must differ'
                $premiseSatisfied = $false
                $payloadPremiseOk = $false
            }
        }
        if ($payloadPremiseOk) {
            $premisePayloadByClass['L'].ok = $true
            $premisePayloadByClass['L'].bytes = [int64]$launchPayloadBytes
            $premisePayloadByClass['L'].sha = [string]$launchPayloadSha
            $premisePayloadByClass['T'].ok = $true
            $premisePayloadByClass['T'].bytes = [int64]$terminalPayloadBytes
            $premisePayloadByClass['T'].sha = [string]$terminalPayloadSha
        }
    }

    # ------------------------------------------------------------------
    # matrix/plan.json (50 deterministic entries, class L then T)
    # ------------------------------------------------------------------
    $expectedPlan = New-Object System.Collections.ArrayList
    foreach ($class in $script:P139Classes) {
        foreach ($stage in $script:P139Stages) {
            for ($index = 1; $index -le $script:P139CellRounds; $index++) {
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
    $planRaw = Read-P139JsonFile -Path (Join-Path $rootFull 'matrix\plan.json') -Label 'matrix/plan.json' -RootShape array
    $planOk = $true
    if ($null -eq $planRaw) {
        Add-P139Failure 'matrix/plan.json must be a JSON array of 50 entries'
        $planOk = $false
    } elseif (-not ($planRaw -is [System.Array])) {
        Add-P139Failure 'matrix/plan.json must be a JSON array of 50 entries'
        $planOk = $false
    } else {
        $planItems = @($planRaw)
        if ($planItems.Count -ne $script:P139TotalRounds) {
            Add-P139Failure ('matrix/plan.json must contain exactly ' + $script:P139TotalRounds + ' entries, got ' + $planItems.Count)
            $planOk = $false
        } elseif ($planItems.Count -eq $expectedPlan.Count) {
            for ($i = 0; $i -lt $expectedPlan.Count; $i++) {
                $expected = $expectedPlan[$i]
                $actual = $planItems[$i]
                if ($null -eq $actual -or ($actual -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' must be a JSON object')
                    $planOk = $false
                    continue
                }
                if (-not (Test-P139ExactObjectKeys -Object $actual -Required @('roundId', 'class', 'stage', 'index') -Label ('matrix/plan.json entry ' + $i))) {
                    $planOk = $false
                    continue
                }
                $idValue = Get-P139Prop $actual 'roundId'
                $classValue = Get-P139Prop $actual 'class'
                $stageValue = Get-P139Prop $actual 'stage'
                $indexValue = Get-P139Prop $actual 'index'
                if (-not (Test-P139IsString $idValue)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' roundId must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$idValue, [string]$expected.roundId, [System.StringComparison]::Ordinal)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' roundId mismatch')
                    $planOk = $false
                }
                if (-not (Test-P139IsString $classValue)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' class must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$classValue, [string]$expected.class, [System.StringComparison]::Ordinal)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' class mismatch')
                    $planOk = $false
                }
                if (-not (Test-P139IsString $stageValue)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' stage must be a JSON string')
                    $planOk = $false
                } elseif (-not [string]::Equals([string]$stageValue, [string]$expected.stage, [System.StringComparison]::Ordinal)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' stage mismatch')
                    $planOk = $false
                }
                if (-not (Test-P139IsInteger $indexValue)) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' index must be a JSON integer')
                    $planOk = $false
                } elseif ([int64]$indexValue -ne [int64]$expected.index) {
                    Add-P139Failure ('matrix/plan.json entry ' + $i + ' index mismatch')
                    $planOk = $false
                }
            }
        }
    }
    if (-not $planOk) {
        Exit-P139WithFailures
    }

    # ------------------------------------------------------------------
    # journal.jsonl
    # ------------------------------------------------------------------
    $journalFailureBefore = $script:P139Failures.Count
    $journal = Read-P139Journal -Path (Join-Path $rootFull 'journal.jsonl')
    $journalByRound = New-P139OrdinalMap
    $journalOrder = New-P139OrdinalMap
    $journalIndex = 0
    foreach ($item in $journal.entries) {
        $journalIndex++
        $entry = $item.entry
        $rid = [string](Get-P139Prop $entry 'roundId')
        if ($journalByRound.ContainsKey($rid)) {
            Add-P139Failure ('journal.jsonl has a duplicate roundId: ' + $rid)
            continue
        }
        $journalByRound[$rid] = $item
        $journalOrder[$rid] = $journalIndex
    }
    $journalStructOk = ($script:P139Failures.Count -eq $journalFailureBefore)

    # ------------------------------------------------------------------
    # rounds directory inventory
    # ------------------------------------------------------------------
    $roundsDir = Join-Path $rootFull 'rounds'
    $expectedIds = New-P139OrdinalMap
    foreach ($entry in $expectedPlan) { $expectedIds[$entry.roundId] = $true }
    $inventoryFailureBefore = $script:P139Failures.Count
    if (-not (Test-Path -LiteralPath $roundsDir -PathType Container)) {
        Add-P139Failure 'rounds directory is missing'
    } else {
        $actualDirs = @(Get-ChildItem -LiteralPath $roundsDir -Force)
        $actualDirCount = 0
        foreach ($dirItem in $actualDirs) {
            $actualDirCount++
            if (-not $dirItem.PSIsContainer) {
                Add-P139Failure ('rounds contains a non-directory entry: ' + $dirItem.Name)
                continue
            }
            if (-not $expectedIds.ContainsKey($dirItem.Name)) {
                Add-P139Failure ('rounds contains an extra entry: ' + $dirItem.Name)
            }
        }
        if ($actualDirCount -ne $script:P139TotalRounds) {
            Add-P139Failure ('rounds directory must contain exactly ' + $script:P139TotalRounds + ' entries, got ' + $actualDirCount)
        }
    }
    $inventoryStructOk = ($script:P139Failures.Count -eq $inventoryFailureBefore)

    # ------------------------------------------------------------------
    # per-round independent recomputation
    # ------------------------------------------------------------------
    $classStats = New-P139OrdinalMap
    $observedCells = New-P139OrdinalMap
    $reconcileStates = New-P139OrdinalMap
    $reconcileRounds = New-P139OrdinalMap
    foreach ($class in $script:P139Classes) {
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
        $observedCells[$class] = New-P139OrdinalMap
        foreach ($stage in $script:P139Stages) {
            $observedCells[$class][$stage] = 0
        }
        $reconcileStates[$class] = New-P139OrdinalMap
        $reconcileStates[$class]['absent'] = 0
        $reconcileStates[$class]['dispatched-unknown'] = 0
        $reconcileStates[$class]['corruption'] = 0
        $reconcileStates[$class]['void'] = 0
        $reconcileRounds[$class] = 0
    }
    $recomputedCut = New-P139OrdinalMap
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
        $failBefore = $script:P139Failures.Count
        $allowedViolationCount = 0

        $roundDir = Join-Path $roundsDir $sid
        $roundPath = Join-Path $roundDir 'round.json'
        $markerPath = Join-Path $roundDir 'marker.json'
        $slotPath = Join-Path $roundDir 'slot.bin'

        if (-not (Test-Path -LiteralPath $roundDir -PathType Container)) {
            Add-P139RoundFailure $sid 'round directory is missing'
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        if (-not (Test-Path -LiteralPath $roundPath -PathType Leaf)) {
            Add-P139RoundFailure $sid 'round.json is missing'
            if (Test-P139IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $roundBytes = [System.IO.File]::ReadAllBytes($roundPath)
        if ($roundBytes.Length -eq 0) {
            Add-P139RoundFailure $sid 'round.json is empty'
            if (Test-P139IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $roundText = [System.Text.Encoding]::UTF8.GetString($roundBytes)
        if ($roundText.Length -gt 0 -and $roundText[0] -eq [char]0xFEFF) { $roundText = $roundText.Substring(1) }
        if ((Get-P139JsonRootKind -Text $roundText) -ne 'object') {
            Add-P139RoundFailure $sid 'round.json is not a JSON object'
            if (Test-P139IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        $round = $null
        try {
            $round = ConvertFrom-P139Json -Text $roundText
        } catch {
            Add-P139RoundFailure $sid ('round.json is not valid JSON: ' + $_.Exception.Message)
            if (Test-P139IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class) {
                $stats.corruption = $stats.corruption + 1
                $totalCorruption = $totalCorruption + 1
            }
            $stats.validAll = $false
            $stats.structOk = $false
            continue
        }
        if ($null -eq $round -or ($round -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139RoundFailure $sid 'round.json is not a JSON object'
            if (Test-P139IndependentSlotCorruption -RoundDir $roundDir -RoundId $sid -Class $class) {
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

        if (-not (Test-P139ExactObjectKeys -Object $round -Required @('schema', 'roundId', 'class', 'stage', 'cut', 'roundIndex', 'requestId', 'pid', 'killed', 'exitCode', 'markerFile', 'markerSha256', 'slotFile', 'slotSize', 'slotSha256', 'headerMagicOk', 'headerPayloadLen', 'reopen', 'recordedAt') -Optional @('error', 'killError', 'reapError') -Label ('round ' + $sid + ': round.json'))) {
            $stats.validAll = $false
            $stats.structOk = $false
        }

        $roundSchema = Get-P139Prop $round 'schema'
        if (-not (Test-P139IsString $roundSchema)) {
            Add-P139RoundFailure $sid 'schema must be a JSON string'
        } elseif (-not [string]::Equals([string]$roundSchema, 'proofrail.p139.round.v1', [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'schema must be proofrail.p139.round.v1'
        }
        $roundIdValue = Get-P139Prop $round 'roundId'
        $classValue = Get-P139Prop $round 'class'
        $stageValue = Get-P139Prop $round 'stage'
        $cutValue = Get-P139Prop $round 'cut'
        $requestIdValue = Get-P139Prop $round 'requestId'
        if (-not (Test-P139IsString $roundIdValue)) {
            Add-P139RoundFailure $sid 'roundId must be a JSON string'
        } elseif (-not [string]::Equals([string]$roundIdValue, $sid, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'roundId does not match the plan'
        }
        if (-not (Test-P139IsString $classValue)) {
            Add-P139RoundFailure $sid 'class must be a JSON string'
        } elseif (-not [string]::Equals([string]$classValue, $class, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid ('class ' + $classValue + ' does not match the plan class ' + $class)
        }
        if (-not (Test-P139IsString $stageValue)) {
            Add-P139RoundFailure $sid 'stage must be a JSON string'
        } elseif (-not [string]::Equals([string]$stageValue, $stage, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid ('stage ' + $stageValue + ' does not match the plan stage ' + $stage)
        }
        if (-not (Test-P139IsString $cutValue)) {
            Add-P139RoundFailure $sid 'cut must be a JSON string'
        } elseif (-not [string]::Equals([string]$cutValue, $stage, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid ('cut ' + $cutValue + ' does not match the planned stage ' + $stage)
        }
        $roundIndexValue = Get-P139Prop $round 'roundIndex'
        if (-not (Test-P139IsInteger $roundIndexValue)) {
            Add-P139RoundFailure $sid 'roundIndex must be a JSON integer'
        } elseif ([int64]$roundIndexValue -ne [int64]$planIndex) {
            Add-P139RoundFailure $sid 'roundIndex does not match the plan index'
        }
        # Pin the derived requestId exactly as Go p139RequestIDForClass does:
        # a fixed per-class id (request-p139-l / request-p139-t) shared by all
        # 25 rounds of a class. A rewritten round.requestId is rejected and the
        # slot payload binding uses the derived value, never the round field.
        $expectedRequestId = Get-P139RequestIdForClass -Class $class
        if ([string]::IsNullOrEmpty($expectedRequestId)) {
            Add-P139RoundFailure $sid ('class ' + $class + ' has no fixed requestId')
        } elseif (-not (Test-P139IsString $requestIdValue)) {
            Add-P139RoundFailure $sid 'requestId must be a JSON string'
        } elseif (-not [string]::Equals([string]$requestIdValue, $expectedRequestId, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid ('requestId ' + $requestIdValue + ' does not match the derived requestId ' + $expectedRequestId)
        } elseif (([string]$requestIdValue) -cnotmatch '^[a-z][a-z0-9]*(-[a-z0-9]+)*$') {
            Add-P139RoundFailure $sid 'requestId must be a valid lowercase id'
        }
        $requestId = $expectedRequestId

        $pidValue = Get-P139Prop $round 'pid'
        if (-not (Test-P139IsInteger $pidValue) -or [int64]$pidValue -le 0) {
            Add-P139RoundFailure $sid 'pid must be a positive integer'
        }
        $killedValue = Get-P139Prop $round 'killed'
        if (-not (Test-P139IsBool $killedValue)) {
            Add-P139RoundFailure $sid 'killed must be a JSON boolean'
        } elseif ([bool]$killedValue -ne $true) {
            Add-P139RoundFailure $sid 'killed must be true'
        }
        $exitCodeValue = Get-P139Prop $round 'exitCode'
        if (-not (Test-P139IsInteger $exitCodeValue)) {
            Add-P139RoundFailure $sid 'exitCode must be an integer'
        } elseif ([int64]$exitCodeValue -eq 0) {
            Add-P139RoundFailure $sid 'exitCode must be non-zero after kill'
        }
        foreach ($optionalField in @('error', 'killError', 'reapError')) {
            if (-not (Test-P139HasProp -Object $round -Name $optionalField)) { continue }
            $optionalValue = Get-P139Prop $round $optionalField
            if (-not (Test-P139IsString $optionalValue)) {
                Add-P139RoundFailure $sid ('round ' + $optionalField + ' must be a JSON string when present')
            } elseif (([string]$optionalValue).Length -gt 0) {
                Add-P139RoundFailure $sid ('round ' + $optionalField + ' must be empty')
            }
        }
        $markerFileValue = Get-P139Prop $round 'markerFile'
        if (-not (Test-P139IsString $markerFileValue)) {
            Add-P139RoundFailure $sid 'markerFile must be a JSON string'
        } elseif (-not [string]::Equals([string]$markerFileValue, 'marker.json', [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'markerFile must be marker.json'
        }
        $slotFileValue = Get-P139Prop $round 'slotFile'
        if (-not (Test-P139IsString $slotFileValue)) {
            Add-P139RoundFailure $sid 'slotFile must be a JSON string'
        } elseif (-not [string]::Equals([string]$slotFileValue, 'slot.bin', [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'slotFile must be slot.bin'
        }
        $recordedAtValue = Get-P139Prop $round 'recordedAt'
        if (-not (Test-P139IsString $recordedAtValue)) {
            Add-P139RoundFailure $sid 'recordedAt must be a JSON string'
        }
        $reopen = Get-P139Prop $round 'reopen'
        $reopenOk = ($null -ne $reopen) -and ($reopen -is [System.Management.Automation.PSCustomObject])
        if (-not $reopenOk) {
            Add-P139RoundFailure $sid 'reopen must be a JSON object'
            $reopen = $null
        }
        $recordedReopenState = ''
        if ($reopenOk) {
            if (-not (Test-P139ExactObjectKeys -Object $reopen -Required @('prebuildSetConsistent', 'state', 'found', 'decodeOk', 'corruption') -Label ('round ' + $sid + ': round.json reopen'))) {
                $stats.validAll = $false
                $stats.structOk = $false
            }
            $prebuildValue = Get-P139Prop $reopen 'prebuildSetConsistent'
            if (-not (Test-P139IsBool $prebuildValue)) {
                Add-P139RoundFailure $sid 'reopen.prebuildSetConsistent must be a JSON boolean'
            } elseif ([bool]$prebuildValue -ne $true) {
                Add-P139RoundFailure $sid 'reopen.prebuildSetConsistent must be true'
            }
            # Go compares round.Reopen.State == rawState unconditionally, so an
            # empty string can never match; reject it explicitly here instead of
            # letting the empty-string short-circuit skip the state comparison.
            $stateValue = Get-P139Prop $reopen 'state'
            if (-not (Test-P139IsString $stateValue)) {
                Add-P139RoundFailure $sid 'reopen.state must be a string'
            } elseif (([string]$stateValue).Length -eq 0) {
                Add-P139RoundFailure $sid 'reopen.state must be a non-empty string'
            } else {
                $recordedReopenState = [string]$stateValue
            }
            foreach ($field in @('found', 'decodeOk', 'corruption')) {
                $flag = Get-P139Prop $reopen $field
                if (-not (Test-P139IsBool $flag)) {
                    Add-P139RoundFailure $sid ('reopen.' + $field + ' must be a boolean')
                }
            }
        }

        # Marker validation.
        $markerOk = $false
        $marker = $null
        $markerBytes = New-Object byte[] 0
        $markerHashActual = Get-P139Sha256Hex -Bytes $markerBytes
        if (-not (Test-Path -LiteralPath $markerPath -PathType Leaf)) {
            Add-P139RoundFailure $sid 'marker.json is missing'
        } else {
            $markerBytes = [System.IO.File]::ReadAllBytes($markerPath)
            $markerHashActual = Get-P139Sha256Hex -Bytes $markerBytes
            if ($markerBytes.Length -eq 0) {
                Add-P139RoundFailure $sid 'marker.json is empty'
            } else {
                $markerText = [System.Text.Encoding]::UTF8.GetString($markerBytes)
                if ($markerText.Length -gt 0 -and $markerText[0] -eq [char]0xFEFF) { $markerText = $markerText.Substring(1) }
                if ((Get-P139JsonRootKind -Text $markerText) -ne 'object') {
                    Add-P139RoundFailure $sid 'marker.json is not a JSON object'
                } else {
                    try {
                        $marker = ConvertFrom-P139Json -Text $markerText
                        if ($null -eq $marker -or ($marker -isnot [System.Management.Automation.PSCustomObject])) {
                            Add-P139RoundFailure $sid 'marker.json is not a JSON object'
                        } else {
                            $markerOk = $true
                        }
                    } catch {
                        Add-P139RoundFailure $sid ('marker.json is not valid JSON: ' + $_.Exception.Message)
                    }
                }
            }
        }
        if ($markerOk) {
            if (-not (Test-P139ExactObjectKeys -Object $marker -Required @('schema', 'roundId', 'class', 'stage', 'cut', 'pid', 'trace', 'mechanisms', 'cutAt') -Label ('round ' + $sid + ': marker.json'))) {
                $markerOk = $false
            }
        }
        $trace = $null
        $mechanisms = $null
        $markerPidValue = 0
        if ($markerOk) {
            $mSchema = Get-P139Prop $marker 'schema'
            if (-not (Test-P139IsString $mSchema)) {
                Add-P139RoundFailure $sid 'marker schema must be a JSON string'
            } elseif (-not [string]::Equals([string]$mSchema, 'proofrail.p139.marker.v1', [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'marker schema must be proofrail.p139.marker.v1'
            }
            $mRoundId = Get-P139Prop $marker 'roundId'
            $mClass = Get-P139Prop $marker 'class'
            $mStage = Get-P139Prop $marker 'stage'
            $mCut = Get-P139Prop $marker 'cut'
            if (-not (Test-P139IsString $mRoundId)) {
                Add-P139RoundFailure $sid 'marker roundId must be a JSON string'
            } elseif (-not [string]::Equals([string]$mRoundId, $sid, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'marker roundId does not match the plan'
            }
            if (-not (Test-P139IsString $mClass)) {
                Add-P139RoundFailure $sid 'marker class must be a JSON string'
            } elseif (-not [string]::Equals([string]$mClass, $class, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'marker class does not match the plan'
            }
            if (-not (Test-P139IsString $mStage)) {
                Add-P139RoundFailure $sid 'marker stage must be a JSON string'
            } elseif (-not [string]::Equals([string]$mStage, $stage, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'marker stage does not match the plan'
            }
            if (-not (Test-P139IsString $mCut)) {
                Add-P139RoundFailure $sid 'marker cut must be a JSON string'
            } elseif (-not [string]::Equals([string]$mCut, $stage, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'marker cut does not match the planned stage'
            }
            $markerPid = Get-P139Prop $marker 'pid'
            if (-not (Test-P139IsInteger $markerPid)) {
                Add-P139RoundFailure $sid 'marker pid must be a JSON integer'
            } elseif ([int64]$markerPid -le 0) {
                Add-P139RoundFailure $sid 'marker pid must be a positive integer'
            } else {
                $markerPidValue = [int64]$markerPid
                if ((Test-P139IsInteger $pidValue) -and ($markerPidValue -ne [int64]$pidValue)) {
                    Add-P139RoundFailure $sid ('marker pid ' + $markerPidValue + ' is not bound to round pid ' + $pidValue)
                }
            }
            $cutAt = Get-P139Prop $marker 'cutAt'
            if (-not (Test-P139IsString $cutAt)) {
                Add-P139RoundFailure $sid 'marker cutAt must be a JSON string'
            } elseif (([string]$cutAt).Length -eq 0) {
                Add-P139RoundFailure $sid 'marker cutAt must be a non-empty string'
            }
            $trace = Get-P139Prop $marker 'trace'
            if ($null -eq $trace -or -not ($trace -is [System.Array])) {
                Add-P139RoundFailure $sid 'marker trace must be a JSON array'
            } elseif (-not (Test-P139TraceBinding -Trace $trace -Cut $stage)) {
                Add-P139RoundFailure $sid 'marker trace is not a valid canonical prefix ending at the cut stage'
            }
            $mechanisms = Get-P139Prop $marker 'mechanisms'
            if ($null -eq $mechanisms -or -not ($mechanisms -is [System.Array])) {
                Add-P139RoundFailure $sid 'marker mechanisms must be a JSON array'
            } else {
                $expectedMechanisms = @(Get-P139ExpectedMechanisms -Stage $stage)
                if (-not (Test-P139SameStringArray -Left $mechanisms -Right $expectedMechanisms)) {
                    Add-P139RoundFailure $sid 'marker mechanisms do not match the expected stage mechanism tokens'
                }
            }
        }

        # Raw slot validation from slot.bin.
        $slotBytes = New-Object byte[] 0
        if (-not (Test-Path -LiteralPath $slotPath -PathType Leaf)) {
            Add-P139RoundFailure $sid 'slot.bin is missing'
        } else {
            $slotBytes = [System.IO.File]::ReadAllBytes($slotPath)
        }
        $slotHashActual = Get-P139Sha256Hex -Bytes $slotBytes
        $slotClass = Get-P139SlotClassification -Raw $slotBytes -Class $class -RequestId $requestId
        $rawState = [string]$slotClass.state
        $rawCorruption = [bool]$slotClass.corruption

        $roundMarkerHash = Get-P139Prop $round 'markerSha256'
        if (-not (Test-P139IsString $roundMarkerHash)) {
            Add-P139RoundFailure $sid 'markerSha256 must be a JSON string'
        } elseif (-not (Test-P139Hex64 $roundMarkerHash)) {
            Add-P139RoundFailure $sid 'markerSha256 must be a 64-char lowercase hex string'
        } elseif (-not [string]::Equals([string]$roundMarkerHash, $markerHashActual, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'round markerSha256 does not match marker.json bytes'
        }
        $roundSlotSize = Get-P139Prop $round 'slotSize'
        if (-not (Test-P139IsInteger $roundSlotSize)) {
            Add-P139RoundFailure $sid 'slotSize must be a JSON integer'
        } elseif ([int64]$roundSlotSize -ne [int64]$slotBytes.Length) {
            Add-P139RoundFailure $sid 'round slotSize does not match slot.bin bytes'
        }
        $roundSlotHash = Get-P139Prop $round 'slotSha256'
        if (-not (Test-P139IsString $roundSlotHash)) {
            Add-P139RoundFailure $sid 'slotSha256 must be a JSON string'
        } elseif (-not (Test-P139Hex64 $roundSlotHash)) {
            Add-P139RoundFailure $sid 'slotSha256 must be a 64-char lowercase hex string'
        } elseif (-not [string]::Equals([string]$roundSlotHash, $slotHashActual, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid 'round slotSha256 does not match slot.bin bytes'
        }
        $roundHeaderMagic = Get-P139Prop $round 'headerMagicOk'
        if (-not (Test-P139IsBool $roundHeaderMagic)) {
            Add-P139RoundFailure $sid 'headerMagicOk must be a JSON boolean'
        } elseif ([bool]$roundHeaderMagic -ne [bool]$slotClass.headerMagicOk) {
            Add-P139RoundFailure $sid 'round headerMagicOk does not match raw slot.bin header'
        }
        $roundHeaderLen = Get-P139Prop $round 'headerPayloadLen'
        if (-not (Test-P139IsInteger $roundHeaderLen)) {
            Add-P139RoundFailure $sid 'round headerPayloadLen must be a JSON integer'
        } elseif ([int64]$roundHeaderLen -lt 0) {
            Add-P139RoundFailure $sid 'round headerPayloadLen must be a non-negative integer'
        } elseif ([uint64]$roundHeaderLen -ne [uint64]$slotClass.headerPayloadLen) {
            Add-P139RoundFailure $sid ('round headerPayloadLen ' + $roundHeaderLen + ' does not match raw slot.bin header ' + $slotClass.headerPayloadLen)
        }

        if ($rawCorruption) {
            Add-P139RoundFailure $sid ('slot.bin classified corruption fail-closed: ' + [string]$slotClass.detail)
            $stats.corruption = $stats.corruption + 1
            $totalCorruption = $totalCorruption + 1
        }
        if (-not [string]::IsNullOrEmpty($recordedReopenState) -and -not [string]::Equals($recordedReopenState, $rawState, [System.StringComparison]::Ordinal)) {
            Add-P139RoundFailure $sid ('round reopen.state ' + $recordedReopenState + ' differs from recomputed raw state ' + $rawState)
        }
        if ($reopenOk) {
            $reopenCorruption = Get-P139Prop $reopen 'corruption'
            if ((Test-P139IsBool $reopenCorruption) -and ([bool]$reopenCorruption -ne $rawCorruption)) {
                Add-P139RoundFailure $sid 'round reopen.corruption differs from recomputed raw classification'
            }
            $reopenFound = Get-P139Prop $reopen 'found'
            $reopenDecode = Get-P139Prop $reopen 'decodeOk'
            if ($rawState -ceq 'absent') {
                if (((Test-P139IsBool $reopenFound) -and [bool]$reopenFound) -or ((Test-P139IsBool $reopenDecode) -and [bool]$reopenDecode)) {
                    Add-P139RoundFailure $sid 'absent round must record found=false decodeOk=false'
                }
            }
            if ($rawState -ceq 'dispatched-unknown') {
                if ((-not (Test-P139IsBool $reopenFound)) -or ([bool]$reopenFound -ne $true) -or (-not (Test-P139IsBool $reopenDecode)) -or ([bool]$reopenDecode -ne $true)) {
                    Add-P139RoundFailure $sid 'dispatched-unknown round must record found=true decodeOk=true'
                }
            }
        }

        # F-1 / N-4: stage shape validation against the frozen class payload.
        $classPayloadInfo = $premisePayloadByClass[$class]
        if ([bool]$classPayloadInfo.ok) {
            $expectedBytes = [int64]$classPayloadInfo.bytes
            $expectedSha = [string]$classPayloadInfo.sha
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
                    $tailSha = Get-P139Sha256Hex -Bytes $tail
                    if (-not [string]::Equals($tailSha, $expectedSha, [System.StringComparison]::Ordinal)) {
                        $shapeProblem = $stage + ' payload tail sha256 does not match the frozen class payload sha256'
                    } elseif ([bool]$classPayloadInfo.seenSet) {
                        if (-not (Test-P139ByteArrayEquals -Left $tail -Right ([byte[]]$classPayloadInfo.seen))) {
                            $shapeProblem = $stage + ' payload tail bytes differ from earlier rounds of the class'
                        }
                    } else {
                        $classPayloadInfo.seen = $tail
                        $classPayloadInfo.seenSet = $true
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
                        $tailSha = Get-P139Sha256Hex -Bytes $tail
                        if (-not [string]::Equals($tailSha, $expectedSha, [System.StringComparison]::Ordinal)) {
                            $shapeProblem = $stage + ' absent slot payload tail sha256 does not match the frozen class payload sha256'
                        } elseif ([bool]$classPayloadInfo.seenSet) {
                            if (-not (Test-P139ByteArrayEquals -Left $tail -Right ([byte[]]$classPayloadInfo.seen))) {
                                $shapeProblem = $stage + ' absent slot payload tail bytes differ from earlier rounds of the class'
                            }
                        } else {
                            $classPayloadInfo.seen = $tail
                            $classPayloadInfo.seenSet = $true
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
                        $payloadSha = Get-P139Sha256Hex -Bytes $payload
                        if (-not [string]::Equals($payloadSha, $expectedSha, [System.StringComparison]::Ordinal)) {
                            $shapeProblem = $stage + ' payload sha256 does not match the frozen class payload sha256'
                        } elseif ([bool]$classPayloadInfo.seenSet) {
                            if (-not (Test-P139ByteArrayEquals -Left $payload -Right ([byte[]]$classPayloadInfo.seen))) {
                                $shapeProblem = $stage + ' payload bytes differ from earlier rounds of the class'
                            }
                        } else {
                            $classPayloadInfo.seen = $payload
                            $classPayloadInfo.seenSet = $true
                        }
                    }
                }
            } else {
                $shapeProblem = 'unknown stage ' + $stage
            }
            if (-not [string]::IsNullOrEmpty($shapeProblem)) {
                Add-P139RoundFailure $sid ('slot payload shape: ' + $shapeProblem)
            }
        }

        $allowedState = Get-P139AllowedState -Stage $stage
        $inAllowed = [string]::Equals($rawState, $allowedState, [System.StringComparison]::Ordinal)
        if (-not $inAllowed) {
            Add-P139RoundFailure $sid ('observed state ' + $rawState + ' is outside the allowed set {' + $allowedState + '} for ' + $stage)
            $allowedViolationCount = 1
        }
        $isOrphan = (([uint64]$slotClass.headerPayloadLen -gt [uint64]0) -and (-not [bool]$slotClass.decodeOk))
        if ($isOrphan) {
            Add-P139RoundFailure $sid 'orphan: slot payloadLen > 0 but payload did not decode'
            $stats.orphans = $stats.orphans + 1
            $totalOrphans = $totalOrphans + 1
        }

        # Journal binding for this round.
        $journalBindingOk = $false
        if (-not $journalByRound.ContainsKey($sid)) {
            Add-P139RoundFailure $sid 'journal entry is missing'
        } else {
            $journalItem = $journalByRound[$sid]
            $journalEntry = $journalItem.entry
            $journalBindingOk = $true
            $jClass = Get-P139Prop $journalEntry 'class'
            $jStage = Get-P139Prop $journalEntry 'stage'
            $jPid = Get-P139Prop $journalEntry 'pid'
            $jMarker = Get-P139Prop $journalEntry 'markerSha256'
            $jSlot = Get-P139Prop $journalEntry 'slotSha256'
            $jRound = Get-P139Prop $journalEntry 'roundSha256'
            if (-not (Test-P139IsString $jClass) -or -not [string]::Equals([string]$jClass, $class, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'journal class does not match the plan'
                $journalBindingOk = $false
            }
            if (-not (Test-P139IsString $jStage) -or -not [string]::Equals([string]$jStage, $stage, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'journal stage does not match the plan'
                $journalBindingOk = $false
            }
            if (-not (Test-P139IsInteger $jPid) -or -not (Test-P139IsInteger $pidValue) -or [int64]$jPid -ne [int64]$pidValue) {
                Add-P139RoundFailure $sid 'journal pid does not match round pid'
                $journalBindingOk = $false
            }
            if (-not (Test-P139Hex64 $jMarker) -or -not [string]::Equals([string]$jMarker, $markerHashActual, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'journal markerSha256 does not match marker.json bytes'
                $journalBindingOk = $false
            }
            if (-not (Test-P139Hex64 $jSlot) -or -not [string]::Equals([string]$jSlot, $slotHashActual, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'journal slotSha256 does not match slot.bin bytes'
                $journalBindingOk = $false
            }
            $roundHashActual = Get-P139Sha256Hex -Bytes $roundBytes
            if (-not (Test-P139Hex64 $jRound) -or -not [string]::Equals([string]$jRound, $roundHashActual, [System.StringComparison]::Ordinal)) {
                Add-P139RoundFailure $sid 'journal roundSha256 does not match round.json bytes'
                $journalBindingOk = $false
            }
            $expectedSeq = $expectedPlan.IndexOf($planEntry) + 1
            $actualSeq = -1
            if ($journalOrder.ContainsKey($sid)) { $actualSeq = [int]$journalOrder[$sid] }
            if ($actualSeq -ne $expectedSeq) {
                Add-P139RoundFailure $sid 'journal entry sequence does not match the deterministic plan order'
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
            $mechanismOk = Test-P139MechanismEvidenceOK -Stage $stage -Trace $trace -Mechanisms $mechanisms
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

        # Reconcile state counts (observed state; void wins for error rounds).
        $reconcileState = $rawState
        if ($recordedReopenState -ceq 'void') { $reconcileState = 'void' }
        if ($reconcileStates[$class].ContainsKey($reconcileState)) {
            $reconcileStates[$class][$reconcileState] = $reconcileStates[$class][$reconcileState] + 1
        } else {
            $reconcileStates[$class]['corruption'] = $reconcileStates[$class]['corruption'] + 1
        }

        # Recomputed cut entry.
        $cutTrace = @()
        if ($markerOk -and ($trace -is [System.Array])) { $cutTrace = @($trace) }
        $cutPid = 0
        if (Test-P139IsInteger $pidValue) { $cutPid = [int64]$pidValue }
        $recomputedCut[$sid] = [pscustomobject][ordered]@{
            roundId      = $sid
            class        = $class
            stage        = $stage
            cut          = $stage
            pid          = $cutPid
            trace        = $cutTrace
            markerSha256 = $markerHashActual
        }

        $roundFailureDelta = $script:P139Failures.Count - $failBefore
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
    $planStructOk = ($expectedPlan.Count -eq $script:P139TotalRounds)
    foreach ($class in $script:P139Classes) {
        $classPlanCount = 0
        foreach ($entry in $expectedPlan) {
            if ($entry.class -ceq $class) { $classPlanCount = $classPlanCount + 1 }
        }
        if ($classPlanCount -ne $script:P139ClassRounds) { $planStructOk = $false }
        foreach ($stage in $script:P139Stages) {
            $cellPlanCount = 0
            foreach ($entry in $expectedPlan) {
                if ($entry.class -ceq $class -and $entry.stage -ceq $stage) { $cellPlanCount = $cellPlanCount + 1 }
            }
            if ($cellPlanCount -ne $script:P139CellRounds) { $planStructOk = $false }
        }
    }
    $globalStructOk = [bool]($planStructOk -and $premiseSatisfied -and $journalStructOk -and $inventoryStructOk -and ($totalCorruption -eq 0) -and ($totalOrphans -eq 0))
    $classStructurallyValid = New-P139OrdinalMap
    $verdictClasses = [ordered]@{}
    foreach ($class in $script:P139Classes) {
        $stats = $classStats[$class]
        $requirementA = ($stats.planned -eq $script:P139ClassRounds) -and
            ($stats.observed -eq $script:P139ClassRounds) -and
            [bool]$stats.validAll -and
            ($stats.corruption -eq 0) -and
            ($stats.orphans -eq 0) -and
            ($stats.journalBindings -eq $script:P139ClassRounds)
        $requirementB = ($stats.negTotal -eq 10) -and ($stats.negPassed -eq 10) -and
            ($stats.posTotal -eq 5) -and ($stats.posPassed -eq 5)
        $requirementC = ($stats.mechWritten -eq 5) -and ($stats.mechSynced -eq 5)
        $classCellsOk = $true
        foreach ($stage in $script:P139Stages) {
            if ([int]$observedCells[$class][$stage] -ne $script:P139CellRounds) { $classCellsOk = $false }
        }
        $structurallyValid = [bool](
            $globalStructOk -and
            [bool]$stats.structOk -and
            ($stats.planned -eq $script:P139ClassRounds) -and
            ($stats.observed -eq $script:P139ClassRounds) -and
            $classCellsOk -and
            ($stats.corruption -eq 0) -and
            ($stats.orphans -eq 0) -and
            ($stats.journalBindings -eq $script:P139ClassRounds)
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
    $discriminationGate = [bool]($verdictClasses['L'].requirementB -and $verdictClasses['T'].requirementB)
    $globalChecks = [ordered]@{
        totalRounds      = [int]$totalObserved
        corruption       = [int]$totalCorruption
        orphans          = [int]$totalOrphans
        journalBindings  = [int]$totalJournalBindings
        premiseSatisfied = [bool]$premiseSatisfied
    }
    $anyCounterexample = $false
    foreach ($class in $script:P139Classes) {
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
        [bool]$classStructurallyValid['L'] -and
        [bool]$classStructurallyValid['T'] -and
        ($verdictClasses['L'].verdict -ceq 'proven') -and
        ($verdictClasses['T'].verdict -ceq 'proven') -and
        ($totalObserved -eq $script:P139TotalRounds) -and
        ($totalCorruption -eq 0) -and
        ($totalOrphans -eq 0) -and
        ($totalJournalBindings -eq $script:P139TotalRounds) -and
        [bool]$premiseSatisfied) {
        $topVerdict = 'proven'
    }

    # ------------------------------------------------------------------
    # cross-check matrix/cut.json
    # ------------------------------------------------------------------
    $cutFile = Read-P139JsonFile -Path (Join-Path $rootFull 'matrix\cut.json') -Label 'matrix/cut.json' -RootShape array
    if ($null -eq $cutFile) {
        Add-P139Failure 'matrix/cut.json must be a JSON array'
    } elseif (-not ($cutFile -is [System.Array])) {
        Add-P139Failure 'matrix/cut.json must be a JSON array'
    } else {
        $cutItems = @($cutFile)
        if ($cutItems.Count -ne $script:P139TotalRounds) {
            Add-P139Failure ('matrix/cut.json must contain exactly ' + $script:P139TotalRounds + ' entries, got ' + $cutItems.Count)
        }
        $seenCut = New-P139OrdinalMap
        for ($cutIndex = 0; $cutIndex -lt $cutItems.Count; $cutIndex++) {
            $cutItem = $cutItems[$cutIndex]
            if ($null -eq $cutItem -or ($cutItem -isnot [System.Management.Automation.PSCustomObject])) {
                Add-P139Failure 'matrix/cut.json contains a non-object entry'
                continue
            }
            if (-not (Test-P139ExactObjectKeys -Object $cutItem -Required @('roundId', 'class', 'stage', 'cut', 'pid', 'trace', 'markerSha256') -Label ('matrix/cut.json entry ' + $cutIndex))) {
                continue
            }
            $cutId = Get-P139Prop $cutItem 'roundId'
            if (-not (Test-P139IsString $cutId)) {
                Add-P139Failure ('matrix/cut.json entry ' + $cutIndex + ' roundId must be a JSON string')
                continue
            }
            if (-not $recomputedCut.ContainsKey([string]$cutId)) {
                Add-P139Failure ('matrix/cut.json contains an unknown roundId: ' + $cutId)
                continue
            }
            $cutId = [string]$cutId
            if ($seenCut.ContainsKey($cutId)) {
                Add-P139Failure ('matrix/cut.json contains a duplicate roundId: ' + $cutId)
                continue
            }
            $seenCut[$cutId] = $true
            $expectedCut = $recomputedCut[$cutId]
            foreach ($field in @('class', 'stage', 'cut')) {
                $value = Get-P139Prop $cutItem $field
                if (-not (Test-P139IsString $value)) {
                    Add-P139Failure ('matrix/cut.json ' + $cutId + ' ' + $field + ' must be a JSON string')
                } elseif (-not [string]::Equals([string]$value, [string]$expectedCut.$field, [System.StringComparison]::Ordinal)) {
                    Add-P139Failure ('matrix/cut.json ' + $cutId + ' ' + $field + ' mismatch')
                }
            }
            $cutPidValue = Get-P139Prop $cutItem 'pid'
            if (-not (Test-P139IsInteger $cutPidValue)) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' pid must be a JSON integer')
            } elseif ([int64]$cutPidValue -ne [int64]$expectedCut.pid) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' pid mismatch')
            }
            $cutMarkerHash = Get-P139Prop $cutItem 'markerSha256'
            if (-not (Test-P139IsString $cutMarkerHash)) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' markerSha256 must be a JSON string')
            } elseif (-not (Test-P139Hex64 $cutMarkerHash)) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' markerSha256 must be a 64-char lowercase hex string')
            } elseif (-not [string]::Equals([string]$cutMarkerHash, [string]$expectedCut.markerSha256, [System.StringComparison]::Ordinal)) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' markerSha256 mismatch')
            }
            $cutTraceValue = Get-P139Prop $cutItem 'trace'
            if ($null -eq $cutTraceValue -or -not ($cutTraceValue -is [System.Array])) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' trace must be a JSON array')
            } elseif (-not (Test-P139SameStringArray -Left $cutTraceValue -Right $expectedCut.trace)) {
                Add-P139Failure ('matrix/cut.json ' + $cutId + ' trace mismatch')
            }
        }
        foreach ($cutId in $recomputedCut.Keys) {
            if (-not $seenCut.ContainsKey($cutId)) {
                Add-P139Failure ('matrix/cut.json is missing roundId: ' + $cutId)
            }
        }
    }

    # ------------------------------------------------------------------
    # cross-check matrix/reconcile.json
    # ------------------------------------------------------------------
    $reconcileFile = Read-P139JsonFile -Path (Join-Path $rootFull 'matrix\reconcile.json') -Label 'matrix/reconcile.json'
    if ($null -eq $reconcileFile) {
        Add-P139Failure 'matrix/reconcile.json must be a JSON object'
    } elseif ($reconcileFile -isnot [System.Management.Automation.PSCustomObject]) {
        Add-P139Failure 'matrix/reconcile.json must be a JSON object'
    } else {
        [void](Test-P139ExactObjectKeys -Object $reconcileFile -Required @('schema', 'total', 'classes') -Label 'matrix/reconcile.json')
        $reSchema = Get-P139Prop $reconcileFile 'schema'
        if (-not (Test-P139IsString $reSchema)) {
            Add-P139Failure 'matrix/reconcile.json schema must be a JSON string'
        } elseif (-not [string]::Equals([string]$reSchema, 'proofrail.p139.reconcile.v1', [System.StringComparison]::Ordinal)) {
            Add-P139Failure 'matrix/reconcile.json schema must be proofrail.p139.reconcile.v1'
        }
        $reTotal = Get-P139Prop $reconcileFile 'total'
        if (-not (Test-P139IsInteger $reTotal)) {
            Add-P139Failure 'matrix/reconcile.json total must be a JSON integer'
        } elseif ([int64]$reTotal -ne [int64]$totalObserved) {
            Add-P139Failure ('matrix/reconcile.json total = ' + $reTotal + ', recomputed ' + $totalObserved)
        }
        $reClasses = Get-P139Prop $reconcileFile 'classes'
        if ($null -eq $reClasses -or ($reClasses -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139Failure 'matrix/reconcile.json classes must be a JSON object'
        } else {
            [void](Test-P139ExactObjectKeys -Object $reClasses -Required $script:P139Classes -Label 'matrix/reconcile.json classes')
            foreach ($class in $script:P139Classes) {
                $classObj = Get-P139Prop $reClasses $class
                if ($null -eq $classObj -or ($classObj -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P139Failure ('matrix/reconcile.json classes.' + $class + ' must be a JSON object')
                    continue
                }
                [void](Test-P139ExactObjectKeys -Object $classObj -Required @('rounds', 'states') -Label ('matrix/reconcile.json classes.' + $class))
                $roundsValue = Get-P139Prop $classObj 'rounds'
                $expectedRounds = [int]$reconcileRounds[$class]
                if (-not (Test-P139IsInteger $roundsValue)) {
                    Add-P139Failure ('matrix/reconcile.json classes.' + $class + '.rounds must be a JSON integer')
                } elseif ([int64]$roundsValue -ne [int64]$expectedRounds) {
                    Add-P139Failure ('matrix/reconcile.json classes.' + $class + '.rounds = ' + $roundsValue + ', recomputed ' + $expectedRounds)
                }
                $statesObj = Get-P139Prop $classObj 'states'
                if ($null -eq $statesObj -or ($statesObj -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P139Failure ('matrix/reconcile.json classes.' + $class + '.states must be a JSON object')
                    continue
                }
                [void](Test-P139ExactObjectKeys -Object $statesObj -Required @('absent', 'dispatched-unknown', 'corruption', 'void') -Label ('matrix/reconcile.json classes.' + $class + '.states'))
                foreach ($stateKey in @('absent', 'dispatched-unknown', 'corruption', 'void')) {
                    $stateValue = Get-P139Prop $statesObj $stateKey
                    $expectedCount = [int]$reconcileStates[$class][$stateKey]
                    if (-not (Test-P139IsInteger $stateValue)) {
                        Add-P139Failure ('matrix/reconcile.json classes.' + $class + '.states.' + $stateKey + ' must be a JSON integer')
                    } elseif ([int64]$stateValue -ne [int64]$expectedCount) {
                        Add-P139Failure ('matrix/reconcile.json classes.' + $class + '.states.' + $stateKey + ' = ' + $stateValue + ', recomputed ' + $expectedCount)
                    }
                }
            }
        }
    }

    # ------------------------------------------------------------------
    # compare stored matrix/verdict.json against the recomputed verdict
    # ------------------------------------------------------------------
    $verdictPath = Join-Path $rootFull 'matrix\verdict.json'
    $storedVerdict = Read-P139JsonFile -Path $verdictPath -Label 'matrix/verdict.json' -RootShape object
    if ($null -ne $storedVerdict) {
        [void](Test-P139ExactObjectKeys -Object $storedVerdict -Required @('schema', 'premise', 'classes', 'discriminationGate', 'globalChecks', 'verdict') -Label 'verdict')
        Assert-P139Field -Object $storedVerdict -Name 'schema' -Expected 'proofrail.p139.verdict.v1' -Kind 'string' -Label 'verdict'
        Assert-P139Field -Object $storedVerdict -Name 'premise' -Expected $script:P139PremiseName -Kind 'string' -Label 'verdict'
        $storedClasses = Get-P139Prop $storedVerdict 'classes'
        if ($null -eq $storedClasses -or ($storedClasses -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139Failure 'verdict.classes must be a JSON object'
        } else {
            [void](Test-P139ExactObjectKeys -Object $storedClasses -Required $script:P139Classes -Label 'verdict.classes')
            foreach ($class in $script:P139Classes) {
                $classObject = Get-P139Prop $storedClasses $class
                if ($null -eq $classObject -or ($classObject -isnot [System.Management.Automation.PSCustomObject])) {
                    Add-P139Failure ('verdict.classes.' + $class + ' must be a JSON object')
                    continue
                }
                [void](Test-P139ExactObjectKeys -Object $classObject -Required @('roundsPlanned', 'roundsObserved', 'requirementA', 'requirementB', 'requirementC', 'negativeControlsPassed', 'negativeControlsTotal', 'positiveControlsPassed', 'positiveControlsTotal', 'mechanismHeaderWritten', 'mechanismHeaderSynced', 'verdict') -Label ('verdict.classes.' + $class))
                $expectedClass = $verdictClasses[$class]
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'roundsPlanned' -Expected $expectedClass.roundsPlanned -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'roundsObserved' -Expected $expectedClass.roundsObserved -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'requirementA' -Expected $expectedClass.requirementA -Kind 'bool'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'requirementB' -Expected $expectedClass.requirementB -Kind 'bool'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'requirementC' -Expected $expectedClass.requirementC -Kind 'bool'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'negativeControlsPassed' -Expected $expectedClass.negativeControlsPassed -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'negativeControlsTotal' -Expected $expectedClass.negativeControlsTotal -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'positiveControlsPassed' -Expected $expectedClass.positiveControlsPassed -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'positiveControlsTotal' -Expected $expectedClass.positiveControlsTotal -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'mechanismHeaderWritten' -Expected $expectedClass.mechanismHeaderWritten -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'mechanismHeaderSynced' -Expected $expectedClass.mechanismHeaderSynced -Kind 'int'
                Assert-P139ClassField -ClassObject $classObject -ClassName $class -Name 'verdict' -Expected $expectedClass.verdict -Kind 'string'
            }
        }
        Assert-P139Field -Object $storedVerdict -Name 'discriminationGate' -Expected $discriminationGate -Kind 'bool' -Label 'verdict'
        $storedGlobal = Get-P139Prop $storedVerdict 'globalChecks'
        if ($null -eq $storedGlobal -or ($storedGlobal -isnot [System.Management.Automation.PSCustomObject])) {
            Add-P139Failure 'verdict.globalChecks must be a JSON object'
        } else {
            [void](Test-P139ExactObjectKeys -Object $storedGlobal -Required @('totalRounds', 'corruption', 'orphans', 'journalBindings', 'premiseSatisfied') -Label 'verdict.globalChecks')
            Assert-P139Field -Object $storedGlobal -Name 'totalRounds' -Expected $globalChecks.totalRounds -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P139Field -Object $storedGlobal -Name 'corruption' -Expected $globalChecks.corruption -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P139Field -Object $storedGlobal -Name 'orphans' -Expected $globalChecks.orphans -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P139Field -Object $storedGlobal -Name 'journalBindings' -Expected $globalChecks.journalBindings -Kind 'int' -Label 'verdict.globalChecks'
            Assert-P139Field -Object $storedGlobal -Name 'premiseSatisfied' -Expected $globalChecks.premiseSatisfied -Kind 'bool' -Label 'verdict.globalChecks'
        }
        Assert-P139Field -Object $storedVerdict -Name 'verdict' -Expected $topVerdict -Kind 'string' -Label 'verdict'
    }

    if ($script:P139Failures.Count -gt 0) {
        foreach ($failure in $script:P139Failures) {
            Write-Output ('FAIL: ' + $failure)
        }
    }

    # A structurally valid attributable counterexample must surface as
    # VERDICT disproven even though it also produces out-of-set raw failures;
    # it is never hidden behind the generic failure summary.
    if ($topVerdict -eq 'disproven') {
        Write-P139VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
        exit 1
    }
    if ($script:P139Failures.Count -gt 0) {
        Write-Output ('VERDICT: FAIL (' + $script:P139Failures.Count + ' failures)')
        exit 1
    }
    if ($topVerdict -ne 'proven') {
        Write-P139VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
        exit 1
    }

    Write-Output 'P139 VERDICT OK'
    Write-P139VerdictReport -VerdictClasses $verdictClasses -ClassStats $classStats -DiscriminationGateValue $discriminationGate -GlobalChecks $globalChecks -TopVerdictValue $topVerdict
    exit 0
} catch {
    Write-Output ('FAIL: verifier exception: ' + $_.Exception.Message)
    exit 1
}
