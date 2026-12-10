# P116 S2-ACL-PROVISION: rehearsal orchestration (B2 pattern).
#
# Runs the paired discipline end to end on a DISPOSABLE tree:
#   1. apply            -> 2. verify present -> 3. revert -> 4. verify zero-difference
#   -> 5. apply again   -> 6. verify present -> 7. revert + residue assertions
#
# The rehearsal directory must live under the repository tmp/ tree and is recreated
# from scratch, so the baseline is always recorded on a clean tree. No secret is
# accepted or emitted. Run elevated: the apply/revert entry points refuse otherwise.
[CmdletBinding()]
param(
    [string]$RehearsalDir = '',
    [string]$AccountName = '',
    [string]$SubjectSid = ''
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'p116-acl-lib.ps1')

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$tmpRoot = [System.IO.Path]::GetFullPath((Join-Path $repoRoot 'tmp'))
if ([string]::IsNullOrWhiteSpace($RehearsalDir)) {
    $RehearsalDir = Join-Path $tmpRoot 'P116-S2-ACL-PROVISION\rehearsal'
}
$rehearsalFull = [System.IO.Path]::GetFullPath($RehearsalDir)
$tmpRootWithSeparator = $tmpRoot.TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar
if (-not ($rehearsalFull + [System.IO.Path]::DirectorySeparatorChar).StartsWith($tmpRootWithSeparator, [System.StringComparison]::OrdinalIgnoreCase)) {
    throw ('the rehearsal directory {0} must live under {1}' -f $rehearsalFull, $tmpRoot)
}
if ($rehearsalFull.TrimEnd('\', '/') -eq $tmpRoot.TrimEnd('\', '/')) {
    throw 'the rehearsal directory must be a dedicated subdirectory, never the tmp root itself'
}
$baseDir = Join-Path $rehearsalFull 'state'
$treeDir = Join-Path $rehearsalFull 'tree'
$runRoot = Join-Path $treeDir 'run-root'
$policyDirectory = Join-Path $runRoot 'agent-runner-policy'
$workspacePath = Join-Path $runRoot 'workspace'
$controlPath = Join-Path $runRoot 'agent-runner-replay'
$summaryPath = Join-Path $rehearsalFull 'summary.json'
$markerName = '.p116-rehearsal-owner'
$markerText = 'p116-s2-acl-provision rehearsal tree; safe to delete'
$markerPath = Join-Path $rehearsalFull $markerName
$treeOwnedByThisRun = $false
$pathTrusted = $false
$step3 = $null
$step7 = $null
$steps = New-Object System.Collections.Generic.List[object]

function Add-P116Step([string]$Name, [int]$ExitCode, [string]$Detail) {
    $script:steps.Add([pscustomobject]@{ name = $Name; exitCode = $ExitCode; detail = $Detail; at = (Get-Date).ToUniversalTime().ToString('o') })
}

# PS 5.1 has no inline $(if ...) expression support in this project's discipline.
function Get-P116StepCode {
    param([bool]$Ok)
    if ($Ok) { return 0 }
    return 1
}

function Invoke-P116EntryScript {
    param([string]$Name, [string]$ScriptPath, [string[]]$Arguments)
    $raw = (& powershell.exe -NoProfile -ExecutionPolicy Bypass -File $ScriptPath @Arguments 2>&1 | Out-String)
    $code = $LASTEXITCODE
    Add-P116Step $Name $code ($raw.Trim())
    return [pscustomobject]@{ exitCode = $code; output = $raw }
}

function Test-P116PresentState {
    param([System.Security.Principal.SecurityIdentifier]$Sid)
    $checks = New-Object System.Collections.Generic.List[object]
    $checks.Add([pscustomobject]@{ check = 'run-root-deny-non-inheriting-only'; ok = (Test-P116OnlyExpectedDeny -Path $runRoot -Sid $Sid -IsDirectory $true -Inherited $false) })
    $checks.Add([pscustomobject]@{ check = 'policy-directory-deny-inheriting-only'; ok = (Test-P116OnlyExpectedDeny -Path $policyDirectory -Sid $Sid -IsDirectory $true -Inherited $true) })
    foreach ($path in @(Get-ChildItem -LiteralPath $policyDirectory -Filter '*.policy.json' -File | ForEach-Object { $_.FullName })) {
        $checks.Add([pscustomobject]@{ check = ('artifact-deny ' + (Split-Path -Leaf $path)); ok = (Test-P116OnlyExpectedDeny -Path $path -Sid $Sid -IsDirectory $false -Inherited $false) })
    }
    foreach ($path in @(Get-ChildItem -LiteralPath $policyDirectory -Filter '*.anchor.json' -File | ForEach-Object { $_.FullName })) {
        $checks.Add([pscustomobject]@{ check = ('anchor-deny ' + (Split-Path -Leaf $path)); ok = (Test-P116OnlyExpectedDeny -Path $path -Sid $Sid -IsDirectory $false -Inherited $false) })
    }
    $checks.Add([pscustomobject]@{ check = 'workspace-allow-modify'; ok = (Test-P116AllowPresent -Path $workspacePath -Sid $Sid -Mask (Get-P116WorkspaceAllowMask)) })
    $checks.Add([pscustomobject]@{ check = 'workspace-no-deny'; ok = (Test-P116DenyAbsent -Path $workspacePath -Sid $Sid) })
    $ancestorHits = @(Get-P116AncestorDenyHits -Path $runRoot -Sid $Sid)
    $checks.Add([pscustomobject]@{ check = 'ancestor-no-deny'; ok = ($ancestorHits.Count -eq 0) })
    return @($checks | Where-Object { -not $_.ok })
}

$result = [pscustomobject]@{ ok = $false; steps = $steps; revertedDiff = ''; residue = @(); error = '' }
try {
    Assert-P116Admin
    $sid = Resolve-P116SubjectSid -AccountName $AccountName -SubjectSid $SubjectSid
    Add-P116Step 'subject' 0 ('resolved subject SID ' + $sid.Value)

    # A reparse point anywhere on the chain would make the recursive removal or the
    # recursive CREATE act on the link target rather than on this rehearsal directory.
    # The check runs even when the final directory does not exist yet.
    $probe = $rehearsalFull
    while (-not [string]::IsNullOrEmpty($probe) -and $probe.Length -ge $tmpRoot.Length) {
        if (Test-Path -LiteralPath $probe) {
            $probeAttributes = (Get-Item -LiteralPath $probe -Force).Attributes
            if (($probeAttributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
                throw ('the rehearsal path {0} is a reparse point; refusing to touch it' -f $probe)
            }
        }
        if ($probe.TrimEnd('\', '/') -eq $tmpRoot.TrimEnd('\', '/')) {
            break
        }
        $probe = [System.IO.Path]::GetDirectoryName($probe)
        if ([string]::IsNullOrEmpty($probe)) {
            break
        }
    }
    # Only a path whose whole chain passed the check may be touched or written to again.
    $pathTrusted = $true
    if (Test-Path -LiteralPath $rehearsalFull) {
        $markerState = Test-P116MarkerOwned -Path $markerPath -MarkerText $markerText
        if (-not $markerState.owned) {
            $refuseReason = ('the rehearsal directory {0} exists but is not a P116-owned rehearsal tree; refusing to remove it' -f $rehearsalFull)
            if ($markerState.reason -like 'read-error:*') {
                $refuseReason = $refuseReason + ' (marker read failed: ' + $markerState.reason + ')'
            }
            throw $refuseReason
        }
        foreach ($candidate in @($treeDir, $baseDir)) {
            if (Test-Path -LiteralPath $candidate) {
                $attributes = (Get-Item -LiteralPath $candidate -Force).Attributes
                if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
                    throw ('the rehearsal path {0} is a reparse point; refusing recursive removal' -f $candidate)
                }
                Remove-Item -LiteralPath $candidate -Recurse -Force
            }
        }
    }
    New-Item -ItemType Directory -Force -Path $policyDirectory | Out-Null
    New-Item -ItemType Directory -Force -Path $workspacePath | Out-Null
    New-Item -ItemType Directory -Force -Path $controlPath | Out-Null
    Write-P116TextFile -Path $markerPath -Text ($markerText + "`n")
    $treeOwnedByThisRun = $true
    Write-P116TextFile -Path (Join-Path $policyDirectory 't.s.1.policy.json') -Text "{`"policy`":`"rehearsal`"}`n"
    Write-P116TextFile -Path (Join-Path $policyDirectory 't.s.1.anchor.json') -Text "{`"anchor`":`"rehearsal`"}`n"
    Add-P116Step 'tree' 0 ('rehearsal tree created at ' + $runRoot)
    New-Item -ItemType Directory -Force -Path $baseDir | Out-Null

    $applyScript = Join-Path $PSScriptRoot 'apply-policy-acl.ps1'
    $revertScript = Join-Path $PSScriptRoot 'revert-policy-acl.ps1'
    $applyArguments = @('-RunRoot', $runRoot, '-BaseDir', $baseDir)
    $revertArguments = @('-RunRoot', $runRoot, '-BaseDir', $baseDir)
    if (-not [string]::IsNullOrWhiteSpace($AccountName)) {
        $applyArguments += @('-AccountName', $AccountName)
        $revertArguments += @('-AccountName', $AccountName)
    } else {
        $applyArguments += @('-SubjectSid', $sid.Value)
        $revertArguments += @('-SubjectSid', $sid.Value)
    }

    $step1 = Invoke-P116EntryScript -Name '1-apply' -ScriptPath $applyScript -Arguments $applyArguments
    if ($step1.exitCode -ne 0) { throw 'step 1 (apply) failed' }

    $failedChecks = @(Test-P116PresentState -Sid $sid)
    Add-P116Step '2-verify-present' (Get-P116StepCode ($failedChecks.Count -eq 0)) (($failedChecks | ForEach-Object { $_.check }) -join ', ')
    if ($failedChecks.Count -ne 0) { throw 'step 2 (verify present) failed' }

    $step3 = Invoke-P116EntryScript -Name '3-revert' -ScriptPath $revertScript -Arguments $revertArguments
    if ($step3.exitCode -ne 0) { throw 'step 3 (revert) failed' }

    $revertResult = Read-P116JsonFile -Path (Join-Path $baseDir 'revert-result.json')
    $diffOk = ([bool]$revertResult.ok -and @($revertResult.failureLines).Count -eq 0)
    $diffText = ''
    $diffFile = Join-Path $baseDir 'revert-diff.txt'
    if (Test-Path -LiteralPath $diffFile) {
        $diffText = ([System.IO.File]::ReadAllText($diffFile)).Trim()
    }
    Add-P116Step '4-verify-zero-diff' (Get-P116StepCode $diffOk) $diffText
    if (-not $diffOk) { throw 'step 4 (zero-difference) failed' }

    # Preserve the successful second-round evidence under its own names before step 7
    # writes fresh revert artifacts. A later failure can then never pick up step 3.
    $step3ResultPath = Join-Path $baseDir 'step3-revert-result.json'
    $step3DiffPath = Join-Path $baseDir 'step3-revert-diff.txt'
    if (Test-Path -LiteralPath (Join-Path $baseDir 'revert-result.json')) {
        Move-Item -LiteralPath (Join-Path $baseDir 'revert-result.json') -Destination $step3ResultPath -Force
    }
    if (Test-Path -LiteralPath $diffFile) {
        Move-Item -LiteralPath $diffFile -Destination $step3DiffPath -Force
    }

    $step5 = Invoke-P116EntryScript -Name '5-apply-again' -ScriptPath $applyScript -Arguments $applyArguments
    if ($step5.exitCode -ne 0) { throw 'step 5 (apply again) failed' }

    $failedChecks = @(Test-P116PresentState -Sid $sid)
    Add-P116Step '6-verify-present-again' (Get-P116StepCode ($failedChecks.Count -eq 0)) (($failedChecks | ForEach-Object { $_.check }) -join ', ')
    if ($failedChecks.Count -ne 0) { throw 'step 6 (verify present again) failed' }

    $step7 = Invoke-P116EntryScript -Name '7-final-revert' -ScriptPath $revertScript -Arguments $revertArguments
    if ($step7.exitCode -ne 0) { throw 'step 7 (final revert) failed' }
    $finalResult = Read-P116JsonFile -Path (Join-Path $baseDir 'revert-result.json')
    $finalDiffText = ''
    if (Test-Path -LiteralPath $diffFile) {
        $finalDiffText = ([System.IO.File]::ReadAllText($diffFile)).Trim()
    }
    $finalOk = ([bool]$finalResult.ok -and @($finalResult.failureLines).Count -eq 0 -and $finalDiffText.StartsWith('restoral: zero-difference'))
    Add-P116Step '7-final-verify' (Get-P116StepCode $finalOk) $finalDiffText
    if (-not $finalOk) { throw 'step 7 (final zero-difference verification) failed' }

    $residue = New-Object System.Collections.Generic.List[string]
    $stateFiles = @(Get-ChildItem -LiteralPath $baseDir -File -Force | ForEach-Object { $_.Name } | Sort-Object)
    $expectedState = @('apply-result.json', 'baseline.json', 'revert-diff.txt', 'revert-result.json', 'step3-revert-diff.txt', 'step3-revert-result.json')
    foreach ($name in $stateFiles) {
        if ($expectedState -notcontains $name) {
            $residue.Add(('state: unexpected file ' + $name))
        }
    }
    $stateFileCount = @(Get-ChildItem -LiteralPath $baseDir -File -Force -Recurse | ForEach-Object { $_.FullName }).Count
    if ($stateFileCount -ne $expectedState.Count) {
        $residue.Add(('state: file count ' + $stateFileCount + ' != expected ' + $expectedState.Count))
    }
    # The residue assertion runs AFTER the one-time tree is removed: a present tree at
    # this point is the failure being measured, not a precondition for deleting it.
    if (Test-Path -LiteralPath $treeDir) {
        $attributes = (Get-Item -LiteralPath $treeDir -Force).Attributes
        if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('the rehearsal tree {0} is a reparse point; refusing recursive removal' -f $treeDir)
        }
        Remove-Item -LiteralPath $treeDir -Recurse -Force
    }
    if (Test-Path -LiteralPath $treeDir) {
        $residue.Add('tree: still present after removal')
    }
    Add-P116Step '8-residue' (Get-P116StepCode ($residue.Count -eq 0)) (($residue.ToArray()) -join ', ')
    if ($residue.Count -ne 0) { throw 'step 8 (residue zero) failed' }

    $result = [pscustomobject]@{
        ok           = $true
        steps        = $steps
        revertedDiff = $finalDiffText
        residue      = @()
        error        = ''
    }
    Write-P116JsonFile -Path $summaryPath -Object $result
    Write-Output ('rehearsal-ok steps=' + $steps.Count)
    Write-Output ('summary: ' + $summaryPath)
    exit 0
} catch {
    $failureMessage = $_.Exception.Message
    $result.ok = $false
    # Failure recovery: try the paired revert, then remove only the one-time tree. The
    # whole rehearsal directory is never deleted - state/, the marker and summary.json
    # stay on disk as evidence, and summary.json is still writable below.
    $recovery = New-Object System.Collections.Generic.List[string]
    try {
        if (-not $treeOwnedByThisRun) {
            $recovery.Add('no-owned-tree-this-run')
        } elseif (Test-Path -LiteralPath (Join-Path $baseDir 'baseline.json')) {
            # Keep the first-failure evidence: the recovery revert rewrites
            # revert-result.json / revert-diff.txt in the same state directory.
            # Deterministic step-level rule: only a revert step that actually failed may
            # contribute first-failure evidence. Step 3 evidence is renamed away before
            # step 7, so a failure in step 5/6 or before step 7 writes a diff can never
            # select an earlier success.
            $revertStepFailed = (($null -ne $step3) -and ($step3.exitCode -ne 0)) -or (($null -ne $step7) -and ($step7.exitCode -ne 0))
            $firstResult = Join-Path $baseDir 'revert-result.json'
            $firstDiff = Join-Path $baseDir 'revert-diff.txt'
            if ($revertStepFailed) {
                if (Test-Path -LiteralPath $firstResult) {
                    Copy-Item -LiteralPath $firstResult -Destination (Join-Path $baseDir 'first-failure-revert-result.json') -Force
                }
                if (Test-Path -LiteralPath $firstDiff) {
                    Copy-Item -LiteralPath $firstDiff -Destination (Join-Path $baseDir 'first-failure-revert-diff.txt') -Force
                } else {
                    $recovery.Add('no-first-failure-diff')
                }
            }
            # No subject argument on purpose: revert restores the recorded baseline
            # subject, so recovery cannot fail on an account that has gone away.
            $null = (& powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'revert-policy-acl.ps1') @('-RunRoot', $runRoot, '-BaseDir', $baseDir) 2>&1 | Out-String)
            $recoveryExit = $LASTEXITCODE
            $recovery.Add('revert-exit-' + $recoveryExit)
            if ($recoveryExit -ne 0) {
                # A failed recovery must keep the tree for forensics.
                $recovery.Add('tree-kept-after-failed-revert')
            } elseif (Test-Path -LiteralPath $treeDir) {
                $attributes = (Get-Item -LiteralPath $treeDir -Force).Attributes
                if (($attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
                    $recovery.Add('tree-is-reparse-point')
                } else {
                    Remove-Item -LiteralPath $treeDir -Recurse -Force
                    $recovery.Add('tree-removed')
                }
            }
        } else {
            $recovery.Add('no-baseline')
        }
    } catch {
        $recovery.Add('recovery-failed: ' + $_.Exception.Message)
    }
    $result.error = $failureMessage + ' [recovery: ' + ($recovery.ToArray() -join ', ') + ']'
    # Write the failure summary only into a directory this script owns. An existing
    # unowned directory must not receive a file it did not create.
    $markerState = [pscustomobject]@{ owned = $false; reason = 'path-not-trusted' }
    if ($pathTrusted) {
        $markerState = Test-P116MarkerOwned -Path $markerPath -MarkerText $markerText
    }
    if ($treeOwnedByThisRun -or $markerState.owned) {
        Write-P116ResultOrStdout -Path $summaryPath -Object $result -Kind 'summary'
    } else {
        $refusal = 'the rehearsal directory is not owned by this script'
        if ($markerState.reason -like 'read-error:*') {
            $refusal = $refusal + ' (' + $markerState.reason + ')'
        }
        Write-P116ResultOrStdout -Path $summaryPath -Object $result -Kind 'summary' -AllowWrite $false -Refusal $refusal
    }
    Write-Output ('rehearsal-failed: ' + $result.error)
    exit 1
}
