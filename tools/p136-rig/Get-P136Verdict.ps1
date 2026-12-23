# Get-P136Verdict.ps1 - independent verdict recomputer for the P136
# launch/terminal process-kill durability matrix.
#
# Input (all under -Root):
#   premise.json
#   rounds/<round-id>/round.json (+ marker.json)
#   journal.jsonl
#   matrix/{plan,cut,reconcile,verdict}.json
#   verifier/{invoke-matrix.stdout,stderr,exit}.txt
#
# The script recomputes every per-round decision from the round records on disk
# and the journal chain. matrix/verdict.json is never trusted as a source of
# truth; it is only cross-checked against the recomputed verdict at the end.
#
# Stop-1 ruling D (honest unresolved): the plain no-replace link path is NOT a
# persistence mechanism recognized by CONTRACTS.md, so mechanism evidence is
# missing for every round (mechanismEvidence=false) and the decision cells are
# not eligible. The expected final state of this slice is therefore:
#   verdict = unresolved, decisionCellsMechanismOk = false,
#   every other condition true, counterexamples = 0.
# Exit 0 ONLY when the recomputed verdict is unresolved, all additional
# conditions hold, and matrix/verdict.json agrees. Exit 1 otherwise.
#
# PowerShell 5.1 compatible. Encoding: UTF-8 with BOM + LF. All output English.

param(
    [string]$Root = ''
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

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
if ([string]::IsNullOrEmpty($Root)) {
    $Root = Join-Path $repoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\05-evidence-raw'
}
$Root = [System.IO.Path]::GetFullPath($Root)

$script:P136Stages = @('temp-written', 'temp-synced', 'temp-closed', 'record-linked', 'parent-synced')
$script:P136DecisionStages = @('record-linked', 'parent-synced')
$script:P136NegativeStage = 'temp-written'
$script:P136PositiveStage = 'record-linked'
$script:P136MechanismReason = 'plain-link-not-contract-recognized-persistence-mechanism'
$script:P136FailureList = New-Object System.Collections.Generic.List[string]

function Add-P136Failure {
    param([Parameter(Mandatory = $true)][string]$Text)
    $script:P136FailureList.Add($Text)
}

function Read-P136Utf8Text {
    param([Parameter(Mandatory = $true)][string]$Path)
    return [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
}

function Read-P136JsonFile {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$Label
    )
    if (-not (Test-Path -LiteralPath $Path)) {
        Add-P136Failure ($Label + ' missing: ' + $Path)
        return $null
    }
    try {
        $raw = Read-P136Utf8Text -Path $Path
        $parsed = ConvertFrom-P136Json -Text $raw
        if ($null -eq $parsed) {
            Add-P136Failure ($Label + ' content is null')
            return $null
        }
        return $parsed
    } catch {
        Add-P136Failure ($Label + ' is not valid JSON: ' + $_.Exception.Message)
        return $null
    }
}

function Get-P136Prop {
    param($Object, [Parameter(Mandatory = $true)][string]$Name, $Default = $null)
    if ($null -eq $Object) { return $Default }
    $property = $Object.PSObject.Properties[$Name]
    if ($null -eq $property) { return $Default }
    return $property.Value
}

function Get-P136JsonValueTypeName {
    param($Value)
    if ($null -eq $Value) { return 'null' }
    return $Value.GetType().Name
}

function Test-P136JsonInteger {
    param($Value)
    if ($null -eq $Value) { return $false }
    if ($Value -is [bool]) { return $false }
    return ($Value -is [int] -or $Value -is [long] -or $Value -is [int16] -or $Value -is [byte] -or $Value -is [sbyte] -or $Value -is [uint16] -or $Value -is [uint32] -or $Value -is [uint64])
}

function Get-P136StrictBool {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [bool]$Default = $false
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P136Failure ($Label + ' is missing boolean ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not ($value -is [bool])) {
        Add-P136Failure ($Label + ' ' + $Name + ' must be a JSON boolean, got ' + (Get-P136JsonValueTypeName -Value $value))
        return $Default
    }
    return [bool]$value
}

function Read-P136JsonIntegerField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [int64]$Default = 0,
        [int64]$Min = [int64][int]::MinValue,
        [int64]$Max = [int64][int]::MaxValue
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P136Failure ($Label + ' is missing integer ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not (Test-P136JsonInteger -Value $value)) {
        Add-P136Failure ($Label + ' ' + $Name + ' must be a JSON integer, got ' + (Get-P136JsonValueTypeName -Value $value))
        return $Default
    }
    $number = [decimal]$value
    if ($number -lt [decimal]$Min -or $number -gt [decimal]$Max) {
        Add-P136Failure ($Label + ' ' + $Name + ' is out of range: ' + [string]$value)
        return $Default
    }
    return [int64]$number
}

function Read-P136JsonStringField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [string]$Default = ''
    )
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P136Failure ($Label + ' is missing string ' + $Name)
        return $Default
    }
    $value = $property.Value
    if (-not ($value -is [string])) {
        Add-P136Failure ($Label + ' ' + $Name + ' must be a JSON string, got ' + (Get-P136JsonValueTypeName -Value $value))
        return $Default
    }
    return [string]$value
}

function Read-P136JsonBoolField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label,
        [bool]$Default = $false
    )
    return (Get-P136StrictBool -Object $Object -Name $Name -Label $Label -Default $Default)
}

function Read-P136JsonArrayField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $result = [ordered]@{ ok = $false; values = $null }
    $property = $null
    if ($null -ne $Object) { $property = $Object.PSObject.Properties[$Name] }
    if ($null -eq $property) {
        Add-P136Failure ($Label + ' is missing array ' + $Name)
        return $result
    }
    $value = $property.Value
    if ($null -eq $value) {
        Add-P136Failure ($Label + ' ' + $Name + ' must be a JSON array, got null')
        return $result
    }
    if (-not ($value -is [System.Array])) {
        Add-P136Failure ($Label + ' ' + $Name + ' must be a JSON array, got ' + (Get-P136JsonValueTypeName -Value $value))
        return $result
    }
    $result.ok = $true
    $result.values = @($value)
    return $result
}

function Read-P136JsonStringArrayField {
    param(
        $Object,
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][string]$Label
    )
    $result = [ordered]@{ ok = $false; values = $null }
    $arrayResult = Read-P136JsonArrayField -Object $Object -Name $Name -Label $Label
    if (-not $arrayResult.ok) { return $result }
    $values = New-Object System.Collections.Generic.List[string]
    foreach ($item in $arrayResult.values) {
        if (-not ($item -is [string])) {
            Add-P136Failure ($Label + ' ' + $Name + ' must contain only JSON strings, got ' + (Get-P136JsonValueTypeName -Value $item))
            return $result
        }
        $values.Add([string]$item)
    }
    $result.ok = $true
    $result.values = $values.ToArray()
    return $result
}

function Test-P136StrictAbsolutePath {
    param([AllowEmptyString()][string]$Path)
    if ([string]::IsNullOrWhiteSpace($Path)) { return $false }
    if ($Path -notmatch '^[A-Za-z]:[\\/]') { return $false }
    return $true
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
    $domainBytes = [System.Text.Encoding]::UTF8.GetBytes($Domain)
    $textBytes = [System.Text.Encoding]::UTF8.GetBytes($Text)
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
    if ($Value -is [char]) { return (ConvertTo-P136CanonicalString -Text ([string]$Value)) }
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

function Test-P136StageKnown {
    param([string]$Stage)
    return ([array]::IndexOf($script:P136Stages, $Stage) -ge 0)
}

function Get-P136ExpectedTrace {
    param([Parameter(Mandatory = $true)][string]$Stage)
    $index = [array]::IndexOf($script:P136Stages, $Stage)
    if ($index -lt 0) { return @() }
    return @($script:P136Stages[0..$index])
}

function Test-P136TraceMatch {
    param([Parameter(Mandatory = $true)][string]$Stage, $Trace)
    $expected = @(Get-P136ExpectedTrace -Stage $Stage)
    if ($expected.Count -eq 0) { return $false }
    $actual = @($Trace | ForEach-Object { [string]$_ })
    if ($actual.Count -ne $expected.Count) { return $false }
    for ($i = 0; $i -lt $expected.Count; $i++) {
        if ($actual[$i] -ne $expected[$i]) { return $false }
    }
    return $true
}

function Get-P136ExpectedState {
    param([Parameter(Mandatory = $true)][string]$Stage)
    if ($Stage -eq 'temp-written' -or $Stage -eq 'temp-synced' -or $Stage -eq 'temp-closed') { return 'absent' }
    return 'present-complete'
}

function Get-P136ExpectedTargetRecord {
    param([Parameter(Mandatory = $true)][string]$Class, [Parameter(Mandatory = $true)][string]$RequestId)
    if ($Class -eq 'T') { return ('terminals/terminal-intent.' + $RequestId + '.jsonl') }
    return ('launches/intent.' + $RequestId + '.jsonl')
}

function ConvertTo-P136UtcTime {
    param([AllowEmptyString()][string]$Text)
    if ([string]::IsNullOrWhiteSpace($Text)) { return $null }
    try {
        return [System.DateTimeOffset]::Parse($Text, [System.Globalization.CultureInfo]::InvariantCulture, [System.Globalization.DateTimeStyles]::RoundtripKind).ToUniversalTime()
    } catch {
        return $null
    }
}

function Read-P136FileIdentity {
    param($Object, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Object) {
        Add-P136Failure ($Label + ' identity is missing')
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
            Add-P136Failure ($Label + ' identity is missing ' + $name)
            $ok = $false
            continue
        }
        $value = $property.Value
        if (-not (Test-P136JsonInteger -Value $value)) {
            Add-P136Failure ($Label + ' identity ' + $name + ' must be a JSON integer, got ' + (Get-P136JsonValueTypeName -Value $value))
            $ok = $false
            continue
        }
        $number = [decimal]$value
        if ($number -lt 0 -or $number -gt $field.max) {
            Add-P136Failure ($Label + ' identity ' + $name + ' is out of range: ' + [string]$value)
            $ok = $false
            continue
        }
        $result[$name] = [int64]$number
    }
    if (-not $ok) { return $null }
    return $result
}

function Test-P136IdentityEqual {
    param($Left, $Right)
    if ($null -eq $Left -or $null -eq $Right) { return $false }
    return ([int64]$Left.volumeSerial -eq [int64]$Right.volumeSerial -and
        [int64]$Left.fileIndexHigh -eq [int64]$Right.fileIndexHigh -and
        [int64]$Left.fileIndexLow -eq [int64]$Right.fileIndexLow -and
        [int64]$Left.creationTime -eq [int64]$Right.creationTime)
}

function Read-P136SnapshotFileDigest {
    param($Object, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Object) { Add-P136Failure ($Label + ' is missing'); return $null }
    $existsProp = $Object.PSObject.Properties['exists']
    $sizeProp = $Object.PSObject.Properties['size']
    $shaProp = $Object.PSObject.Properties['sha256']
    if ($null -eq $existsProp -or $null -eq $sizeProp -or $null -eq $shaProp) {
        Add-P136Failure ($Label + ' is missing exists/size/sha256')
        return $null
    }
    if (-not ($existsProp.Value -is [bool])) {
        Add-P136Failure ($Label + ' exists must be a JSON boolean, got ' + (Get-P136JsonValueTypeName -Value $existsProp.Value))
        return $null
    }
    if (-not (Test-P136JsonInteger -Value $sizeProp.Value)) {
        Add-P136Failure ($Label + ' size must be a JSON integer, got ' + (Get-P136JsonValueTypeName -Value $sizeProp.Value))
        return $null
    }
    $sizeValue = [decimal]$sizeProp.Value
    if ($sizeValue -lt 0 -or $sizeValue -gt [decimal][int64]::MaxValue) {
        Add-P136Failure ($Label + ' size is out of range: ' + [string]$sizeProp.Value)
        return $null
    }
    if (-not ($shaProp.Value -is [string])) {
        Add-P136Failure ($Label + ' sha256 must be a JSON string')
        return $null
    }
    $identityProp = $Object.PSObject.Properties['identity']
    if ($null -eq $identityProp) {
        Add-P136Failure ($Label + ' is missing identity')
        return $null
    }
    $identity = Read-P136FileIdentity -Object $identityProp.Value -Label $Label
    if ($null -eq $identity) { return $null }
    return [ordered]@{
        exists   = [bool]$existsProp.Value
        size     = [int64]$sizeValue
        sha256   = [string]$shaProp.Value
        identity = $identity
    }
}

function Compare-P136FileDigest {
    param($Left, $Right, [Parameter(Mandatory = $true)][string]$Label, [switch]$IncludeIdentity)
    if ($null -eq $Left -or $null -eq $Right) {
        Add-P136Failure ($Label + ' cannot be reconciled: snapshot digest is missing or invalid')
        return $false
    }
    if ($Left.exists -ne $Right.exists -or [int64]$Left.size -ne [int64]$Right.size -or [string]$Left.sha256 -ne [string]$Right.sha256) {
        Add-P136Failure ($Label + ' disagrees on exists/size/sha256')
        return $false
    }
    if ($IncludeIdentity) {
        if ($Left.exists -or $Right.exists) {
            foreach ($identityCheck in @(
                    @{ side = 'before'; identity = $Left.identity },
                    @{ side = 'after'; identity = $Right.identity })) {
                $identity = $identityCheck.identity
                if ([int64]$identity.volumeSerial -eq 0 -or [int64]$identity.creationTime -eq 0 -or
                    ([int64]$identity.fileIndexHigh -eq 0 -and [int64]$identity.fileIndexLow -eq 0)) {
                    Add-P136Failure ($Label + ' ' + $identityCheck.side + ' identity is incomplete for an existing file')
                    return $false
                }
            }
        }
        if (-not (Test-P136IdentityEqual -Left $Left.identity -Right $Right.identity)) {
            Add-P136Failure ($Label + ' disagrees on identity')
            return $false
        }
    }
    return $true
}

function Read-P136SnapshotEntries {
    param($Object, [Parameter(Mandatory = $true)][string]$Name, [Parameter(Mandatory = $true)][string]$Label)
    $field = Read-P136JsonStringArrayField -Object $Object -Name $Name -Label $Label
    if (-not $field.ok) { return $null }
    return ,$field.values
}

function Compare-P136EntryList {
    param($Left, $Right, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Left -or $null -eq $Right) {
        Add-P136Failure ($Label + ' cannot be reconciled: entry list is missing or invalid')
        return $false
    }
    if (($Left -join '|') -ne ($Right -join '|')) {
        Add-P136Failure ($Label + ' disagrees')
        return $false
    }
    return $true
}

function Read-P136RoundSnapshot {
    param($Round, [Parameter(Mandatory = $true)][string]$Name, [Parameter(Mandatory = $true)][string]$Label)
    $property = $null
    if ($null -ne $Round) { $property = $Round.PSObject.Properties[$Name] }
    if ($null -eq $property -or $null -eq $property.Value) {
        Add-P136Failure ($Label + ' is missing')
        return $null
    }
    $value = $property.Value
    return [ordered]@{
        requestSlot       = Read-P136SnapshotFileDigest -Object (Get-P136Prop -Object $value -Name 'requestSlot' -Default $null) -Label ($Label + '.requestSlot')
        completionSlot    = Read-P136SnapshotFileDigest -Object (Get-P136Prop -Object $value -Name 'completionSlot' -Default $null) -Label ($Label + '.completionSlot')
        prebuildSet       = Read-P136SnapshotFileDigest -Object (Get-P136Prop -Object $value -Name 'prebuildSet' -Default $null) -Label ($Label + '.prebuildSet')
        targetRecord      = Read-P136SnapshotFileDigest -Object (Get-P136Prop -Object $value -Name 'targetRecord' -Default $null) -Label ($Label + '.targetRecord')
        requestEntries    = Read-P136SnapshotEntries -Object $value -Name 'requestEntries' -Label $Label
        completionEntries = Read-P136SnapshotEntries -Object $value -Name 'completionEntries' -Label $Label
        targetEntries     = Read-P136SnapshotEntries -Object $value -Name 'targetEntries' -Label $Label
        rootEntries       = Read-P136SnapshotEntries -Object $value -Name 'rootEntries' -Label $Label
    }
}

