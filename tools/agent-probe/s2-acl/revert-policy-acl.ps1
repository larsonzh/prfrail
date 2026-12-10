# P116 S2-ACL-PROVISION: revert the ACL provisioning and prove zero difference against the baseline.
#
# Restores every recorded object's DACL to the baseline spelling (the exact inverse of
# apply) and then compares, per slot, EXISTENCE, DACL PRESENCE (a null DACL must never
# protection flag (the `D:` spelling for an empty one). apply only ever writes
# explicit ACEs, so the exact inverse is the explicit DACL; the inherited part is
# re-materialised by Windows from the restored parent chain, and a full-descriptor
# verdict would fail on an inherited ACE set captured before the tree was sealed
# (P118 root cause). Full-descriptor differences stay in rawDiffLines as evidence.
# Any verdict difference is a failure: "revert could not restore" is never reported
# as success. Pair with apply-policy-acl.ps1. Run elevated.
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$RunRoot,
    [string]$AccountName = '',
    [string]$SubjectSid = '',
    [string]$BaseDir = ''
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'p116-acl-lib.ps1')

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
if ([string]::IsNullOrWhiteSpace($BaseDir)) {
    $BaseDir = Join-Path $repoRoot 'tmp\P116-S2-ACL-PROVISION\state'
}
$baselinePath = Join-Path $BaseDir 'baseline.json'
$resultPath = Join-Path $BaseDir 'revert-result.json'
$diffPath = Join-Path $BaseDir 'revert-diff.txt'
$steps = New-Object System.Collections.Generic.List[object]

function Add-P116Step([string]$Name, [string]$Detail) {
    $script:steps.Add([pscustomobject]@{ name = $Name; detail = $Detail; at = (Get-Date).ToUniversalTime().ToString('o') })
}

# True when the descriptor carries a DACL section at all. A null DACL and an empty
# DACL both render an empty access list, so only the descriptor itself can tell them
# apart - a null DACL grants everyone full control and must never pass as an empty one.
# An unparseable descriptor throws: the verdict is fail-closed by construction.
function Test-P116DaclPresent {
    param([string]$Sddl)
    # A blank descriptor must fail closed. Measured on this host, an EMPTY string does
    # NOT make RawSecurityDescriptor throw - it parses as a descriptor with a null DACL -
    # so the refusal has to be explicit; unparseable input still throws below.
    if ([string]::IsNullOrWhiteSpace($Sddl)) {
        throw 'the recorded security descriptor is empty; the DACL presence cannot be judged'
    }
    try {
        $descriptor = New-Object System.Security.AccessControl.RawSecurityDescriptor($Sddl)
    } catch {
        throw ('the recorded security descriptor could not be parsed: ' + $_.Exception.Message)
    }
    return ($null -ne $descriptor.DiscretionaryAcl)
}

