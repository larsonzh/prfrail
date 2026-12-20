# P133 user-executed elevated ACL/admission proof leg runner.
# Run only from an elevated PowerShell session after provisioning the dedicated
# local account and proofrail/agent-runner credential through the P117/P124 flow.
param(
    [string]$RepoRoot = 'D:\LZProjects\prfrail'
)

$ErrorActionPreference = 'Stop'
$identity = [System.Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object System.Security.Principal.WindowsPrincipal($identity)
if (-not $principal.IsInRole([System.Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'This runner must be executed from an elevated PowerShell session.'
}
if (-not (Test-Path -LiteralPath (Join-Path $RepoRoot 'go.mod') -PathType Leaf)) {
    throw "RepoRoot does not contain go.mod: $RepoRoot"
}

$previous = $env:PROOFRAIL_P133_ELEVATED_ADMISSION
Push-Location -LiteralPath $RepoRoot
try {
    $env:PROOFRAIL_P133_ELEVATED_ADMISSION = '1'
    & go test -count=1 -run '^TestP133AdmissionProofWindows$' -v ./internal/adapters/
    $code = $LASTEXITCODE
} finally {
    if ($null -eq $previous) {
        Remove-Item Env:PROOFRAIL_P133_ELEVATED_ADMISSION -ErrorAction SilentlyContinue
    } else {
        $env:PROOFRAIL_P133_ELEVATED_ADMISSION = $previous
    }
    Pop-Location
}
exit $code