function Read-P136InventoryEntry {
    param($Entry, [Parameter(Mandatory = $true)][string]$Label)
    if ($null -eq $Entry -or -not ($Entry -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure ($Label + ' is missing or not an object')
        return $null
    }
    $reads = [int](Read-P136JsonIntegerField -Object $Entry -Name 'reads' -Label $Label)
    $converged = Read-P136JsonBoolField -Object $Entry -Name 'converged' -Label $Label
    $logField = Read-P136JsonArrayField -Object $Entry -Name 'readsLog' -Label $Label
    if (-not $logField.ok) {
        Add-P136Failure ($Label + ' readsLog is missing or invalid')
        return $null
    }
    $log = @($logField.values)
    if ($reads -lt 2 -or $reads -gt 4) {
        Add-P136Failure ($Label + ' reads must be 2..4, got ' + $reads)
        return $null
    }
    if ($log.Count -ne $reads) {
        Add-P136Failure ($Label + ' readsLog has ' + $log.Count + ' entries, want ' + $reads)
        return $null
    }
    if (-not $converged) {
        Add-P136Failure ($Label + ' did not converge into a stable pair')
        return $null
    }
    $digests = New-Object System.Collections.Generic.List[object]
    foreach ($readItem in $log) {
        $readDigest = Read-P136SnapshotFileDigest -Object $readItem -Label ($Label + ' readsLog entry')
        if ($null -eq $readDigest) { return $null }
        $digests.Add($readDigest)
    }
    $last = $digests[$digests.Count - 1]
    $previous = $digests[$digests.Count - 2]
    if (-not (Compare-P136FileDigest -Left $previous -Right $last -Label ($Label + ' stable pair') -IncludeIdentity)) {
        return $null
    }
    return $last
}

function Invoke-P136CodecProbe {
    param(
        [Parameter(Mandatory = $true)]$Items,
        [Parameter(Mandatory = $true)][string]$RepoRoot
    )
    $scratchDir = Join-Path $RepoRoot 'tmp\P136-S2-LAUNCH-TERMINAL-DURABILITY\selftest'
    [void](New-Item -ItemType Directory -Path $scratchDir -Force)
    $tempList = Join-Path $scratchDir ('codec-decode-' + [guid]::NewGuid().ToString('N') + '.json')
    try {
        $json = ConvertTo-P136CanonicalJson -Value $Items
        [System.IO.File]::WriteAllText($tempList, $json, (New-Object System.Text.UTF8Encoding($false)))
        $psi = New-Object System.Diagnostics.ProcessStartInfo
        $psi.FileName = 'go'
        # -v is required: without it the test framework swallows the probe's
        # stdout and the P136-CODEC markers never reach the verifier.
        $psi.Arguments = 'test -tags p136native,c6slot -count=1 -run ^TestP136RecordCodecProbe$ ./internal/adapters/ -v'
        $psi.WorkingDirectory = $RepoRoot
        $psi.UseShellExecute = $false
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
        $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8
        $psi.EnvironmentVariables['PROOFRAIL_P136_CODEC'] = 'decode'
        $psi.EnvironmentVariables['PROOFRAIL_P136_CODEC_INPUT'] = $tempList
        $process = [System.Diagnostics.Process]::Start($psi)
        $outTask = $process.StandardOutput.ReadToEndAsync()
        $errTask = $process.StandardError.ReadToEndAsync()
        $process.WaitForExit()
        $stdout = $outTask.Result
        $stderr = $errTask.Result
        if ($process.ExitCode -ne 0) {
            return [ordered]@{ ok = $false; error = ('codec probe exited ' + $process.ExitCode + ': ' + $stderr); results = @() }
        }
        $beginMarker = 'P136-CODEC-BEGIN'
        $endMarker = 'P136-CODEC-END'
        $begin = $stdout.IndexOf($beginMarker, [System.StringComparison]::Ordinal)
        $end = $stdout.IndexOf($endMarker, [System.StringComparison]::Ordinal)
        if ($begin -lt 0 -or $end -le $begin) {
            return [ordered]@{ ok = $false; error = 'codec probe produced no marked JSON output'; results = @() }
        }
        $jsonStart = $begin + $beginMarker.Length
        $jsonText = $stdout.Substring($jsonStart, $end - $jsonStart).Trim()
        try {
            $parsed = ConvertFrom-P136Json -Text $jsonText
        } catch {
            return [ordered]@{ ok = $false; error = ('codec probe JSON parse failed: ' + $_.Exception.Message); results = @() }
        }
        return [ordered]@{ ok = $true; error = ''; results = @($parsed) }
    } finally {
        Remove-Item -LiteralPath $tempList -Force -ErrorAction SilentlyContinue
    }
}

function Test-P136ProductionDecode {
    param(
        [Parameter(Mandatory = $true)]$Items,
        [Parameter(Mandatory = $true)][string]$RepoRoot
    )
    $probe = Invoke-P136CodecProbe -Items $Items -RepoRoot $RepoRoot
    if (-not $probe.ok) {
        Add-P136Failure ('production decode probe failed: ' + $probe.error)
        return
    }
    if ($probe.results.Count -ne $Items.Count) {
        Add-P136Failure ('production decode probe returned ' + $probe.results.Count + ' results, want ' + $Items.Count)
        return
    }
    for ($i = 0; $i -lt $Items.Count; $i++) {
        $item = $Items[$i]
        $result = $probe.results[$i]
        $label = 'production decode ' + $item.kind + ' for round ' + $item.roundId
        $recordHash = [string](Read-P136JsonStringField -Object $result -Name 'recordHash' -Label $label)
        $bindings = Get-P136Prop -Object $result -Name 'bindings' -Default $null
        $ok = Read-P136JsonBoolField -Object $result -Name 'ok' -Label $label
        if (-not $ok) {
            $decodeError = Read-P136JsonStringField -Object $result -Name 'error' -Label $label
            Add-P136Failure ($label + ' rejected by the production decoder: ' + $decodeError)
            continue
        }
        if ($recordHash -ne [string]$item.recordHash) {
            Add-P136Failure ($label + ' recordHash ' + $recordHash + ' disagrees with the recorded ' + [string]$item.recordHash)
        }
        if ($null -eq $bindings -or -not ($bindings -is [System.Management.Automation.PSCustomObject])) {
            Add-P136Failure ($label + ' bindings are missing')
            continue
        }
        if ((Read-P136JsonStringField -Object $bindings -Name 'requestId' -Label $label) -ne [string]$item.requestId) {
            Add-P136Failure ($label + ' requestId binding disagrees with the round binding')
        }
        if ((Read-P136JsonStringField -Object $bindings -Name 'runId' -Label $label) -ne [string]$item.runId) {
            Add-P136Failure ($label + ' runId binding disagrees with the round binding')
        }
        if ($item.kind -ne 'request-slot') {
            if ((Read-P136JsonStringField -Object $bindings -Name 'requestHash' -Label $label) -ne [string]$item.requestHash) {
                Add-P136Failure ($label + ' requestHash binding disagrees with the persisted request recordHash')
            }
        }
    }
}

function Read-P136FileDigest {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        return [ordered]@{ exists = $false; size = [int64]0; sha256 = '' }
    }
    $item = Get-Item -LiteralPath $Path -Force
    if ($item.PSIsContainer) {
        return [ordered]@{ exists = $false; size = [int64]0; sha256 = '' }
    }
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    return [ordered]@{ exists = $true; size = [int64]$bytes.Length; sha256 = (Get-P136Sha256Hex -Bytes $bytes) }
}

function Get-P136DirEntryNamesSorted {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return @() }
    $names = [string[]]@(Get-ChildItem -LiteralPath $Path -Force | ForEach-Object { [string]$_.Name })
    [Array]::Sort($names, [System.StringComparer]::Ordinal)
    return $names
}

function Read-P136SlotDiskState {
    param([Parameter(Mandatory = $true)][string]$Path)
    $result = [ordered]@{ exists = $false; state = 'absent'; payloadLen = 0; payloadDigest = ''; canonical = $false; detail = ''; payload = $null }
    if (-not (Test-Path -LiteralPath $Path)) { return $result }
    $result.exists = $true
    $bytes = [System.IO.File]::ReadAllBytes($Path)
    if ($bytes.Length -lt 16) {
        $result.state = 'corrupt'
        $result.detail = 'slot is shorter than its 16-byte header'
        return $result
    }
    $magic = [byte[]](0x50, 0x52, 0x53, 0x4C, 0x4F, 0x54, 0x31, 0x00)
    for ($i = 0; $i -lt 8; $i++) {
        if ($bytes[$i] -ne $magic[$i]) {
            $result.state = 'corrupt'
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
        $result.state = 'corrupt'
        $result.detail = 'slot payload length exceeds the bound'
        return $result
    }
    $length = [int]$payloadLen
    $result.payloadLen = $length
    if ($bytes.Length -ne (16 + $length)) {
        $result.state = 'corrupt'
        $result.detail = 'slot length does not match its committed payload length'
        return $result
    }
    $payload = New-Object byte[] $length
    [Array]::Copy($bytes, 16, $payload, 0, $length)
    $result.payloadDigest = Get-P136Sha256Hex -Bytes $payload
    $result.canonical = Test-P136PayloadIsCanonicalJsonl -Bytes $payload
    $result.payload = $payload
    $result.state = 'present-complete'
    return $result
}

function Test-P136PayloadIsCanonicalJsonl {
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
        $parsedBody = ConvertFrom-P136Json -Text $body
    } catch {
        return $false
    }
    if ($null -eq $parsedBody) { return $false }
    if (-not ($parsedBody -is [System.Management.Automation.PSCustomObject])) { return $false }
    return $true
}

function Read-P136RecordPayload {
    param(
        [Parameter(Mandatory = $true)][byte[]]$Bytes,
        [Parameter(Mandatory = $true)][string]$Kind
    )
    $result = [ordered]@{ ok = $false; error = ''; recordHash = ''; body = $null; payloadDigest = '' }
    $result.payloadDigest = Get-P136Sha256Hex -Bytes $Bytes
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
        $parsed = ConvertFrom-P136Json -Text $line
    } catch {
        $result.error = ('payload is not valid JSON: ' + $_.Exception.Message)
        return $result
    }
    if ($null -eq $parsed -or -not ($parsed -is [System.Management.Automation.PSCustomObject])) {
        $result.error = 'payload is not a JSON object'
        return $result
    }
    $bodyProperty = $parsed.PSObject.Properties[$Kind]
    if ($null -eq $bodyProperty -or $null -eq $bodyProperty.Value) {
        $result.error = ('payload is missing the ' + $Kind + ' body')
        return $result
    }
    $bodyObject = $bodyProperty.Value
    $canonicalBody = ConvertTo-P136CanonicalJson -Value $bodyObject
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
    elseif ($Kind -eq 'receipt') { $domain = "proofrail:agent-runner-launch-receipt:1`n" }
    elseif ($Kind -eq 'intent') { $domain = "proofrail:agent-runner-terminal-intent:1`n" }
    else { $result.error = 'unknown record payload kind'; return $result }
    $expectedHash = 'sha256:' + (Get-P136DomainHashHex -Domain $domain -Text $canonicalBody)
    if ($expectedHash -ne $recordHash) { $result.error = 'payload recordHash does not recompute from its canonical body'; return $result }
    $recordHashField = ConvertTo-P136CanonicalString -Text $recordHash
    $schemaField = ConvertTo-P136CanonicalString -Text $schemaVersion
    if ($Kind -eq 'request') {
        $reconstructed = '{"recordHash":' + $recordHashField + ',"request":' + $canonicalBody + ',"schemaVersion":' + $schemaField + '}'
    } else {
        $reconstructed = '{"' + $Kind + '":' + $canonicalBody + ',"recordHash":' + $recordHashField + ',"schemaVersion":' + $schemaField + '}'
    }
    if ($reconstructed -ne $line) { $result.error = 'payload is not canonical JSONL'; return $result }
    $result.ok = $true
    $result.recordHash = $recordHash
    $result.body = $bodyObject
    return $result
}

function Test-P136PrebuildSet {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [Parameter(Mandatory = $true)][string]$ExpectedRequestID,
        [Parameter(Mandatory = $true)][string]$ExpectedRunID,
        [Parameter(Mandatory = $true)][string]$RoundID
    )
    $result = [ordered]@{ ok = $false; error = '' }
    if (-not (Test-Path -LiteralPath $Path)) {
        $result.error = 'prebuild-set.jsonl is missing from the round root'
        return $result
    }
    $bytes = [System.IO.File]::ReadAllBytes($Path)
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
        $parsed = ConvertFrom-P136Json -Text $line
    } catch {
        $result.error = ('prebuild-set.jsonl is not valid JSON: ' + $_.Exception.Message)
        return $result
    }
    if ($null -eq $parsed -or -not ($parsed -is [System.Management.Automation.PSCustomObject])) {
        $result.error = 'prebuild-set.jsonl is not a JSON object'
        return $result
    }
    foreach ($stringField in @('kind', 'schemaVersion', 'runId', 'createdAt', 'recordHash')) {
        $stringProp = $parsed.PSObject.Properties[$stringField]
        if ($null -eq $stringProp -or -not ($stringProp.Value -is [string])) {
            $result.error = ('prebuild-set.jsonl ' + $stringField + ' must be a JSON string')
            return $result
        }
    }
    $countProp = $parsed.PSObject.Properties['count']
    if ($null -eq $countProp -or -not (Test-P136JsonInteger -Value $countProp.Value)) {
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
    $canonicalBody = ConvertTo-P136CanonicalJson -Value $body
    $expectedHash = 'sha256:' + (Get-P136DomainHashHex -Domain "proofrail:agent-runner-replay-prebuild-set:1`n" -Text $canonicalBody)
    if ($expectedHash -ne $recordHash) { $result.error = 'prebuild-set.jsonl recordHash does not recompute from its canonical body'; return $result }
    $reconstructed = '{"count":' + (ConvertTo-P136CanonicalJson -Value $count) +
        ',"createdAt":' + (ConvertTo-P136CanonicalString -Text $createdAt) +
        ',"kind":' + (ConvertTo-P136CanonicalString -Text $kind) +
        ',"recordHash":' + (ConvertTo-P136CanonicalString -Text $recordHash) +
        ',"requestIds":' + (ConvertTo-P136CanonicalJson -Value $requestIds) +
        ',"runId":' + (ConvertTo-P136CanonicalString -Text $runId) +
        ',"schemaVersion":' + (ConvertTo-P136CanonicalString -Text $schemaVersion) + '}'
    if ($reconstructed -ne $line) { $result.error = 'prebuild-set.jsonl is not canonical JSONL'; return $result }
    $result.ok = $true
    return $result
}

