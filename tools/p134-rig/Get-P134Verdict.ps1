# Get-P134Verdict.ps1 - independent verdict recomputer for the P134 C6
# process-kill durability matrix.
#
# Input (all under -Root):
#   premise.json
#   rounds/<round-id>/round.json (+ marker.json)
#   journal.jsonl
#   matrix/{plan,cut,reconcile,verdict}.json
#
# The script recomputes every per-round decision from the round records and the
# journal chain. matrix/verdict.json is never trusted as a source of truth; it is
# only cross-checked against the recomputed verdict at the end. Exit 0 only when
# every round is recomputed OK, the discrimination gate, global invariants,
# decision-cell mechanism evidence and the journal chain all hold, the recomputed
# verdict is 'proven', and matrix/verdict.json agrees. Exit 1 otherwise.
#
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$Root = ''
)

$ErrorActionPreference = 'Stop'

# PowerShell 7 ConvertFrom-Json turns ISO date strings into DateTime objects,
# which destroys the exact canonical bytes the hashes and timestamp checks are
# computed over. Keep every JSON string as a string when the shell supports
# -DateKind; PowerShell 5.1 never coerces dates and takes the plain path.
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

if ([string]::IsNullOrEmpty($Root)) {
    $repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
    $Root = Join-Path $repoRoot 'tmp\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence'
}
$Root = [System.IO.Path]::GetFullPath($Root)

$script:P134Stages = @('slot-created', 'slot-written', 'slot-data-synced', 'slot-header-written', 'slot-header-synced')
$script:P134DecisionStages = @('slot-header-written', 'slot-header-synced')
$script:P134NegativeStages = @('slot-written', 'slot-data-synced')
$script:P134PositiveStages = @('slot-header-synced')
$script:P134FailureList = New-Object System.Collections.Generic.List[string]

function Add-P134Failure {
    param([Parameter(Mandatory = $true)][string]$Text)
    $script:P134FailureList.Add($Text)
}

function Read-P134Utf8Text {
    param([Parameter(Mandatory = $true)][string]$Path)
    return [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
}

function Read-P134JsonFile {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    if (-not (Test-Path -LiteralPath $Path)) {
        Add-P134Failure ($Label + ' missing: ' + $Path)
        return $null
    }
    try {
        $raw = Read-P134Utf8Text -Path $Path
        $parsed = ConvertFrom-P134Json -Text $raw
        if ($null -eq $parsed) {
            Add-P134Failure ($Label + ' content is null')
            return $null
        }
        return $parsed
    } catch {
        Add-P134Failure ($Label + ' is not valid JSON: ' + $_.Exception.Message)
        return $null
    }
}

function Get-P134Prop {
    param($Object, [Parameter(Mandatory = $true)][string]$Name, $Default = $null)
    if ($null -eq $Object) { return $Default }
    $property = $Object.PSObject.Properties[$Name]
    if ($null -eq $property) { return $Default }
    return $property.Value
}

function Test-P134StrictBoolValue {
    param($Value)
    return ($Value -is [bool])
}

function Test-P134StrictTrue {
    param($Value)
    return (($Value -is [bool]) -and $Value)
}

function Get-P134StrictBool {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [bool]$Default = $false
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P134Failure ($Label + ' is missing boolean ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not ($value -is [bool])) {
        Add-P134Failure ($Label + ' ' + $Name + ' must be a JSON boolean, got ' + (Get-P134JsonValueTypeName -Value $value))
        return $Default
    }
    return [bool]$value
}

function Get-P134JsonValueTypeName {
    param($Value)
    if ($null -eq $Value) { return 'null' }
    return $Value.GetType().Name
}

# P134 fix round 6 (MEDIUM): Windows drive-relative paths such as D:relative
# pass [System.IO.Path]::IsPathRooted and resolve against the per-drive cwd in
# GetFullPath. Only drive-letter absolute paths (optionally forward or back
# slash) are accepted here; UNC, root-relative \foo and drive-relative D:foo
# are rejected.
function Test-P134StrictAbsolutePath {
    param([AllowEmptyString()][string]$Path)
    if ([string]::IsNullOrWhiteSpace($Path)) { return $false }
    if ($Path -notmatch '^[A-Za-z]:[\\/]') { return $false }
    return $true
}

function Read-P134JsonIntegerField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [int64]$Default = 0,
        # P134 fix round 7 (LOW): every input field read through this helper is
        # consumed through an [int] cast. Bounding the range to Int32 here makes
        # an out-of-int32 integer a structured out-of-range failure instead of
        # an unhandled cast exception at the call site.
        [int64]$Min = [int64][int]::MinValue,
        [int64]$Max = [int64][int]::MaxValue
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P134Failure ($Label + ' is missing integer ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not (Test-P134JsonInteger -Value $value)) {
        Add-P134Failure ($Label + ' ' + $Name + ' must be a JSON integer, got ' + (Get-P134JsonValueTypeName -Value $value))
        return $Default
    }
    $number = [decimal]$value
    if ($number -lt [decimal]$Min -or $number -gt [decimal]$Max) {
        Add-P134Failure ($Label + ' ' + $Name + ' is out of range: ' + [string]$value)
        return $Default
    }
    return [int64]$number
}

function Read-P134JsonStringField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [string]$Default = ''
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P134Failure ($Label + ' is missing string ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not ($value -is [string])) {
        Add-P134Failure ($Label + ' ' + $Name + ' must be a JSON string, got ' + (Get-P134JsonValueTypeName -Value $value))
        return $Default
    }
    return [string]$value
}

function Read-P134JsonBoolField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [bool]$Default = $false
    )
    return (Get-P134StrictBool -Object $Object -Name $Name -Label $Label -Default $Default)
}

function Read-P134JsonArrayField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $result = [ordered]@{ ok = $false; values = $null }
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P134Failure ($Label + ' is missing array ' + $Name)
        return $result
    }
    $value = $property.Value
    if ($null -eq $value) {
        Add-P134Failure ($Label + ' ' + $Name + ' must be a JSON array, got null')
        return $result
    }
    if (-not ($value -is [System.Array])) {
        Add-P134Failure ($Label + ' ' + $Name + ' must be a JSON array, got ' + (Get-P134JsonValueTypeName -Value $value))
        return $result
    }
    $result.ok = $true
    $result.values = @($value)
    return $result
}

function Read-P134JsonStringArrayField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $result = [ordered]@{ ok = $false; values = $null }
    $arrayResult = Read-P134JsonArrayField -Object $Object -Name $Name -Label $Label
    if (-not $arrayResult.ok) { return $result }
    $values = New-Object System.Collections.Generic.List[string]
    foreach ($item in $arrayResult.values) {
        if (-not ($item -is [string])) {
            Add-P134Failure ($Label + ' ' + $Name + ' must contain only JSON strings, got ' + (Get-P134JsonValueTypeName -Value $item))
            return $result
        }
        $values.Add([string]$item)
    }
    $result.ok = $true
    $result.values = $values.ToArray()
    return $result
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

function Test-P134StageKnown {
    param([string]$Stage)
    return ([array]::IndexOf($script:P134Stages, $Stage) -ge 0)
}

function Get-P134ExpectedTrace {
    param([Parameter(Mandatory = $true)][string]$Stage)
    $index = [array]::IndexOf($script:P134Stages, $Stage)
    if ($index -lt 0) { return @() }
    return @($script:P134Stages[0..$index])
}

function Test-P134TraceMatch {
    param([Parameter(Mandatory = $true)][string]$Stage, $Trace)
    $expected = @(Get-P134ExpectedTrace -Stage $Stage)
    if ($expected.Count -eq 0) { return $false }
    $actual = @($Trace | ForEach-Object { [string]$_ })
    if ($actual.Count -ne $expected.Count) { return $false }
    for ($i = 0; $i -lt $expected.Count; $i++) {
        if ($actual[$i] -ne $expected[$i]) { return $false }
    }
    return $true
}

function Get-P134ExpectedSlotState {
    param([Parameter(Mandatory = $true)][string]$Stage)
    if ($Stage -eq 'slot-created' -or $Stage -eq 'slot-written' -or $Stage -eq 'slot-data-synced') { return 'absent' }
    return 'published'
}

function Get-P134ExpectedReplayState {
    param([Parameter(Mandatory = $true)][string]$Class, [Parameter(Mandatory = $true)][string]$Stage)
    $slotState = Get-P134ExpectedSlotState -Stage $Stage
    if ($Class -eq 'R') {
        if ($slotState -eq 'absent') { return 'absent' }
        return 'dispatched-unknown'
    }
    if ($Class -eq 'C') {
        if ($slotState -eq 'absent') { return 'dispatched-unknown' }
        return 'terminal-receipt-present'
    }
    return ''
}

function Get-P134ReplayForSlot {
    param([string]$Class, [string]$SlotState)
    if ($Class -eq 'R' -and $SlotState -eq 'absent') { return 'absent' }
    if ($Class -eq 'R' -and $SlotState -eq 'published') { return 'dispatched-unknown' }
    if ($Class -eq 'C' -and $SlotState -eq 'absent') { return 'dispatched-unknown' }
    if ($Class -eq 'C' -and $SlotState -eq 'published') { return 'terminal-receipt-present' }
    return ''
}

function Test-P134PayloadIsCanonicalJsonl {
    param([Parameter(Mandatory = $true)][byte[]]$Bytes)
    try {
        $utf8 = New-Object System.Text.UTF8Encoding($false, $true)
        $text = $utf8.GetString($Bytes)
    } catch {
        return $false
    }
    if (-not $text.EndsWith("`n")) { return $false }
    if ($text.Contains("`r")) { return $false }
    $body = $text.Substring(0, $text.Length - 1)
    if ($body.Length -eq 0) { return $false }
    if ($body.Contains("`n")) { return $false }
    try {
        $parsedBody = ConvertFrom-P134Json -Text $body
    } catch {
        return $false
    }
    if ($null -eq $parsedBody) { return $false }
    if (-not ($parsedBody -is [System.Management.Automation.PSCustomObject])) { return $false }
    return $true
}

