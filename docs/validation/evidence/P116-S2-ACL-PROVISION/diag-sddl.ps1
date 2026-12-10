$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\..\tools\agent-probe\s2-acl\p116-acl-lib.ps1')
$root = Join-Path $PSScriptRoot 'diag-tree'
if (Test-Path -LiteralPath $root) { Remove-Item -LiteralPath $root -Recurse -Force }
New-Item -ItemType Directory -Force -Path $root | Out-Null
$beforeFull = (Get-Acl -LiteralPath $root).Sddl
$beforeExplicit = Get-P116ExplicitDaclSddl -Path $root -IsDirectory $true
Write-Output ('before-full=' + $beforeFull)
Write-Output ('before-explicit=' + $beforeExplicit)

$sid = New-Object System.Security.Principal.SecurityIdentifier('S-1-5-32-568')
$mask = Get-P116DenyRights -IsDirectory $true
$rule = New-Object System.Security.AccessControl.FileSystemAccessRule($sid, [System.Security.AccessControl.FileSystemRights]$mask, ([System.Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [System.Security.AccessControl.InheritanceFlags]::ObjectInherit), [System.Security.AccessControl.PropagationFlags]::None, [System.Security.AccessControl.AccessControlType]::Deny)
$action = (Invoke-P116AddRule -Path $root -IsDirectory $true -Rule $rule -Role 'diag').action
Write-Output ('applied=' + $action)
Write-Output ('denied-explicit=' + (Get-P116ExplicitDaclSddl -Path $root -IsDirectory $true))

Invoke-P116RestoreDacl -Path $root -IsDirectory $true -DaclSddl $beforeExplicit
$afterFull = (Get-Acl -LiteralPath $root).Sddl
$afterExplicit = Get-P116ExplicitDaclSddl -Path $root -IsDirectory $true
Write-Output ('after-full=' + $afterFull)
Write-Output ('after-explicit=' + $afterExplicit)
Write-Output ('full-equal=' + ($beforeFull -eq $afterFull))
Write-Output ('explicit-equal=' + ($beforeExplicit -eq $afterExplicit))
Remove-Item -LiteralPath $root -Recurse -Force