function Read-P136JournalChain {
    param([Parameter(Mandatory = $true)][string]$Path)
    $result = [ordered]@{ ok = $false; error = ''; records = @() }
    if (-not (Test-Path -LiteralPath $Path)) {
        $result.error = 'journal.jsonl missing'
        return $result
    }
    $text = Read-P136Utf8Text -Path $Path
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
        $computed = Get-P136LineHash -HashedText $hashedText -PrevHash $prev
        if ($computed -ne $stored) {
            $result.error = ('journal line ' + $lineNumber + ' recordHash mismatch')
            return $result
        }
        try {
            $parsed = ConvertFrom-P136Json -Text $line
        } catch {
            $result.error = ('journal line ' + $lineNumber + ' is not valid JSON: ' + $_.Exception.Message)
            return $result
        }
        if ($null -eq $parsed -or -not ($parsed -is [System.Management.Automation.PSCustomObject])) {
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

function Test-P136TargetEntryName {
    param([Parameter(Mandatory = $true)][string]$Class, [Parameter(Mandatory = $true)][string]$RequestId, [Parameter(Mandatory = $true)][string]$Name)
    $target = 'intent.' + $RequestId + '.jsonl'
    if ($Class -eq 'T') { $target = 'terminal-intent.' + $RequestId + '.jsonl' }
    if ($Name -eq $target) { return $true }
    return ($Name.StartsWith('.' + $target + '.') -and $Name.EndsWith('.tmp'))
}

Write-Output ('P136 verdict recomputation root=' + $Root)

# --- premise ----------------------------------------------------------------
$premise = Read-P136JsonFile -Path (Join-Path $Root 'premise.json') -Label 'premise.json'
$roundsPerCell = 0
$premiseCells = 0
$premiseRounds = 0
$premiseText = ''
$premiseMechanismNote = ''
if ($null -eq $premise) {
    Add-P136Failure 'premise.json is missing or null; premise reconciliation cannot be skipped'
} else {
    if ((Read-P136JsonStringField -Object $premise -Name 'schema' -Label 'premise') -ne 'p136-premise') {
        Add-P136Failure 'premise.json schema is not p136-premise'
    }
    $roundsPerCell = [int](Read-P136JsonIntegerField -Object $premise -Name 'roundsPerCell' -Label 'premise')
    $premiseCells = [int](Read-P136JsonIntegerField -Object $premise -Name 'cells' -Label 'premise')
    $premiseRounds = [int](Read-P136JsonIntegerField -Object $premise -Name 'rounds' -Label 'premise')
    $premiseText = Read-P136JsonStringField -Object $premise -Name 'premiseText' -Label 'premise'
    $premiseMechanismNote = Read-P136JsonStringField -Object $premise -Name 'mechanismNote' -Label 'premise'
    $premiseMechanism = Read-P136JsonStringField -Object $premise -Name 'mechanism' -Label 'premise'
    $injectionMethod = Read-P136JsonStringField -Object $premise -Name 'injectionMethod' -Label 'premise'
    $singleHost = Read-P136JsonBoolField -Object $premise -Name 'singleHost' -Label 'premise'
    $probes = [int](Read-P136JsonIntegerField -Object $premise -Name 'probes' -Label 'premise' -Default -1)
    $payloadBytes = [int](Read-P136JsonIntegerField -Object $premise -Name 'payloadBytes' -Label 'premise')
    $requestPayloadBytes = [int](Read-P136JsonIntegerField -Object $premise -Name 'requestPayloadBytes' -Label 'premise' -Default -1)
    $launchReceiptPayloadBytes = [int](Read-P136JsonIntegerField -Object $premise -Name 'launchReceiptPayloadBytes' -Label 'premise' -Default -1)
    $terminalIntentPayloadBytes = [int](Read-P136JsonIntegerField -Object $premise -Name 'terminalIntentPayloadBytes' -Label 'premise' -Default -1)
    $boundary = Read-P136JsonStringField -Object $premise -Name 'boundary' -Label 'premise'
    $premiseId = Read-P136JsonStringField -Object $premise -Name 'premiseId' -Label 'premise'
    $premiseOS = Read-P136JsonStringField -Object $premise -Name 'os' -Label 'premise'
    $premiseGOOS = Read-P136JsonStringField -Object $premise -Name 'goos' -Label 'premise'
    $buildTagsField = Read-P136JsonStringArrayField -Object $premise -Name 'buildTags' -Label 'premise'
    $buildTags = @()
    if ($buildTagsField.ok) { $buildTags = $buildTagsField.values }
    $recordClass = Read-P136JsonStringField -Object $premise -Name 'recordClass' -Label 'premise'
    $premiseVolumeRoot = Read-P136JsonStringField -Object $premise -Name 'volumeRoot' -Label 'premise'
    $premiseDriveType = Read-P136JsonStringField -Object $premise -Name 'driveType' -Label 'premise'
    $premiseFileSystem = Read-P136JsonStringField -Object $premise -Name 'fileSystem' -Label 'premise'
    $uncoveredField = Read-P136JsonStringArrayField -Object $premise -Name 'uncoveredRecordKinds' -Label 'premise'
    if ($premiseId -ne 'P136-LT-WINDOWS-PROCESS-KILL') { Add-P136Failure ('premise premiseId must be P136-LT-WINDOWS-PROCESS-KILL, got ' + $premiseId) }
    if ($premiseOS -ne 'windows') { Add-P136Failure ('premise os must be windows, got ' + $premiseOS) }
    if ($premiseGOOS -ne 'windows') { Add-P136Failure ('premise goos must be windows, got ' + $premiseGOOS) }
    if (-not (Test-P136StrictAbsolutePath -Path $premiseVolumeRoot)) {
        Add-P136Failure ('premise volumeRoot reading is missing or not rooted: ' + $premiseVolumeRoot)
    } elseif ($premiseVolumeRoot -notmatch '^[A-Za-z]:\\$') {
        Add-P136Failure ('premise volumeRoot must be a canonical Windows drive root X:\: ' + $premiseVolumeRoot)
    } else {
        $premiseVolumeRoot = $premiseVolumeRoot.ToUpperInvariant()
        try {
            $premiseDrive = New-Object System.IO.DriveInfo($premiseVolumeRoot)
            if ($premiseDrive.DriveType -ne [System.IO.DriveType]::Fixed) {
                Add-P136Failure ('premise volumeRoot must be a local fixed drive root, got ' + [string]$premiseDrive.DriveType + ': ' + $premiseVolumeRoot)
            }
        } catch {
            Add-P136Failure ('premise volumeRoot is not an accessible local fixed drive root: ' + $premiseVolumeRoot)
        }
    }
    if ($premiseDriveType -ne 'fixed') { Add-P136Failure ('premise driveType must be fixed, got ' + $premiseDriveType) }
    if ($premiseFileSystem -ne 'NTFS') { Add-P136Failure ('premise fileSystem must be NTFS, got ' + $premiseFileSystem) }
    if (-not ($buildTags -contains 'c6slot')) { Add-P136Failure 'premise buildTags must contain c6slot' }
    if (-not ($buildTags -contains 'p136native')) { Add-P136Failure 'premise buildTags must contain p136native' }
    if ($recordClass -ne 'launch-terminal') { Add-P136Failure ('premise recordClass must be launch-terminal, got ' + $recordClass) }
    if ($roundsPerCell -lt 5) { Add-P136Failure ('premise roundsPerCell must be >= 5, got ' + $roundsPerCell) }
    if ($premiseCells -ne 10) { Add-P136Failure ('premise cells must be 10, got ' + $premiseCells) }
    if ($premiseRounds -ne ($premiseCells * $roundsPerCell)) { Add-P136Failure 'premise rounds must equal cells * roundsPerCell' }
    if ($injectionMethod -notmatch 'process-kill') { Add-P136Failure ('premise injectionMethod must be process-kill, got ' + $injectionMethod) }
    if (-not $singleHost) { Add-P136Failure 'premise singleHost must be true' }
    if ($probes -ne 0) { Add-P136Failure ('premise probes must be 0, got ' + $probes) }
    if ($payloadBytes -le 0) { Add-P136Failure 'premise payloadBytes must be positive' }
    if ($requestPayloadBytes -le 0) { Add-P136Failure 'premise requestPayloadBytes must be positive' }
    if ($launchReceiptPayloadBytes -le 0) { Add-P136Failure 'premise launchReceiptPayloadBytes must be positive' }
    if ($terminalIntentPayloadBytes -le 0) { Add-P136Failure 'premise terminalIntentPayloadBytes must be positive' }
    if ($payloadBytes -ne $requestPayloadBytes -and $payloadBytes -ne $launchReceiptPayloadBytes -and $payloadBytes -ne $terminalIntentPayloadBytes) {
        Add-P136Failure ('premise payloadBytes ' + $payloadBytes + ' must equal one measured record class size')
    }
    if ($payloadBytes -lt $requestPayloadBytes -or $payloadBytes -lt $launchReceiptPayloadBytes -or $payloadBytes -lt $terminalIntentPayloadBytes) {
        Add-P136Failure 'premise payloadBytes must be the maximum of the measured per-class sizes'
    }
    if ($premiseText -notmatch ('request R = ' + $requestPayloadBytes + ' B')) {
        Add-P136Failure ('premise premiseText must state the measured request size request R = ' + $requestPayloadBytes + ' B')
    }
    if ($premiseText -notmatch ('launch-intent L = ' + $launchReceiptPayloadBytes + ' B')) {
        Add-P136Failure ('premise premiseText must state the measured launch size launch-intent L = ' + $launchReceiptPayloadBytes + ' B')
    }
    if ($premiseText -notmatch ('terminal-intent T = ' + $terminalIntentPayloadBytes + ' B')) {
        Add-P136Failure ('premise premiseText must state the measured terminal size terminal-intent T = ' + $terminalIntentPayloadBytes + ' B')
    }
    if ($premiseText -match 'record-level ~1 KiB') {
        Add-P136Failure 'premise premiseText must not use the record-level ~1 KiB approximation'
    }
    if ([string]::IsNullOrWhiteSpace($premiseText)) { Add-P136Failure 'premise premiseText must be non-empty' }
    if ([string]::IsNullOrWhiteSpace($boundary)) { Add-P136Failure 'premise boundary must be non-empty' }
    if ([string]::IsNullOrWhiteSpace($premiseMechanism)) { Add-P136Failure 'premise mechanism must be non-empty' }
    if ([string]::IsNullOrWhiteSpace($premiseMechanismNote)) { Add-P136Failure 'premise mechanismNote must be non-empty' }
    if (-not $uncoveredField.ok) {
        Add-P136Failure 'premise uncoveredRecordKinds is missing or invalid'
    } else {
        foreach ($uncovered in @('launch-identity', 'terminal-closure')) {
            if (-not ($uncoveredField.values -contains $uncovered)) {
                Add-P136Failure ('premise uncoveredRecordKinds must include ' + $uncovered)
            }
        }
    }
}

# --- verifier raw outputs ----------------------------------------------------
$verifierDir = Join-Path $Root 'verifier'
$declaredVerifierFiles = @('invoke-matrix.stdout.txt', 'invoke-matrix.stderr.txt', 'invoke-matrix.exit.txt')
if (-not (Test-Path -LiteralPath $verifierDir -PathType Container)) {
    Add-P136Failure 'verifier directory missing; verifier raw outputs are required evidence'
} else {
    foreach ($verifierFile in $declaredVerifierFiles) {
        $verifierFilePath = Join-Path $verifierDir $verifierFile
        if (-not (Test-Path -LiteralPath $verifierFilePath -PathType Leaf)) {
            Add-P136Failure ('verifier raw output missing: ' + $verifierFile)
        }
    }
    $verifierStdoutPath = Join-Path $verifierDir 'invoke-matrix.stdout.txt'
    $verifierExitPath = Join-Path $verifierDir 'invoke-matrix.exit.txt'
    if (Test-Path -LiteralPath $verifierStdoutPath -PathType Leaf) {
        try {
            $verifierStdoutText = [System.IO.File]::ReadAllText($verifierStdoutPath, [System.Text.Encoding]::UTF8)
            if ([string]::IsNullOrWhiteSpace($verifierStdoutText)) {
                Add-P136Failure 'verifier raw output invoke-matrix.stdout.txt is empty'
            } else {
                if ($verifierStdoutText -notmatch '--- PASS: TestP136NativeDurabilityMatrix') {
                    Add-P136Failure 'verifier raw output invoke-matrix.stdout.txt must carry the matrix --- PASS line'
                }
                if ($verifierStdoutText -notmatch '(?m)^ok\s+github\.com/larsonzh/prfrail/internal/adapters\b') {
                    Add-P136Failure 'verifier raw output invoke-matrix.stdout.txt must carry the package ok line'
                }
            }
        } catch {
            Add-P136Failure ('verifier raw output invoke-matrix.stdout.txt could not be read: ' + $_.Exception.Message)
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
                Add-P136Failure 'verifier raw output invoke-matrix.exit.txt must start with exitCode=0 rounds=<n> out=<dir>'
            } else {
                $exitRounds = [int64]0
                if (-not [int64]::TryParse($verifierExitMatch.Groups[1].Value, [ref]$exitRounds)) {
                    Add-P136Failure 'verifier raw output invoke-matrix.exit.txt rounds is not a valid integer'
                } elseif ($roundsPerCell -gt 0 -and $exitRounds -ne [int64]$roundsPerCell) {
                    Add-P136Failure ('verifier raw output invoke-matrix.exit.txt rounds ' + $verifierExitMatch.Groups[1].Value + ' disagrees with premise roundsPerCell ' + $roundsPerCell)
                }
            }
        } catch {
            Add-P136Failure ('verifier raw output invoke-matrix.exit.txt could not be read: ' + $_.Exception.Message)
        }
    }
}

# --- rounds ------------------------------------------------------------------
$roundsDir = Join-Path $Root 'rounds'
$roundDirs = @()
if (Test-Path -LiteralPath $roundsDir) {
    $roundDirs = @(Get-ChildItem -LiteralPath $roundsDir -Directory | Sort-Object Name)
} else {
    Add-P136Failure 'rounds directory missing'
}

$computedRounds = New-Object System.Collections.Generic.List[object]
$computedById = @{}
$codecItems = New-Object System.Collections.Generic.List[object]
$codecIndex = 0
foreach ($roundDir in $roundDirs) {
    $roundFileLabel = 'round ' + $roundDir.Name + '/round.json'
    $round = Read-P136JsonFile -Path (Join-Path $roundDir.FullName 'round.json') -Label $roundFileLabel
    if ($null -eq $round) {
        Add-P136Failure ('round directory ' + $roundDir.Name + ' round.json is missing or null; round reconciliation cannot be skipped')
        continue
    }
    $roundId = Read-P136JsonStringField -Object $round -Name 'roundId' -Label $roundFileLabel
    $roundLabel = 'round ' + $roundId
    if ((Read-P136JsonStringField -Object $round -Name 'schema' -Label $roundLabel) -ne 'p136-round') { Add-P136Failure ('round ' + $roundId + ' schema is not p136-round') }
    $class = Read-P136JsonStringField -Object $round -Name 'class' -Label $roundLabel
    $stage = Read-P136JsonStringField -Object $round -Name 'stage' -Label $roundLabel
    $roundNumber = [int](Read-P136JsonIntegerField -Object $round -Name 'round' -Label $roundLabel)
    $runId = Read-P136JsonStringField -Object $round -Name 'runId' -Label $roundLabel
    $requestId = Read-P136JsonStringField -Object $round -Name 'requestId' -Label $roundLabel
    $roundCompletionId = Read-P136JsonStringField -Object $round -Name 'completionId' -Label $roundLabel
    $roundRootField = Read-P136JsonStringField -Object $round -Name 'root' -Label $roundLabel
    $roundSessionBlock = Read-P136JsonBoolField -Object $round -Name 'sessionBlock' -Label $roundLabel
    $recordedTargetRecord = Read-P136JsonStringField -Object $round -Name 'targetRecord' -Label $roundLabel
    $stageHitAt = Read-P136JsonStringField -Object $round -Name 'stageHitAt' -Label $roundLabel
    $cutAt = Read-P136JsonStringField -Object $round -Name 'cutAt' -Label $roundLabel
    $exitConfirmedAt = Read-P136JsonStringField -Object $round -Name 'exitConfirmedAt' -Label $roundLabel
    $roundCompletedAt = Read-P136JsonStringField -Object $round -Name 'roundCompletedAt' -Label $roundLabel
    $exitConfirmed = Read-P136JsonBoolField -Object $round -Name 'exitConfirmed' -Label $roundLabel
    $roundChildPid = [int](Read-P136JsonIntegerField -Object $round -Name 'childPid' -Label $roundLabel)
    $markerFile = Read-P136JsonStringField -Object $round -Name 'markerFile' -Label $roundLabel
    $markerDigest = Read-P136JsonStringField -Object $round -Name 'markerDigest' -Label $roundLabel
    $stageHit = Read-P136JsonBoolField -Object $round -Name 'stageHit' -Label $roundLabel
    $stageTraceField = Read-P136JsonStringArrayField -Object $round -Name 'stageTrace' -Label $roundLabel
    $stageTrace = @()
    if ($stageTraceField.ok) { $stageTrace = $stageTraceField.values }
    $stageTraceOk = Read-P136JsonBoolField -Object $round -Name 'stageTraceOk' -Label $roundLabel
    $recordedMechanism = Read-P136JsonBoolField -Object $round -Name 'mechanismEvidence' -Label $roundLabel
    $recordedMechanismRequired = Read-P136JsonBoolField -Object $round -Name 'mechanismRequired' -Label $roundLabel
    $mechanismReason = Read-P136JsonStringField -Object $round -Name 'mechanismReason' -Label $roundLabel
    $recordState = Read-P136JsonStringField -Object $round -Name 'recordState' -Label $roundLabel
    $reopenState = Read-P136JsonStringField -Object $round -Name 'reopenState' -Label $roundLabel
    $expectedRecordState = Read-P136JsonStringField -Object $round -Name 'expectedRecordState' -Label $roundLabel
    $recordedAllowed = Read-P136JsonBoolField -Object $round -Name 'allowedSetOk' -Label $roundLabel
    $recordedConsistent = Read-P136JsonBoolField -Object $round -Name 'stateInspectConsistent' -Label $roundLabel
    $recordedCorruption = Read-P136JsonBoolField -Object $round -Name 'corruption' -Label $roundLabel
    $recordedPartial = Read-P136JsonBoolField -Object $round -Name 'partialReadable' -Label $roundLabel
    $payloadBytesLen = [int](Read-P136JsonIntegerField -Object $round -Name 'payloadBytes' -Label $roundLabel)
    $payloadDigest = Read-P136JsonStringField -Object $round -Name 'payloadDigest' -Label $roundLabel
    $observedPayloadDigest = Read-P136JsonStringField -Object $round -Name 'observedPayloadDigest' -Label $roundLabel
    $recordedPayloadMatched = Read-P136JsonBoolField -Object $round -Name 'payloadMatched' -Label $roundLabel
    $requestPayloadBytesLen = [int](Read-P136JsonIntegerField -Object $round -Name 'requestPayloadBytes' -Label $roundLabel)
    $requestPayloadDigest = Read-P136JsonStringField -Object $round -Name 'requestPayloadDigest' -Label $roundLabel
    $requestRecordHash = Read-P136JsonStringField -Object $round -Name 'requestRecordHash' -Label $roundLabel
    $targetRecordHash = Read-P136JsonStringField -Object $round -Name 'targetRecordHash' -Label $roundLabel
    $requestSlotState = Read-P136JsonStringField -Object $round -Name 'requestSlotState' -Label $roundLabel
    $completionSlotState = Read-P136JsonStringField -Object $round -Name 'completionSlotState' -Label $roundLabel
    $reopenPublication = Read-P136JsonStringField -Object $round -Name 'reopenPublicationDurability' -Label $roundLabel
    $reopenLaunch = Read-P136JsonStringField -Object $round -Name 'reopenLaunchDurability' -Label $roundLabel
    $reopenTerminal = Read-P136JsonStringField -Object $round -Name 'reopenTerminalDurability' -Label $roundLabel
    $recordedVerdict = Read-P136JsonStringField -Object $round -Name 'roundVerdict' -Label $roundLabel
    $errorText = Read-P136JsonStringField -Object $round -Name 'error' -Label $roundLabel
    $invariants = Get-P136Prop -Object $round -Name 'invariants' -Default $null

    if ($roundId -eq '') { Add-P136Failure ('round directory ' + $roundDir.Name + ' has an empty roundId') }
    if ($roundId -ne $roundDir.Name) { Add-P136Failure ('round directory ' + $roundDir.Name + ' does not match roundId ' + $roundId) }
    if ($class -ne 'L' -and $class -ne 'T') { Add-P136Failure ('round ' + $roundId + ' has illegal class ' + $class) }
    if (-not (Test-P136StageKnown -Stage $stage)) { Add-P136Failure ('round ' + $roundId + ' has illegal stage ' + $stage) }
    if ($roundNumber -lt 1) { Add-P136Failure ('round ' + $roundId + ' has illegal round number ' + $roundNumber) }
    if ([string]::IsNullOrWhiteSpace($runId)) { Add-P136Failure ('round ' + $roundId + ' runId is missing') }
    if ([string]::IsNullOrWhiteSpace($requestId)) { Add-P136Failure ('round ' + $roundId + ' requestId is missing') }
    if ([string]::IsNullOrWhiteSpace($roundCompletionId)) { Add-P136Failure ('round ' + $roundId + ' completionId is missing') }
    if ($roundRootField -ne ('rounds/' + $roundId + '/root')) { Add-P136Failure ('round ' + $roundId + ' root ' + $roundRootField + ' disagrees with the round binding') }
    if ($roundSessionBlock) { Add-P136Failure ('round ' + $roundId + ' carries a session block; a blocked session must not produce an accepted matrix') }
    if (-not [string]::IsNullOrWhiteSpace($verifierStdoutText)) {
        # Field-level reconciliation (07-r2 F-3): the raw P136 round line in
        # invoke-matrix.stdout.txt must carry the same class / stage /
        # record / reopen / mechanism / verdict as round.json. A single
        # disagreeing field rejects the archive. The line may carry a go test
        # file:line prefix or the fixture prefix, so only the trailing fields
        # are anchored.
        $roundLineMatches = [regex]::Matches($verifierStdoutText, ('(?m)P136 round\s+' + [regex]::Escape($roundId) + '\b[^\r\n]*$'))
        if ($roundLineMatches.Count -eq 0) {
            Add-P136Failure ('round ' + $roundId + ' has no P136 round line in invoke-matrix.stdout.txt; raw readings are not bound to this round')
        } elseif ($roundLineMatches.Count -gt 1) {
            Add-P136Failure ('round ' + $roundId + ' has ' + $roundLineMatches.Count + ' P136 round lines in invoke-matrix.stdout.txt; exactly one line per round is required')
        } else {
            $roundLineMatch = $roundLineMatches[0]
            $stdoutFields = [ordered]@{}
            $stdoutFieldsOk = $true
            foreach ($fieldName in @('class', 'stage', 'record', 'reopen', 'mechanism', 'verdict')) {
                $fieldMatch = [regex]::Match($roundLineMatch.Value, ('(?<!\S)' + $fieldName + '=(\S+)'))
                if (-not $fieldMatch.Success) {
                    Add-P136Failure ('round ' + $roundId + ' stdout round line is missing the ' + $fieldName + ' field')
                    $stdoutFieldsOk = $false
                } else {
                    $stdoutFields[$fieldName] = $fieldMatch.Groups[1].Value
                }
            }
            if ($stdoutFieldsOk) {
                $expectedMechanism = 'false'
                if ([bool]$recordedMechanism) { $expectedMechanism = 'true' }
                $expectedFields = [ordered]@{
                    class     = [string]$class
                    stage     = [string]$stage
                    record    = [string]$recordState
                    reopen    = [string]$reopenState
                    mechanism = $expectedMechanism
                    verdict   = [string]$recordedVerdict
                }
                foreach ($fieldName in @('class', 'stage', 'record', 'reopen', 'mechanism', 'verdict')) {
                    if ([string]$stdoutFields[$fieldName] -ne [string]$expectedFields[$fieldName]) {
                        Add-P136Failure ('round ' + $roundId + ' stdout round line ' + $fieldName + '=' + $stdoutFields[$fieldName] + ' disagrees with round.json ' + $fieldName + '=' + $expectedFields[$fieldName])
                    }
                }
            }
        }
    }

    $stageHitTime = ConvertTo-P136UtcTime -Text $stageHitAt
    $cutTime = ConvertTo-P136UtcTime -Text $cutAt
    $exitConfirmedTime = ConvertTo-P136UtcTime -Text $exitConfirmedAt
    $roundCompletedTime = ConvertTo-P136UtcTime -Text $roundCompletedAt
    if ($null -eq $stageHitTime) { Add-P136Failure ('round ' + $roundId + ' stageHitAt is missing or invalid: ' + $stageHitAt) }
    if ($null -eq $cutTime) { Add-P136Failure ('round ' + $roundId + ' cutAt is missing or invalid: ' + $cutAt) }
    if ($null -eq $exitConfirmedTime) { Add-P136Failure ('round ' + $roundId + ' exitConfirmedAt is missing or invalid: ' + $exitConfirmedAt) }
    if ($null -eq $roundCompletedTime) { Add-P136Failure ('round ' + $roundId + ' roundCompletedAt is missing or invalid: ' + $roundCompletedAt) }
    if (-not $exitConfirmed) { Add-P136Failure ('round ' + $roundId + ' exitConfirmed is false') }
    if ($null -ne $stageHitTime -and $null -ne $cutTime -and $null -ne $exitConfirmedTime -and $null -ne $roundCompletedTime) {
        if ($stageHitTime -gt $cutTime -or $cutTime -gt $exitConfirmedTime -or $exitConfirmedTime -gt $roundCompletedTime) {
            Add-P136Failure ('round ' + $roundId + ' timestamp order invalid: stageHitAt=' + $stageHitAt + ' cutAt=' + $cutAt + ' exitConfirmedAt=' + $exitConfirmedAt + ' roundCompletedAt=' + $roundCompletedAt)
        }
    }

    $expectedTargetRecord = Get-P136ExpectedTargetRecord -Class $class -RequestId $requestId
    if ($recordedTargetRecord -ne $expectedTargetRecord) {
        Add-P136Failure ('round ' + $roundId + ' targetRecord ' + $recordedTargetRecord + ' disagrees with recomputation ' + $expectedTargetRecord)
    }
    $expectedState = ''
    if (Test-P136StageKnown -Stage $stage) { $expectedState = Get-P136ExpectedState -Stage $stage }
    if ($expectedRecordState -ne $expectedState) { Add-P136Failure ('round ' + $roundId + ' expectedRecordState disagrees with recomputation') }
    $mechanismRequired = ($script:P136DecisionStages -contains $stage)
    if ($recordedMechanismRequired -ne $mechanismRequired) { Add-P136Failure ('round ' + $roundId + ' mechanismRequired disagrees with stage class') }
    if ($recordedMechanism) { Add-P136Failure ('round ' + $roundId + ' mechanismEvidence must be false: the plain link path is not a contract-recognized persistence mechanism') }
    if ($mechanismReason -ne $script:P136MechanismReason) { Add-P136Failure ('round ' + $roundId + ' mechanismReason is not the plain-link reason') }

    $recomputedTraceOk = Test-P136TraceMatch -Stage $stage -Trace $stageTrace
    if ($recomputedTraceOk -ne $stageTraceOk) { Add-P136Failure ('round ' + $roundId + ' recorded stageTraceOk disagrees with its stage trace') }
    if (-not $recomputedTraceOk) { Add-P136Failure ('round ' + $roundId + ' stage trace is missing or tampered') }
    if (-not $stageHit) { Add-P136Failure ('round ' + $roundId + ' stageHit is false') }

    $recordEnumOk = ($recordState -eq 'absent' -or $recordState -eq 'present-complete' -or $recordState -eq 'corrupt')
    $reopenEnumOk = ($reopenState -eq 'absent' -or $reopenState -eq 'present-complete' -or $reopenState -eq 'corrupt')
    $requestSlotEnumOk = ($requestSlotState -eq 'absent' -or $requestSlotState -eq 'present-complete' -or $requestSlotState -eq 'corrupt')
    $completionSlotEnumOk = ($completionSlotState -eq 'absent' -or $completionSlotState -eq 'present-complete' -or $completionSlotState -eq 'corrupt')
    if (-not $recordEnumOk) { Add-P136Failure ('round ' + $roundId + ' has illegal recordState ' + $recordState) }
    if (-not $reopenEnumOk) { Add-P136Failure ('round ' + $roundId + ' has illegal reopenState ' + $reopenState) }
    if (-not $requestSlotEnumOk) { Add-P136Failure ('round ' + $roundId + ' has illegal requestSlotState ' + $requestSlotState) }
    if (-not $completionSlotEnumOk) { Add-P136Failure ('round ' + $roundId + ' has illegal completionSlotState ' + $completionSlotState) }

    $recomputedAllowed = ($recordState -eq $expectedState -and $reopenState -eq $expectedState)
    if ($recomputedAllowed -ne $recordedAllowed) { Add-P136Failure ('round ' + $roundId + ' recorded allowedSetOk disagrees with recomputation') }
    if (-not $recomputedAllowed) { Add-P136Failure ('round ' + $roundId + ' state is outside the allowed set: record=' + $recordState + ' reopen=' + $reopenState + ' want=' + $expectedState) }
    $recomputedConsistent = ($recordState -eq $reopenState)
    if ($recomputedConsistent -ne $recordedConsistent) { Add-P136Failure ('round ' + $roundId + ' recorded stateInspectConsistent disagrees with recomputation') }
    if (-not $recomputedConsistent) { Add-P136Failure ('round ' + $roundId + ' reopen classification disagrees with direct record classification') }
    $recomputedCorruption = ($recordState -eq 'corrupt' -or $reopenState -eq 'corrupt')
    if ($recomputedCorruption -ne $recordedCorruption) { Add-P136Failure ('round ' + $roundId + ' recorded corruption disagrees with recomputation') }
    if ($recordedCorruption -or $recomputedCorruption) { Add-P136Failure ('round ' + $roundId + ' carries corruption') }
    $recomputedPartial = ($recordState -eq 'corrupt')
    if ($recomputedPartial -ne $recordedPartial) { Add-P136Failure ('round ' + $roundId + ' recorded partialReadable disagrees with recomputation') }
    if ($recordedPartial -or $recomputedPartial) { Add-P136Failure ('round ' + $roundId + ' carries a partial readable record') }
    if ($requestSlotState -ne 'present-complete') { Add-P136Failure ('round ' + $roundId + ' request slot is not present-complete') }
    if ($completionSlotState -ne 'absent') { Add-P136Failure ('round ' + $roundId + ' completion slot is not absent') }
    if ($reopenPublication -ne 'proven') { Add-P136Failure ('round ' + $roundId + ' reopenPublicationDurability is ' + $reopenPublication + ', want proven') }
    if ($reopenLaunch -ne 'unproven') { Add-P136Failure ('round ' + $roundId + ' reopenLaunchDurability is ' + $reopenLaunch + ', want unproven') }
    if ($reopenTerminal -ne 'unproven') { Add-P136Failure ('round ' + $roundId + ' reopenTerminalDurability is ' + $reopenTerminal + ', want unproven') }
    if (-not [string]::IsNullOrEmpty($errorText)) { Add-P136Failure ('round ' + $roundId + ' records an error: ' + $errorText) }
    if ($recordedVerdict -ne 'ok') { Add-P136Failure ('round ' + $roundId + ' roundVerdict is ' + $recordedVerdict) }
    if ($payloadDigest -notmatch '^[0-9a-f]{64}$') { Add-P136Failure ('round ' + $roundId + ' payloadDigest is malformed') }
    if ($requestPayloadDigest -notmatch '^[0-9a-f]{64}$') { Add-P136Failure ('round ' + $roundId + ' requestPayloadDigest is malformed') }
    if ($requestRecordHash -notmatch '^sha256:[0-9a-f]{64}$') { Add-P136Failure ('round ' + $roundId + ' requestRecordHash is malformed') }
    if ($targetRecordHash -notmatch '^sha256:[0-9a-f]{64}$') { Add-P136Failure ('round ' + $roundId + ' targetRecordHash is malformed') }
    if ($payloadBytesLen -le 0) { Add-P136Failure ('round ' + $roundId + ' payloadBytes must be positive') }
    if ($requestPayloadBytesLen -le 0) { Add-P136Failure ('round ' + $roundId + ' requestPayloadBytes must be positive') }
    if ($requestPayloadBytesLen -ne $requestPayloadBytes) {
        Add-P136Failure ('round ' + $roundId + ' requestPayloadBytes ' + $requestPayloadBytesLen + ' disagrees with premise requestPayloadBytes ' + $requestPayloadBytes)
    }
    if ($class -eq 'L' -and $payloadBytesLen -ne $launchReceiptPayloadBytes) {
        Add-P136Failure ('round ' + $roundId + ' payloadBytes ' + $payloadBytesLen + ' disagrees with premise launchReceiptPayloadBytes ' + $launchReceiptPayloadBytes)
    }
    if ($class -eq 'T' -and $payloadBytesLen -ne $terminalIntentPayloadBytes) {
        Add-P136Failure ('round ' + $roundId + ' payloadBytes ' + $payloadBytesLen + ' disagrees with premise terminalIntentPayloadBytes ' + $terminalIntentPayloadBytes)
    }
    if (-not $recordedPayloadMatched) { Add-P136Failure ('round ' + $roundId + ' payloadMatched is false') }

    $invariantsLabel = 'round ' + $roundId + ' invariants'
    $invPrebuildOk = $false
    $invRequestSlot = $false
    $invCompletionSlot = $false
    $invPrebuildSet = $false
    $invTargetRecord = $false
    $invDirectoryEntries = $false
    if ($null -eq $invariants) {
        Add-P136Failure ($invariantsLabel + ' object is missing or null')
    } elseif (-not ($invariants -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure ($invariantsLabel + ' must be a JSON object, got ' + (Get-P136JsonValueTypeName -Value $invariants))
    } else {
        $invPrebuildOk = Read-P136JsonBoolField -Object $invariants -Name 'prebuildReopenOk' -Label $invariantsLabel
        $invRequestSlot = Read-P136JsonBoolField -Object $invariants -Name 'requestSlotUnchanged' -Label $invariantsLabel
        $invCompletionSlot = Read-P136JsonBoolField -Object $invariants -Name 'completionSlotUnchanged' -Label $invariantsLabel
        $invPrebuildSet = Read-P136JsonBoolField -Object $invariants -Name 'prebuildSetUnchanged' -Label $invariantsLabel
        $invTargetRecord = Read-P136JsonBoolField -Object $invariants -Name 'targetRecordUnchanged' -Label $invariantsLabel
        $invDirectoryEntries = Read-P136JsonBoolField -Object $invariants -Name 'directoryEntriesUnchanged' -Label $invariantsLabel
    }
    if (-not $invPrebuildOk) { Add-P136Failure ('round ' + $roundId + ' prebuildReopenOk is false') }
    if (-not $invRequestSlot) { Add-P136Failure ('round ' + $roundId + ' requestSlotUnchanged is false') }
    if (-not $invCompletionSlot) { Add-P136Failure ('round ' + $roundId + ' completionSlotUnchanged is false') }
    if (-not $invPrebuildSet) { Add-P136Failure ('round ' + $roundId + ' prebuildSetUnchanged is false') }
    if (-not $invTargetRecord) { Add-P136Failure ('round ' + $roundId + ' targetRecordUnchanged is false') }
    if (-not $invDirectoryEntries) { Add-P136Failure ('round ' + $roundId + ' directoryEntriesUnchanged is false') }

    $roundRoot = Join-Path $roundDir.FullName 'root'

    # --- marker ------------------------------------------------------------
    $markerPid = 0
    if ([string]::IsNullOrEmpty($markerDigest)) {
        Add-P136Failure ('round ' + $roundId + ' markerDigest is missing')
    } else {
        $markerPath = Join-Path $roundDir.FullName $markerFile
        if (-not (Test-Path -LiteralPath $markerPath)) {
            Add-P136Failure ('round ' + $roundId + ' marker file missing: ' + $markerFile)
        } else {
            $markerBytes = [System.IO.File]::ReadAllBytes($markerPath)
            $liveMarkerDigest = Get-P136Sha256Hex -Bytes $markerBytes
            if ($liveMarkerDigest -ne $markerDigest) {
                Add-P136Failure ('round ' + $roundId + ' marker digest disagrees with marker file bytes')
            }
            try {
                $marker = ConvertFrom-P136Json -Text (Read-P136Utf8Text -Path $markerPath)
                if ($null -eq $marker -or -not ($marker -is [System.Management.Automation.PSCustomObject])) {
                    Add-P136Failure ('round ' + $roundId + ' marker content is null or not a JSON object')
                } else {
                    $markerLabel = 'round ' + $roundId + ' marker'
                    if ((Read-P136JsonStringField -Object $marker -Name 'round' -Label $markerLabel) -ne $roundId) { Add-P136Failure ('round ' + $roundId + ' marker round disagrees') }
                    if ((Read-P136JsonStringField -Object $marker -Name 'class' -Label $markerLabel) -ne $class) { Add-P136Failure ('round ' + $roundId + ' marker class disagrees') }
                    if ((Read-P136JsonStringField -Object $marker -Name 'stage' -Label $markerLabel) -ne $stage) { Add-P136Failure ('round ' + $roundId + ' marker stage disagrees') }
                    # The marker must carry the pid of the helper process that
                    # published it, and that pid must bind the round record's
                    # childPid (07-r3 M1 r4).
                    $markerPid = [int](Read-P136JsonIntegerField -Object $marker -Name 'pid' -Label $markerLabel)
                    if ($roundChildPid -le 0) {
                        Add-P136Failure ('round ' + $roundId + ' childPid must be a positive process id, got ' + $roundChildPid)
                    } elseif ($markerPid -le 0) {
                        Add-P136Failure ('round ' + $roundId + ' marker pid must be a positive process id, got ' + $markerPid)
                    } elseif ($markerPid -ne $roundChildPid) {
                        Add-P136Failure ('round ' + $roundId + ' marker pid ' + $markerPid + ' disagrees with round childPid ' + $roundChildPid)
                    }
                    $markerTimestamp = Read-P136JsonStringField -Object $marker -Name 'timestamp' -Label $markerLabel
                    $markerTime = ConvertTo-P136UtcTime -Text $markerTimestamp
                    if ($null -eq $markerTime) {
                        Add-P136Failure ('round ' + $roundId + ' marker timestamp is missing or invalid: ' + $markerTimestamp)
                    } elseif ($null -ne $stageHitTime -and $markerTime.UtcDateTime.Ticks -ne $stageHitTime.UtcDateTime.Ticks) {
                        Add-P136Failure ('round ' + $roundId + ' marker timestamp disagrees with round stageHitAt')
                    }
                    $markerTraceField = Read-P136JsonStringArrayField -Object $marker -Name 'trace' -Label $markerLabel
                    if (-not $markerTraceField.ok) {
                        Add-P136Failure ('round ' + $roundId + ' marker trace is missing or invalid')
                    } elseif (($markerTraceField.values -join '|') -ne ($stageTrace -join '|')) {
                        Add-P136Failure ('round ' + $roundId + ' marker trace disagrees with round stageTrace')
                    }
                    $markerRecordPath = Read-P136JsonStringField -Object $marker -Name 'path' -Label $markerLabel
                    if (-not [string]::IsNullOrWhiteSpace($markerRecordPath) -and -not [string]::IsNullOrEmpty($premiseVolumeRoot)) {
                        if (Test-P136StrictAbsolutePath -Path $markerRecordPath) {
                            try {
                                $markerPathRoot = [System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath($markerRecordPath))
                                if ($markerPathRoot -ne $premiseVolumeRoot) {
                                    Add-P136Failure ('round ' + $roundId + ' marker path root ' + $markerPathRoot + ' disagrees with premise volumeRoot ' + $premiseVolumeRoot + ': ' + $markerRecordPath)
                                }
                            } catch {
                                Add-P136Failure ('round ' + $roundId + ' marker path root is invalid: ' + $_.Exception.Message)
                            }
                        }
                    }
                    if ([string]::IsNullOrWhiteSpace($markerRecordPath)) {
                        Add-P136Failure ('round ' + $roundId + ' marker path is missing')
                    } elseif (-not (Test-P136StrictAbsolutePath -Path $markerRecordPath)) {
                        Add-P136Failure ('round ' + $roundId + ' marker path is not absolute: ' + $markerRecordPath)
                    } else {
                        $expectedMarkerPath = [System.IO.Path]::GetFullPath((Join-Path $roundRoot ($expectedTargetRecord.Replace('/', '\'))))
                        $expectedMarkerTail = '\rounds\' + $roundId + '\root\' + $expectedTargetRecord.Replace('/', '\')
                        try {
                            $actualMarkerPath = [System.IO.Path]::GetFullPath($markerRecordPath)
                            $markerPathOk = ($actualMarkerPath -eq $expectedMarkerPath)
                            if (-not $markerPathOk) {
                                $markerPathOk = $actualMarkerPath.EndsWith($expectedMarkerTail, [System.StringComparison]::OrdinalIgnoreCase)
                            }
                            if (-not $markerPathOk) {
                                Add-P136Failure ('round ' + $roundId + ' marker path does not land on the target record ' + $expectedTargetRecord + ': ' + $markerRecordPath)
                            }
                        } catch {
                            Add-P136Failure ('round ' + $roundId + ' marker path is invalid: ' + $_.Exception.Message)
                        }
                    }
                }
            } catch {
                Add-P136Failure ('round ' + $roundId + ' marker is not valid JSON: ' + $_.Exception.Message)
            }
        }
    }

    # --- prebuild set and persisted request prerequisite -------------------
    $prebuildSetPath = Join-Path $roundRoot 'prebuild-set.jsonl'
    $prebuildSetCheck = Test-P136PrebuildSet -Path $prebuildSetPath -ExpectedRequestID $requestId -ExpectedRunID $runId -RoundID $roundId
    if (-not $prebuildSetCheck.ok) { Add-P136Failure ('round ' + $roundId + ' ' + $prebuildSetCheck.error) }
    $requestSlotPath = Join-Path (Join-Path $roundRoot 'requests') ('request.' + $requestId + '.jsonl')
    $completionSlotPath = Join-Path (Join-Path $roundRoot 'completions') ('completion.' + $requestId + '.jsonl')
    $diskRequest = Read-P136SlotDiskState -Path $requestSlotPath
    $diskCompletion = Read-P136SlotDiskState -Path $completionSlotPath
    if ($diskRequest.state -ne $requestSlotState) { Add-P136Failure ('round ' + $roundId + ' request slot disk state ' + $diskRequest.state + ' disagrees with recorded ' + $requestSlotState) }
    if ($diskCompletion.state -ne $completionSlotState) { Add-P136Failure ('round ' + $roundId + ' completion slot disk state ' + $diskCompletion.state + ' disagrees with recorded ' + $completionSlotState) }
    if ($diskRequest.state -eq 'present-complete') {
        if ($null -eq $diskRequest.payload) {
            Add-P136Failure ('round ' + $roundId + ' request slot payload is unavailable')
        } else {
            $requestPayloadCheck = Read-P136RecordPayload -Bytes $diskRequest.payload -Kind 'request'
            if (-not $requestPayloadCheck.ok) {
                Add-P136Failure ('round ' + $roundId + ' request slot payload invalid: ' + $requestPayloadCheck.error)
            } else {
                $requestPayloadLabel = 'round ' + $roundId + ' request slot payload'
                if ((Read-P136JsonStringField -Object $requestPayloadCheck.body -Name 'requestId' -Label $requestPayloadLabel) -ne $requestId) {
                    Add-P136Failure ('round ' + $roundId + ' request slot payload requestId disagrees with round requestId')
                }
                if ((Read-P136JsonStringField -Object $requestPayloadCheck.body -Name 'runId' -Label $requestPayloadLabel) -ne $runId) {
                    Add-P136Failure ('round ' + $roundId + ' request slot payload runId disagrees with round runId')
                }
                if ($requestPayloadCheck.payloadDigest -ne $requestPayloadDigest) {
                    Add-P136Failure ('round ' + $roundId + ' request slot payload digest disagrees with recorded requestPayloadDigest')
                }
                if ($diskRequest.payloadLen -ne $requestPayloadBytesLen) {
                    Add-P136Failure ('round ' + $roundId + ' request slot payload length ' + $diskRequest.payloadLen + ' disagrees with recorded requestPayloadBytes ' + $requestPayloadBytesLen)
                }
                if ($requestPayloadCheck.recordHash -ne $requestRecordHash) {
                    Add-P136Failure ('round ' + $roundId + ' request slot payload recordHash disagrees with recorded requestRecordHash')
                }
            }
        }
    } else {
        Add-P136Failure ('round ' + $roundId + ' request slot is not a committed request record')
    }

    # --- target record disk classification ----------------------------------
    $targetPath = Join-Path $roundRoot ($expectedTargetRecord.Replace('/', '\'))
    $diskTargetState = 'absent'
    $diskTargetDigest = ''
    $diskTargetLen = 0
    $diskTargetError = ''
    if (Test-Path -LiteralPath $targetPath) {
        $targetBytes = [System.IO.File]::ReadAllBytes($targetPath)
        $diskTargetDigest = Get-P136Sha256Hex -Bytes $targetBytes
        $diskTargetLen = $targetBytes.Length
        if ($diskTargetDigest -ne $payloadDigest) {
            $diskTargetState = 'corrupt'
            $diskTargetError = 'target record digest disagrees with expected payloadDigest'
        } else {
            $bodyKind = 'receipt'
            if ($class -eq 'T') { $bodyKind = 'intent' }
            $targetPayloadCheck = Read-P136RecordPayload -Bytes $targetBytes -Kind $bodyKind
            if (-not $targetPayloadCheck.ok) {
                $diskTargetState = 'corrupt'
                $diskTargetError = 'target record payload invalid: ' + $targetPayloadCheck.error
            } else {
                $targetLabel = 'round ' + $roundId + ' target record payload'
                $requestIdLive = Read-P136JsonStringField -Object $targetPayloadCheck.body -Name 'requestId' -Label $targetLabel
                $runIdLive = Read-P136JsonStringField -Object $targetPayloadCheck.body -Name 'runId' -Label $targetLabel
                $requestHashLive = Read-P136JsonStringField -Object $targetPayloadCheck.body -Name 'requestHash' -Label $targetLabel
                if ($requestIdLive -ne $requestId) {
                    $diskTargetState = 'corrupt'; $diskTargetError = 'target record requestId disagrees with round requestId'
                } elseif ($runIdLive -ne $runId) {
                    $diskTargetState = 'corrupt'; $diskTargetError = 'target record runId disagrees with round runId'
                } elseif ($requestHashLive -ne $requestRecordHash) {
                    $diskTargetState = 'corrupt'; $diskTargetError = 'target record requestHash disagrees with the persisted request recordHash'
                } elseif ($targetPayloadCheck.recordHash -ne $targetRecordHash) {
                    $diskTargetState = 'corrupt'; $diskTargetError = 'target record recordHash disagrees with recorded targetRecordHash'
                } else {
                    $diskTargetState = 'present-complete'
                }
            }
        }
    }
    if ($diskTargetState -ne $recordState) {
        Add-P136Failure ('round ' + $roundId + ' target record disk state ' + $diskTargetState + ' disagrees with recorded ' + $recordState)
    }
    if ($diskTargetError -ne '') { Add-P136Failure ('round ' + $roundId + ' ' + $diskTargetError) }
    if ($diskTargetState -eq 'absent') {
        if (-not [string]::IsNullOrEmpty($observedPayloadDigest)) {
            Add-P136Failure ('round ' + $roundId + ' absent target record must not record an observedPayloadDigest')
        }
    } elseif ($diskTargetState -eq 'present-complete') {
        if ($diskTargetDigest -ne $payloadDigest) { Add-P136Failure ('round ' + $roundId + ' target record digest disagrees with expected payloadDigest') }
        if ($observedPayloadDigest -ne $diskTargetDigest) { Add-P136Failure ('round ' + $roundId + ' observedPayloadDigest disagrees with target record disk digest') }
        if ($diskTargetDigest -ne $observedPayloadDigest) { Add-P136Failure ('round ' + $roundId + ' target record disk payload digest disagrees with observedPayloadDigest') }
        if ($diskTargetLen -ne $payloadBytesLen) { Add-P136Failure ('round ' + $roundId + ' target record disk length ' + $diskTargetLen + ' disagrees with recorded payloadBytes ' + $payloadBytesLen) }
    } else {
        Add-P136Failure ('round ' + $roundId + ' target record is corrupt on disk')
    }

    # --- reopen snapshots ---------------------------------------------------
    $reopenBefore = Read-P136RoundSnapshot -Round $round -Name 'reopenBefore' -Label ('round ' + $roundId + ' reopenBefore')
    $reopenAfter = Read-P136RoundSnapshot -Round $round -Name 'reopenAfter' -Label ('round ' + $roundId + ' reopenAfter')
    $recomputedPrebuildOk = $invPrebuildOk
    $recomputedRequestSlot = $false
    $recomputedCompletionSlot = $false
    $recomputedPrebuildSet = $false
    $recomputedTargetRecord = $false
    $recomputedDirectoryEntries = $false
    if ($null -eq $reopenBefore -or $null -eq $reopenAfter) {
        Add-P136Failure ('round ' + $roundId + ' reopen snapshots are missing or invalid; before/after reconciliation cannot be skipped')
    } else {
        [void](Compare-P136FileDigest -Left $reopenBefore.requestSlot -Right $reopenAfter.requestSlot -Label ('round ' + $roundId + ' reopen before/after requestSlot') -IncludeIdentity)
        [void](Compare-P136FileDigest -Left $reopenBefore.completionSlot -Right $reopenAfter.completionSlot -Label ('round ' + $roundId + ' reopen before/after completionSlot') -IncludeIdentity)
        [void](Compare-P136FileDigest -Left $reopenBefore.prebuildSet -Right $reopenAfter.prebuildSet -Label ('round ' + $roundId + ' reopen before/after prebuildSet') -IncludeIdentity)
        [void](Compare-P136FileDigest -Left $reopenBefore.targetRecord -Right $reopenAfter.targetRecord -Label ('round ' + $roundId + ' reopen before/after targetRecord') -IncludeIdentity)
        [void](Compare-P136EntryList -Left $reopenBefore.requestEntries -Right $reopenAfter.requestEntries -Label ('round ' + $roundId + ' reopen before/after requestEntries'))
        [void](Compare-P136EntryList -Left $reopenBefore.completionEntries -Right $reopenAfter.completionEntries -Label ('round ' + $roundId + ' reopen before/after completionEntries'))
        [void](Compare-P136EntryList -Left $reopenBefore.targetEntries -Right $reopenAfter.targetEntries -Label ('round ' + $roundId + ' reopen before/after targetEntries'))
        [void](Compare-P136EntryList -Left $reopenBefore.rootEntries -Right $reopenAfter.rootEntries -Label ('round ' + $roundId + ' reopen before/after rootEntries'))
        $reopenDigestsPresent = ($null -ne $reopenBefore.requestSlot -and $null -ne $reopenAfter.requestSlot -and
            $null -ne $reopenBefore.completionSlot -and $null -ne $reopenAfter.completionSlot -and
            $null -ne $reopenBefore.prebuildSet -and $null -ne $reopenAfter.prebuildSet -and
            $null -ne $reopenBefore.targetRecord -and $null -ne $reopenAfter.targetRecord)
        if (-not $reopenDigestsPresent) {
            Add-P136Failure ('round ' + $roundId + ' reopen file digests are incomplete; before/after invariant reconciliation cannot be skipped')
        } else {
            $recomputedRequestSlot = ($reopenBefore.requestSlot.exists -eq $reopenAfter.requestSlot.exists -and [int64]$reopenBefore.requestSlot.size -eq [int64]$reopenAfter.requestSlot.size -and [string]$reopenBefore.requestSlot.sha256 -eq [string]$reopenAfter.requestSlot.sha256 -and (Test-P136IdentityEqual -Left $reopenBefore.requestSlot.identity -Right $reopenAfter.requestSlot.identity))
            $recomputedCompletionSlot = ($reopenBefore.completionSlot.exists -eq $reopenAfter.completionSlot.exists -and [int64]$reopenBefore.completionSlot.size -eq [int64]$reopenAfter.completionSlot.size -and [string]$reopenBefore.completionSlot.sha256 -eq [string]$reopenAfter.completionSlot.sha256 -and (Test-P136IdentityEqual -Left $reopenBefore.completionSlot.identity -Right $reopenAfter.completionSlot.identity))
            $recomputedPrebuildSet = ($reopenBefore.prebuildSet.exists -eq $reopenAfter.prebuildSet.exists -and [int64]$reopenBefore.prebuildSet.size -eq [int64]$reopenAfter.prebuildSet.size -and [string]$reopenBefore.prebuildSet.sha256 -eq [string]$reopenAfter.prebuildSet.sha256 -and (Test-P136IdentityEqual -Left $reopenBefore.prebuildSet.identity -Right $reopenAfter.prebuildSet.identity))
            $recomputedTargetRecord = ($reopenBefore.targetRecord.exists -eq $reopenAfter.targetRecord.exists -and [int64]$reopenBefore.targetRecord.size -eq [int64]$reopenAfter.targetRecord.size -and [string]$reopenBefore.targetRecord.sha256 -eq [string]$reopenAfter.targetRecord.sha256 -and (Test-P136IdentityEqual -Left $reopenBefore.targetRecord.identity -Right $reopenAfter.targetRecord.identity))
            $currentRequestSlot = Read-P136FileDigest -Path $requestSlotPath
            $currentCompletionSlot = Read-P136FileDigest -Path $completionSlotPath
            $currentPrebuildSet = Read-P136FileDigest -Path $prebuildSetPath
            $currentTarget = Read-P136FileDigest -Path $targetPath
            [void](Compare-P136FileDigest -Left $currentRequestSlot -Right $reopenAfter.requestSlot -Label ('round ' + $roundId + ' current request slot vs reopen snapshot'))
            [void](Compare-P136FileDigest -Left $currentCompletionSlot -Right $reopenAfter.completionSlot -Label ('round ' + $roundId + ' current completion slot vs reopen snapshot'))
            [void](Compare-P136FileDigest -Left $currentPrebuildSet -Right $reopenAfter.prebuildSet -Label ('round ' + $roundId + ' current prebuild-set vs reopen snapshot'))
            [void](Compare-P136FileDigest -Left $currentTarget -Right $reopenAfter.targetRecord -Label ('round ' + $roundId + ' current target record vs reopen snapshot'))
        }
        $reopenEntriesPresent = ($null -ne $reopenBefore.requestEntries -and $null -ne $reopenAfter.requestEntries -and
            $null -ne $reopenBefore.completionEntries -and $null -ne $reopenAfter.completionEntries -and
            $null -ne $reopenBefore.targetEntries -and $null -ne $reopenAfter.targetEntries -and
            $null -ne $reopenBefore.rootEntries -and $null -ne $reopenAfter.rootEntries)
        if (-not $reopenEntriesPresent) {
            Add-P136Failure ('round ' + $roundId + ' reopen directory entry lists are incomplete; before/after entry reconciliation cannot be skipped')
        } else {
            $recomputedDirectoryEntries = (
                ($reopenBefore.requestEntries -join '|') -eq ($reopenAfter.requestEntries -join '|') -and
                ($reopenBefore.completionEntries -join '|') -eq ($reopenAfter.completionEntries -join '|') -and
                ($reopenBefore.targetEntries -join '|') -eq ($reopenAfter.targetEntries -join '|') -and
                ($reopenBefore.rootEntries -join '|') -eq ($reopenAfter.rootEntries -join '|'))
            $currentRequestEntries = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot 'requests')
            $currentCompletionEntries = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot 'completions')
            $currentTargetDirName = 'launches'
            if ($class -eq 'T') { $currentTargetDirName = 'terminals' }
            $currentTargetEntries = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot $currentTargetDirName)
            $currentRootEntries = Get-P136DirEntryNamesSorted -Path $roundRoot
            [void](Compare-P136EntryList -Left $currentRequestEntries -Right $reopenAfter.requestEntries -Label ('round ' + $roundId + ' current request entries vs reopen snapshot'))
            [void](Compare-P136EntryList -Left $currentCompletionEntries -Right $reopenAfter.completionEntries -Label ('round ' + $roundId + ' current completion entries vs reopen snapshot'))
            [void](Compare-P136EntryList -Left $currentTargetEntries -Right $reopenAfter.targetEntries -Label ('round ' + $roundId + ' current target entries vs reopen snapshot'))
            [void](Compare-P136EntryList -Left $currentRootEntries -Right $reopenAfter.rootEntries -Label ('round ' + $roundId + ' current root entries vs reopen snapshot'))
        }
        $recomputedPrebuildOk = $invPrebuildOk
        if (($recomputedRequestSlot -ne $invRequestSlot) -or ($recomputedCompletionSlot -ne $invCompletionSlot) -or ($recomputedPrebuildSet -ne $invPrebuildSet) -or ($recomputedTargetRecord -ne $invTargetRecord) -or ($recomputedDirectoryEntries -ne $invDirectoryEntries)) {
            Add-P136Failure ('round ' + $roundId + ' recorded invariants disagree with the reopen before/after recomputation')
        }
    }
    $recomputedInvariantsOk = ($recomputedPrebuildOk -and $recomputedRequestSlot -and $recomputedCompletionSlot -and $recomputedPrebuildSet -and $recomputedTargetRecord -and $recomputedDirectoryEntries)
    if (-not $recomputedInvariantsOk) { Add-P136Failure ('round ' + $roundId + ' reopen invariants are not all satisfied') }

    # --- bounded inventory read sequences -----------------------------------
    $inventoryDoc = Get-P136Prop -Object $round -Name 'inventoryReads' -Default $null
    if ($null -eq $inventoryDoc -or -not ($inventoryDoc -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure ('round ' + $roundId + ' inventoryReads is missing or not an object')
    } else {
        foreach ($sideName in @('before', 'after')) {
            $sideDoc = Get-P136Prop -Object $inventoryDoc -Name $sideName -Default $null
            $sideSnap = $reopenBefore
            if ($sideName -eq 'after') { $sideSnap = $reopenAfter }
            if ($null -eq $sideDoc -or -not ($sideDoc -is [System.Management.Automation.PSCustomObject])) {
                Add-P136Failure ('round ' + $roundId + ' inventoryReads.' + $sideName + ' is missing or not an object')
                continue
            }
            foreach ($file in @('requestSlot', 'completionSlot', 'prebuildSet', 'targetRecord')) {
                $entry = Get-P136Prop -Object $sideDoc -Name $file -Default $null
                $lastDigest = Read-P136InventoryEntry -Entry $entry -Label ('round ' + $roundId + ' inventoryReads.' + $sideName + '.' + $file)
                if ($null -eq $lastDigest) { continue }
                $snapDigest = $sideSnap[$file]
                [void](Compare-P136FileDigest -Left $lastDigest -Right $snapDigest -Label ('round ' + $roundId + ' inventory ' + $sideName + ' ' + $file + ' vs reopen snapshot') -IncludeIdentity)
            }
        }
    }

    # Directory content shape: the request/completion slots are fixed names and
    # the target directory may hold the target record plus only its leftover
    # no-replace temp files (created before the kill).
    $requestEntriesNow = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot 'requests')
    if (($requestEntriesNow -join '|') -ne ('request.' + $requestId + '.jsonl')) {
        Add-P136Failure ('round ' + $roundId + ' requests directory entries are unexpected: ' + ($requestEntriesNow -join ','))
    }
    $completionEntriesNow = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot 'completions')
    if (($completionEntriesNow -join '|') -ne ('completion.' + $requestId + '.jsonl')) {
        Add-P136Failure ('round ' + $roundId + ' completions directory entries are unexpected: ' + ($completionEntriesNow -join ','))
    }
    $targetDirNameNow = 'launches'
    $otherTargetDirName = 'terminals'
    if ($class -eq 'T') { $targetDirNameNow = 'terminals'; $otherTargetDirName = 'launches' }
    $targetLeafNow = 'intent.' + $requestId + '.jsonl'
    if ($class -eq 'T') { $targetLeafNow = 'terminal-intent.' + $requestId + '.jsonl' }
    $targetEntriesNow = Get-P136DirEntryNamesSorted -Path (Join-Path $roundRoot $targetDirNameNow)
    foreach ($entryName in $targetEntriesNow) {
        if (-not (Test-P136TargetEntryName -Class $class -RequestId $requestId -Name $entryName)) {
            Add-P136Failure ('round ' + $roundId + ' target directory holds an unexpected entry: ' + $entryName)
        } elseif ($entryName -ne $targetLeafNow) {
            $targetTempPath = Join-Path (Join-Path $roundRoot $targetDirNameNow) $entryName
            if (-not (Test-Path -LiteralPath $targetTempPath -PathType Leaf)) {
                Add-P136Failure ('round ' + $roundId + ' target temp entry is not a file: ' + $entryName)
            } else {
                $targetTempLen = [int64]([System.IO.File]::ReadAllBytes($targetTempPath)).Length
                if ($targetTempLen -ne [int64]$payloadBytesLen) {
                    Add-P136Failure ('round ' + $roundId + ' target temp file ' + $entryName + ' length ' + $targetTempLen + ' disagrees with recorded payloadBytes ' + $payloadBytesLen)
                }
            }
        }
    }
    if (Test-Path -LiteralPath (Join-Path $roundRoot $otherTargetDirName)) {
        Add-P136Failure ('round ' + $roundId + ' holds an unexpected directory ' + $otherTargetDirName)
    }
    $rootEntriesNow = Get-P136DirEntryNamesSorted -Path $roundRoot
    $expectedRootEntries = @('completions', 'prebuild-set.jsonl', 'requests', $targetDirNameNow)
    [Array]::Sort($expectedRootEntries, [System.StringComparer]::Ordinal)
    if (($rootEntriesNow -join '|') -ne ($expectedRootEntries -join '|')) {
        Add-P136Failure ('round ' + $roundId + ' root entries are unexpected: ' + ($rootEntriesNow -join ','))
    }

    $computed = [ordered]@{
        roundId                = $roundId
        class                  = $class
        stage                  = $stage
        round                  = $roundNumber
        requestId              = $requestId
        completionId           = $roundCompletionId
        root                   = $roundRootField
        stageHitAt             = $stageHitAt
        cutAt                  = $cutAt
        exitConfirmedAt        = $exitConfirmedAt
        roundCompletedAt       = $roundCompletedAt
        exitConfirmed          = $exitConfirmed
        markerDigest           = $markerDigest
        childPid               = $roundChildPid
        markerPid              = $markerPid
        stageHit               = $stageHit
        sessionBlock           = $roundSessionBlock
        stageTraceOk           = $recomputedTraceOk
        mechanismEvidence      = $recordedMechanism
        mechanismRequired      = $mechanismRequired
        recordState            = $recordState
        reopenState            = $reopenState
        allowedSetOk           = $recomputedAllowed
        stateInspectConsistent = $recomputedConsistent
        corruption             = ($recordedCorruption -or $recomputedCorruption)
        partialReadable        = ($recordedPartial -or $recomputedPartial)
        prebuildReopenOk       = $invPrebuildOk
        requestSlotUnchanged   = $invRequestSlot
        prebuildSetUnchanged   = $invPrebuildSet
        directoryEntriesUnchanged = $invDirectoryEntries
        reopenLaunchDurability = $reopenLaunch
        reopenTerminalDurability = $reopenTerminal
        roundVerdict           = $recordedVerdict
    }
    if ($computedById.ContainsKey($roundId)) {
        Add-P136Failure ('duplicate roundId ' + $roundId)
    } else {
        $computedById[$roundId] = $computed
    }
    $computedRounds.Add($computed)

    # --- production decode probe items (07-r1 H4) ---------------------------
    $codecItems.Add([ordered]@{
        index       = $codecIndex
        kind        = 'request-slot'
        file        = $requestSlotPath
        roundId     = $roundId
        recordHash  = $requestRecordHash
        requestId   = $requestId
        runId       = $runId
        requestHash = ''
    })
    $codecIndex++
    if ($diskTargetState -eq 'present-complete') {
        $targetKind = 'receipt'
        if ($class -eq 'T') { $targetKind = 'intent' }
        $codecItems.Add([ordered]@{
            index       = $codecIndex
            kind        = $targetKind
            file        = $targetPath
            roundId     = $roundId
            recordHash  = $targetRecordHash
            requestId   = $requestId
            runId       = $runId
            requestHash = $requestRecordHash
        })
        $codecIndex++
    }
}

# --- stdout round-line census (07-r3 M1) -------------------------------------
# Every round owns exactly one P136 round line in invoke-matrix.stdout.txt:
# no duplicates, no extra lines for unknown rounds.
if (-not [string]::IsNullOrWhiteSpace($verifierStdoutText) -and $computedById.Count -gt 0) {
    $allRoundLineMatches = [regex]::Matches($verifierStdoutText, '(?m)P136 round\s+(\S+)')
    if ($allRoundLineMatches.Count -ne $computedById.Count) {
        Add-P136Failure ('invoke-matrix.stdout.txt carries ' + $allRoundLineMatches.Count + ' P136 round lines, want ' + $computedById.Count)
    }
    foreach ($roundLineHit in $allRoundLineMatches) {
        $roundLineRoundId = [string]$roundLineHit.Groups[1].Value
        if (-not $computedById.ContainsKey($roundLineRoundId)) {
            Add-P136Failure ('invoke-matrix.stdout.txt carries an extra P136 round line for unknown round ' + $roundLineRoundId)
        }
    }
}

# --- coverage ----------------------------------------------------------------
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
    Add-P136Failure ('round count ' + $computedRounds.Count + ' does not equal premise rounds ' + $premiseRounds)
}
foreach ($class in @('L', 'T')) {
    foreach ($stage in $script:P136Stages) {
        $key = $class + '|' + $stage
        $numbers = @()
        if ($cellNumbers.ContainsKey($key)) { $numbers = @($cellNumbers[$key] | Sort-Object) }
        if ($numbers.Count -ne $roundsPerCell) {
            $coverageOk = $false
            Add-P136Failure ('cell ' + $key + ' has ' + $numbers.Count + ' rounds, want ' + $roundsPerCell)
            continue
        }
        for ($i = 0; $i -lt $numbers.Count; $i++) {
            if ($numbers[$i] -ne ($i + 1)) {
                $coverageOk = $false
                Add-P136Failure ('cell ' + $key + ' round numbers are not 1..' + $roundsPerCell)
                break
            }
        }
    }
}

# --- production decode verification (07-r1 H4) ------------------------------
if ($codecItems.Count -gt 0) {
    Test-P136ProductionDecode -Items $codecItems -RepoRoot $repoRoot
}

# --- journal chain -----------------------------------------------------------
$journal = Read-P136JournalChain -Path (Join-Path $Root 'journal.jsonl')
$journalOk = [bool]$journal.ok
if (-not $journalOk) { Add-P136Failure ('journal chain: ' + [string]$journal.error) }
if ($journalOk) {
    $journalRecords = @($journal.records)
    if ($journalRecords.Count -ne $computedRounds.Count) {
        $journalOk = $false
        Add-P136Failure ('journal has ' + $journalRecords.Count + ' records, want ' + $computedRounds.Count)
    } else {
        $seenJournal = @{}
        $journalIndex = 0
        foreach ($journalRecord in $journalRecords) {
            $journalIndex++
            $journalRoundId = Read-P136JsonStringField -Object $journalRecord -Name 'roundId' -Label ('journal record ' + $journalIndex)
            if ((Read-P136JsonStringField -Object $journalRecord -Name 'schema' -Label ('journal record ' + $journalIndex)) -ne 'p136-journal') {
                $journalOk = $false
                Add-P136Failure ('journal record ' + $journalIndex + ' schema is not p136-journal')
            }
            if ($seenJournal.ContainsKey($journalRoundId)) {
                $journalOk = $false
                Add-P136Failure ('journal repeats roundId ' + $journalRoundId)
                continue
            }
            $seenJournal[$journalRoundId] = $true
            if (-not $computedById.ContainsKey($journalRoundId)) {
                $journalOk = $false
                Add-P136Failure ('journal references unknown round ' + $journalRoundId)
                continue
            }
            $computed = $computedById[$journalRoundId]
            $journalLabel = 'journal record for ' + $journalRoundId
            $journalClass = Read-P136JsonStringField -Object $journalRecord -Name 'class' -Label $journalLabel
            $journalStage = Read-P136JsonStringField -Object $journalRecord -Name 'stage' -Label $journalLabel
            $journalRoundNumber = [int](Read-P136JsonIntegerField -Object $journalRecord -Name 'round' -Label $journalLabel)
            $journalRequestId = Read-P136JsonStringField -Object $journalRecord -Name 'requestId' -Label $journalLabel
            $journalStageHitAt = Read-P136JsonStringField -Object $journalRecord -Name 'stageHitAt' -Label $journalLabel
            $journalCutAt = Read-P136JsonStringField -Object $journalRecord -Name 'cutAt' -Label $journalLabel
            $journalExitConfirmedAt = Read-P136JsonStringField -Object $journalRecord -Name 'exitConfirmedAt' -Label $journalLabel
            $journalRoundCompletedAt = Read-P136JsonStringField -Object $journalRecord -Name 'roundCompletedAt' -Label $journalLabel
            $journalExitConfirmed = Read-P136JsonBoolField -Object $journalRecord -Name 'exitConfirmed' -Label $journalLabel
            $journalMarkerDigest = Read-P136JsonStringField -Object $journalRecord -Name 'markerDigest' -Label $journalLabel
            $journalRecordState = Read-P136JsonStringField -Object $journalRecord -Name 'recordState' -Label $journalLabel
            $journalReopenState = Read-P136JsonStringField -Object $journalRecord -Name 'reopenState' -Label $journalLabel
            $journalResult = Read-P136JsonStringField -Object $journalRecord -Name 'result' -Label $journalLabel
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
                $journalRecordState -ne [string]$computed.recordState -or
                $journalReopenState -ne [string]$computed.reopenState -or
                $journalResult -ne [string]$computed.roundVerdict) {
                $journalOk = $false
                Add-P136Failure ('journal record for ' + $journalRoundId + ' disagrees with round.json')
            }
        }
        if ($seenJournal.Keys.Count -ne $computedById.Keys.Count) {
            $journalOk = $false
            Add-P136Failure 'journal and rounds do not cover the same round set'
        }
    }
}

# --- discrimination gate -----------------------------------------------------
$negTotal = 0
$negLost = 0
$posTotal = 0
$posSurvived = 0
foreach ($computed in $computedRounds) {
    if ([string]$computed.stage -eq $script:P136NegativeStage) {
        $negTotal++
        if ([string]$computed.recordState -eq 'absent' -and [string]$computed.reopenState -eq 'absent' -and (-not [bool]$computed.corruption)) {
            $negLost++
        }
    }
    if ([string]$computed.stage -eq $script:P136PositiveStage) {
        $posTotal++
        if ([string]$computed.recordState -eq 'present-complete' -and [string]$computed.reopenState -eq 'present-complete' -and (-not [bool]$computed.corruption)) {
            $posSurvived++
        }
    }
}
$negCellsOk = $true
$posCellsOk = $true
foreach ($class in @('L', 'T')) {
    $negKey = $class + '|' + $script:P136NegativeStage
    $posKey = $class + '|' + $script:P136PositiveStage
    $negCount = 0
    $posCount = 0
    if ($cellNumbers.ContainsKey($negKey)) { $negCount = @($cellNumbers[$negKey]).Count }
    if ($cellNumbers.ContainsKey($posKey)) { $posCount = @($cellNumbers[$posKey]).Count }
    if ($negCount -ne $roundsPerCell) { $negCellsOk = $false }
    if ($posCount -ne $roundsPerCell) { $posCellsOk = $false }
}
# The temp-written-vs-record-linked contrast is a visibility observation
# only: it can tell published from not-yet-published, never durable from
# merely visible. The A7 discrimination gate is therefore recorded as NOT
# ESTABLISHED (gateOk=false) under stop-1 ruling D. The observation counts
# must still be complete and consistent.
$gateOk = $false
$visibilityOk = $negCellsOk -and $posCellsOk -and ($negTotal -eq (2 * $roundsPerCell)) -and ($negLost -eq $negTotal) -and ($negLost -ge 1) -and ($posTotal -eq (2 * $roundsPerCell)) -and ($posSurvived -eq $posTotal)
if (-not $visibilityOk) { Add-P136Failure 'link visibility observation is incomplete or inconsistent' }

# --- aggregate recomputation ------------------------------------------------
$allowedSetOk = $true
$decisionMechanismOk = $true
$corruptionCount = 0
$partialReadableCount = 0
$prebuildOk = $true
$requestSlotOk = $true
$prebuildSetOk = $true
$dirEntriesOk = $true
$stateConsistentOk = $true
$reopenLaunchOk = $true
$reopenTerminalOk = $true
$counterexamples = 0
$visibilityAnomalies = New-Object System.Collections.Generic.List[object]
$invalidRounds = New-Object System.Collections.Generic.List[object]
foreach ($computed in $computedRounds) {
    if (-not [bool]$computed.allowedSetOk) { $allowedSetOk = $false }
    if (($script:P136DecisionStages -contains ([string]$computed.stage)) -and (-not [bool]$computed.mechanismEvidence)) { $decisionMechanismOk = $false }
    if ([bool]$computed.corruption) { $corruptionCount++ }
    if ([bool]$computed.partialReadable) { $partialReadableCount++ }
    if (-not [bool]$computed.stateInspectConsistent) { $stateConsistentOk = $false }
    if (-not [bool]$computed.prebuildReopenOk) { $prebuildOk = $false }
    if (-not [bool]$computed.requestSlotUnchanged) { $requestSlotOk = $false }
    if (-not [bool]$computed.prebuildSetUnchanged) { $prebuildSetOk = $false }
    if (-not [bool]$computed.directoryEntriesUnchanged) { $dirEntriesOk = $false }
    if ([string]$computed.reopenLaunchDurability -ne 'unproven') { $reopenLaunchOk = $false }
    if ([string]$computed.reopenTerminalDurability -ne 'unproven') { $reopenTerminalOk = $false }
    if ([string]$computed.roundVerdict -ne 'ok') {
        $invalidRounds.Add([ordered]@{ roundId = [string]$computed.roundId; class = [string]$computed.class; stage = [string]$computed.stage; reason = 'round verdict is not ok' })
    }
    if ([bool]$computed.sessionBlock) {
        $invalidRounds.Add([ordered]@{ roundId = [string]$computed.roundId; class = [string]$computed.class; stage = [string]$computed.stage; reason = 'session block' })
    }
    $expectedState = Get-P136ExpectedState -Stage ([string]$computed.stage)
    $outside = (-not ([string]$computed.recordState -eq $expectedState -and [string]$computed.reopenState -eq $expectedState))
    # Three-way classification: a durability counterexample requires a VALID
    # round (verdict ok, no session block) whose mechanism actually executed
    # and whose state is still lost/corrupt. Invalid rounds are recorded in
    # their own class and are never counterexamples; without mechanism
    # evidence the same observation on a valid round is only a visibility
    # anomaly (07-r3 H3).
    $validRound = ([string]$computed.roundVerdict -eq 'ok') -and (-not [bool]$computed.sessionBlock)
    # Each valid round contributes AT MOST ONE counterexample or one
    # anomaly: corruption is a subset of the out-of-set classification, so
    # the two checks must not double-count the same round (07-r3 H3).
    $classified = $false
    if ($validRound -and [bool]$computed.stageHit -and $outside) {
        if ([bool]$computed.mechanismEvidence) {
            $counterexamples++
        } else {
            $visibilityAnomalies.Add([ordered]@{ roundId = [string]$computed.roundId; class = [string]$computed.class; stage = [string]$computed.stage; reason = ('state outside the allowed set without mechanism evidence: record=' + [string]$computed.recordState + ' reopen=' + [string]$computed.reopenState + ' want=' + $expectedState) })
        }
        $classified = $true
    }
    if ($validRound -and [bool]$computed.stageHit -and (-not $classified) -and [bool]$computed.corruption) {
        if ([bool]$computed.mechanismEvidence) {
            $counterexamples++
        } else {
            $visibilityAnomalies.Add([ordered]@{ roundId = [string]$computed.roundId; class = [string]$computed.class; stage = [string]$computed.stage; reason = 'corruption without mechanism evidence' })
        }
    }
}

$verdict = 'unresolved'
if ($counterexamples -gt 0) {
    $verdict = 'disproven'
} elseif ($script:P136FailureList.Count -eq 0 -and $coverageOk -and $allowedSetOk -and $decisionMechanismOk -and $gateOk -and
    $corruptionCount -eq 0 -and $partialReadableCount -eq 0 -and $prebuildOk -and $requestSlotOk -and $prebuildSetOk -and $dirEntriesOk -and
    $stateConsistentOk -and $journalOk -and $reopenLaunchOk -and $reopenTerminalOk) {
    $verdict = 'proven'
}
# A disproven claim is only printable on a fully valid archive. Any failure
# collected so far (for example a round claiming mechanism evidence, which is
# rejected by construction) means the input is invalid, and an invalid input
# must never be reported as disproven (07-r3 H3).
if ($verdict -eq 'disproven' -and $script:P136FailureList.Count -gt 0) {
    $verdict = 'unresolved'
}

# --- matrix cross-checks -----------------------------------------------------
$plan = Read-P136JsonFile -Path (Join-Path $Root 'matrix\plan.json') -Label 'matrix/plan.json'
if ($null -eq $plan) {
    Add-P136Failure 'matrix/plan.json is missing or null; plan reconciliation cannot be skipped'
} else {
    if ((Read-P136JsonStringField -Object $plan -Name 'schema' -Label 'matrix/plan.json') -ne 'p136-matrix-plan') { Add-P136Failure 'plan.json schema is not p136-matrix-plan' }
    if ([int](Read-P136JsonIntegerField -Object $plan -Name 'roundsPerCell' -Label 'matrix/plan.json') -ne $roundsPerCell) { Add-P136Failure 'plan.json roundsPerCell disagrees with premise' }
    if ([int](Read-P136JsonIntegerField -Object $plan -Name 'rounds' -Label 'matrix/plan.json') -ne $computedRounds.Count) { Add-P136Failure 'plan.json rounds disagrees with the round count' }
    $planEntriesField = Read-P136JsonArrayField -Object $plan -Name 'entries' -Label 'matrix/plan.json'
    if (-not $planEntriesField.ok) {
        Add-P136Failure 'matrix/plan.json entries are missing or invalid; plan reconciliation cannot be skipped'
    } else {
        $planEntries = $planEntriesField.values
        if ($planEntries.Count -ne $computedRounds.Count) { Add-P136Failure 'plan.json entries count disagrees with the round count' }
        $seenPlan = @{}
        foreach ($entry in $planEntries) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P136Failure ('plan.json entry must be a JSON object, got ' + (Get-P136JsonValueTypeName -Value $entry))
                continue
            }
            $planRoundId = Read-P136JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/plan.json entry'
            if ($seenPlan.ContainsKey($planRoundId)) { Add-P136Failure ('plan.json repeats roundId ' + $planRoundId); continue }
            $seenPlan[$planRoundId] = $true
            if (-not $computedById.ContainsKey($planRoundId)) { Add-P136Failure ('plan.json entry ' + $planRoundId + ' has no round.json'); continue }
            $computed = $computedById[$planRoundId]
            $planEntryLabel = 'plan.json entry ' + $planRoundId
            if ((Read-P136JsonStringField -Object $entry -Name 'class' -Label $planEntryLabel) -ne [string]$computed.class -or
                (Read-P136JsonStringField -Object $entry -Name 'stage' -Label $planEntryLabel) -ne [string]$computed.stage -or
                [int](Read-P136JsonIntegerField -Object $entry -Name 'round' -Label $planEntryLabel) -ne [int]$computed.round -or
                (Read-P136JsonStringField -Object $entry -Name 'requestId' -Label $planEntryLabel) -ne [string]$computed.requestId -or
                (Read-P136JsonStringField -Object $entry -Name 'completionId' -Label $planEntryLabel) -ne [string]$computed.completionId -or
                (Read-P136JsonStringField -Object $entry -Name 'root' -Label $planEntryLabel) -ne [string]$computed.root) {
                Add-P136Failure ('plan.json entry ' + $planRoundId + ' disagrees with round.json')
            }
        }
        foreach ($roundId in $computedById.Keys) {
            if (-not $seenPlan.ContainsKey($roundId)) { Add-P136Failure ('plan.json is missing round ' + $roundId) }
        }
    }
}