function ConvertTo-P134CanonicalString {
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

function ConvertTo-P134CanonicalJson {
    param($Value)
    if ($null -eq $Value) { return 'null' }
    if ($Value -is [bool]) {
        if ($Value) { return 'true' }
        return 'false'
    }
    if ($Value -is [string]) { return (ConvertTo-P134CanonicalString -Text $Value) }
    if ($Value -is [char]) { return (ConvertTo-P134CanonicalString -Text ([string]$Value)) }
    if ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [sbyte] -or $Value -is [uint16] -or $Value -is [uint32] -or $Value -is [uint64]) {
        return [System.Convert]::ToString($Value, [System.Globalization.CultureInfo]::InvariantCulture)
    }
    if ($Value -is [double] -or $Value -is [single] -or $Value -is [decimal]) {
        $number = [double]$Value
        if ($number -eq 0) { return '0' }
        if ($number -eq [Math]::Truncate($number) -and [Math]::Abs($number) -lt 9007199254740992) {
            return [System.Convert]::ToString([long]$number, [System.Globalization.CultureInfo]::InvariantCulture)
        }
        return $number.ToString('R', [System.Globalization.CultureInfo]::InvariantCulture)
    }
    if ($Value -is [System.Collections.IDictionary]) {
        $keys = [string[]]@($Value.Keys | ForEach-Object { [string]$_ })
        [Array]::Sort($keys, [System.StringComparer]::Ordinal)
        $builder = New-Object System.Text.StringBuilder
        [void]$builder.Append('{')
        for ($i = 0; $i -lt $keys.Count; $i++) {
            if ($i -gt 0) { [void]$builder.Append(',') }
            [void]$builder.Append((ConvertTo-P134CanonicalString -Text $keys[$i]))
            [void]$builder.Append(':')
            [void]$builder.Append((ConvertTo-P134CanonicalJson -Value $Value[$keys[$i]]))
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
            [void]$builder.Append((ConvertTo-P134CanonicalJson -Value $item))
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
        [void]$builder.Append((ConvertTo-P134CanonicalString -Text $nameArray[$i]))
        [void]$builder.Append(':')
        [void]$builder.Append((ConvertTo-P134CanonicalJson -Value $map[$nameArray[$i]]))
    }
    [void]$builder.Append('}')
    return $builder.ToString()
}

function Get-P134DomainHashHex {
    param(
        [Parameter(Mandatory = $true)][string]$Domain,
        [Parameter(Mandatory = $true)][AllowEmptyString()][string]$Text
    )
    $domainBytes = [System.Text.Encoding]::UTF8.GetBytes($Domain)
    $textBytes = [System.Text.Encoding]::UTF8.GetBytes($Text)
    $all = New-Object byte[] ($domainBytes.Length + $textBytes.Length)
    [Array]::Copy($domainBytes, 0, $all, 0, $domainBytes.Length)
    [Array]::Copy($textBytes, 0, $all, $domainBytes.Length, $textBytes.Length)
    return (Get-P134Sha256Hex -Bytes $all)
}

function Read-P134RecordPayload {
    param(
        [Parameter(Mandatory = $true)][byte[]]$Bytes,
        [Parameter(Mandatory = $true)][string]$Kind
    )
    $result = [ordered]@{
        ok            = $false
        error         = ''
        recordHash    = ''
        body          = $null
        parsed        = $null
        payloadDigest = ''
    }
    $result.payloadDigest = Get-P134Sha256Hex -Bytes $Bytes
    try {
        $utf8 = New-Object System.Text.UTF8Encoding($false, $true)
        $text = $utf8.GetString($Bytes)
    } catch {
        $result.error = 'payload is not valid UTF-8'
        return $result
    }
    if (-not $text.EndsWith("`n")) { $result.error = 'payload does not end with a newline'; return $result }
    if ($text.Contains("`r")) { $result.error = 'payload contains a carriage return'; return $result }
    $line = $text.Substring(0, $text.Length - 1)
    if ($line.Length -eq 0 -or $line.Contains("`n")) { $result.error = 'payload is not a single canonical JSONL line'; return $result }
    try {
        $parsed = ConvertFrom-P134Json -Text $line
    } catch {
        $result.error = ('payload is not valid JSON: ' + $_.Exception.Message)
        return $result
    }
    if ($null -eq $parsed) { $result.error = 'payload is null'; return $result }
    if (-not ($parsed -is [System.Management.Automation.PSCustomObject])) { $result.error = 'payload is not a JSON object'; return $result }
    $bodyProperty = $parsed.PSObject.Properties[$Kind]
    if ($null -eq $bodyProperty) { $result.error = ('payload is missing the ' + $Kind + ' body'); return $result }
    $bodyObject = $bodyProperty.Value
    if ($null -eq $bodyObject) { $result.error = ('payload ' + $Kind + ' body is null'); return $result }
    $canonicalBody = ConvertTo-P134CanonicalJson -Value $bodyObject
    $recordHashProp = $parsed.PSObject.Properties['recordHash']
    $schemaVersionProp = $parsed.PSObject.Properties['schemaVersion']
    if ($null -eq $recordHashProp -or -not ($recordHashProp.Value -is [string])) { $result.error = 'payload recordHash is missing or not a JSON string'; return $result }
    if ($null -eq $schemaVersionProp -or -not ($schemaVersionProp.Value -is [string])) { $result.error = 'payload schemaVersion is missing or not a JSON string'; return $result }
    $recordHash = [string]$recordHashProp.Value
    $schemaVersion = [string]$schemaVersionProp.Value
    if ($recordHash -notmatch '^sha256:[0-9a-f]{64}$') { $result.error = 'payload recordHash is malformed'; return $result }
    if ([string]::IsNullOrWhiteSpace($schemaVersion)) { $result.error = 'payload schemaVersion is missing'; return $result }
    $domain = ''
    if ($Kind -eq 'request') { $domain = "proofrail:agent-runner-request:1`n" }
    elseif ($Kind -eq 'completion') { $domain = "proofrail:agent-runner-completion:1`n" }
    else { $result.error = 'unknown record payload kind'; return $result }
    $expectedHash = 'sha256:' + (Get-P134DomainHashHex -Domain $domain -Text $canonicalBody)
    if ($expectedHash -ne $recordHash) { $result.error = 'payload recordHash does not recompute from its canonical body'; return $result }
    $recordHashField = ConvertTo-P134CanonicalString -Text $recordHash
    $schemaField = ConvertTo-P134CanonicalString -Text $schemaVersion
    $reconstructed = ''
    if ($Kind -eq 'request') {
        $reconstructed = '{"recordHash":' + $recordHashField + ',"request":' + $canonicalBody + ',"schemaVersion":' + $schemaField + '}'
    } else {
        $reconstructed = '{"completion":' + $canonicalBody + ',"recordHash":' + $recordHashField + ',"schemaVersion":' + $schemaField + '}'
    }
    if ($reconstructed -ne $line) { $result.error = 'payload is not canonical JSONL'; return $result }
    $result.ok = $true
    $result.recordHash = $recordHash
    $result.body = $bodyObject
    $result.parsed = $parsed
    return $result
}

function Test-P134PrebuildSet {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$ExpectedRequestID,
        [Parameter(Mandatory = $true)][string]$ExpectedRunID,
        [Parameter(Mandatory = $true)][string]$RoundID
    )
    $result = [ordered]@{ ok = $false; error = ''; bytesDigest = ''; size = 0 }
    if (-not (Test-Path -LiteralPath $Path)) {
        $result.error = 'prebuild-set.jsonl is missing from the round root'
        return $result
    }
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    $result.size = $bytes.Length
    $result.bytesDigest = Get-P134Sha256Hex -Bytes $bytes
    if ($bytes.Length -le 0) { $result.error = 'prebuild-set.jsonl is empty'; return $result }
    try {
        $utf8 = New-Object System.Text.UTF8Encoding($false, $true)
        $text = $utf8.GetString($bytes)
    } catch {
        $result.error = 'prebuild-set.jsonl is not valid UTF-8'
        return $result
    }
    if (-not $text.EndsWith("`n")) { $result.error = 'prebuild-set.jsonl does not end with a newline'; return $result }
    if ($text.Contains("`r")) { $result.error = 'prebuild-set.jsonl contains a carriage return'; return $result }
    $line = $text.Substring(0, $text.Length - 1)
    if ($line.Length -eq 0 -or $line.Contains("`n")) { $result.error = 'prebuild-set.jsonl is not a single JSONL line'; return $result }
    try {
        $parsed = ConvertFrom-P134Json -Text $line
    } catch {
        $result.error = ('prebuild-set.jsonl is not valid JSON: ' + $_.Exception.Message)
        return $result
    }
    if ($null -eq $parsed) { $result.error = 'prebuild-set.jsonl content is null'; return $result }
    if (-not ($parsed -is [System.Management.Automation.PSCustomObject])) { $result.error = 'prebuild-set.jsonl is not a JSON object'; return $result }
    foreach ($stringField in @('kind', 'schemaVersion', 'runId', 'createdAt', 'recordHash')) {
        $stringProp = $parsed.PSObject.Properties[$stringField]
        if ($null -eq $stringProp -or -not ($stringProp.Value -is [string])) {
            $result.error = ('prebuild-set.jsonl ' + $stringField + ' must be a JSON string')
            return $result
        }
    }
    $countProp = $parsed.PSObject.Properties['count']
    if ($null -eq $countProp -or -not (Test-P134JsonInteger -Value $countProp.Value)) {
        $result.error = 'prebuild-set.jsonl count must be a JSON integer'
        return $result
    }
    if ([decimal]$countProp.Value -lt 0 -or [decimal]$countProp.Value -gt 2147483647) {
        $result.error = 'prebuild-set.jsonl count is out of range'
        return $result
    }
    $requestIdsProp = $parsed.PSObject.Properties['requestIds']
    if ($null -eq $requestIdsProp -or $null -eq $requestIdsProp.Value -or -not ($requestIdsProp.Value -is [System.Array])) {
        $result.error = 'prebuild-set.jsonl requestIds must be a JSON array'
        return $result
    }
    $requestIdsList = New-Object System.Collections.Generic.List[string]
    foreach ($rawRequestId in @($requestIdsProp.Value)) {
        if (-not ($rawRequestId -is [string])) {
            $result.error = 'prebuild-set.jsonl requestIds must contain only JSON strings'
            return $result
        }
        $requestIdsList.Add([string]$rawRequestId)
    }
    $requestIds = $requestIdsList.ToArray()
    $kind = [string]$parsed.kind
    $schemaVersion = [string]$parsed.schemaVersion
    $runId = [string]$parsed.runId
    $createdAt = [string]$parsed.createdAt
    $recordHash = [string]$parsed.recordHash
    $count = [int]$countProp.Value
    if ($kind -ne 'agent-runner-replay-prebuild-set') { $result.error = ('prebuild-set.jsonl kind is wrong: ' + $kind); return $result }
    if ($schemaVersion -ne '1') { $result.error = ('prebuild-set.jsonl schemaVersion must be 1, got ' + $schemaVersion); return $result }
    if ([string]::IsNullOrWhiteSpace($createdAt)) { $result.error = 'prebuild-set.jsonl createdAt is missing'; return $result }
    if ($count -ne $requestIds.Count) { $result.error = 'prebuild-set.jsonl count does not match requestIds'; return $result }
    if ($requestIds.Count -ne 1 -or $requestIds[0] -ne $ExpectedRequestID) {
        $result.error = ('prebuild-set.jsonl requestIds ' + ($requestIds -join ',') + ' do not bind round ' + $RoundID + ' requestId ' + $ExpectedRequestID)
        return $result
    }
    if ($runId -ne $ExpectedRunID) {
        $result.error = ('prebuild-set.jsonl runId ' + $runId + ' does not bind the round runId ' + $ExpectedRunID)
        return $result
    }
    if ($recordHash -notmatch '^sha256:[0-9a-f]{64}$') { $result.error = 'prebuild-set.jsonl recordHash is malformed'; return $result }
    $body = [ordered]@{
        count         = $count
        createdAt     = $createdAt
        kind          = $kind
        requestIds    = $requestIds
        runId         = $runId
        schemaVersion = $schemaVersion
    }
    $canonicalBody = ConvertTo-P134CanonicalJson -Value $body
    $expectedHash = 'sha256:' + (Get-P134DomainHashHex -Domain "proofrail:agent-runner-replay-prebuild-set:1`n" -Text $canonicalBody)
    if ($expectedHash -ne $recordHash) { $result.error = 'prebuild-set.jsonl recordHash does not recompute from its canonical body'; return $result }
    $reconstructed = '{"count":' + (ConvertTo-P134CanonicalJson -Value $count) +
        ',"createdAt":' + (ConvertTo-P134CanonicalString -Text $createdAt) +
        ',"kind":' + (ConvertTo-P134CanonicalString -Text $kind) +
        ',"recordHash":' + (ConvertTo-P134CanonicalString -Text $recordHash) +
        ',"requestIds":' + (ConvertTo-P134CanonicalJson -Value $requestIds) +
        ',"runId":' + (ConvertTo-P134CanonicalString -Text $runId) +
        ',"schemaVersion":' + (ConvertTo-P134CanonicalString -Text $schemaVersion) + '}'
    if ($reconstructed -ne $line) { $result.error = 'prebuild-set.jsonl is not canonical JSONL'; return $result }
    $result.ok = $true
    return $result
}

function Get-P134FileDigest {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        return [ordered]@{ exists = $false; size = [int64]0; sha256 = '' }
    }
    $item = Get-Item -LiteralPath $Path -Force
    if ($item.PSIsContainer) {
        return [ordered]@{ exists = $false; size = [int64]0; sha256 = '' }
    }
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    return [ordered]@{ exists = $true; size = [int64]$bytes.Length; sha256 = (Get-P134Sha256Hex -Bytes $bytes) }
}

function Get-P134DirEntryNamesSorted {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return @() }
    $names = [string[]]@(Get-ChildItem -LiteralPath $Path -Force | ForEach-Object { [string]$_.Name })
    [Array]::Sort($names, [System.StringComparer]::Ordinal)
    return $names
}

function Test-P134JsonInteger {
    param($Value)
    if ($null -eq $Value) { return $false }
    if ($Value -is [bool]) { return $false }
    # P134 fix round 6 (MEDIUM): only exact integer CLR types are JSON
    # integers. decimal/double/single are rejected so a FILETIME above 2^53 can
    # never be rounded into a different integer and compare false-green.
    return ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [sbyte] -or $Value -is [uint16] -or $Value -is [uint32] -or $Value -is [uint64])
}

function Read-P134FileIdentity {
    param($Object, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Object) {
        Add-P134Failure ($Label + ' identity is missing')
        return $null
    }
    $fields = @(
        @{ name = 'volumeSerial'; max = [decimal]4294967295 },
        @{ name = 'fileIndexHigh'; max = [decimal]4294967295 },
        @{ name = 'fileIndexLow'; max = [decimal]4294967295 },
        @{ name = 'creationTime'; max = [decimal]9223372036854775807 }
    )
    $result = [ordered]@{ volumeSerial = [int64]0; fileIndexHigh = [int64]0; fileIndexLow = [int64]0; creationTime = [int64]0 }
    $ok = $true
    foreach ($field in $fields) {
        $name = [string]$field.name
        $property = $Object.PSObject.Properties[$name]
        if ($null -eq $property) {
            Add-P134Failure ($Label + ' identity is missing ' + $name)
            $ok = $false
            continue
        }
        $value = $property.Value
        if (-not (Test-P134JsonInteger -Value $value)) {
            Add-P134Failure ($Label + ' identity ' + $name + ' must be a JSON integer, got ' + (Get-P134JsonValueTypeName -Value $value))
            $ok = $false
            continue
        }
        $number = [decimal]$value
        if ($number -lt 0 -or $number -gt $field.max) {
            Add-P134Failure ($Label + ' identity ' + $name + ' is out of range: ' + [string]$value)
            $ok = $false
            continue
        }
        $result[$name] = [int64]$number
    }
    if (-not $ok) { return $null }
    return $result
}

function Test-P134IdentityEqual {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    return ([int64]$Left.volumeSerial -eq [int64]$Right.volumeSerial -and
        [int64]$Left.fileIndexHigh -eq [int64]$Right.fileIndexHigh -and
        [int64]$Left.fileIndexLow -eq [int64]$Right.fileIndexLow -and
        [int64]$Left.creationTime -eq [int64]$Right.creationTime)
}

function Read-P134SnapshotFileDigest {
    param($Object, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Object) { Add-P134Failure ($Label + ' is missing'); return $null }
    $existsProp = $Object.PSObject.Properties['exists']
    $sizeProp = $Object.PSObject.Properties['size']
    $shaProp = $Object.PSObject.Properties['sha256']
    if ($null -eq $existsProp -or $null -eq $sizeProp -or $null -eq $shaProp) {
        Add-P134Failure ($Label + ' is missing exists/size/sha256')
        return $null
    }
    if (-not ($existsProp.Value -is [bool])) {
        $typeName = 'null'
        if ($null -ne $existsProp.Value) { $typeName = $existsProp.Value.GetType().Name }
        Add-P134Failure ($Label + ' exists must be a JSON boolean, got ' + $typeName)
        return $null
    }
    if (-not (Test-P134JsonInteger -Value $sizeProp.Value)) {
        Add-P134Failure ($Label + ' size must be a JSON integer, got ' + (Get-P134JsonValueTypeName -Value $sizeProp.Value))
        return $null
    }
    $sizeValue = [decimal]$sizeProp.Value
    if ($sizeValue -lt 0 -or $sizeValue -gt [decimal][int64]::MaxValue) {
        Add-P134Failure ($Label + ' size is out of range: ' + [string]$sizeProp.Value)
        return $null
    }
    if (-not ($shaProp.Value -is [string])) {
        Add-P134Failure ($Label + ' sha256 must be a JSON string')
        return $null
    }
    $identityProp = $Object.PSObject.Properties['identity']
    if ($null -eq $identityProp) {
        Add-P134Failure ($Label + ' is missing identity')
        return $null
    }
    $identity = Read-P134FileIdentity -Object $identityProp.Value -Label $Label
    if ($null -eq $identity) { return $null }
    return [ordered]@{
        exists   = [bool]$existsProp.Value
        size     = [int64]$sizeValue
        sha256   = [string]$shaProp.Value
        identity = $identity
    }
}