$result = [pscustomobject]@{ ok = $false; subjectSid = ''; diffLines = @(); failureLines = @(); steps = $steps; error = '' }
try {
    Assert-P116Admin
    Add-P116Step 'admin' 'elevated token confirmed (TokenElevation)'

    $runRootFull = Get-P116NormalizedPath -Path $RunRoot
    if (-not (Test-Path -LiteralPath $baselinePath)) {
        throw ('no baseline found at {0}; revert cannot prove restoral' -f $baselinePath)
    }
    $baseline = Read-P116JsonFile -Path $baselinePath
    if ($baseline.runRootPath.TrimEnd('\', '/') -ne $runRootFull.TrimEnd('\', '/')) {
        throw ('the recorded baseline belongs to run root {0}, not {1}; use a separate -BaseDir' -f $baseline.runRootPath, $runRootFull)
    }
    $hasAccount = -not [string]::IsNullOrWhiteSpace($AccountName)
    $hasSid = -not [string]::IsNullOrWhiteSpace($SubjectSid)
    if ($hasAccount -or $hasSid) {
        $sid = Resolve-P116SubjectSid -AccountName $AccountName -SubjectSid $SubjectSid
        if ($sid.Value -ne $baseline.subjectSid) {
            throw ('the requested subject {0} is not the baseline subject {1}' -f $sid.Value, $baseline.subjectSid)
        }
    }
    Add-P116Step 'baseline' ('loaded ' + $baselinePath)

    # Every restorable path must still be inside the recorded run root, and the run
    # root itself must be exactly the recorded one. A baseline slot that drifted (a
    # moved directory, a rewritten baseline) must not direct a DACL write outside the
    # provisioned tree.
    $rootFull = (Get-P116NormalizedPath -Path $baseline.runRootPath)
    $rootPrefix = $rootFull + [System.IO.Path]::DirectorySeparatorChar
    foreach ($slot in $baseline.objects) {
        $slotFull = (Get-P116NormalizedPath -Path $slot.path)
        if ($slot.role -eq 'run-root') {
            if ($slotFull -ne $rootFull) {
                throw ('the run-root slot {0} is not the recorded run root {1}' -f $slotFull, $rootFull)
            }
            continue
        }
        if ($slotFull -eq $rootFull) {
            throw ('the {0} slot must not be the run root itself' -f $slot.role)
        }
        if (-not ($slotFull + [System.IO.Path]::DirectorySeparatorChar).StartsWith($rootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw ('the {0} slot {1} escapes the recorded run root {2}' -f $slot.role, $slotFull, $rootFull)
        }
    }

    $restoreFailures = New-Object System.Collections.Generic.List[string]
    foreach ($slot in $baseline.objects) {
        if ($slot.role -eq 'control') {
            # The control directory is observed only; writing its DACL back would be a
            # change the provisioning never made.
            continue
        }
        $exists = Test-Path -LiteralPath $slot.path
        if ([bool]$slot.exists -ne $exists) {
            $restoreFailures.Add(('{0}: existence-changed' -f $slot.role))
            continue
        }
        if (-not $exists) {
            continue
        }
        $isDirectory = ($slot.kind -eq 'dir')
        Invoke-P116RestoreDacl -Path $slot.path -IsDirectory $isDirectory -DaclSddl $slot.dacl
        Add-P116Step ('restore-' + $slot.role) 'dacl restored from baseline'
    }

    $workspacePath = ''
    $workspaceSlots = @($baseline.objects | Where-Object { $_.role -eq 'workspace' })
    if ($workspaceSlots.Count -gt 0) {
        $workspacePath = $workspaceSlots[0].path
    }
    $controlPath = ''
    $controlSlots = @($baseline.objects | Where-Object { $_.role -eq 'control' })
    if ($controlSlots.Count -gt 0) {
        $controlPath = $controlSlots[0].path
    }

    $current = New-P116Snapshot -RunRoot $baseline.runRootPath -PolicyDirectory $baseline.policyDirectory `
        -ArtifactPaths @($baseline.objects | Where-Object { $_.role -eq 'artifact' } | ForEach-Object { $_.path }) `
        -AnchorPaths @($baseline.objects | Where-Object { $_.role -eq 'anchor' } | ForEach-Object { $_.path }) `
        -WorkspacePath $workspacePath `
        -ControlPath $controlPath `
        -SubjectAccount $baseline.subjectAccount `
        -SubjectSid (New-Object System.Security.Principal.SecurityIdentifier($baseline.subjectSid))

    # Identity gates and full-descriptor evidence. Compare-P116Snapshot still refuses a
    # foreign run root / subject, but its differences are INFORMATION only: the verdict
    # is the explicit DACL below.
    $descriptorDifferences = @(Compare-P116Snapshot -Baseline $baseline -Current $current)

    # Verdict = existence + the explicit DACL (protection flag included; an empty one
    # renders as `D:`). The inherited part is re-materialised by Windows from the
    # restored parent chain, so a full-descriptor verdict would fail on an inherited
    # ACE set captured before the tree was sealed (P118 root cause). A difference line
    # carries the current inherited (ID) ACE count for the slot so the two calibers
    # stay distinguishable in the evidence.
    $differences = New-Object System.Collections.Generic.List[string]
    $currentByKey = @{}
    foreach ($currentSlot in $current.objects) {
        $currentByKey[$currentSlot.role + '|' + $currentSlot.path] = $currentSlot
    }
    foreach ($baseSlot in $baseline.objects) {
        $key = $baseSlot.role + '|' + $baseSlot.path
        if (-not $currentByKey.ContainsKey($key)) {
            $differences.Add(('{0}: object-missing' -f $baseSlot.role))
            continue
        }
        $currentSlot = $currentByKey[$key]
        if ([bool]$baseSlot.exists -ne [bool]$currentSlot.exists) {
            $differences.Add(('{0}: existence-changed' -f $baseSlot.role))
            continue
        }
        if (-not $baseSlot.exists) {
            continue
        }
        # A null DACL (no `D:` section at all) and an empty DACL (`D:`) both render an
        # empty access list, so the explicit spelling alone cannot tell them apart and a
        # null DACL - which grants everyone full control - would slip through. The
        # presence parity is read from the two full descriptors the snapshot already
        # carries, so no baseline schema change is needed.
        $baseHasDacl = Test-P116DaclPresent -Sddl ([string]$baseSlot.sddl)
        $currentHasDacl = Test-P116DaclPresent -Sddl ([string]$currentSlot.sddl)
        if ($baseHasDacl -ne $currentHasDacl) {
            $differences.Add(('{0}: dacl-presence-changed (path={1})' -f $baseSlot.role, $baseSlot.path))
            continue
        }
        $isDirectory = ($baseSlot.kind -eq 'dir')
        $inheritedCount = -1
        try {
            $inheritedCount = @((Get-Acl -LiteralPath $baseSlot.path).GetAccessRules($false, $true, [System.Security.Principal.SecurityIdentifier])).Count
        } catch {
            $inheritedCount = -1
        }
        $currentDacl = Get-P116ExplicitDaclSddl -Path $baseSlot.path -IsDirectory $isDirectory
        if ([string]$currentDacl -ne [string]$baseSlot.dacl) {
            $differences.Add(('{0}: explicit-dacl-changed (path={1}, inherited-aces={2})' -f $baseSlot.role, $baseSlot.path, $inheritedCount))
        }
    }

    # Full-descriptor differences stay in the evidence, in both spellings: raw and with
    # the AI control flag normalized away. They are informational, never the verdict.
    $rawDifferences = New-Object System.Collections.Generic.List[string]
    foreach ($baseSlot in $baseline.objects) {
        if (-not $baseSlot.exists) {
            continue
        }
        foreach ($currentSlot in $current.objects) {
            if (($currentSlot.role -eq $baseSlot.role) -and ($currentSlot.path -eq $baseSlot.path)) {
                if ([string]$baseSlot.sddl -ne [string]$currentSlot.sddl) {
                    $rawDifferences.Add(('{0}: raw-sddl-differs' -f $baseSlot.role))
                }
                if ((Get-P116ComparableSddl -Sddl ([string]$baseSlot.sddl)) -ne (Get-P116ComparableSddl -Sddl ([string]$currentSlot.sddl))) {
                    $rawDifferences.Add(('{0}: comparable-sddl-differs (informational)' -f $baseSlot.role))
                }
                break
            }
        }
    }
    foreach ($descriptorLine in $descriptorDifferences) {
        $rawDifferences.Add(('snapshot|' + $descriptorLine))
    }
    $failureLines = @($restoreFailures.ToArray()) + @($differences.ToArray())

    $diffText = 'restoral: zero-difference'
    if ($failureLines.Count -ne 0) {
        $diffText = $failureLines -join "`n"
    }
    Write-P116TextFile -Path $diffPath -Text ($diffText + "`n")
    Add-P116Step 'diff' $diffText

    $result = [pscustomobject]@{
        ok           = ($failureLines.Count -eq 0)
        subjectSid   = $baseline.subjectSid
        runRoot      = $runRootFull
        baselinePath = $baselinePath
        diffLines    = $differences.ToArray()
        rawDiffLines = $rawDifferences.ToArray()
        failureLines = $failureLines
        steps        = $steps
        error        = ''
    }
    Write-P116JsonFile -Path $resultPath -Object $result
    Write-Output ('revert-diff: ' + $diffText)
    Write-Output ('revert-result: ' + $resultPath)
    if ($failureLines.Count -ne 0) {
        exit 1
    }
    exit 0
} catch {
    $failureMessage = $_.Exception.Message
    $result.ok = $false
    $result.error = $failureMessage
    try {
        Write-P116JsonFile -Path $resultPath -Object $result
    } catch {
        # The console carries the failure; a rejected result write (reparse point) must
        # not hide it, so the JSON also goes to stdout.
        $result.error = $result.error + ' [result-not-written: ' + $_.Exception.Message + ']'
        Write-Output ('result-json: ' + ($result | ConvertTo-Json -Depth 6).Replace("`r`n", "`n"))
    }
    Write-Output ('revert-failed: ' + $failureMessage)
    exit 1
}