$cut = Read-P136JsonFile -Path (Join-Path $Root 'matrix\cut.json') -Label 'matrix/cut.json'
if ($null -eq $cut) {
    Add-P136Failure 'matrix/cut.json is missing or null; cut reconciliation cannot be skipped'
} else {
    if ((Read-P136JsonStringField -Object $cut -Name 'schema' -Label 'matrix/cut.json') -ne 'p136-matrix-cut') { Add-P136Failure 'cut.json schema is not p136-matrix-cut' }
    $cutEntriesField = Read-P136JsonArrayField -Object $cut -Name 'entries' -Label 'matrix/cut.json'
    if (-not $cutEntriesField.ok) {
        Add-P136Failure 'matrix/cut.json entries are missing or invalid; cut reconciliation cannot be skipped'
    } else {
        $cutEntries = $cutEntriesField.values
        if ($cutEntries.Count -ne $computedRounds.Count) { Add-P136Failure 'cut.json entries count disagrees with the round count' }
        $seenCut = @{}
        $seenCutPids = @{}
        foreach ($entry in $cutEntries) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P136Failure ('cut.json entry must be a JSON object, got ' + (Get-P136JsonValueTypeName -Value $entry))
                continue
            }
            $cutRoundId = Read-P136JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/cut.json entry'
            if ($seenCut.ContainsKey($cutRoundId)) { Add-P136Failure ('cut.json repeats roundId ' + $cutRoundId); continue }
            $seenCut[$cutRoundId] = $true
            if (-not $computedById.ContainsKey($cutRoundId)) { Add-P136Failure ('cut.json entry ' + $cutRoundId + ' has no round.json'); continue }
            $computed = $computedById[$cutRoundId]
            $cutEntryLabel = 'cut.json entry ' + $cutRoundId
            $cutExitConfirmed = Read-P136JsonBoolField -Object $entry -Name 'exitConfirmed' -Label $cutEntryLabel
            $cutStageHit = Read-P136JsonBoolField -Object $entry -Name 'stageHit' -Label $cutEntryLabel
            $cutChildPid = [int](Read-P136JsonIntegerField -Object $entry -Name 'childPid' -Label $cutEntryLabel)
            $cutMarkerDigest = Read-P136JsonStringField -Object $entry -Name 'markerDigest' -Label $cutEntryLabel
            $cutMarkerStage = Read-P136JsonStringField -Object $entry -Name 'markerStage' -Label $cutEntryLabel
            # The child pid must be bound to the round's machine evidence: the
            # marker digest, a confirmed helper exit and the pid chain marker
            # pid -> round childPid -> cut childPid (07-r3 M1 r4). A positive
            # unique pid that does not match the marker pid and the round
            # childPid is rejected.
            $cutPidBound = ($cutChildPid -eq [int]$computed.childPid) -and ($cutChildPid -eq [int]$computed.markerPid)
            $cutEvidenceBound = ($cutMarkerDigest -eq [string]$computed.markerDigest) -and $cutExitConfirmed -and $cutStageHit -and $cutPidBound
            if ($cutChildPid -le 0) {
                Add-P136Failure ('cut.json entry ' + $cutRoundId + ' childPid must be a positive process id, got ' + $cutChildPid)
            } elseif ($seenCutPids.ContainsKey([int]$cutChildPid)) {
                Add-P136Failure ('cut.json repeats childPid ' + $cutChildPid + ' across rounds')
            } elseif (-not $cutEvidenceBound) {
                Add-P136Failure ('cut.json entry ' + $cutRoundId + ' childPid is not bound to the round marker and exit evidence')
            } else {
                $seenCutPids[[int]$cutChildPid] = $true
            }
            if ($cutMarkerStage -ne [string]$computed.stage) {
                Add-P136Failure ('cut.json entry ' + $cutRoundId + ' markerStage ' + $cutMarkerStage + ' disagrees with round stage ' + [string]$computed.stage)
            }
            if ((Read-P136JsonStringField -Object $entry -Name 'class' -Label $cutEntryLabel) -ne [string]$computed.class -or
                (Read-P136JsonStringField -Object $entry -Name 'stage' -Label $cutEntryLabel) -ne [string]$computed.stage -or
                [int](Read-P136JsonIntegerField -Object $entry -Name 'round' -Label $cutEntryLabel) -ne [int]$computed.round -or
                (Read-P136JsonStringField -Object $entry -Name 'stageHitAt' -Label $cutEntryLabel) -ne [string]$computed.stageHitAt -or
                (Read-P136JsonStringField -Object $entry -Name 'cutAt' -Label $cutEntryLabel) -ne [string]$computed.cutAt -or
                (Read-P136JsonStringField -Object $entry -Name 'exitConfirmedAt' -Label $cutEntryLabel) -ne [string]$computed.exitConfirmedAt -or
                (Read-P136JsonStringField -Object $entry -Name 'roundCompletedAt' -Label $cutEntryLabel) -ne [string]$computed.roundCompletedAt -or
                (-not $cutExitConfirmed) -or
                (Read-P136JsonStringField -Object $entry -Name 'markerDigest' -Label $cutEntryLabel) -ne [string]$computed.markerDigest -or
                (-not $cutStageHit)) {
                Add-P136Failure ('cut.json entry ' + $cutRoundId + ' disagrees with round.json')
            }
            $cutTargetRecord = Read-P136JsonStringField -Object $entry -Name 'targetRecord' -Label $cutEntryLabel
            $expectedCutTarget = Get-P136ExpectedTargetRecord -Class ([string]$computed.class) -RequestId ([string]$computed.requestId)
            if ($cutTargetRecord -ne $expectedCutTarget) { Add-P136Failure ('cut.json entry ' + $cutRoundId + ' targetRecord disagrees with recomputation') }
        }
        foreach ($roundId in $computedById.Keys) {
            if (-not $seenCut.ContainsKey($roundId)) { Add-P136Failure ('cut.json is missing round ' + $roundId) }
        }
    }
}