function Compare-P134FileDigest {
    param($Left, $Right, [Parameter(Mandatory = $true)][string]$Label, [switch]$IncludeIdentity)
    if ($null -eq $Left -or $null -eq $Right) {
        Add-P134Failure ($Label + ' cannot be reconciled: snapshot digest is missing or invalid')
        return $false
    }
    if ($Left.exists -ne $Right.exists -or [int64]$Left.size -ne [int64]$Right.size -or [string]$Left.sha256 -ne [string]$Right.sha256) {
        Add-P134Failure ($Label + ' disagrees on exists/size/sha256')
        return $false
    }
    if ($IncludeIdentity) {
        if ($null -eq $Left.identity -or $null -eq $Right.identity) {
            Add-P134Failure ($Label + ' disagrees on identity (identity missing in a before/after snapshot)')
            return $false
        }
        if ($Left.exists -or $Right.exists) {
            foreach ($identityCheck in @(
                    @{ side = 'before'; identity = $Left.identity },
                    @{ side = 'after'; identity = $Right.identity })) {
                $identity = $identityCheck.identity
                if ([int64]$identity.volumeSerial -eq 0 -or [int64]$identity.creationTime -eq 0 -or
                    ([int64]$identity.fileIndexHigh -eq 0 -and [int64]$identity.fileIndexLow -eq 0)) {
                    Add-P134Failure ($Label + ' ' + $identityCheck.side + ' identity is incomplete for an existing file')
                    return $false
                }
            }
        }
        if (-not (Test-P134IdentityEqual -Left $Left.identity -Right $Right.identity)) {
            Add-P134Failure ($Label + ' disagrees on identity')
            return $false
        }
    }
    return $true
}

function Read-P134SnapshotEntries {
    param($Object, [Parameter(Mandatory = $true)][string]$Name, [Parameter(Mandatory = $true)][string]$Label)
    $field = Read-P134JsonStringArrayField -Object $Object -Name $Name -Label $Label
    if (-not $field.ok) { return $null }
    return ,$field.values
}

function Compare-P134EntryList {
    param($Left, $Right, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Left -or $null -eq $Right) {
        Add-P134Failure ($Label + ' cannot be reconciled: entry list is missing or invalid')
        return $false
    }
    if (($Left -join '|') -ne ($Right -join '|')) {
        Add-P134Failure ($Label + ' disagrees')
        return $false
    }
    return $true
}

function Read-P134RoundSnapshot {
    param($Round, [Parameter(Mandatory = $true)][string]$Name, [Parameter(Mandatory = $true)][string]$Label)
    $property = $null
    if ($null -ne $Round) { $property = $Round.PSObject.Properties[$Name] }
    if ($null -eq $property -or $null -eq $property.Value) {
        Add-P134Failure ($Label + ' is missing')
        return $null
    }
    $value = $property.Value
    return [ordered]@{
        requestSlot       = Read-P134SnapshotFileDigest -Object (Get-P134Prop -Object $value -Name 'requestSlot' -Default $null) -Label ($Label + '.requestSlot')
        completionSlot    = Read-P134SnapshotFileDigest -Object (Get-P134Prop -Object $value -Name 'completionSlot' -Default $null) -Label ($Label + '.completionSlot')
        prebuildSet       = Read-P134SnapshotFileDigest -Object (Get-P134Prop -Object $value -Name 'prebuildSet' -Default $null) -Label ($Label + '.prebuildSet')
        requestEntries    = Read-P134SnapshotEntries -Object $value -Name 'requestEntries' -Label $Label
        completionEntries = Read-P134SnapshotEntries -Object $value -Name 'completionEntries' -Label $Label
        rootEntries       = Read-P134SnapshotEntries -Object $value -Name 'rootEntries' -Label $Label
    }
}

function ConvertTo-P134UtcTime {
    param([AllowEmptyString()][string]$Text)
    if ([string]::IsNullOrWhiteSpace($Text)) { return $null }
    try {
        return [System.DateTimeOffset]::Parse($Text, [System.Globalization.CultureInfo]::InvariantCulture, [System.Globalization.DateTimeStyles]::RoundtripKind).ToUniversalTime()
    } catch {
        return $null
    }
}

function Read-P134SlotDiskState {
    param([Parameter(Mandatory = $true)][string]$Path)
    $result = [ordered]@{ exists = $false; state = 'missing'; payloadLen = 0; payloadDigest = ''; canonical = $false; detail = ''; payload = $null }
    if (-not (Test-Path -LiteralPath $Path)) { return $result }
    $result.exists = $true
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    if ($bytes.Length -lt 16) {
        $result.state = 'corruption'
        $result.detail = 'slot is shorter than its 16-byte header'
        return $result
    }
    $magic = [byte[]](0x50, 0x52, 0x53, 0x4C, 0x4F, 0x54, 0x31, 0x00)
    for ($i = 0; $i -lt 8; $i++) {
        if ($bytes[$i] -ne $magic[$i]) {
            $result.state = 'corruption'
            $result.detail = 'slot magic mismatch'
            return $result
        }
    }
    $payloadLen = [System.BitConverter]::ToUInt64($bytes, 8)
    if ($payloadLen -eq 0) {
        $result.state = 'absent'
        return $result
    }
    if ($payloadLen -gt 1048576) {
        $result.state = 'corruption'
        $result.detail = 'slot payload length exceeds the bound'
        return $result
    }
    $length = [int]$payloadLen
    $result.payloadLen = $length
    if ($bytes.Length -ne (16 + $length)) {
        $result.state = 'corruption'
        $result.detail = 'slot length does not match its committed payload length'
        return $result
    }
    $payload = New-Object byte[] $length
    [Array]::Copy($bytes, 16, $payload, 0, $length)
    $result.payloadDigest = Get-P134Sha256Hex -Bytes $payload
    $result.canonical = Test-P134PayloadIsCanonicalJsonl -Bytes $payload
    $result.payload = $payload
    $result.state = 'published'
    return $result
}

function Read-P134JournalChain {
    param([Parameter(Mandatory = $true)][string]$Path)
    $result = [ordered]@{ ok = $false; error = ''; records = @() }
    if (-not (Test-Path -LiteralPath $Path)) {
        $result.error = 'journal.jsonl missing'
        return $result
    }
    $text = Read-P134Utf8Text -Path $Path
    if (-not $text.EndsWith("`n")) {
        $result.error = 'journal.jsonl does not end with a newline'
        return $result
    }
    $trimmed = $text.Substring(0, $text.Length - 1)
    $lines = @($trimmed -split "`n")
    $records = New-Object System.Collections.Generic.List[object]
    $prev = 'null'
    $marker = ',"recordHash":"'
    $lineNumber = 0
    foreach ($line in $lines) {
        $lineNumber++
        $hashIndex = $line.LastIndexOf($marker)
        if ($hashIndex -lt 0) {
            $result.error = ('journal line ' + $lineNumber + ' has no recordHash field')
            return $result
        }
        $hashedText = $line.Substring(0, $hashIndex) + '}'
        $tail = $line.Substring($hashIndex + $marker.Length)
        if (-not $tail.EndsWith('"}')) {
            $result.error = ('journal line ' + $lineNumber + ' has a malformed recordHash tail')
            return $result
        }
        $stored = $tail.Substring(0, $tail.Length - 2)
        if ($stored.Length -ne 64) {
            $result.error = ('journal line ' + $lineNumber + ' recordHash length is not 64')
            return $result
        }
        $reconstructed = $hashedText.Substring(0, $hashedText.Length - 1) + $marker + $stored + '"}'
        if ($reconstructed -ne $line) {
            $result.error = ('journal line ' + $lineNumber + ' is not canonical')
            return $result
        }
        $computed = Get-P134LineHash -HashedText $hashedText -PrevHash $prev
        if ($computed -ne $stored) {
            $result.error = ('journal line ' + $lineNumber + ' recordHash mismatch')
            return $result
        }
        try {
            $parsed = ConvertFrom-P134Json -Text $line
        } catch {
            $result.error = ('journal line ' + $lineNumber + ' is not valid JSON: ' + $_.Exception.Message)
            return $result
        }
        if ($null -eq $parsed) {
            $result.error = ('journal line ' + $lineNumber + ' is null')
            return $result
        }
        if (-not ($parsed -is [System.Management.Automation.PSCustomObject])) {
            $result.error = ('journal line ' + $lineNumber + ' is not a JSON object')
            return $result
        }
        $parsedPrev = 'null'
        $prevProp = $parsed.PSObject.Properties['prevHash']
        if ($null -eq $prevProp) {
            $result.error = ('journal line ' + $lineNumber + ' is missing prevHash')
            return $result
        }
        if ($null -ne $prevProp.Value) {
            if (-not ($prevProp.Value -is [string])) {
                $result.error = ('journal line ' + $lineNumber + ' prevHash must be a JSON string or null')
                return $result
            }
            $parsedPrev = [string]$prevProp.Value
        }
        if ($parsedPrev -ne $prev) {
            $result.error = ('journal line ' + $lineNumber + ' prevHash discontinuity')
            return $result
        }
        $records.Add($parsed)
        $prev = $stored
    }
    $result.ok = $true
    $result.records = $records.ToArray()
    return $result
}

Write-Output ('P134 verdict recomputation root=' + $Root)

$premise = Read-P134JsonFile -Path (Join-Path $Root 'premise.json') -Label 'premise.json'
$roundsPerCell = 0
$premiseCells = 0
$premiseRounds = 0
$premiseText = ''
if ($null -eq $premise) {
    Add-P134Failure 'premise.json is missing or null; premise reconciliation cannot be skipped'
} else {
    if ((Read-P134JsonStringField -Object $premise -Name 'schema' -Label 'premise') -ne 'p134-premise') {
        Add-P134Failure 'premise.json schema is not p134-premise'
    }
    $roundsPerCell = [int](Read-P134JsonIntegerField -Object $premise -Name 'roundsPerCell' -Label 'premise')
    $premiseCells = [int](Read-P134JsonIntegerField -Object $premise -Name 'cells' -Label 'premise')
    $premiseRounds = [int](Read-P134JsonIntegerField -Object $premise -Name 'rounds' -Label 'premise')
    $premiseText = Read-P134JsonStringField -Object $premise -Name 'premiseText' -Label 'premise'
    $injectionMethod = Read-P134JsonStringField -Object $premise -Name 'injectionMethod' -Label 'premise'
    $singleHost = Read-P134JsonBoolField -Object $premise -Name 'singleHost' -Label 'premise'
    $probes = [int](Read-P134JsonIntegerField -Object $premise -Name 'probes' -Label 'premise' -Default -1)
    $payloadBytes = [int](Read-P134JsonIntegerField -Object $premise -Name 'payloadBytes' -Label 'premise')
    $boundary = Read-P134JsonStringField -Object $premise -Name 'boundary' -Label 'premise'
    $premiseId = Read-P134JsonStringField -Object $premise -Name 'premiseId' -Label 'premise'
    $premiseOS = Read-P134JsonStringField -Object $premise -Name 'os' -Label 'premise'
    $premiseGOOS = Read-P134JsonStringField -Object $premise -Name 'goos' -Label 'premise'
    $buildTagsField = Read-P134JsonStringArrayField -Object $premise -Name 'buildTags' -Label 'premise'
    $buildTags = @()
    if ($buildTagsField.ok) { $buildTags = $buildTagsField.values }
    $recordClass = Read-P134JsonStringField -Object $premise -Name 'recordClass' -Label 'premise'
    $premiseVolumeRoot = Read-P134JsonStringField -Object $premise -Name 'volumeRoot' -Label 'premise'
    $premiseDriveType = Read-P134JsonStringField -Object $premise -Name 'driveType' -Label 'premise'
    $premiseFileSystem = Read-P134JsonStringField -Object $premise -Name 'fileSystem' -Label 'premise'
    if ($premiseId -ne 'P134-C6-WINDOWS-PROCESS-KILL') { Add-P134Failure ('premise premiseId must be P134-C6-WINDOWS-PROCESS-KILL, got ' + $premiseId) }
    if ($premiseOS -ne 'windows') { Add-P134Failure ('premise os must be windows, got ' + $premiseOS) }
    if ($premiseGOOS -ne 'windows') { Add-P134Failure ('premise goos must be windows, got ' + $premiseGOOS) }
    if (-not (Test-P134StrictAbsolutePath -Path $premiseVolumeRoot)) {
        Add-P134Failure ('premise volumeRoot reading is missing or not rooted: ' + $premiseVolumeRoot)
    } elseif ($premiseVolumeRoot -notmatch '^[A-Za-z]:\\$') {
        Add-P134Failure ('premise volumeRoot must be a canonical Windows drive root X:\: ' + $premiseVolumeRoot)
    } else {
        $premiseVolumeRoot = $premiseVolumeRoot.ToUpperInvariant()
        try {
            $premiseDrive = New-Object System.IO.DriveInfo($premiseVolumeRoot)
            if ($premiseDrive.DriveType -ne [System.IO.DriveType]::Fixed) {
                Add-P134Failure ('premise volumeRoot must be a local fixed drive root, got ' + [string]$premiseDrive.DriveType + ': ' + $premiseVolumeRoot)
            }
        } catch {
            Add-P134Failure ('premise volumeRoot is not an accessible local fixed drive root: ' + $premiseVolumeRoot)
        }
    }
    if ($premiseDriveType -ne 'fixed') {
        Add-P134Failure ('premise driveType must be fixed, got ' + $premiseDriveType)
    }
    if ($premiseFileSystem -ne 'NTFS') {
        Add-P134Failure ('premise fileSystem must be NTFS, got ' + $premiseFileSystem)
    }
    if (-not ($buildTags -contains 'c6slot')) { Add-P134Failure 'premise buildTags must contain c6slot' }
    if (-not ($buildTags -contains 'p134native')) { Add-P134Failure 'premise buildTags must contain p134native' }
    if ($recordClass -ne 'request-completion') { Add-P134Failure ('premise recordClass must be request-completion, got ' + $recordClass) }
    if ($roundsPerCell -lt 5) { Add-P134Failure ('premise roundsPerCell must be >= 5, got ' + $roundsPerCell) }
    if ($premiseCells -ne 10) { Add-P134Failure ('premise cells must be 10, got ' + $premiseCells) }
    if ($premiseRounds -ne ($premiseCells * $roundsPerCell)) { Add-P134Failure 'premise rounds must equal cells * roundsPerCell' }
    if ($injectionMethod -notmatch 'process-kill') { Add-P134Failure ('premise injectionMethod must be process-kill, got ' + $injectionMethod) }
    if (-not $singleHost) { Add-P134Failure 'premise singleHost must be true' }
    if ($probes -ne 0) { Add-P134Failure ('premise probes must be 0, got ' + $probes) }
    if ($payloadBytes -le 0) { Add-P134Failure 'premise payloadBytes must be positive' }
    if ([string]::IsNullOrWhiteSpace($premiseText)) { Add-P134Failure 'premise premiseText must be non-empty' }
    if ([string]::IsNullOrWhiteSpace($boundary)) { Add-P134Failure 'premise boundary must be non-empty' }
}

