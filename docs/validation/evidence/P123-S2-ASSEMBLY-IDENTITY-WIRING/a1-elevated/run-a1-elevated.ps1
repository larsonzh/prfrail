# P123 A1 dedicated elevated leg runner (user executes once in an elevated PowerShell).
# Writes raw go test output and a JSON summary under tmp\P123-S2-ASSEMBLY-IDENTITY-WIRING\a1-elevated\.
$ErrorActionPreference = 'Stop'
Set-Location 'D:\LZProjects\prfrail'
$dir = Join-Path (Get-Location) 'tmp\P123-S2-ASSEMBLY-IDENTITY-WIRING\a1-elevated'
if (-not (Test-Path -LiteralPath $dir)) {
    New-Item -ItemType Directory -Path $dir -Force | Out-Null
}
$pattern = 'TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestStartManagedDedicatedNeverFallsBackWindows|TestDeriveManagedIdentityTokenDedicatedAccountPinMismatchWindows|TestDeriveManagedIdentityTokenDedicatedLogonFailureWindows|TestDeriveManagedIdentityTokenDedicatedUnusableSecretWindows|TestDeriveManagedIdentityTokenDedicatedWithoutCredentialWindows|TestDeriveManagedIdentityTokenDedicatedRejectsQualifiedAccountWindows'
$out = Join-Path $dir 'guard-a1.txt'
$cmd = 'go test -count=1 -v ./internal/guard -run "' + $pattern + '" > "' + $out + '" 2>&1'
& cmd /c $cmd
$exitCode = $LASTEXITCODE
$text = [IO.File]::ReadAllText($out)
$passCount = ([regex]::Matches($text, '(?m)^--- PASS: ')).Count
$skipCount = ([regex]::Matches($text, '(?m)^--- SKIP: ')).Count
$failCount = ([regex]::Matches($text, '(?m)^--- FAIL: ')).Count
$residualUsers = @()
try {
    $residualUsers = @(Get-LocalUser -Name 'pfrail_t_*' -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Name)
} catch {
    $residualUsers = @(net user 2>$null | Select-String -Pattern '^pfrail_t_' | ForEach-Object { $_.Line.Trim() })
}
$residualCreds = @()
try {
    $residualCreds = @(cmdkey /list 2>$null | Select-String -SimpleMatch 'proofrail/probe')
} catch {
    $residualCreds = @()
}
$ok = ($exitCode -eq 0 -and $passCount -eq 7 -and $skipCount -eq 0 -and $failCount -eq 0 -and $residualUsers.Count -eq 0 -and $residualCreds.Count -eq 0)
$summary = [pscustomobject]@{
    ok = $ok
    exit = $exitCode
    pass = $passCount
    skip = $skipCount
    fail = $failCount
    residualUsers = ($residualUsers -join ',')
    residualCreds = ($residualCreds -join ';')
}
$json = $summary | ConvertTo-Json -Compress
[IO.File]::WriteAllText((Join-Path $dir 'elevated-summary.json'), $json, (New-Object Text.UTF8Encoding($false)))
Write-Output ('EXIT=' + $exitCode + ' PASS=' + $passCount + ' SKIP=' + $skipCount + ' FAIL=' + $failCount)
Write-Output ('RESIDUAL_USERS=' + ($residualUsers -join ','))
Write-Output ('RESIDUAL_CREDS=' + ($residualCreds -join ';'))
if ($ok) {
    Write-Output 'A1_ELEVATED: PASS'
} else {
    Write-Output 'A1_ELEVATED: FAIL'
}