$reconcile = Read-P136JsonFile -Path (Join-Path $Root 'matrix\reconcile.json') -Label 'matrix/reconcile.json'
if ($null -eq $reconcile) {
    Add-P136Failure 'matrix/reconcile.json is missing or null; reconciliation cannot be skipped'
} else {
    if ((Read-P136JsonStringField -Object $reconcile -Name 'schema' -Label 'matrix/reconcile.json') -ne 'p136-matrix-reconcile') { Add-P136Failure 'reconcile.json schema is not p136-matrix-reconcile' }
    $reconcileRoundsField = Read-P136JsonArrayField -Object $reconcile -Name 'rounds' -Label 'matrix/reconcile.json'
    if (-not $reconcileRoundsField.ok) {
        Add-P136Failure 'matrix/reconcile.json rounds are missing or invalid; reconciliation cannot be skipped'
    } else {
        $reconcileRounds = $reconcileRoundsField.values
        if ($reconcileRounds.Count -ne $computedRounds.Count) { Add-P136Failure 'reconcile.json rounds count disagrees with the round count' }
        $seenReconcile = @{}
        foreach ($entry in $reconcileRounds) {
            if (-not ($entry -is [System.Management.Automation.PSCustomObject])) {
                Add-P136Failure ('reconcile.json entry must be a JSON object, got ' + (Get-P136JsonValueTypeName -Value $entry))
                continue
            }
            $reconcileRoundId = Read-P136JsonStringField -Object $entry -Name 'roundId' -Label 'matrix/reconcile.json entry'
            if ($seenReconcile.ContainsKey($reconcileRoundId)) { Add-P136Failure ('reconcile.json repeats roundId ' + $reconcileRoundId); continue }
            $seenReconcile[$reconcileRoundId] = $true
            if (-not $computedById.ContainsKey($reconcileRoundId)) { Add-P136Failure ('reconcile.json entry ' + $reconcileRoundId + ' has no round.json'); continue }
            $computed = $computedById[$reconcileRoundId]
            $reconcileLabel = 'reconcile.json entry ' + $reconcileRoundId
            $reconcileMechanism = Read-P136JsonBoolField -Object $entry -Name 'mechanismEvidence' -Label $reconcileLabel
            $reconcileAllowed = Read-P136JsonBoolField -Object $entry -Name 'allowedSetOk' -Label $reconcileLabel
            if ((Read-P136JsonStringField -Object $entry -Name 'class' -Label $reconcileLabel) -ne [string]$computed.class -or
                (Read-P136JsonStringField -Object $entry -Name 'stage' -Label $reconcileLabel) -ne [string]$computed.stage -or
                [int](Read-P136JsonIntegerField -Object $entry -Name 'round' -Label $reconcileLabel) -ne [int]$computed.round -or
                (Read-P136JsonStringField -Object $entry -Name 'recordState' -Label $reconcileLabel) -ne [string]$computed.recordState -or
                (Read-P136JsonStringField -Object $entry -Name 'reopenState' -Label $reconcileLabel) -ne [string]$computed.reopenState -or
                $reconcileMechanism -ne [bool]$computed.mechanismEvidence -or
                $reconcileAllowed -ne [bool]$computed.allowedSetOk -or
                (Read-P136JsonStringField -Object $entry -Name 'roundVerdict' -Label $reconcileLabel) -ne [string]$computed.roundVerdict) {
                Add-P136Failure ('reconcile.json entry ' + $reconcileRoundId + ' disagrees with round.json')
            }
        }
    }
    $summary = Get-P136Prop -Object $reconcile -Name 'summary' -Default $null
    if ($null -eq $summary) {
        Add-P136Failure 'reconcile.json summary is missing'
    } elseif (-not ($summary -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure ('reconcile.json summary must be a JSON object, got ' + (Get-P136JsonValueTypeName -Value $summary))
    } else {
        if ([int](Read-P136JsonIntegerField -Object $summary -Name 'rounds' -Label 'reconcile.json summary') -ne $computedRounds.Count) { Add-P136Failure 'reconcile.json summary rounds disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'allowedSetOk' -Label 'reconcile.json summary') -ne $allowedSetOk) { Add-P136Failure 'reconcile.json summary allowedSetOk disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'decisionCellsMechanismOk' -Label 'reconcile.json summary') -ne $decisionMechanismOk) { Add-P136Failure 'reconcile.json summary decisionCellsMechanismOk disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'discriminationGateOk' -Label 'reconcile.json summary') -ne $gateOk) { Add-P136Failure 'reconcile.json summary discriminationGateOk disagrees' }
        if ([int](Read-P136JsonIntegerField -Object $summary -Name 'corruption' -Label 'reconcile.json summary') -ne $corruptionCount) { Add-P136Failure 'reconcile.json summary corruption disagrees' }
        if ([int](Read-P136JsonIntegerField -Object $summary -Name 'partialReadable' -Label 'reconcile.json summary') -ne $partialReadableCount) { Add-P136Failure 'reconcile.json summary partialReadable disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'prebuildReopenOk' -Label 'reconcile.json summary') -ne $prebuildOk) { Add-P136Failure 'reconcile.json summary prebuildReopenOk disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'requestSlotUnchanged' -Label 'reconcile.json summary') -ne $requestSlotOk) { Add-P136Failure 'reconcile.json summary requestSlotUnchanged disagrees' }
        if ((Read-P136JsonBoolField -Object $summary -Name 'journalChainOk' -Label 'reconcile.json summary') -ne $journalOk) { Add-P136Failure 'reconcile.json summary journalChainOk disagrees' }
    }
}

