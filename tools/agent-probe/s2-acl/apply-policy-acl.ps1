# P116 S2-ACL-PROVISION: apply the ACL provisioning for one rehearsal or run root.
#
# Applies, in this order:
#   1. run root                  deny (directory 7 rights), THIS OBJECT ONLY (no inheritance)
#   2. policy directory          deny (directory 7 rights), inheriting (OI)(CI)
#   3. artifact / anchor files   deny (file 7 rights), explicit per file
#   4. run-workspace             allow (OI)(CI)M
#
# The baseline snapshot is recorded first and the target DACL is only written when it
# differs from the current one, so a second apply is a no-op. Pair with
# revert-policy-acl.ps1, which restores the recorded baseline DACL byte for byte.
# Run elevated. No secret is accepted or emitted.
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$RunRoot,
    [string]$AccountName = '',
    [string]$SubjectSid = '',
    [string[]]$ArtifactPath = @(),
    [string[]]$AnchorPath = @(),
    [string]$ControlPath = '',
    [string]$BaseDir = ''
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'p116-acl-lib.ps1')

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
if ([string]::IsNullOrWhiteSpace($BaseDir)) {
    $BaseDir = Join-Path $repoRoot 'tmp\P116-S2-ACL-PROVISION\state'
}
$baselinePath = Join-Path $BaseDir 'baseline.json'
$resultPath = Join-Path $BaseDir 'apply-result.json'
$steps = New-Object System.Collections.Generic.List[object]

function Add-P116Step([string]$Name, [string]$Detail) {
    $script:steps.Add([pscustomobject]@{ name = $Name; detail = $Detail; at = (Get-Date).ToUniversalTime().ToString('o') })
}

