$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\..\tools\agent-probe\s2-acl\p116-acl-lib.ps1')
$operatorSid = Get-P116OperatorSid
Write-Output ('operator-user=' + (Test-P116UserSid -Sid $operatorSid))
Write-Output ('iis-group-user=' + (Test-P116UserSid -Sid (New-Object System.Security.Principal.SecurityIdentifier('S-1-5-32-568'))))
Write-Output ('everyone-user=' + (Test-P116UserSid -Sid (New-Object System.Security.Principal.SecurityIdentifier('S-1-1-0'))))
Write-Output ('phantom-user=' + (Test-P116UserSid -Sid (New-Object System.Security.Principal.SecurityIdentifier('S-1-5-21-999999999-999999999-999999999-1234'))))