$verdictDoc = Read-P136JsonFile -Path (Join-Path $Root 'matrix\verdict.json') -Label 'matrix/verdict.json'
if ($null -eq $verdictDoc) {
    Add-P136Failure 'matrix/verdict.json is missing or null; verdict reconciliation cannot be skipped'
} else {
    if ((Read-P136JsonStringField -Object $verdictDoc -Name 'schema' -Label 'matrix/verdict.json') -ne 'p136-matrix-verdict') { Add-P136Failure 'matrix/verdict.json schema is not p136-matrix-verdict' }
    $verdictRecorded = Read-P136JsonStringField -Object $verdictDoc -Name 'verdict' -Label 'matrix/verdict.json'
    if ($verdictRecorded -ne $verdict) {
        Add-P136Failure ('matrix/verdict.json verdict ' + $verdictRecorded + ' disagrees with recomputed verdict ' + $verdict)
    }
    if ([int](Read-P136JsonIntegerField -Object $verdictDoc -Name 'rounds' -Label 'matrix/verdict.json') -ne $computedRounds.Count) { Add-P136Failure 'matrix/verdict.json rounds disagrees' }
    if ([int](Read-P136JsonIntegerField -Object $verdictDoc -Name 'cells' -Label 'matrix/verdict.json') -ne $premiseCells) { Add-P136Failure 'matrix/verdict.json cells disagrees' }
    if ([int](Read-P136JsonIntegerField -Object $verdictDoc -Name 'roundsPerCell' -Label 'matrix/verdict.json') -ne $roundsPerCell) { Add-P136Failure 'matrix/verdict.json roundsPerCell disagrees' }
    if ((Read-P136JsonStringField -Object $verdictDoc -Name 'premise' -Label 'matrix/verdict.json') -ne $premiseText) { Add-P136Failure 'matrix/verdict.json premise disagrees with premise.json' }
    if ((Read-P136JsonStringField -Object $verdictDoc -Name 'mechanismNote' -Label 'matrix/verdict.json') -ne $premiseMechanismNote) { Add-P136Failure 'matrix/verdict.json mechanismNote disagrees with premise.json' }
    if ((Read-P136JsonBoolField -Object $verdictDoc -Name 'allowedSetOk' -Label 'matrix/verdict.json') -ne $allowedSetOk) { Add-P136Failure 'matrix/verdict.json allowedSetOk disagrees' }
    if ((Read-P136JsonBoolField -Object $verdictDoc -Name 'decisionCellsMechanismOk' -Label 'matrix/verdict.json') -ne $decisionMechanismOk) { Add-P136Failure 'matrix/verdict.json decisionCellsMechanismOk disagrees' }
    if ((Read-P136JsonBoolField -Object $verdictDoc -Name 'journalChainOk' -Label 'matrix/verdict.json') -ne $journalOk) { Add-P136Failure 'matrix/verdict.json journalChainOk disagrees' }
    if ([int](Read-P136JsonIntegerField -Object $verdictDoc -Name 'counterexamples' -Label 'matrix/verdict.json') -ne $counterexamples) { Add-P136Failure 'matrix/verdict.json counterexamples disagrees' }
    $gate = Get-P136Prop -Object $verdictDoc -Name 'discriminationGate' -Default $null
    if ($null -eq $gate -or -not ($gate -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure 'matrix/verdict.json discriminationGate is missing or not an object'
    } else {
        if ((Read-P136JsonBoolField -Object $gate -Name 'ok' -Label 'matrix/verdict.json discriminationGate') -ne $gateOk) { Add-P136Failure 'matrix/verdict.json discriminationGate.ok disagrees with the not-established gate' }
        if ((Read-P136JsonBoolField -Object $gate -Name 'established' -Label 'matrix/verdict.json discriminationGate') -ne $false) { Add-P136Failure 'matrix/verdict.json discriminationGate.established must be false' }
        $observation = Get-P136Prop -Object $gate -Name 'visibilityObservation' -Default $null
        if ($null -eq $observation -or -not ($observation -is [System.Management.Automation.PSCustomObject])) {
            Add-P136Failure 'matrix/verdict.json visibilityObservation is missing or not an object'
        } else {
            if ((Read-P136JsonStringField -Object $observation -Name 'negativeControlStage' -Label 'matrix/verdict.json visibilityObservation') -ne $script:P136NegativeStage) { Add-P136Failure 'matrix/verdict.json visibilityObservation.negativeControlStage disagrees' }
            if ([int](Read-P136JsonIntegerField -Object $observation -Name 'negativeControlTotal' -Label 'matrix/verdict.json visibilityObservation') -ne $negTotal) { Add-P136Failure 'matrix/verdict.json visibilityObservation.negativeControlTotal disagrees' }
            if ([int](Read-P136JsonIntegerField -Object $observation -Name 'negativeControlLost' -Label 'matrix/verdict.json visibilityObservation') -ne $negLost) { Add-P136Failure 'matrix/verdict.json visibilityObservation.negativeControlLost disagrees' }
            if ((Read-P136JsonStringField -Object $observation -Name 'positiveControlStage' -Label 'matrix/verdict.json visibilityObservation') -ne $script:P136PositiveStage) { Add-P136Failure 'matrix/verdict.json visibilityObservation.positiveControlStage disagrees' }
            if ([int](Read-P136JsonIntegerField -Object $observation -Name 'positiveControlTotal' -Label 'matrix/verdict.json visibilityObservation') -ne $posTotal) { Add-P136Failure 'matrix/verdict.json visibilityObservation.positiveControlTotal disagrees' }
            if ([int](Read-P136JsonIntegerField -Object $observation -Name 'positiveControlSurvived' -Label 'matrix/verdict.json visibilityObservation') -ne $posSurvived) { Add-P136Failure 'matrix/verdict.json visibilityObservation.positiveControlSurvived disagrees' }
            if ([string]::IsNullOrWhiteSpace((Read-P136JsonStringField -Object $observation -Name 'note' -Label 'matrix/verdict.json visibilityObservation'))) { Add-P136Failure 'matrix/verdict.json visibilityObservation.note must be non-empty' }
        }
    }
    $verdictAnomaliesField = Read-P136JsonArrayField -Object $verdictDoc -Name 'visibilityAnomalies' -Label 'matrix/verdict.json'
    if (-not $verdictAnomaliesField.ok) {
        Add-P136Failure 'matrix/verdict.json visibilityAnomalies is missing or invalid'
    } elseif ($verdictAnomaliesField.values.Count -ne $visibilityAnomalies.Count) {
        Add-P136Failure ('matrix/verdict.json visibilityAnomalies has ' + $verdictAnomaliesField.values.Count + ' entries, recomputation has ' + $visibilityAnomalies.Count)
    } else {
        for ($i = 0; $i -lt $visibilityAnomalies.Count; $i++) {
            $recordedRef = $verdictAnomaliesField.values[$i]
            $computedRef = $visibilityAnomalies[$i]
            if ([string](Read-P136JsonStringField -Object $recordedRef -Name 'roundId' -Label 'matrix/verdict.json visibilityAnomalies') -ne [string]$computedRef.roundId -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'class' -Label 'matrix/verdict.json visibilityAnomalies') -ne [string]$computedRef.class -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'stage' -Label 'matrix/verdict.json visibilityAnomalies') -ne [string]$computedRef.stage -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'reason' -Label 'matrix/verdict.json visibilityAnomalies') -ne [string]$computedRef.reason) {
                Add-P136Failure ('matrix/verdict.json visibilityAnomalies entry ' + $i + ' disagrees with the recomputation')
            }
        }
    }
    $verdictInvalidField = Read-P136JsonArrayField -Object $verdictDoc -Name 'invalidRounds' -Label 'matrix/verdict.json'
    if (-not $verdictInvalidField.ok) {
        Add-P136Failure 'matrix/verdict.json invalidRounds is missing or invalid'
    } elseif ($verdictInvalidField.values.Count -ne $invalidRounds.Count) {
        Add-P136Failure ('matrix/verdict.json invalidRounds has ' + $verdictInvalidField.values.Count + ' entries, recomputation has ' + $invalidRounds.Count)
    } else {
        for ($i = 0; $i -lt $invalidRounds.Count; $i++) {
            $recordedRef = $verdictInvalidField.values[$i]
            $computedRef = $invalidRounds[$i]
            if ([string](Read-P136JsonStringField -Object $recordedRef -Name 'roundId' -Label 'matrix/verdict.json invalidRounds') -ne [string]$computedRef.roundId -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'class' -Label 'matrix/verdict.json invalidRounds') -ne [string]$computedRef.class -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'stage' -Label 'matrix/verdict.json invalidRounds') -ne [string]$computedRef.stage -or
                [string](Read-P136JsonStringField -Object $recordedRef -Name 'reason' -Label 'matrix/verdict.json invalidRounds') -ne [string]$computedRef.reason) {
                Add-P136Failure ('matrix/verdict.json invalidRounds entry ' + $i + ' disagrees with the recomputation')
            }
        }
    }
    $invariantsDoc = Get-P136Prop -Object $verdictDoc -Name 'globalInvariants' -Default $null
    if ($null -eq $invariantsDoc -or -not ($invariantsDoc -is [System.Management.Automation.PSCustomObject])) {
        Add-P136Failure 'matrix/verdict.json globalInvariants is missing or not an object'
    } else {
        if ([int](Read-P136JsonIntegerField -Object $invariantsDoc -Name 'corruption' -Label 'matrix/verdict.json globalInvariants') -ne $corruptionCount) { Add-P136Failure 'matrix/verdict.json corruption disagrees' }
        if ([int](Read-P136JsonIntegerField -Object $invariantsDoc -Name 'partialReadable' -Label 'matrix/verdict.json globalInvariants') -ne $partialReadableCount) { Add-P136Failure 'matrix/verdict.json partialReadable disagrees' }
        if ((Read-P136JsonBoolField -Object $invariantsDoc -Name 'prebuildReopenOk' -Label 'matrix/verdict.json globalInvariants') -ne $prebuildOk) { Add-P136Failure 'matrix/verdict.json prebuildReopenOk disagrees' }
        if ((Read-P136JsonBoolField -Object $invariantsDoc -Name 'requestSlotUnchanged' -Label 'matrix/verdict.json globalInvariants') -ne $requestSlotOk) { Add-P136Failure 'matrix/verdict.json requestSlotUnchanged disagrees' }
        if ((Read-P136JsonBoolField -Object $invariantsDoc -Name 'prebuildSetUnchanged' -Label 'matrix/verdict.json globalInvariants') -ne $prebuildSetOk) { Add-P136Failure 'matrix/verdict.json prebuildSetUnchanged disagrees' }
        if ((Read-P136JsonBoolField -Object $invariantsDoc -Name 'directoryEntriesUnchanged' -Label 'matrix/verdict.json globalInvariants') -ne $dirEntriesOk) { Add-P136Failure 'matrix/verdict.json directoryEntriesUnchanged disagrees' }
        if ((Read-P136JsonBoolField -Object $invariantsDoc -Name 'stateInspectConsistent' -Label 'matrix/verdict.json globalInvariants') -ne $stateConsistentOk) { Add-P136Failure 'matrix/verdict.json stateInspectConsistent disagrees' }
        if ((Read-P136JsonStringField -Object $invariantsDoc -Name 'reopenLaunchDurability' -Label 'matrix/verdict.json globalInvariants') -ne 'unproven') { Add-P136Failure 'matrix/verdict.json reopenLaunchDurability disagrees' }
        if ((Read-P136JsonStringField -Object $invariantsDoc -Name 'reopenTerminalDurability' -Label 'matrix/verdict.json globalInvariants') -ne 'unproven') { Add-P136Failure 'matrix/verdict.json reopenTerminalDurability disagrees' }
    }
    $failuresField = Read-P136JsonArrayField -Object $verdictDoc -Name 'failures' -Label 'matrix/verdict.json'
    if (-not $failuresField.ok) {
        Add-P136Failure 'matrix/verdict.json failures is missing or invalid'
    } elseif ($failuresField.values.Count -ne 0) {
        Add-P136Failure ('matrix/verdict.json records ' + $failuresField.values.Count + ' failures')
    }
}

