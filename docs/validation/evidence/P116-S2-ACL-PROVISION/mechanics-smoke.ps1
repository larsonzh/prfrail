# P116 controller-side mechanics smoke (NON-ELEVATED, disposable tree).
#
# It exercises the library functions the elevated entry points compose: baseline
# capture, deny/allow application, read-back verification, idempotency and explicit-
# DACL restore with a byte-for-byte comparison. It does NOT replace the elevated
# rehearsal (the entry points keep their TokenElevation gate); it only proves the ACL
# mechanics on an object tree the operator owns, before the user runs the elevated
# leg.
[CmdletBinding()]
param(
    [string]$SubjectSid = 'S-1-5-32-568'
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\..\tools\agent-probe\s2-acl\p116-acl-lib.ps1')

$root = Join-Path $PSScriptRoot 'mechanics-smoke'
if (Test-Path -LiteralPath $root) {
    Remove-Item -LiteralPath $root -Recurse -Force
}
$runRoot = Join-Path $root 'run-root'
$policyDirectory = Join-Path $runRoot 'agent-runner-policy'
$workspace = Join-Path $runRoot 'workspace'
$control = Join-Path $runRoot 'agent-runner-replay'
New-Item -ItemType Directory -Force -Path $policyDirectory | Out-Null
New-Item -ItemType Directory -Force -Path $workspace | Out-Null
New-Item -ItemType Directory -Force -Path $control | Out-Null
$artifact = Join-Path $policyDirectory 't.s.1.policy.json'
$anchor = Join-Path $policyDirectory 't.s.1.anchor.json'
Write-P116TextFile -Path $artifact -Text "{`"policy`":`"smoke`"}`n"
Write-P116TextFile -Path $anchor -Text "{`"anchor`":`"smoke`"}`n"

$sid = New-Object System.Security.Principal.SecurityIdentifier($SubjectSid)
$baseline = New-P116Snapshot -RunRoot $runRoot -PolicyDirectory $policyDirectory -ArtifactPaths @($artifact) -AnchorPaths @($anchor) -WorkspacePath $workspace -ControlPath $control -SubjectAccount '' -SubjectSid $sid

function Add-DenyIfMissing {
    param([string]$Path, [bool]$IsDirectory, [bool]$Inherit)
    $mask = Get-P116DenyRights -IsDirectory $IsDirectory
    $inheritance = [System.Security.AccessControl.InheritanceFlags]::None
    if ($Inherit) {
        $inheritance = [System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit
    }
    if (Test-P116ExactExplicitRule -Path $Path -Sid $sid -Mask $mask -Inheritance $inheritance -Propagation ([System.Security.AccessControl.PropagationFlags]::None) -Type ([System.Security.AccessControl.AccessControlType]::Deny)) {
        return 'unchanged'
    }
    $rule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, [System.Security.AccessControl.FileSystemRights]$mask, $inheritance, [System.Security.AccessControl.PropagationFlags]::None, [System.Security.AccessControl.AccessControlType]::Deny)
    return (Invoke-P116AddRule -Path $Path -IsDirectory $IsDirectory -Rule $rule -Role 'smoke').action
}

$results = New-Object System.Collections.Generic.List[string]
$results.Add('run-root=' + (Add-DenyIfMissing -Path $runRoot -IsDirectory $true -Inherit $false))
$results.Add('policy-directory=' + (Add-DenyIfMissing -Path $policyDirectory -IsDirectory $true -Inherit $true))
$fileMask = Get-P116DenyRights -IsDirectory $false
if (-not (Test-P116ExactExplicitRule -Path $policyDirectory -Sid $sid -Mask $fileMask -Inheritance ([System.Security.AccessControl.InheritanceFlags]::ObjectInherit) -Propagation ([System.Security.AccessControl.PropagationFlags]::InheritOnly) -Type ([System.Security.AccessControl.AccessControlType]::Deny))) {
    $policyFileRule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, [System.Security.AccessControl.FileSystemRights]$fileMask, [System.Security.AccessControl.InheritanceFlags]::ObjectInherit, [System.Security.AccessControl.PropagationFlags]::InheritOnly, [System.Security.AccessControl.AccessControlType]::Deny)
    $results.Add('policy-directory-files=' + (Invoke-P116AddRule -Path $policyDirectory -IsDirectory $true -Rule $policyFileRule -Role 'smoke').action)
} else {
    $results.Add('policy-directory-files=unchanged')
}
$results.Add('artifact=' + (Add-DenyIfMissing -Path $artifact -IsDirectory $false -Inherit $false))
$results.Add('anchor=' + (Add-DenyIfMissing -Path $anchor -IsDirectory $false -Inherit $false))
$workspaceMask = Get-P116WorkspaceAllowMask
$workspaceRule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, [System.Security.AccessControl.FileSystemRights]$workspaceMask, ([System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit), [System.Security.AccessControl.PropagationFlags]::None, [System.Security.AccessControl.AccessControlType]::Allow)
$results.Add('workspace=' + (Invoke-P116AddRule -Path $workspace -IsDirectory $true -Rule $workspaceRule -Role 'smoke').action)

$checks = New-Object System.Collections.Generic.List[string]
$checks.Add('run-root-deny=' + (Test-P116OnlyExpectedDeny -Path $runRoot -Sid $sid -IsDirectory $true -Inherited $false))
$checks.Add('policy-deny=' + (Test-P116OnlyExpectedDeny -Path $policyDirectory -Sid $sid -IsDirectory $true -Inherited $true))
$checks.Add('artifact-deny=' + (Test-P116OnlyExpectedDeny -Path $artifact -Sid $sid -IsDirectory $false -Inherited $false))
$checks.Add('anchor-deny=' + (Test-P116OnlyExpectedDeny -Path $anchor -Sid $sid -IsDirectory $false -Inherited $false))
$checks.Add('workspace-allow=' + (Test-P116AllowPresent -Path $workspace -Sid $sid -Mask $workspaceMask))

# Second application must be a no-op.
$results.Add('second-run-root=' + (Add-DenyIfMissing -Path $runRoot -IsDirectory $true -Inherit $false))
$results.Add('second-policy=' + (Add-DenyIfMissing -Path $policyDirectory -IsDirectory $true -Inherit $true))
$results.Add('second-artifact=' + (Add-DenyIfMissing -Path $artifact -IsDirectory $false -Inherit $false))

foreach ($slot in $baseline.objects) {
    if (-not $slot.exists) { continue }
    Invoke-P116RestoreDacl -Path $slot.path -IsDirectory ($slot.kind -eq 'dir') -DaclSddl $slot.dacl
}
$after = New-P116Snapshot -RunRoot $runRoot -PolicyDirectory $policyDirectory -ArtifactPaths @($artifact) -AnchorPaths @($anchor) -WorkspacePath $workspace -ControlPath $control -SubjectAccount '' -SubjectSid $sid
$diff = @(Compare-P116Snapshot -Baseline $baseline -Current $after)

$ok = ($diff.Count -eq 0)
foreach ($line in $results) { Write-Output $line }
foreach ($line in $checks) { Write-Output $line }
if ($ok) {
    Write-Output 'restoral: zero-difference'
} else {
    foreach ($line in $diff) { Write-Output ('diff: ' + $line) }
}
Remove-Item -LiteralPath $root -Recurse -Force
if ($ok) { exit 0 }
exit 1
