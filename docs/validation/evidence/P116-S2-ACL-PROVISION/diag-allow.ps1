$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\..\tools\agent-probe\s2-acl\p116-acl-lib.ps1')
$dir = Join-Path $PSScriptRoot 'diag-allow-tree'
if (Test-Path -LiteralPath $dir) { Remove-Item -LiteralPath $dir -Recurse -Force }
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$sid = New-Object System.Security.Principal.SecurityIdentifier('S-1-5-21-1534623497-3210060989-2537542992-1001')
$inh = [System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit
$mask = Get-P116WorkspaceAllowMask
Write-Output ('mask=' + $mask + ' modify=' + [int][System.Security.AccessControl.FileSystemRights]::Modify)
$rule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, [System.Security.AccessControl.FileSystemRights]$mask, $inh, [System.Security.AccessControl.PropagationFlags]::None, [System.Security.AccessControl.AccessControlType]::Allow)
$acl = Get-Acl -LiteralPath $dir
$acl.AddAccessRule($rule)
Set-Acl -LiteralPath $dir -AclObject $acl
$read = Get-Acl -LiteralPath $dir
foreach ($r in $read.GetAccessRules($true, $false, [System.Security.Principal.SecurityIdentifier])) {
    if ($r.IdentityReference.Value -ne $sid.Value) { continue }
    Write-Output ('rights=' + [int]$r.FileSystemRights + ' inh=' + $r.InheritanceFlags + ' prop=' + $r.PropagationFlags + ' type=' + $r.AccessControlType)
}
Write-Output ('allowPresent=' + (Test-P116AllowPresent -Path $dir -Sid $sid -Mask $mask))
Remove-Item -LiteralPath $dir -Recurse -Force