# --- expected final state (stop-1 ruling D = honest unresolved) --------------
# Defensive gate: failures collected after the verdict was computed (matrix
# cross-checks) must also keep an invalid archive from being reported as
# disproven (07-r3 H3).
if ($verdict -eq 'disproven' -and $script:P136FailureList.Count -gt 0) {
    $verdict = 'unresolved'
}
if ($verdict -ne 'unresolved') {
    Add-P136Failure ('recomputed verdict is ' + $verdict + ', want unresolved (mechanism evidence is missing by construction)')
}
if ($decisionMechanismOk) {
    Add-P136Failure 'decisionCellsMechanismOk is true, want false: the plain link path is not a contract-recognized persistence mechanism'
}
if ($counterexamples -ne 0) {
    Add-P136Failure ('counterexamples = ' + $counterexamples + ', want 0')
}
if (-not $allowedSetOk) { Add-P136Failure 'allowedSetOk is false, want true' }
if ($gateOk) { Add-P136Failure 'discrimination gate must be recorded as NOT established (ok=false); visibility is an observation only' }
if ($visibilityAnomalies.Count -ne 0) { Add-P136Failure ('visibility anomalies = ' + $visibilityAnomalies.Count + ', want 0') }
if ($invalidRounds.Count -ne 0) { Add-P136Failure ('invalid rounds = ' + $invalidRounds.Count + ', want 0') }
if ($corruptionCount -ne 0) { Add-P136Failure ('corruption = ' + $corruptionCount + ', want 0') }
if ($partialReadableCount -ne 0) { Add-P136Failure ('partialReadable = ' + $partialReadableCount + ', want 0') }
if (-not $prebuildOk) { Add-P136Failure 'prebuildReopenOk is false, want true' }
if (-not $requestSlotOk) { Add-P136Failure 'requestSlotUnchanged is false, want true' }
if (-not $prebuildSetOk) { Add-P136Failure 'prebuildSetUnchanged is false, want true' }
if (-not $dirEntriesOk) { Add-P136Failure 'directoryEntriesUnchanged is false, want true' }
if (-not $stateConsistentOk) { Add-P136Failure 'stateInspectConsistent is false, want true' }
if (-not $journalOk) { Add-P136Failure 'journalChainOk is false, want true' }
if (-not $prebuildOk -or -not $requestSlotOk -or -not $stateConsistentOk) { }
if (-not $reopenLaunchOk) { Add-P136Failure 'reopenLaunchDurability is not unproven in every round' }
if (-not $reopenTerminalOk) { Add-P136Failure 'reopenTerminalDurability is not unproven in every round' }