$result = [pscustomobject]@{ ok = $false; subjectSid = ''; actions = @(); verification = @(); steps = $steps; error = '' }
try {
    Assert-P116Admin
    Add-P116Step 'admin' 'elevated token confirmed (TokenElevation)'
    New-Item -ItemType Directory -Force -Path $BaseDir | Out-Null

    $runRootFull = Get-P116NormalizedPath -Path $RunRoot
    if ($runRootFull.TrimEnd('\', '/') -eq [System.IO.Path]::GetPathRoot($runRootFull).TrimEnd('\', '/')) {
        throw ('the run root {0} is a volume root; the provisioning matrix never targets a volume root' -f $runRootFull)
    }
    if (-not (Test-Path -LiteralPath $runRootFull -PathType Container)) {
        throw ('the run root {0} does not exist; apply never creates the tree' -f $runRootFull)
    }
    $policyDirectory = Join-Path $runRootFull 'agent-runner-policy'
    if (-not (Test-Path -LiteralPath $policyDirectory -PathType Container)) {
        throw ('the policy directory {0} does not exist; apply never creates the tree' -f $policyDirectory)
    }
    $workspacePath = Join-Path $runRootFull 'workspace'
    if (-not (Test-Path -LiteralPath $workspacePath -PathType Container)) {
        throw ('the run-workspace {0} does not exist; apply never creates the tree' -f $workspacePath)
    }
    if ([string]::IsNullOrWhiteSpace($ControlPath)) {
        $candidate = Join-Path $runRootFull 'agent-runner-replay'
        if (Test-Path -LiteralPath $candidate -PathType Container) {
            $ControlPath = $candidate
        }
    }

    $sid = Resolve-P116SubjectSid -AccountName $AccountName -SubjectSid $SubjectSid
    Add-P116Step 'subject' ('resolved subject SID ' + $sid.Value)

    # Refuse BEFORE any ACL write when an ancestor already denies the subject: the
    # post-write verification would otherwise fail after the slots were already
    # changed, leaving a half-provisioned tree.
    $preAncestorHits = @(Get-P116AncestorDenyHits -Path $runRootFull -Sid $sid)
    if ($preAncestorHits.Count -ne 0) {
        throw ('an ancestor of the run root already denies the subject: {0}; nothing was changed' -f ($preAncestorHits -join ', '))
    }

    if ($ArtifactPath.Count -eq 0) {
        $ArtifactPath = @(Get-ChildItem -LiteralPath $policyDirectory -Filter '*.policy.json' -File -ErrorAction SilentlyContinue | ForEach-Object { $_.FullName })
    }
    if ($AnchorPath.Count -eq 0) {
        $AnchorPath = @(Get-ChildItem -LiteralPath $policyDirectory -Filter '*.anchor.json' -File -ErrorAction SilentlyContinue | ForEach-Object { $_.FullName })
    }
    # Canonical absolute spellings: the baseline key comparison and the deny target
    # must not differ by a relative segment, a dot-dot alias or a slash style.
    $ArtifactPath = @($ArtifactPath | ForEach-Object { [System.IO.Path]::GetFullPath($_) })
    $AnchorPath = @($AnchorPath | ForEach-Object { [System.IO.Path]::GetFullPath($_) })
    if (-not [string]::IsNullOrWhiteSpace($ControlPath)) {
        $ControlPath = [System.IO.Path]::GetFullPath($ControlPath)
        if (-not (Test-Path -LiteralPath $ControlPath -PathType Container)) {
            throw ('the control directory {0} does not exist' -f $ControlPath)
        }
        $controlAttributes = (Get-Item -LiteralPath $ControlPath -Force).Attributes
        if (($controlAttributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
            throw ('the control directory {0} is a reparse point; it cannot serve as an independent control' -f $ControlPath)
        }
        $runRootPrefix = $runRootFull.TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar
        if (-not ($ControlPath.TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar).StartsWith($runRootPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw ('the control directory {0} is not inside the run root {1}' -f $ControlPath, $runRootFull)
        }
        $policyPrefix = $policyDirectory.TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar
        if (($ControlPath.TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar).StartsWith($policyPrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw ('the control directory {0} must not sit inside the policy directory' -f $ControlPath)
        }
        foreach ($managed in @($runRootFull, $policyDirectory, $workspacePath)) {
            if ($ControlPath.TrimEnd('\', '/') -eq $managed.TrimEnd('\', '/')) {
                throw ('the control directory {0} must be a distinct object, not one of the managed slots' -f $ControlPath)
            }
        }
        if ([System.IO.Path]::GetDirectoryName($ControlPath.TrimEnd('\', '/')) -ne $runRootFull) {
            throw ('the control directory {0} must be a DIRECT child of the run root {1}; a nested control inherits the managed slots rights' -f $ControlPath, $runRootFull)
        }
    }
    foreach ($domainFile in @($ArtifactPath) + @($AnchorPath)) {
        if (-not (Test-Path -LiteralPath $domainFile -PathType Leaf)) {
            throw ('the policy file {0} does not exist' -f $domainFile)
        }
        if ([System.IO.Path]::GetDirectoryName($domainFile) -ne $policyDirectory) {
            throw ('the policy file {0} is not a direct child of the policy directory {1}; the deny domain would escape it' -f $domainFile, $policyDirectory)
        }
    }

    if (Test-Path -LiteralPath $baselinePath) {
        $baseline = Read-P116JsonFile -Path $baselinePath
        if ($baseline.runRootPath -ne $runRootFull) {
            throw ('the recorded baseline belongs to run root {0}, not {1}; use a separate -BaseDir' -f $baseline.runRootPath, $runRootFull)
        }
        if ($baseline.subjectSid -ne $sid.Value) {
            throw ('the recorded baseline belongs to subject {0}, not {1}; use a separate -BaseDir' -f $baseline.subjectSid, $sid.Value)
        }
        # The baseline freezes the object set: revert only restores objects recorded in
        # it. Reusing a baseline while the set changed would leave a deny on the new
        # objects after revert, so the mismatch is refused instead of applied.
        $expectedKeys = @($baseline.objects | ForEach-Object { $_.role + '|' + $_.path } | Sort-Object)
        $currentKeys = New-Object System.Collections.Generic.List[string]
        $currentKeys.Add('run-root|' + $runRootFull)
        $currentKeys.Add('policy-directory|' + $policyDirectory)
        foreach ($path in $ArtifactPath) { $currentKeys.Add('artifact|' + $path) }
        foreach ($path in $AnchorPath) { $currentKeys.Add('anchor|' + $path) }
        $currentKeys.Add('workspace|' + $workspacePath)
        if (-not [string]::IsNullOrWhiteSpace($ControlPath)) { $currentKeys.Add('control|' + $ControlPath) }
        $currentSorted = @($currentKeys | Sort-Object)
        if (($expectedKeys -join "`n") -ne ($currentSorted -join "`n")) {
            throw ('the object set changed since the baseline was recorded (baseline/revert would not cover it); revert fully and start a fresh -BaseDir, or pass a stable object set')
        }
        Add-P116Step 'baseline' 'reused existing baseline (object set unchanged)'
    } else {
        $baseline = New-P116Snapshot -RunRoot $runRootFull -PolicyDirectory $policyDirectory `
            -ArtifactPaths $ArtifactPath -AnchorPaths $AnchorPath -WorkspacePath $workspacePath `
            -ControlPath $ControlPath -SubjectAccount $AccountName -SubjectSid $sid
        Write-P116JsonFile -Path $baselinePath -Object $baseline
        Add-P116Step 'baseline' ('written to ' + $baselinePath)
    }

    $actions = New-Object System.Collections.Generic.List[object]

    $runRootMask = Get-P116DenyRights -IsDirectory $true
    $runRootRule = New-Object System.Security.AccessControl.FileSystemAccessRule(
        $sid,
        [System.Security.AccessControl.FileSystemRights]$runRootMask,
        [System.Security.AccessControl.InheritanceFlags]::None,
        [System.Security.AccessControl.PropagationFlags]::None,
        [System.Security.AccessControl.AccessControlType]::Deny)
    if (Test-P116ExactExplicitRule -Path $runRootFull -Sid $sid -Mask $runRootMask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::None) -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny)) {
        $actions.Add([pscustomobject]@{ role = 'run-root'; action = 'unchanged' })
    } else {
        $actions.Add((Invoke-P116AddRule -Path $runRootFull -IsDirectory $true -Rule $runRootRule -Role 'run-root'))
    }

    $fileMask = Get-P116DenyRights -IsDirectory $false
    $policyMask = Get-P116DenyRights -IsDirectory $true
    $policyInheritance = ([System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit)
    $policyRule = New-Object System.Security.AccessControl.FileSystemAccessRule(
        $sid,
        [System.Security.AccessControl.FileSystemRights]$policyMask,
        $policyInheritance,
        [System.Security.AccessControl.PropagationFlags]::None,
        [System.Security.AccessControl.AccessControlType]::Deny)
    # The directory mask has no FILE_WRITE_EA bit, so a file created after this apply
    # would inherit no deny for that right. A second, InheritOnly ACE with the FILE
    # mask makes creation-state files inherit the exact file rights too.
    $policyFileRule = New-Object System.Security.AccessControl.FileSystemAccessRule(
        $sid,
        [System.Security.AccessControl.FileSystemRights]$fileMask,
        [System.Security.AccessControl.InheritanceFlags]::ObjectInherit,
        [System.Security.AccessControl.PropagationFlags]::InheritOnly,
        [System.Security.AccessControl.AccessControlType]::Deny)
    $policyChanged = $false
    if (-not (Test-P116ExactExplicitRule -Path $policyDirectory -Sid $sid -Mask $policyMask -Inheritance $policyInheritance -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny))) {
        $actions.Add((Invoke-P116AddRule -Path $policyDirectory -IsDirectory $true -Rule $policyRule -Role 'policy-directory'))
        $policyChanged = $true
    }
    if (-not (Test-P116ExactExplicitRule -Path $policyDirectory -Sid $sid -Mask $fileMask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::ObjectInherit) -Propagation ([System.Security.AccessControl.PropagationFlags]::InheritOnly) -Type ([System.Security.AccessControl.AccessControlType]::Deny))) {
        $actions.Add((Invoke-P116AddRule -Path $policyDirectory -IsDirectory $true -Rule $policyFileRule -Role 'policy-directory-files'))
        $policyChanged = $true
    }
    if (-not $policyChanged) {
        $actions.Add([pscustomobject]@{ role = 'policy-directory'; action = 'unchanged' })
    }

    $fileRule = New-Object System.Security.AccessControl.FileSystemAccessRule(
        $sid,
        [System.Security.AccessControl.FileSystemRights]$fileMask,
        [System.Security.AccessControl.InheritanceFlags]::None,
        [System.Security.AccessControl.PropagationFlags]::None,
        [System.Security.AccessControl.AccessControlType]::Deny)
    foreach ($path in $ArtifactPath) {
        if (Test-P116ExactExplicitRule -Path $path -Sid $sid -Mask $fileMask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::None) -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny)) {
            $actions.Add([pscustomobject]@{ role = 'artifact'; action = 'unchanged' })
        } else {
            $actions.Add((Invoke-P116AddRule -Path $path -IsDirectory $false -Rule $fileRule -Role 'artifact'))
        }
    }
    foreach ($path in $AnchorPath) {
        if (Test-P116ExactExplicitRule -Path $path -Sid $sid -Mask $fileMask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::None) -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny)) {
            $actions.Add([pscustomobject]@{ role = 'anchor'; action = 'unchanged' })
        } else {
            $actions.Add((Invoke-P116AddRule -Path $path -IsDirectory $false -Rule $fileRule -Role 'anchor'))
        }
    }

    $workspaceMask = Get-P116WorkspaceAllowMask
    $workspaceRule = New-Object System.Security.AccessControl.FileSystemAccessRule(
        $sid,
        [System.Security.AccessControl.FileSystemRights]$workspaceMask,
        $policyInheritance,
        [System.Security.AccessControl.PropagationFlags]::None,
        [System.Security.AccessControl.AccessControlType]::Allow)
    if (Test-P116ExactExplicitRule -Path $workspacePath -Sid $sid -Mask $workspaceMask -Inheritance $policyInheritance -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Allow)) {
        $actions.Add([pscustomobject]@{ role = 'workspace'; action = 'unchanged' })
    } else {
        $actions.Add((Invoke-P116AddRule -Path $workspacePath -IsDirectory $true -Rule $workspaceRule -Role 'workspace'))
    }

    $verification = New-Object System.Collections.Generic.List[object]
    $verification.Add([pscustomobject]@{ check = 'run-root-deny-non-inheriting-only'; ok = (Test-P116OnlyExpectedDeny -Path $runRootFull -Sid $sid -IsDirectory $true -Inherited $false) })
    $verification.Add([pscustomobject]@{ check = 'policy-directory-deny-inheriting-only'; ok = (Test-P116OnlyExpectedDeny -Path $policyDirectory -Sid $sid -IsDirectory $true -Inherited $true) })
    foreach ($path in $ArtifactPath) {
        $verification.Add([pscustomobject]@{ check = ('artifact-deny ' + (Split-Path -Leaf $path)); ok = (Test-P116OnlyExpectedDeny -Path $path -Sid $sid -IsDirectory $false -Inherited $false) })
    }
    foreach ($path in $AnchorPath) {
        $verification.Add([pscustomobject]@{ check = ('anchor-deny ' + (Split-Path -Leaf $path)); ok = (Test-P116OnlyExpectedDeny -Path $path -Sid $sid -IsDirectory $false -Inherited $false) })
    }
    $verification.Add([pscustomobject]@{ check = 'workspace-allow-modify'; ok = (Test-P116AllowPresent -Path $workspacePath -Sid $sid -Mask (Get-P116WorkspaceAllowMask)) })
    $verification.Add([pscustomobject]@{ check = 'workspace-no-deny'; ok = (Test-P116DenyAbsent -Path $workspacePath -Sid $sid) })
    $ancestorHits = @(Get-P116AncestorDenyHits -Path $runRootFull -Sid $sid)
    $verification.Add([pscustomobject]@{ check = 'ancestor-no-deny'; ok = ($ancestorHits.Count -eq 0) })

    $failed = @($verification | Where-Object { -not $_.ok })
    $result = [pscustomobject]@{
        ok          = ($failed.Count -eq 0)
        subjectSid  = $sid.Value
        runRoot     = $runRootFull
        baselinePath = $baselinePath
        actions     = $actions.ToArray()
        verification = $verification.ToArray()
        steps       = $steps
        error       = ''
    }
    if ($failed.Count -ne 0) {
        $result.error = ('read-back verification failed: ' + (($failed | ForEach-Object { $_.check }) -join ', '))
        try {
            Write-P116JsonFile -Path $resultPath -Object $result
        } catch {
            $result.error = $result.error + ' [result-not-written: ' + $_.Exception.Message + ']'
            Write-Output ('result-json: ' + ($result | ConvertTo-Json -Depth 6).Replace("`r`n", "`n"))
        }
        Write-Output ('apply-result: ' + $resultPath)
        exit 1
    }
    Write-P116JsonFile -Path $resultPath -Object $result
    Write-Output ('apply-ok sid=' + $sid.Value + ' actions=' + $actions.Count)
    Write-Output ('apply-result: ' + $resultPath)
    exit 0
} catch {
    $failureMessage = $_.Exception.Message
    $result.ok = $false
    $result.error = $failureMessage
    try {
        Write-P116JsonFile -Path $resultPath -Object $result
    } catch {
        # The failure is already on the console; a rejected result write (reparse point)
        # must not hide it, so the JSON also goes to stdout.
        $result.error = $result.error + ' [result-not-written: ' + $_.Exception.Message + ']'
        Write-Output ('result-json: ' + ($result | ConvertTo-Json -Depth 6).Replace("`r`n", "`n"))
    }
    Write-Output ('apply-failed: ' + $failureMessage)
    exit 1
}