$verifierDir = Join-Path $Root 'verifier'
# P134 fix round 7 (LOW): the verifier raw outputs are checked item by item
# against the declared list produced by Invoke-P134Matrix.ps1. A directory that
# merely contains some file (e.g. an unrelated replacement) is no longer enough.
$declaredVerifierFiles = @('invoke-matrix.stdout.txt', 'invoke-matrix.stderr.txt', 'invoke-matrix.exit.txt')
if (-not (Test-Path -LiteralPath $verifierDir -PathType Container)) {
    Add-P134Failure 'verifier directory missing; verifier raw outputs are required evidence'
} else {
    foreach ($verifierFile in $declaredVerifierFiles) {
        $verifierFilePath = Join-Path $verifierDir $verifierFile
        if (-not (Test-Path -LiteralPath $verifierFilePath -PathType Leaf)) {
            Add-P134Failure ('verifier raw output missing: ' + $verifierFile)
        }
    }
    $verifierStdoutPath = Join-Path $verifierDir 'invoke-matrix.stdout.txt'
    $verifierExitPath = Join-Path $verifierDir 'invoke-matrix.exit.txt'
    # P134 fix round 8 (LOW): a raw-output file that exists but cannot be read
    # (e.g. held open exclusively) must produce a structured failure instead of
    # an unhandled exception that skips the verdict summary.
    if (Test-Path -LiteralPath $verifierStdoutPath -PathType Leaf) {
        try {
            $verifierStdoutText = [System.IO.File]::ReadAllText($verifierStdoutPath, [System.Text.Encoding]::UTF8)
            if ([string]::IsNullOrWhiteSpace($verifierStdoutText)) {
                Add-P134Failure 'verifier raw output invoke-matrix.stdout.txt is empty'
            }
        } catch {
            Add-P134Failure ('verifier raw output invoke-matrix.stdout.txt could not be read: ' + $_.Exception.Message)
        }
    }
    if (Test-Path -LiteralPath $verifierExitPath -PathType Leaf) {
        try {
            $verifierExitText = [System.IO.File]::ReadAllText($verifierExitPath, [System.Text.Encoding]::UTF8).Trim()
            $verifierExitLines = @($verifierExitText -split "`r?`n")
            $verifierExitMatch = [regex]::Match('', '^$')
            if ($verifierExitLines.Count -ge 1) {
                $verifierExitMatch = [regex]::Match($verifierExitLines[0], '^exitCode=0 rounds=([0-9]+) out=.+')
            }
            if (-not $verifierExitMatch.Success) {
                Add-P134Failure 'verifier raw output invoke-matrix.exit.txt must start with exitCode=0 rounds=<n> out=<dir>'
            } else {
                $exitRounds = [int64]0
                if (-not [int64]::TryParse($verifierExitMatch.Groups[1].Value, [ref]$exitRounds)) {
                    Add-P134Failure 'verifier raw output invoke-matrix.exit.txt rounds is not a valid integer'
                } elseif ($roundsPerCell -gt 0 -and $exitRounds -ne [int64]$roundsPerCell) {
                    Add-P134Failure ('verifier raw output invoke-matrix.exit.txt rounds ' + $verifierExitMatch.Groups[1].Value + ' disagrees with premise roundsPerCell ' + $roundsPerCell)
                }
            }
        } catch {
            Add-P134Failure ('verifier raw output invoke-matrix.exit.txt could not be read: ' + $_.Exception.Message)
        }
    }
}

$roundsDir = Join-Path $Root 'rounds'
$roundDirs = @()
if (Test-Path -LiteralPath $roundsDir) {
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsDir -Directory | Sort-Object Name)
} else {
    Add-P134Failure 'rounds directory missing'
}