foreach ($computed in $computedRounds) {
    Write-Output ('ROUND {0} class={1} stage={2} record={3} reopen={4} mechanism={5} allowed={6} verdict={7}' -f `
            [string]$computed.roundId, [string]$computed.class, [string]$computed.stage, [string]$computed.recordState,
            [string]$computed.reopenState, [bool]$computed.mechanismEvidence, [bool]$computed.allowedSetOk, [string]$computed.roundVerdict)
}
Write-Output ('SUMMARY rounds={0} cells={1} roundsPerCell={2} allowedSetOk={3} decisionCellsMechanismOk={4} gateOk={5} visibilityObservation(negativeLost={6}/{7} positiveSurvived={8}/{9}) visibilityAnomalies={10} invalidRounds={11} corruption={12} partialReadable={13} prebuildReopenOk={14} requestSlotUnchanged={15} prebuildSetUnchanged={16} stateInspectConsistent={17} journalChainOk={18} counterexamples={19} verdict={20}' -f `
        $computedRounds.Count, $premiseCells, $roundsPerCell, $allowedSetOk, $decisionMechanismOk, $gateOk,
        $negLost, $negTotal, $posSurvived, $posTotal, $visibilityAnomalies.Count, $invalidRounds.Count,
        $corruptionCount, $partialReadableCount, $prebuildOk, $requestSlotOk, $prebuildSetOk,
        $stateConsistentOk, $journalOk, $counterexamples, $verdict)
foreach ($failure in $script:P136FailureList) {
    Write-Output ('FAIL ' + $failure)
}
if ($script:P136FailureList.Count -eq 0 -and $verdict -eq 'unresolved' -and (-not $decisionMechanismOk) -and $counterexamples -eq 0) {
    Write-Output 'GET-P136-VERDICT: PASS'
    exit 0
}
Write-Output 'GET-P136-VERDICT: FAIL'
exit 1