$computedRounds = New-Object System.Collections.Generic.List[object]
$computedById = @{}
foreach ($roundDir in $roundDirs) {
    $roundFileLabel = 'round ' + $roundDir.Name + '/round.json'
    $round = Read-P134JsonFile -Path (Join-Path $roundDir.FullName 'round.json') -Label $roundFileLabel
    if ($null -eq $round) {
        Add-P134Failure ('round directory ' + $roundDir.Name + ' round.json is missing or null; round reconciliation cannot be skipped')
        continue
    }
    $roundId = Read-P134JsonStringField -Object $round -Name 'roundId' -Label $roundFileLabel
    $roundLabel = 'round ' + $roundId
    $class = Read-P134JsonStringField -Object $round -Name 'class' -Label $roundLabel
    $stage = Read-P134JsonStringField -Object $round -Name 'stage' -Label $roundLabel
    $roundNumber = [int](Read-P134JsonIntegerField -Object $round -Name 'round' -Label $roundLabel)
    $requestId = Read-P134JsonStringField -Object $round -Name 'requestId' -Label $roundLabel
    $recordedTargetSlot = Read-P134JsonStringField -Object $round -Name 'targetSlot' -Label $roundLabel
    $markerFile = Read-P134JsonStringField -Object $round -Name 'markerFile' -Label $roundLabel
    $markerDigest = Read-P134JsonStringField -Object $round -Name 'markerDigest' -Label $roundLabel
    $stageHit = Read-P134JsonBoolField -Object $round -Name 'stageHit' -Label $roundLabel
    $stageTraceField = Read-P134JsonStringArrayField -Object $round -Name 'stageTrace' -Label $roundLabel
    $stageTrace = @()
    if ($stageTraceField.ok) { $stageTrace = $stageTraceField.values }
    $recordedMechanism = Read-P134JsonBoolField -Object $round -Name 'mechanismEvidence' -Label $roundLabel
    $recordedMechanismRequired = Read-P134JsonBoolField -Object $round -Name 'mechanismRequired' -Label $roundLabel
    $slotState = Read-P134JsonStringField -Object $round -Name 'slotState' -Label $roundLabel
    $replayState = Read-P134JsonStringField -Object $round -Name 'replayState' -Label $roundLabel
    $requestSlotState = Read-P134JsonStringField -Object $round -Name 'requestSlotState' -Label $roundLabel
    $completionSlotState = Read-P134JsonStringField -Object $round -Name 'completionSlotState' -Label $roundLabel
    $recordedExpectedSlot = Read-P134JsonStringField -Object $round -Name 'expectedSlotState' -Label $roundLabel
    $recordedExpectedReplay = Read-P134JsonStringField -Object $round -Name 'expectedReplayState' -Label $roundLabel
    $recordedAllowed = Read-P134JsonBoolField -Object $round -Name 'allowedSetOk' -Label $roundLabel
    $recordedConsistent = Read-P134JsonBoolField -Object $round -Name 'stateInspectConsistent' -Label $roundLabel
    $recordedOrphan = Read-P134JsonBoolField -Object $round -Name 'orphanCompletion' -Label $roundLabel
    $recordedCorruption = Read-P134JsonBoolField -Object $round -Name 'corruption' -Label $roundLabel
    $payloadBytesLen = [int](Read-P134JsonIntegerField -Object $round -Name 'payloadBytes' -Label $roundLabel)
    $payloadDigest = Read-P134JsonStringField -Object $round -Name 'payloadDigest' -Label $roundLabel
    $observedPayloadDigest = Read-P134JsonStringField -Object $round -Name 'observedPayloadDigest' -Label $roundLabel
    $recordedPayloadMatched = Read-P134JsonBoolField -Object $round -Name 'payloadMatched' -Label $roundLabel
    $recordedVerdict = Read-P134JsonStringField -Object $round -Name 'roundVerdict' -Label $roundLabel
    $errorText = Read-P134JsonStringField -Object $round -Name 'error' -Label $roundLabel
    $invariants = Get-P134Prop -Object $round -Name 'invariants' -Default $null
    $runId = Read-P134JsonStringField -Object $round -Name 'runId' -Label $roundLabel
    $stageHitAt = Read-P134JsonStringField -Object $round -Name 'stageHitAt' -Label $roundLabel
    $cutAt = Read-P134JsonStringField -Object $round -Name 'cutAt' -Label $roundLabel
    $exitConfirmedAt = Read-P134JsonStringField -Object $round -Name 'exitConfirmedAt' -Label $roundLabel
    $roundCompletedAt = Read-P134JsonStringField -Object $round -Name 'roundCompletedAt' -Label $roundLabel
    $exitConfirmed = Read-P134JsonBoolField -Object $round -Name 'exitConfirmed' -Label $roundLabel
    $requestPayloadBytesLen = [int](Read-P134JsonIntegerField -Object $round -Name 'requestPayloadBytes' -Label $roundLabel)
    $requestPayloadDigest = Read-P134JsonStringField -Object $round -Name 'requestPayloadDigest' -Label $roundLabel
    $requestRecordHash = Read-P134JsonStringField -Object $round -Name 'requestRecordHash' -Label $roundLabel
    $completionRecordHash = Read-P134JsonStringField -Object $round -Name 'completionRecordHash' -Label $roundLabel

    if ($roundId -eq '') { Add-P134Failure ('round directory ' + $roundDir.Name + ' has an empty roundId') }
    if ([string]::IsNullOrWhiteSpace($runId)) { Add-P134Failure ('round ' + $roundId + ' runId is missing') }
    if ($requestPayloadBytesLen -le 0) { Add-P134Failure ('round ' + $roundId + ' requestPayloadBytes must be positive') }
    if ($requestPayloadDigest -notmatch '^[0-9a-f]{64}$') { Add-P134Failure ('round ' + $roundId + ' requestPayloadDigest is malformed') }
    if ($requestRecordHash -notmatch '^sha256:[0-9a-f]{64}$') { Add-P134Failure ('round ' + $roundId + ' requestRecordHash is malformed') }
    if ($class -eq 'C' -and $completionRecordHash -notmatch '^sha256:[0-9a-f]{64}$') { Add-P134Failure ('round ' + $roundId + ' completionRecordHash is malformed') }

    $stageHitTime = ConvertTo-P134UtcTime -Text $stageHitAt
    $cutTime = ConvertTo-P134UtcTime -Text $cutAt
    $exitConfirmedTime = ConvertTo-P134UtcTime -Text $exitConfirmedAt
    $roundCompletedTime = ConvertTo-P134UtcTime -Text $roundCompletedAt
    if ($null -eq $stageHitTime) { Add-P134Failure ('round ' + $roundId + ' stageHitAt is missing or invalid: ' + $stageHitAt) }
    if ($null -eq $cutTime) { Add-P134Failure ('round ' + $roundId + ' cutAt is missing or invalid: ' + $cutAt) }
    if ($null -eq $exitConfirmedTime) { Add-P134Failure ('round ' + $roundId + ' exitConfirmedAt is missing or invalid: ' + $exitConfirmedAt) }
    if ($null -eq $roundCompletedTime) { Add-P134Failure ('round ' + $roundId + ' roundCompletedAt is missing or invalid: ' + $roundCompletedAt) }
    if (-not $exitConfirmed) { Add-P134Failure ('round ' + $roundId + ' exitConfirmed is false') }
    if ($null -ne $stageHitTime -and $null -ne $cutTime -and $null -ne $exitConfirmedTime -and $null -ne $roundCompletedTime) {
        if ($stageHitTime -gt $cutTime -or $cutTime -gt $exitConfirmedTime -or $exitConfirmedTime -gt $roundCompletedTime) {
            Add-P134Failure ('round ' + $roundId + ' timestamp order invalid: stageHitAt=' + $stageHitAt + ' cutAt=' + $cutAt + ' exitConfirmedAt=' + $exitConfirmedAt + ' roundCompletedAt=' + $roundCompletedAt)
        }
    }
    if ($roundId -ne $roundDir.Name) { Add-P134Failure ('round directory ' + $roundDir.Name + ' does not match roundId ' + $roundId) }
    if ($class -ne 'R' -and $class -ne 'C') { Add-P134Failure ('round ' + $roundId + ' has illegal class ' + $class) }
    if (-not (Test-P134StageKnown -Stage $stage)) { Add-P134Failure ('round ' + $roundId + ' has illegal stage ' + $stage) }
    if ($roundNumber -lt 1) { Add-P134Failure ('round ' + $roundId + ' has illegal round number ' + $roundNumber) }

    $expectedTargetSlot = ''
    if ($class -eq 'R' -or $class -eq 'C') {
        $expectedTargetSlot = 'requests/request.' + $requestId + '.jsonl'
        if ($class -eq 'C') { $expectedTargetSlot = 'completions/completion.' + $requestId + '.jsonl' }
        if ($recordedTargetSlot -ne $expectedTargetSlot) {
            Add-P134Failure ('round ' + $roundId + ' targetSlot ' + $recordedTargetSlot + ' disagrees with recomputation ' + $expectedTargetSlot)
        }
    }

    $expectedSlot = ''
    $expectedReplay = ''
    if (Test-P134StageKnown -Stage $stage) {
        $expectedSlot = Get-P134ExpectedSlotState -Stage $stage
        $expectedReplay = Get-P134ExpectedReplayState -Class $class -Stage $stage
    }
    if ($recordedExpectedSlot -ne $expectedSlot) { Add-P134Failure ('round ' + $roundId + ' expectedSlotState disagrees with recomputation') }
    if ($recordedExpectedReplay -ne $expectedReplay) { Add-P134Failure ('round ' + $roundId + ' expectedReplayState disagrees with recomputation') }
    $mechanismRequired = ($script:P134DecisionStages -contains $stage)
    if ($recordedMechanismRequired -ne $mechanismRequired) { Add-P134Failure ('round ' + $roundId + ' mechanismRequired disagrees with stage class') }

    $recomputedMechanism = Test-P134TraceMatch -Stage $stage -Trace $stageTrace
    if ($recomputedMechanism -ne $recordedMechanism) {
        Add-P134Failure ('round ' + $roundId + ' recorded mechanismEvidence disagrees with its stage trace')
    }
    if (-not $recomputedMechanism) {
        Add-P134Failure ('round ' + $roundId + ' stage trace is missing or tampered')
    }
    if (-not $stageHit) { Add-P134Failure ('round ' + $roundId + ' stageHit is false') }

    $slotEnumOk = ($slotState -eq 'absent' -or $slotState -eq 'published')
    $replayEnumOk = ($replayState -eq 'absent' -or $replayState -eq 'dispatched-unknown' -or $replayState -eq 'terminal-receipt-present')
    $requestSlotEnumOk = ($requestSlotState -eq 'absent' -or $requestSlotState -eq 'published')
    $completionSlotEnumOk = ($completionSlotState -eq 'absent' -or $completionSlotState -eq 'published')
    if (-not $slotEnumOk) { Add-P134Failure ('round ' + $roundId + ' has illegal slotState ' + $slotState) }
    if (-not $replayEnumOk) { Add-P134Failure ('round ' + $roundId + ' has illegal replayState ' + $replayState) }
    if (-not $requestSlotEnumOk) { Add-P134Failure ('round ' + $roundId + ' has illegal requestSlotState ' + $requestSlotState) }
    if (-not $completionSlotEnumOk) { Add-P134Failure ('round ' + $roundId + ' has illegal completionSlotState ' + $completionSlotState) }

    $recomputedAllowed = ($slotState -eq $expectedSlot -and $replayState -eq $expectedReplay)
    if ($recomputedAllowed -ne $recordedAllowed) {
        Add-P134Failure ('round ' + $roundId + ' recorded allowedSetOk disagrees with recomputation')
    }
    if (-not $recomputedAllowed) {
        Add-P134Failure ('round ' + $roundId + ' state is outside the allowed set: slot=' + $slotState + ' replay=' + $replayState)
    }
    $replayFromSlot = Get-P134ReplayForSlot -Class $class -SlotState $slotState
    $recomputedConsistent = ($replayFromSlot -ne '' -and $replayState -eq $replayFromSlot)
    if ($recomputedConsistent -ne $recordedConsistent) {
        Add-P134Failure ('round ' + $roundId + ' recorded stateInspectConsistent disagrees with recomputation')
    }
    if (-not $recomputedConsistent) {
        Add-P134Failure ('round ' + $roundId + ' State classification disagrees with the slot classification')
    }
    $recomputedOrphan = ($completionSlotState -eq 'published' -and $requestSlotState -ne 'published')
    if ($recomputedOrphan -ne $recordedOrphan) {
        Add-P134Failure ('round ' + $roundId + ' recorded orphanCompletion disagrees with recomputation')
    }
    if ($recomputedOrphan) { Add-P134Failure ('round ' + $roundId + ' is a true orphan completion') }
    if ($class -eq 'C' -and $requestSlotState -ne 'published') {
        Add-P134Failure ('round ' + $roundId + ' C round request slot is not published')
    }
    if ($class -eq 'R' -and $completionSlotState -ne 'absent') {
        Add-P134Failure ('round ' + $roundId + ' R round completion slot is not absent')
    }
    $recomputedCorruption = (-not $slotEnumOk) -or (-not $replayEnumOk) -or (-not $requestSlotEnumOk) -or (-not $completionSlotEnumOk)
    if ($recordedCorruption -or $recomputedCorruption) {
        Add-P134Failure ('round ' + $roundId + ' carries corruption')
    }
    if (-not [string]::IsNullOrEmpty($errorText)) {
        Add-P134Failure ('round ' + $roundId + ' records an error: ' + $errorText)
    }
    if ($slotState -eq 'published' -and $observedPayloadDigest -ne $payloadDigest) {
        Add-P134Failure ('round ' + $roundId + ' published slot payload digest does not match the expected record digest')
    }
    if ([string]::IsNullOrEmpty($payloadDigest)) {
        Add-P134Failure ('round ' + $roundId + ' payloadDigest is missing')
    }
    if ($payloadBytesLen -le 0) {
        Add-P134Failure ('round ' + $roundId + ' payloadBytes must be positive, got ' + $payloadBytesLen)
    }
    if (-not $recordedPayloadMatched) {
        Add-P134Failure ('round ' + $roundId + ' payloadMatched is false')
    }
    if ($recordedVerdict -ne 'ok') {
        Add-P134Failure ('round ' + $roundId + ' roundVerdict is ' + $recordedVerdict)
    }

    $invariantsLabel = 'round ' + $roundId + ' invariants'
    $prebuildReopenOk = $false
    $slotBytesUnchanged = $false
    $prebuildSetUnchanged = $false
    $directoryEntriesUnchanged = $false
    if ($null -eq $invariants) {
        Add-P134Failure ($invariantsLabel + ' object is missing or null')
    } elseif (-not ($invariants -is [System.Management.Automation.PSCustomObject])) {
        Add-P134Failure ($invariantsLabel + ' must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $invariants))
    } else {
        $prebuildReopenOk = Read-P134JsonBoolField -Object $invariants -Name 'prebuildReopenOk' -Label $invariantsLabel
        $slotBytesUnchanged = Read-P134JsonBoolField -Object $invariants -Name 'slotBytesUnchanged' -Label $invariantsLabel
        $prebuildSetUnchanged = Read-P134JsonBoolField -Object $invariants -Name 'prebuildSetUnchanged' -Label $invariantsLabel
        $directoryEntriesUnchanged = Read-P134JsonBoolField -Object $invariants -Name 'directoryEntriesUnchanged' -Label $invariantsLabel
    }
    if (-not $prebuildReopenOk) { Add-P134Failure ('round ' + $roundId + ' prebuildReopenOk is false') }
    if (-not $slotBytesUnchanged) { Add-P134Failure ('round ' + $roundId + ' slotBytesUnchanged is false') }
    if (-not $prebuildSetUnchanged) { Add-P134Failure ('round ' + $roundId + ' prebuildSetUnchanged is false') }
    if (-not $directoryEntriesUnchanged) { Add-P134Failure ('round ' + $roundId + ' directoryEntriesUnchanged is false') }

    $roundRoot = Join-Path $roundDir.FullName 'root'
    if ([string]::IsNullOrEmpty($markerDigest)) {
        Add-P134Failure ('round ' + $roundId + ' markerDigest is missing')
    } else {
        $markerPath = Join-Path $roundDir.FullName $markerFile
        if (-not (Test-Path -LiteralPath $markerPath)) {
            Add-P134Failure ('round ' + $roundId + ' marker file missing: ' + $markerFile)
        } else {
            $markerBytes = [System.IO.File]::ReadAllBytes($markerPath)
            $liveMarkerDigest = Get-P134Sha256Hex -Bytes $markerBytes
            if ($liveMarkerDigest -ne $markerDigest) {
                Add-P134Failure ('round ' + $roundId + ' marker digest disagrees with marker file bytes')
            }
            try {
                $marker = ConvertFrom-P134Json -Text (Read-P134Utf8Text -Path $markerPath)
                if ($null -eq $marker) {
                    Add-P134Failure ('round ' + $roundId + ' marker content is null')
                } elseif (-not ($marker -is [System.Management.Automation.PSCustomObject])) {
                    Add-P134Failure ('round ' + $roundId + ' marker must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $marker))
                } else {
                $markerLabel = 'round ' + $roundId + ' marker'
                if ((Read-P134JsonStringField -Object $marker -Name 'round' -Label $markerLabel) -ne $roundId) {
                    Add-P134Failure ('round ' + $roundId + ' marker round disagrees')
                }
                if ((Read-P134JsonStringField -Object $marker -Name 'class' -Label $markerLabel) -ne $class) {
                    Add-P134Failure ('round ' + $roundId + ' marker class disagrees')
                }
                if ((Read-P134JsonStringField -Object $marker -Name 'stage' -Label $markerLabel) -ne $stage) {
                    Add-P134Failure ('round ' + $roundId + ' marker stage disagrees')
                }
                $markerTimestamp = Read-P134JsonStringField -Object $marker -Name 'timestamp' -Label $markerLabel
                $markerTime = ConvertTo-P134UtcTime -Text $markerTimestamp
                if ($null -eq $markerTime) {
                    Add-P134Failure ('round ' + $roundId + ' marker timestamp is missing or invalid: ' + $markerTimestamp)
                } elseif ($null -ne $stageHitTime -and $markerTime.UtcDateTime.Ticks -ne $stageHitTime.UtcDateTime.Ticks) {
                    Add-P134Failure ('round ' + $roundId + ' marker timestamp disagrees with round stageHitAt')
                }
                $markerTraceField = Read-P134JsonStringArrayField -Object $marker -Name 'trace' -Label $markerLabel
                if (-not $markerTraceField.ok) {
                    Add-P134Failure ('round ' + $roundId + ' marker trace is missing or invalid')
                } elseif (($markerTraceField.values -join '|') -ne ($stageTrace -join '|')) {
                    Add-P134Failure ('round ' + $roundId + ' marker trace disagrees with round stageTrace')
                }
                $markerSlotPath = Read-P134JsonStringField -Object $marker -Name 'path' -Label $markerLabel
                # Reconcile the original marker absolute path root with the
                # premise volume root. The marker path keeps the original
                # volume prefix even in a relocated archive copy, so this check
                # never uses the archive destination path/drive.
                if (-not [string]::IsNullOrWhiteSpace($markerSlotPath) -and -not [string]::IsNullOrEmpty($premiseVolumeRoot)) {
                    if (Test-P134StrictAbsolutePath -Path $markerSlotPath) {
                        try {
                            $markerPathRoot = [System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath($markerSlotPath))
                            if ([string]::IsNullOrEmpty($markerPathRoot)) {
                                Add-P134Failure ('round ' + $roundId + ' marker path has no volume root: ' + $markerSlotPath)
                            } elseif (-not $markerPathRoot.Equals($premiseVolumeRoot, [System.StringComparison]::OrdinalIgnoreCase)) {
                                Add-P134Failure ('round ' + $roundId + ' marker path root ' + $markerPathRoot + ' disagrees with premise volumeRoot ' + $premiseVolumeRoot + ': ' + $markerSlotPath)
                            }
                        } catch {
                            Add-P134Failure ('round ' + $roundId + ' marker path root is invalid: ' + $_.Exception.Message)
                        }
                    }
                }
                if ($expectedTargetSlot -ne '') {
                    if ([string]::IsNullOrWhiteSpace($markerSlotPath)) {
                        Add-P134Failure ('round ' + $roundId + ' marker path is missing')
                    } elseif (-not (Test-P134StrictAbsolutePath -Path $markerSlotPath)) {
                        Add-P134Failure ('round ' + $roundId + ' marker path is not absolute: ' + $markerSlotPath)
                    } else {
                        $expectedMarkerPath = [System.IO.Path]::GetFullPath((Join-Path $roundRoot ($expectedTargetSlot.Replace('/', '\'))))
                        $expectedMarkerTail = '\rounds\' + $roundId + '\root\' + $expectedTargetSlot.Replace('/', '\')
                        try {
                            $actualMarkerPath = [System.IO.Path]::GetFullPath($markerSlotPath)
                            $markerPathOk = ($actualMarkerPath -eq $expectedMarkerPath)
                            if (-not $markerPathOk) {
                                # A relocated evidence copy keeps the original absolute
                                # prefix; the path still has to land on this round's
                                # exact target request/completion slot.
                                $markerPathOk = $actualMarkerPath.EndsWith($expectedMarkerTail, [System.StringComparison]::OrdinalIgnoreCase)
                            }
                            if (-not $markerPathOk) {
                                Add-P134Failure ('round ' + $roundId + ' marker path does not land on the target slot ' + $expectedTargetSlot + ': ' + $markerSlotPath)
                            }
                        } catch {
                            Add-P134Failure ('round ' + $roundId + ' marker path is invalid: ' + $_.Exception.Message)
                        }
                    }
                }
                }
            } catch {
                Add-P134Failure ('round ' + $roundId + ' marker is not valid JSON: ' + $_.Exception.Message)
            }
        }
    }

    $prebuildSetPath = Join-Path $roundRoot 'prebuild-set.jsonl'
    $prebuildSetCheck = Test-P134PrebuildSet -Path $prebuildSetPath -ExpectedRequestID $requestId -ExpectedRunID $runId -RoundID $roundId
    if (-not $prebuildSetCheck.ok) {
        Add-P134Failure ('round ' + $roundId + ' ' + $prebuildSetCheck.error)
    }
    $requestSlotPath = Join-Path (Join-Path $roundRoot 'requests') ('request.' + $requestId + '.jsonl')
    $completionSlotPath = Join-Path (Join-Path $roundRoot 'completions') ('completion.' + $requestId + '.jsonl')
    $diskRequest = Read-P134SlotDiskState -Path $requestSlotPath
    $diskCompletion = Read-P134SlotDiskState -Path $completionSlotPath
    if ($diskRequest.state -ne $requestSlotState) {
        Add-P134Failure ('round ' + $roundId + ' request slot disk state ' + $diskRequest.state + ' disagrees with recorded ' + $requestSlotState)
    }
    if ($diskCompletion.state -ne $completionSlotState) {
        Add-P134Failure ('round ' + $roundId + ' completion slot disk state ' + $diskCompletion.state + ' disagrees with recorded ' + $completionSlotState)
    }
    $diskTarget = $diskRequest
    if ($class -eq 'C') { $diskTarget = $diskCompletion }
    if ($diskTarget.state -ne $slotState) {
        Add-P134Failure ('round ' + $roundId + ' target slot disk state ' + $diskTarget.state + ' disagrees with recorded ' + $slotState)
    }
    $recomputedPayloadMatched = $false
    if ($diskTarget.state -eq 'absent' -and $slotState -eq 'absent') {
        $recomputedPayloadMatched = $true
        if (-not [string]::IsNullOrEmpty($observedPayloadDigest)) {
            Add-P134Failure ('round ' + $roundId + ' absent target slot must not record an observedPayloadDigest')
        }
    } elseif ($diskTarget.state -eq 'published' -and $slotState -eq 'published') {
        if (-not $diskTarget.canonical) {
            Add-P134Failure ('round ' + $roundId + ' target slot payload is not canonical UTF-8 JSONL')
        }
        if ($diskTarget.payloadLen -ne $payloadBytesLen) {
            Add-P134Failure ('round ' + $roundId + ' target slot disk payload length ' + $diskTarget.payloadLen + ' disagrees with recorded payloadBytes ' + $payloadBytesLen)
        }
        if ($diskTarget.payloadDigest -ne $payloadDigest) {
            Add-P134Failure ('round ' + $roundId + ' target slot disk payload digest disagrees with expected payloadDigest')
        }
        if ($diskTarget.payloadDigest -ne $observedPayloadDigest) {
            Add-P134Failure ('round ' + $roundId + ' target slot disk payload digest disagrees with observedPayloadDigest')
        }
        $recomputedPayloadMatched = ($diskTarget.canonical -and ($diskTarget.payloadLen -eq $payloadBytesLen) -and ($diskTarget.payloadDigest -eq $payloadDigest))
    }
    if ($recordedPayloadMatched -ne $recomputedPayloadMatched) {
        Add-P134Failure ('round ' + $roundId + ' recorded payloadMatched disagrees with disk payload recomputation')
    }
    if (-not $recomputedPayloadMatched) {
        Add-P134Failure ('round ' + $roundId + ' target slot payload does not match the expected canonical record on disk')
    }

    $requestRecordHashLive = ''
    $requestPayloadVerified = $false
    if ($diskRequest.state -eq 'published' -and $requestSlotState -eq 'published') {
        if ($null -eq $diskRequest.payload) {
            Add-P134Failure ('round ' + $roundId + ' request slot payload is unavailable')
        } else {
            $requestPayloadCheck = Read-P134RecordPayload -Bytes $diskRequest.payload -Kind 'request'
            if (-not $requestPayloadCheck.ok) {
                Add-P134Failure ('round ' + $roundId + ' request slot payload invalid: ' + $requestPayloadCheck.error)
            } else {
                $requestRecordHashLive = [string]$requestPayloadCheck.recordHash
                $requestBody = $requestPayloadCheck.body
                $requestPayloadLabel = 'round ' + $roundId + ' request slot payload'
                if ((Read-P134JsonStringField -Object $requestBody -Name 'requestId' -Label $requestPayloadLabel) -ne $requestId) {
                    Add-P134Failure ('round ' + $roundId + ' request slot payload requestId disagrees with round requestId')
                }
                if ((Read-P134JsonStringField -Object $requestBody -Name 'runId' -Label $requestPayloadLabel) -ne $runId) {
                    Add-P134Failure ('round ' + $roundId + ' request slot payload runId disagrees with round runId')
                }
                if ($requestPayloadCheck.payloadDigest -ne $requestPayloadDigest) {
                    Add-P134Failure ('round ' + $roundId + ' request slot payload digest disagrees with recorded requestPayloadDigest')
                }
                if ($diskRequest.payloadLen -ne $requestPayloadBytesLen) {
                    Add-P134Failure ('round ' + $roundId + ' request slot payload length ' + $diskRequest.payloadLen + ' disagrees with recorded requestPayloadBytes ' + $requestPayloadBytesLen)
                }
                if ($requestRecordHashLive -ne $requestRecordHash) {
                    Add-P134Failure ('round ' + $roundId + ' request slot payload recordHash disagrees with recorded requestRecordHash')
                }
                $requestPayloadVerified = $true
            }
        }
    } elseif ($diskRequest.state -eq 'absent' -and $requestSlotState -eq 'absent') {
        $requestPayloadVerified = $true
    }
    if ($class -eq 'C' -and -not $requestPayloadVerified) {
        Add-P134Failure ('round ' + $roundId + ' C round request slot payload is not a verified committed request record')
    }
    if ($class -eq 'C' -and $diskCompletion.state -eq 'published' -and $slotState -eq 'published') {
        if ($null -eq $diskCompletion.payload) {
            Add-P134Failure ('round ' + $roundId + ' completion slot payload is unavailable')
        } else {
            $completionPayloadCheck = Read-P134RecordPayload -Bytes $diskCompletion.payload -Kind 'completion'
            if (-not $completionPayloadCheck.ok) {
                Add-P134Failure ('round ' + $roundId + ' completion slot payload invalid: ' + $completionPayloadCheck.error)
            } else {
                $completionBody = $completionPayloadCheck.body
                $completionPayloadLabel = 'round ' + $roundId + ' completion slot payload'
                if ((Read-P134JsonStringField -Object $completionBody -Name 'requestId' -Label $completionPayloadLabel) -ne $requestId) {
                    Add-P134Failure ('round ' + $roundId + ' completion slot payload requestId disagrees with round requestId')
                }
                if ((Read-P134JsonStringField -Object $completionBody -Name 'runId' -Label $completionPayloadLabel) -ne $runId) {
                    Add-P134Failure ('round ' + $roundId + ' completion slot payload runId disagrees with round runId')
                }
                if ($completionPayloadCheck.recordHash -ne $completionRecordHash) {
                    Add-P134Failure ('round ' + $roundId + ' completion slot payload recordHash disagrees with recorded completionRecordHash')
                }
                $boundRequestHash = Read-P134JsonStringField -Object $completionBody -Name 'requestHash' -Label $completionPayloadLabel
                if ($requestRecordHashLive -eq '' -or $boundRequestHash -ne $requestRecordHashLive) {
                    Add-P134Failure ('round ' + $roundId + ' completion payload requestHash does not bind the request recordHash')
                }
            }
        }
    }

    $reopenBefore = Read-P134RoundSnapshot -Round $round -Name 'reopenBefore' -Label ('round ' + $roundId + ' reopenBefore')
    $reopenAfter = Read-P134RoundSnapshot -Round $round -Name 'reopenAfter' -Label ('round ' + $roundId + ' reopenAfter')
    $recomputedPrebuildSetUnchanged = $false
    $recomputedSlotBytesUnchanged = $false
    $recomputedDirectoryEntriesUnchanged = $false
    if ($null -eq $reopenBefore -or $null -eq $reopenAfter) {
        Add-P134Failure ('round ' + $roundId + ' reopen snapshots are missing or invalid; before/after reconciliation cannot be skipped')
    } else {
        [void](Compare-P134FileDigest -Left $reopenBefore.requestSlot -Right $reopenAfter.requestSlot -Label ('round ' + $roundId + ' reopen before/after requestSlot') -IncludeIdentity)
        [void](Compare-P134FileDigest -Left $reopenBefore.completionSlot -Right $reopenAfter.completionSlot -Label ('round ' + $roundId + ' reopen before/after completionSlot') -IncludeIdentity)
        [void](Compare-P134FileDigest -Left $reopenBefore.prebuildSet -Right $reopenAfter.prebuildSet -Label ('round ' + $roundId + ' reopen before/after prebuildSet') -IncludeIdentity)
        [void](Compare-P134EntryList -Left $reopenBefore.requestEntries -Right $reopenAfter.requestEntries -Label ('round ' + $roundId + ' reopen before/after requestEntries'))
        [void](Compare-P134EntryList -Left $reopenBefore.completionEntries -Right $reopenAfter.completionEntries -Label ('round ' + $roundId + ' reopen before/after completionEntries'))
        [void](Compare-P134EntryList -Left $reopenBefore.rootEntries -Right $reopenAfter.rootEntries -Label ('round ' + $roundId + ' reopen before/after rootEntries'))
        $reopenDigestsPresent = ($null -ne $reopenBefore.requestSlot -and $null -ne $reopenAfter.requestSlot -and
            $null -ne $reopenBefore.completionSlot -and $null -ne $reopenAfter.completionSlot -and
            $null -ne $reopenBefore.prebuildSet -and $null -ne $reopenAfter.prebuildSet)
        if (-not $reopenDigestsPresent) {
            Add-P134Failure ('round ' + $roundId + ' reopen file digests are incomplete; before/after invariant reconciliation cannot be skipped')
        } else {
            $recomputedSlotBytesUnchanged = (
                $reopenBefore.requestSlot.exists -eq $reopenAfter.requestSlot.exists -and
                [int64]$reopenBefore.requestSlot.size -eq [int64]$reopenAfter.requestSlot.size -and
                [string]$reopenBefore.requestSlot.sha256 -eq [string]$reopenAfter.requestSlot.sha256 -and
                (Test-P134IdentityEqual -Left $reopenBefore.requestSlot.identity -Right $reopenAfter.requestSlot.identity) -and
                $reopenBefore.completionSlot.exists -eq $reopenAfter.completionSlot.exists -and
                [int64]$reopenBefore.completionSlot.size -eq [int64]$reopenAfter.completionSlot.size -and
                [string]$reopenBefore.completionSlot.sha256 -eq [string]$reopenAfter.completionSlot.sha256 -and
                (Test-P134IdentityEqual -Left $reopenBefore.completionSlot.identity -Right $reopenAfter.completionSlot.identity))
            $recomputedPrebuildSetUnchanged = (
                $reopenBefore.prebuildSet.exists -eq $reopenAfter.prebuildSet.exists -and
                [int64]$reopenBefore.prebuildSet.size -eq [int64]$reopenAfter.prebuildSet.size -and
                [string]$reopenBefore.prebuildSet.sha256 -eq [string]$reopenAfter.prebuildSet.sha256 -and
                (Test-P134IdentityEqual -Left $reopenBefore.prebuildSet.identity -Right $reopenAfter.prebuildSet.identity))
            $currentRequestSlot = Get-P134FileDigest -Path $requestSlotPath
            $currentCompletionSlot = Get-P134FileDigest -Path $completionSlotPath
            $currentPrebuildSet = Get-P134FileDigest -Path $prebuildSetPath
            [void](Compare-P134FileDigest -Left $currentRequestSlot -Right $reopenAfter.requestSlot -Label ('round ' + $roundId + ' current request slot vs reopen snapshot'))
            [void](Compare-P134FileDigest -Left $currentCompletionSlot -Right $reopenAfter.completionSlot -Label ('round ' + $roundId + ' current completion slot vs reopen snapshot'))
            [void](Compare-P134FileDigest -Left $currentPrebuildSet -Right $reopenAfter.prebuildSet -Label ('round ' + $roundId + ' current prebuild-set vs reopen snapshot'))
        }
        $reopenEntriesPresent = ($null -ne $reopenBefore.requestEntries -and $null -ne $reopenAfter.requestEntries -and
            $null -ne $reopenBefore.completionEntries -and $null -ne $reopenAfter.completionEntries -and
            $null -ne $reopenBefore.rootEntries -and $null -ne $reopenAfter.rootEntries)
        if (-not $reopenEntriesPresent) {
            Add-P134Failure ('round ' + $roundId + ' reopen directory entry lists are incomplete; before/after entry reconciliation cannot be skipped')
        } else {
            $recomputedDirectoryEntriesUnchanged = (
                ($reopenBefore.requestEntries -join '|') -eq ($reopenAfter.requestEntries -join '|') -and
                ($reopenBefore.completionEntries -join '|') -eq ($reopenAfter.completionEntries -join '|') -and
                ($reopenBefore.rootEntries -join '|') -eq ($reopenAfter.rootEntries -join '|'))
            $currentRequestEntries = Get-P134DirEntryNamesSorted -Path (Join-Path $roundRoot 'requests')
            $currentCompletionEntries = Get-P134DirEntryNamesSorted -Path (Join-Path $roundRoot 'completions')
            $currentRootEntries = Get-P134DirEntryNamesSorted -Path $roundRoot
            [void](Compare-P134EntryList -Left $currentRequestEntries -Right $reopenAfter.requestEntries -Label ('round ' + $roundId + ' current request entries vs reopen snapshot'))
            [void](Compare-P134EntryList -Left $currentCompletionEntries -Right $reopenAfter.completionEntries -Label ('round ' + $roundId + ' current completion entries vs reopen snapshot'))
            [void](Compare-P134EntryList -Left $currentRootEntries -Right $reopenAfter.rootEntries -Label ('round ' + $roundId + ' current root entries vs reopen snapshot'))
        }
    }
    $requestDir = Join-Path $roundRoot 'requests'
    $completionDir = Join-Path $roundRoot 'completions'
    $requestEntryNames = @()
    if (Test-Path -LiteralPath $requestDir) {
        $requestEntryNames = @(Get-ChildItem -LiteralPath $requestDir -File | ForEach-Object { $_.Name } | Sort-Object)
    }
    if (($requestEntryNames -join '|') -ne ('request.' + $requestId + '.jsonl')) {
        Add-P134Failure ('round ' + $roundId + ' requests directory entries are unexpected: ' + ($requestEntryNames -join ','))
    }
    $completionEntryNames = @()
    if (Test-Path -LiteralPath $completionDir) {
        $completionEntryNames = @(Get-ChildItem -LiteralPath $completionDir -File | ForEach-Object { $_.Name } | Sort-Object)
    }
    if (($completionEntryNames -join '|') -ne ('completion.' + $requestId + '.jsonl')) {
        Add-P134Failure ('round ' + $roundId + ' completions directory entries are unexpected: ' + ($completionEntryNames -join ','))
    }

    $computed = [ordered]@{
        roundId                = $roundId
        class                  = $class
        stage                  = $stage
        round                  = $roundNumber
        requestId              = $requestId
        stageHitAt             = $stageHitAt
        cutAt                  = $cutAt
        exitConfirmedAt        = $exitConfirmedAt
        roundCompletedAt       = $roundCompletedAt
        exitConfirmed          = $exitConfirmed
        markerDigest           = $markerDigest
        stageHit               = $stageHit
        mechanismEvidence      = $recomputedMechanism
        slotState              = $slotState
        replayState            = $replayState
        allowedSetOk           = $recomputedAllowed
        stateInspectConsistent = $recomputedConsistent
        orphanCompletion       = $recomputedOrphan
        corruption             = ($recordedCorruption -or $recomputedCorruption)
        prebuildReopenOk       = $prebuildReopenOk
        slotBytesUnchanged     = ($slotBytesUnchanged -and $prebuildSetUnchanged -and $directoryEntriesUnchanged -and $recomputedSlotBytesUnchanged -and $recomputedPrebuildSetUnchanged -and $recomputedDirectoryEntriesUnchanged)
        roundVerdict           = $recordedVerdict
    }
    if ($computedById.ContainsKey($roundId)) {
        Add-P134Failure ('duplicate roundId ' + $roundId)
    } else {
        $computedById[$roundId] = $computed
    }
    $computedRounds.Add($computed)
}

$coverageOk = $true
$cellNumbers = @{}
foreach ($computed in $computedRounds) {
    $key = ([string]$computed.class + '|' + [string]$computed.stage)
    if (-not $cellNumbers.ContainsKey($key)) {
        $cellNumbers[$key] = New-Object System.Collections.Generic.List[int]
    }
    $cellNumbers[$key].Add([int]$computed.round)
}
if ($premiseRounds -gt 0 -and $computedRounds.Count -ne $premiseRounds) {
    $coverageOk = $false
    Add-P134Failure ('round count ' + $computedRounds.Count + ' does not equal premise rounds ' + $premiseRounds)
}
foreach ($class in @('R', 'C')) {
    foreach ($stage in $script:P134Stages) {
        $key = $class + '|' + $stage
        $numbers = @()
        if ($cellNumbers.ContainsKey($key)) { $numbers = @($cellNumbers[$key] | Sort-Object) }
        if ($numbers.Count -ne $roundsPerCell) {
            $coverageOk = $false
            Add-P134Failure ('cell ' + $key + ' has ' + $numbers.Count + ' rounds, want ' + $roundsPerCell)
            continue
        }
        for ($i = 0; $i -lt $numbers.Count; $i++) {
            if ($numbers[$i] -ne ($i + 1)) {
                $coverageOk = $false
                Add-P134Failure ('cell ' + $key + ' round numbers are not 1..' + $roundsPerCell)
                break
            }
        }
    }
}

$journal = Read-P134JournalChain -Path (Join-Path $Root 'journal.jsonl')
$journalOk = [bool]$journal.ok
if (-not $journalOk) {
    Add-P134Failure ('journal chain: ' + [string]$journal.error)
}
if ($journalOk) {
    $journalRecords = @($journal.records)
    if ($journalRecords.Count -ne $computedRounds.Count) {
        $journalOk = $false
        Add-P134Failure ('journal has ' + $journalRecords.Count + ' records, want ' + $computedRounds.Count)
    } else {
        $seenJournal = @{}
        $journalIndex = 0
        foreach ($journalRecord in $journalRecords) {
            $journalIndex++
            $journalRoundId = Read-P134JsonStringField -Object $journalRecord -Name 'roundId' -Label ('journal record ' + $journalIndex)
            if ($seenJournal.ContainsKey($journalRoundId)) {
                $journalOk = $false
                Add-P134Failure ('journal repeats roundId ' + $journalRoundId)
                continue
            }
            $seenJournal[$journalRoundId] = $true
            if (-not $computedById.ContainsKey($journalRoundId)) {
                $journalOk = $false
                Add-P134Failure ('journal references unknown round ' + $journalRoundId)
                continue
            }
            $computed = $computedById[$journalRoundId]
            $journalLabel = 'journal record for ' + $journalRoundId
            $journalClass = Read-P134JsonStringField -Object $journalRecord -Name 'class' -Label $journalLabel
            $journalStage = Read-P134JsonStringField -Object $journalRecord -Name 'stage' -Label $journalLabel
            $journalRoundNumber = [int](Read-P134JsonIntegerField -Object $journalRecord -Name 'round' -Label $journalLabel)
            $journalRequestId = Read-P134JsonStringField -Object $journalRecord -Name 'requestId' -Label $journalLabel
            $journalStageHitAt = Read-P134JsonStringField -Object $journalRecord -Name 'stageHitAt' -Label $journalLabel
            $journalCutAt = Read-P134JsonStringField -Object $journalRecord -Name 'cutAt' -Label $journalLabel
            $journalExitConfirmedAt = Read-P134JsonStringField -Object $journalRecord -Name 'exitConfirmedAt' -Label $journalLabel
            $journalRoundCompletedAt = Read-P134JsonStringField -Object $journalRecord -Name 'roundCompletedAt' -Label $journalLabel
            $journalExitConfirmed = Read-P134JsonBoolField -Object $journalRecord -Name 'exitConfirmed' -Label $journalLabel
            $journalMarkerDigest = Read-P134JsonStringField -Object $journalRecord -Name 'markerDigest' -Label $journalLabel
            $journalSlotState = Read-P134JsonStringField -Object $journalRecord -Name 'slotState' -Label $journalLabel
            $journalReplayState = Read-P134JsonStringField -Object $journalRecord -Name 'replayState' -Label $journalLabel
            $journalResult = Read-P134JsonStringField -Object $journalRecord -Name 'result' -Label $journalLabel
            if ($journalClass -ne [string]$computed.class -or
                $journalStage -ne [string]$computed.stage -or
                $journalRoundNumber -ne [int]$computed.round -or
                $journalRequestId -ne [string]$computed.requestId -or
                $journalStageHitAt -ne [string]$computed.stageHitAt -or
                $journalCutAt -ne [string]$computed.cutAt -or
                $journalExitConfirmedAt -ne [string]$computed.exitConfirmedAt -or
                $journalRoundCompletedAt -ne [string]$computed.roundCompletedAt -or
                $journalExitConfirmed -ne [bool]$computed.exitConfirmed -or
                $journalMarkerDigest -ne [string]$computed.markerDigest -or
                $journalSlotState -ne [string]$computed.slotState -or
                $journalReplayState -ne [string]$computed.replayState -or
                $journalResult -ne [string]$computed.roundVerdict) {
                $journalOk = $false
                Add-P134Failure ('journal record for ' + $journalRoundId + ' disagrees with round.json')
            }
        }
        if ($seenJournal.Keys.Count -ne $computedById.Keys.Count) {
            $journalOk = $false
            Add-P134Failure 'journal and rounds do not cover the same round set'
        }
    }
}

$negTotal = 0
$negLost = 0
$posTotal = 0
$posSurvived = 0
foreach ($computed in $computedRounds) {
    $expectedReplay = Get-P134ExpectedReplayState -Class ([string]$computed.class) -Stage ([string]$computed.stage)
    if ($script:P134NegativeStages -contains ([string]$computed.stage)) {
        $negTotal++
        if ([string]$computed.slotState -eq 'absent' -and [string]$computed.replayState -eq $expectedReplay -and (-not [bool]$computed.corruption)) {
            $negLost++
        }
    }
    if ($script:P134PositiveStages -contains ([string]$computed.stage)) {
        $posTotal++
        if ([string]$computed.slotState -eq 'published' -and [string]$computed.replayState -eq $expectedReplay -and (-not [bool]$computed.corruption)) {
            $posSurvived++
        }
    }
}
$negCellsOk = $true
$posCellsOk = $true
foreach ($class in @('R', 'C')) {
    foreach ($stage in $script:P134NegativeStages) {
        $key = $class + '|' + $stage
        $count = 0
        if ($cellNumbers.ContainsKey($key)) { $count = @($cellNumbers[$key]).Count }
        if ($count -ne $roundsPerCell) { $negCellsOk = $false }
    }
    foreach ($stage in $script:P134PositiveStages) {
        $key = $class + '|' + $stage
        $count = 0
        if ($cellNumbers.ContainsKey($key)) { $count = @($cellNumbers[$key]).Count }
        if ($count -ne $roundsPerCell) { $posCellsOk = $false }
    }
}
$gateOk = $negCellsOk -and $posCellsOk -and ($negTotal -eq (4 * $roundsPerCell)) -and ($negLost -eq $negTotal) -and ($negLost -ge 1) -and ($posTotal -eq (2 * $roundsPerCell)) -and ($posSurvived -eq $posTotal)

$allowedSetOk = $true
$decisionMechanismOk = $true
$corruptionCount = 0
$orphanCount = 0
$prebuildOk = $true
$slotBytesOk = $true
$stateConsistentOk = $true
$counterexamples = 0
foreach ($computed in $computedRounds) {
    if (-not [bool]$computed.allowedSetOk) { $allowedSetOk = $false }
    if (($script:P134DecisionStages -contains ([string]$computed.stage)) -and (-not [bool]$computed.mechanismEvidence)) { $decisionMechanismOk = $false }
    if ([bool]$computed.corruption) { $corruptionCount++ }
    if ([bool]$computed.orphanCompletion) { $orphanCount++ }
    if (-not [bool]$computed.stateInspectConsistent) { $stateConsistentOk = $false }
    if (-not [bool]$computed.prebuildReopenOk) { $prebuildOk = $false }
    if (-not [bool]$computed.slotBytesUnchanged) { $slotBytesOk = $false }
    $expectedSlot = Get-P134ExpectedSlotState -Stage ([string]$computed.stage)
    $expectedReplay = Get-P134ExpectedReplayState -Class ([string]$computed.class) -Stage ([string]$computed.stage)
    $outside = (-not ([string]$computed.slotState -eq $expectedSlot -and [string]$computed.replayState -eq $expectedReplay))
    if ([bool]$computed.stageHit -and [bool]$computed.mechanismEvidence -and $outside -and (-not [bool]$computed.corruption)) {
        $counterexamples++
    }
}

$verdict = 'unresolved'
if ($counterexamples -gt 0) {
    $verdict = 'disproven'
} elseif ($script:P134FailureList.Count -eq 0 -and $coverageOk -and $allowedSetOk -and $decisionMechanismOk -and $gateOk -and
    $corruptionCount -eq 0 -and $orphanCount -eq 0 -and $prebuildOk -and $slotBytesOk -and $stateConsistentOk -and $journalOk) {
    $verdict = 'proven'
}

# --- matrix cross-checks -----------------------------------------------------
$plan = Read-P134JsonFile -Path (Join-Path $Root 'matrix\plan.json') -Label 'matrix/plan.json'
if ($null -eq $plan) {
    Add-P134Failure 'matrix/plan.json is missing or null; plan reconciliation cannot be skipped'
} else {
    if ([int](Read-P134JsonIntegerField -Object $plan -Name 'roundsPerCell' -Label 'matrix/plan.json') -ne $roundsPerCell) {
        Add-P134Failure 'plan.json roundsPerCell disagrees with premise'
    }
    if ([int](Read-P134JsonIntegerField -Object $plan -Name 'rounds' -Label 'matrix/plan.json') -ne $computedRounds.Count) {
        Add-P134Failure 'plan.json rounds disagrees with the round count'
    }
    $planEntriesField = Read-P134JsonArrayField -Object $plan -Name 'entries' -Label 'matrix/plan.json'
    if (-not $planEntriesField.ok) {
        Add-P134Failure 'matrix/plan.json entries are missing or invalid; plan reconciliation cannot be skipped'
    } else {
        $planEntries = $planEntriesField.values
        if ($planEntries.Count -ne $computedRounds.Count) {
            Add-P134Failure 'plan.json entries count disagrees with the round count'
        }
        $seenPlan = @{}
        foreach ($entry in $planEntries) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P134Failure ('plan.json entry must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $entry))
                continue
            }
            $roundId = Read-P134JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/plan.json entry'
            if ($seenPlan.ContainsKey($roundId)) { Add-P134Failure ('plan.json repeats roundId ' + $roundId); continue }
            $seenPlan[$roundId] = $true
            if (-not $computedById.ContainsKey($roundId)) { Add-P134Failure ('plan.json entry ' + $roundId + ' has no round.json'); continue }
            $computed = $computedById[$roundId]
            $planEntryLabel = 'plan.json entry ' + $roundId
            $planEntryClass = Read-P134JsonStringField -Object $entry -Name 'class' -Label $planEntryLabel
            $planEntryStage = Read-P134JsonStringField -Object $entry -Name 'stage' -Label $planEntryLabel
            $planEntryRound = [int](Read-P134JsonIntegerField -Object $entry -Name 'round' -Label $planEntryLabel)
            if ($planEntryClass -ne [string]$computed.class -or
                $planEntryStage -ne [string]$computed.stage -or
                $planEntryRound -ne [int]$computed.round) {
                Add-P134Failure ('plan.json entry ' + $roundId + ' disagrees with round.json')
            }
        }
        foreach ($roundId in $computedById.Keys) {
            if (-not $seenPlan.ContainsKey($roundId)) { Add-P134Failure ('plan.json is missing round ' + $roundId) }
        }
    }
}

$cut = Read-P134JsonFile -Path (Join-Path $Root 'matrix\cut.json') -Label 'matrix/cut.json'
if ($null -eq $cut) {
    Add-P134Failure 'matrix/cut.json is missing or null; cut reconciliation cannot be skipped'
} else {
    $cutEntriesField = Read-P134JsonArrayField -Object $cut -Name 'entries' -Label 'matrix/cut.json'
    if (-not $cutEntriesField.ok) {
        Add-P134Failure 'matrix/cut.json entries are missing or invalid; cut reconciliation cannot be skipped'
    } else {
        $cutEntries = $cutEntriesField.values
        if ($cutEntries.Count -ne $computedRounds.Count) { Add-P134Failure 'cut.json entries count disagrees with the round count' }
        $seenCut = @{}
        foreach ($entry in $cutEntries) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P134Failure ('cut.json entry must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $entry))
                continue
            }
            $roundId = Read-P134JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/cut.json entry'
            if ($seenCut.ContainsKey($roundId)) { Add-P134Failure ('cut.json repeats roundId ' + $roundId); continue }
            $seenCut[$roundId] = $true
            if (-not $computedById.ContainsKey($roundId)) { Add-P134Failure ('cut.json entry ' + $roundId + ' has no round.json'); continue }
            $computed = $computedById[$roundId]
            $cutEntryLabel = 'cut.json entry ' + $roundId
            $cutExitConfirmed = Read-P134JsonBoolField -Object $entry -Name 'exitConfirmed' -Label $cutEntryLabel
            $cutStageHit = Read-P134JsonBoolField -Object $entry -Name 'stageHit' -Label $cutEntryLabel
            $cutEntryClass = Read-P134JsonStringField -Object $entry -Name 'class' -Label $cutEntryLabel
            $cutEntryStage = Read-P134JsonStringField -Object $entry -Name 'stage' -Label $cutEntryLabel
            $cutEntryRound = [int](Read-P134JsonIntegerField -Object $entry -Name 'round' -Label $cutEntryLabel)
            $cutEntryStageHitAt = Read-P134JsonStringField -Object $entry -Name 'stageHitAt' -Label $cutEntryLabel
            $cutEntryCutAt = Read-P134JsonStringField -Object $entry -Name 'cutAt' -Label $cutEntryLabel
            $cutEntryExitConfirmedAt = Read-P134JsonStringField -Object $entry -Name 'exitConfirmedAt' -Label $cutEntryLabel
            $cutEntryRoundCompletedAt = Read-P134JsonStringField -Object $entry -Name 'roundCompletedAt' -Label $cutEntryLabel
            $cutEntryMarkerDigest = Read-P134JsonStringField -Object $entry -Name 'markerDigest' -Label $cutEntryLabel
            if ($cutEntryClass -ne [string]$computed.class -or
                $cutEntryStage -ne [string]$computed.stage -or
                $cutEntryRound -ne [int]$computed.round -or
                $cutEntryStageHitAt -ne [string]$computed.stageHitAt -or
                $cutEntryCutAt -ne [string]$computed.cutAt -or
                $cutEntryExitConfirmedAt -ne [string]$computed.exitConfirmedAt -or
                $cutEntryRoundCompletedAt -ne [string]$computed.roundCompletedAt -or
                (-not $cutExitConfirmed) -or
                $cutEntryMarkerDigest -ne [string]$computed.markerDigest -or
                (-not $cutStageHit)) {
                Add-P134Failure ('cut.json entry ' + $roundId + ' disagrees with round.json')
            }
        }
        foreach ($roundId in $computedById.Keys) {
            if (-not $seenCut.ContainsKey($roundId)) { Add-P134Failure ('cut.json is missing round ' + $roundId) }
        }
    }
}

$reconcile = Read-P134JsonFile -Path (Join-Path $Root 'matrix\reconcile.json') -Label 'matrix/reconcile.json'
if ($null -eq $reconcile) {
    Add-P134Failure 'matrix/reconcile.json is missing or null; reconciliation cannot be skipped'
} else {
    $reconcileRoundsField = Read-P134JsonArrayField -Object $reconcile -Name 'rounds' -Label 'matrix/reconcile.json'
    if (-not $reconcileRoundsField.ok) {
        Add-P134Failure 'matrix/reconcile.json rounds are missing or invalid; reconciliation cannot be skipped'
    } else {
        $reconcileRounds = $reconcileRoundsField.values
        if ($reconcileRounds.Count -ne $computedRounds.Count) { Add-P134Failure 'reconcile.json rounds count disagrees with the round count' }
        $seenReconcile = @{}
        foreach ($entry in $reconcileRounds) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P134Failure ('reconcile.json entry must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $entry))
                continue
            }
            $roundId = Read-P134JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/reconcile.json entry'
            if ($seenReconcile.ContainsKey($roundId)) { Add-P134Failure ('reconcile.json repeats roundId ' + $roundId); continue }
            $seenReconcile[$roundId] = $true
            if (-not $computedById.ContainsKey($roundId)) { Add-P134Failure ('reconcile.json entry ' + $roundId + ' has no round.json'); continue }
            $computed = $computedById[$roundId]
            $reconcileLabel = 'reconcile.json entry ' + $roundId
            $reconcileMechanismEvidence = Read-P134JsonBoolField -Object $entry -Name 'mechanismEvidence' -Label $reconcileLabel
            $reconcileAllowedSetOk = Read-P134JsonBoolField -Object $entry -Name 'allowedSetOk' -Label $reconcileLabel
            $reconcileClass = Read-P134JsonStringField -Object $entry -Name 'class' -Label $reconcileLabel
            $reconcileStage = Read-P134JsonStringField -Object $entry -Name 'stage' -Label $reconcileLabel
            $reconcileRound = [int](Read-P134JsonIntegerField -Object $entry -Name 'round' -Label $reconcileLabel)
            $reconcileSlotState = Read-P134JsonStringField -Object $entry -Name 'slotState' -Label $reconcileLabel
            $reconcileReplayState = Read-P134JsonStringField -Object $entry -Name 'replayState' -Label $reconcileLabel
            $reconcileRoundVerdict = Read-P134JsonStringField -Object $entry -Name 'roundVerdict' -Label $reconcileLabel
            if ($reconcileClass -ne [string]$computed.class -or
                $reconcileStage -ne [string]$computed.stage -or
                $reconcileRound -ne [int]$computed.round -or
                $reconcileSlotState -ne [string]$computed.slotState -or
                $reconcileReplayState -ne [string]$computed.replayState -or
                $reconcileMechanismEvidence -ne [bool]$computed.mechanismEvidence -or
                $reconcileAllowedSetOk -ne [bool]$computed.allowedSetOk -or
                $reconcileRoundVerdict -ne [string]$computed.roundVerdict) {
                Add-P134Failure ('reconcile.json entry ' + $roundId + ' disagrees with round.json')
            }
        }
    }
    $summary = Get-P134Prop -Object $reconcile -Name 'summary' -Default $null
    if ($null -eq $summary) {
        Add-P134Failure 'reconcile.json summary is missing'
    } elseif (-not ($summary -is [System.Management.Automation.PSCustomObject])) {
        Add-P134Failure ('reconcile.json summary must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $summary))
    } else {
        if ([int](Read-P134JsonIntegerField -Object $summary -Name 'rounds' -Label 'reconcile.json summary') -ne $computedRounds.Count) { Add-P134Failure 'reconcile.json summary rounds disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'allowedSetOk' -Label 'reconcile.json summary') -ne $allowedSetOk) { Add-P134Failure 'reconcile.json summary allowedSetOk disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'decisionCellsMechanismOk' -Label 'reconcile.json summary') -ne $decisionMechanismOk) { Add-P134Failure 'reconcile.json summary decisionCellsMechanismOk disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'discriminationGateOk' -Label 'reconcile.json summary') -ne $gateOk) { Add-P134Failure 'reconcile.json summary discriminationGateOk disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $summary -Name 'corruption' -Label 'reconcile.json summary') -ne $corruptionCount) { Add-P134Failure 'reconcile.json summary corruption disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $summary -Name 'orphanCompletion' -Label 'reconcile.json summary') -ne $orphanCount) { Add-P134Failure 'reconcile.json summary orphanCompletion disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'prebuildReopenOk' -Label 'reconcile.json summary') -ne $prebuildOk) { Add-P134Failure 'reconcile.json summary prebuildReopenOk disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'slotBytesUnchanged' -Label 'reconcile.json summary') -ne $slotBytesOk) { Add-P134Failure 'reconcile.json summary slotBytesUnchanged disagrees' }
        if ((Read-P134JsonBoolField -Object $summary -Name 'journalChainOk' -Label 'reconcile.json summary') -ne $journalOk) { Add-P134Failure 'reconcile.json summary journalChainOk disagrees' }
    }
}

$verdictDoc = Read-P134JsonFile -Path (Join-Path $Root 'matrix\verdict.json') -Label 'matrix/verdict.json'
if ($null -eq $verdictDoc) {
    Add-P134Failure 'matrix/verdict.json is missing or null; verdict reconciliation cannot be skipped'
} else {
    $verdictRecorded = Read-P134JsonStringField -Object $verdictDoc -Name 'verdict' -Label 'matrix/verdict.json'
    if ($verdictRecorded -ne $verdict) {
        Add-P134Failure ('matrix/verdict.json verdict ' + $verdictRecorded + ' disagrees with recomputed verdict ' + $verdict)
    }
    if ([int](Read-P134JsonIntegerField -Object $verdictDoc -Name 'rounds' -Label 'matrix/verdict.json') -ne $computedRounds.Count) { Add-P134Failure 'matrix/verdict.json rounds disagrees' }
    if ([int](Read-P134JsonIntegerField -Object $verdictDoc -Name 'cells' -Label 'matrix/verdict.json') -ne $premiseCells) { Add-P134Failure 'matrix/verdict.json cells disagrees' }
    if ([int](Read-P134JsonIntegerField -Object $verdictDoc -Name 'roundsPerCell' -Label 'matrix/verdict.json') -ne $roundsPerCell) { Add-P134Failure 'matrix/verdict.json roundsPerCell disagrees' }
    if ((Read-P134JsonStringField -Object $verdictDoc -Name 'premise' -Label 'matrix/verdict.json') -ne $premiseText) { Add-P134Failure 'matrix/verdict.json premise disagrees with premise.json' }
    if ((Read-P134JsonBoolField -Object $verdictDoc -Name 'allowedSetOk' -Label 'matrix/verdict.json') -ne $allowedSetOk) { Add-P134Failure 'matrix/verdict.json allowedSetOk disagrees' }
    if ((Read-P134JsonBoolField -Object $verdictDoc -Name 'decisionCellsMechanismOk' -Label 'matrix/verdict.json') -ne $decisionMechanismOk) { Add-P134Failure 'matrix/verdict.json decisionCellsMechanismOk disagrees' }
    if ((Read-P134JsonBoolField -Object $verdictDoc -Name 'journalChainOk' -Label 'matrix/verdict.json') -ne $journalOk) { Add-P134Failure 'matrix/verdict.json journalChainOk disagrees' }
    if ([int](Read-P134JsonIntegerField -Object $verdictDoc -Name 'counterexamples' -Label 'matrix/verdict.json') -ne $counterexamples) { Add-P134Failure 'matrix/verdict.json counterexamples disagrees' }
    $gate = Get-P134Prop -Object $verdictDoc -Name 'discriminationGate' -Default $null
    if ($null -eq $gate) {
        Add-P134Failure 'matrix/verdict.json discriminationGate is missing'
    } elseif (-not ($gate -is [System.Management.Automation.PSCustomObject])) {
        Add-P134Failure ('matrix/verdict.json discriminationGate must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $gate))
    } else {
        if ((Read-P134JsonBoolField -Object $gate -Name 'ok' -Label 'matrix/verdict.json discriminationGate') -ne $gateOk) { Add-P134Failure 'matrix/verdict.json discriminationGate.ok disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $gate -Name 'negativeControlTotal' -Label 'matrix/verdict.json discriminationGate') -ne $negTotal) { Add-P134Failure 'matrix/verdict.json negativeControlTotal disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $gate -Name 'negativeControlLost' -Label 'matrix/verdict.json discriminationGate') -ne $negLost) { Add-P134Failure 'matrix/verdict.json negativeControlLost disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $gate -Name 'positiveControlTotal' -Label 'matrix/verdict.json discriminationGate') -ne $posTotal) { Add-P134Failure 'matrix/verdict.json positiveControlTotal disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $gate -Name 'positiveControlSurvived' -Label 'matrix/verdict.json discriminationGate') -ne $posSurvived) { Add-P134Failure 'matrix/verdict.json positiveControlSurvived disagrees' }
    }
    $invariantsDoc = Get-P134Prop -Object $verdictDoc -Name 'globalInvariants' -Default $null
    if ($null -eq $invariantsDoc) {
        Add-P134Failure 'matrix/verdict.json globalInvariants is missing'
    } elseif (-not ($invariantsDoc -is [System.Management.Automation.PSCustomObject])) {
        Add-P134Failure ('matrix/verdict.json globalInvariants must be a JSON object, got ' + (Get-P134JsonValueTypeName -Value $invariantsDoc))
    } else {
        if ([int](Read-P134JsonIntegerField -Object $invariantsDoc -Name 'corruption' -Label 'matrix/verdict.json globalInvariants') -ne $corruptionCount) { Add-P134Failure 'matrix/verdict.json corruption disagrees' }
        if ([int](Read-P134JsonIntegerField -Object $invariantsDoc -Name 'orphanCompletion' -Label 'matrix/verdict.json globalInvariants') -ne $orphanCount) { Add-P134Failure 'matrix/verdict.json orphanCompletion disagrees' }
        if ((Read-P134JsonBoolField -Object $invariantsDoc -Name 'prebuildReopenOk' -Label 'matrix/verdict.json globalInvariants') -ne $prebuildOk) { Add-P134Failure 'matrix/verdict.json prebuildReopenOk disagrees' }
        if ((Read-P134JsonBoolField -Object $invariantsDoc -Name 'slotBytesUnchanged' -Label 'matrix/verdict.json globalInvariants') -ne $slotBytesOk) { Add-P134Failure 'matrix/verdict.json slotBytesUnchanged disagrees' }
        if ((Read-P134JsonBoolField -Object $invariantsDoc -Name 'stateInspectConsistent' -Label 'matrix/verdict.json globalInvariants') -ne $stateConsistentOk) { Add-P134Failure 'matrix/verdict.json stateInspectConsistent disagrees' }
    }
}

foreach ($computed in $computedRounds) {
    Write-Output ('ROUND {0} class={1} stage={2} slot={3} replay={4} mechanism={5} allowed={6} verdict={7}' -f `
            [string]$computed.roundId, [string]$computed.class, [string]$computed.stage, [string]$computed.slotState,
            [string]$computed.replayState, [bool]$computed.mechanismEvidence, [bool]$computed.allowedSetOk, [string]$computed.roundVerdict)
}
Write-Output ('SUMMARY rounds={0} cells={1} roundsPerCell={2} allowedSetOk={3} decisionCellsMechanismOk={4} gateOk={5} negativeLost={6}/{7} positiveSurvived={8}/{9} corruption={10} orphanCompletion={11} prebuildReopenOk={12} slotBytesUnchanged={13} stateInspectConsistent={14} journalChainOk={15} counterexamples={16} verdict={17}' -f `
        $computedRounds.Count, $premiseCells, $roundsPerCell, $allowedSetOk, $decisionMechanismOk, $gateOk,
        $negLost, $negTotal, $posSurvived, $posTotal, $corruptionCount, $orphanCount, $prebuildOk, $slotBytesOk,
        $stateConsistentOk, $journalOk, $counterexamples, $verdict)
foreach ($failure in $script:P134FailureList) {
    Write-Output ('FAIL ' + $failure)
}
if ($script:P134FailureList.Count -eq 0 -and $verdict -eq 'proven') {
    Write-Output 'GET-P134-VERDICT: PASS'
    exit 0
}
Write-Output 'GET-P134-VERDICT: FAIL'
exit 1
