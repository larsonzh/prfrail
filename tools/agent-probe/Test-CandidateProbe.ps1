#requires -Version 5.1
<#
.SYNOPSIS
    Self-test for tools/agent-probe/Invoke-CandidateProbe.ps1.

.DESCRIPTION
    Exercises the runner end to end against a hermetic stub candidate, so the pin check, the dry-run
    gate, the artifact set, the OS argv capture and the version-text policy can all be verified
    without any billable model call.

    The test never touches the real candidate binary and never calls a model.

.PARAMETER KeepArtifacts
    Keep the temporary test directory instead of removing it (for inspection).
#>
[CmdletBinding()]
param(
    [switch]$KeepArtifacts
)

$ErrorActionPreference = 'Stop'

$RepoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$RunnerPath = Join-Path $PSScriptRoot 'Invoke-CandidateProbe.ps1'
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$root = Join-Path $RepoRoot "tmp\b1-probe\selftest-$stamp"
New-Item -ItemType Directory -Force -Path $root | Out-Null

$failures = New-Object System.Collections.Generic.List[string]
$checks = 0

function Assert-That {
    param([bool]$Condition, [string]$Message)
    $script:checks = $script:checks + 1
    if ($Condition) {
        Write-Output "ok   - $Message"
    } else {
        Write-Output "FAIL - $Message"
        $script:failures.Add($Message)
    }
}

function Invoke-Runner {
    param([string[]]$Arguments)
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $output = & powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -File $RunnerPath @Arguments 2>&1 | Out-String
        $code = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previous
    }
    return [pscustomobject]@{ Output = $output; ExitCode = $code }
}

# Hermetic stub candidate: records that it ran, writes a usage file, emits a small JSON transcript,
# then stays alive briefly so the runner's Win32_Process polling can observe its command line.
$stubScript = Join-Path $root 'stub-candidate.ps1'
$stubMarker = Join-Path $root 'stub-executed.txt'
$stubBody = @'
$marker = Join-Path $PSScriptRoot 'stub-executed.txt'
if ($args -notcontains '--version') {
    [IO.File]::WriteAllText($marker, (Get-Date).ToUniversalTime().ToString('o'), (New-Object System.Text.UTF8Encoding($false)))
}
$names = @('COPILOT_MODEL', 'COPILOT_PROVIDER_MODEL_ID', 'COPILOT_PROVIDER_WIRE_MODEL')
$lines = foreach ($n in $names) { $n + '=' + [string][Environment]::GetEnvironmentVariable($n, 'Process') }
$target = if ($args -contains '--version') { Join-Path $PSScriptRoot 'stub-model-env-version.txt' } else { Join-Path $PSScriptRoot 'stub-model-env.txt' }
[IO.File]::WriteAllLines($target, $lines, (New-Object System.Text.UTF8Encoding($false)))
$usagePath = ''
for ($i = 0; $i -lt $args.Count; $i++) {
    if ($args[$i] -eq '--usage-output-file' -and $i + 1 -lt $args.Count) { $usagePath = $args[$i + 1] }
}
if ($usagePath -ne '') {
    [IO.File]::WriteAllText($usagePath, '{"totalPremiumRequestCost":1,"totalUserRequests":1}', (New-Object System.Text.UTF8Encoding($false)))
}
Write-Output '{"type":"assistant.message","data":{"content":"PONG"}}'
Write-Output '{"type":"result","data":{"exitCode":0}}'
Start-Sleep -Seconds 2
exit 0
'@
[IO.File]::WriteAllText($stubScript, $stubBody, (New-Object System.Text.UTF8Encoding($true)))

$stubCmd = Join-Path $root 'stub-candidate.cmd'
$stubCmdBody = "@echo off`r`npowershell -NoProfile -ExecutionPolicy Bypass -File `"%~dp0stub-candidate.ps1`" %*`r`n"
[IO.File]::WriteAllText($stubCmd, $stubCmdBody, (New-Object System.Text.UTF8Encoding($false)))
$stubSha256 = (Get-FileHash -LiteralPath $stubCmd -Algorithm SHA256).Hash

# 0. the model pin contract: a missing, blank, or auto -Model fails closed before anything runs.
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256
)
Assert-That ($result.ExitCode -ne 0) 'a missing -Model fails closed'
Assert-That (-not (Test-Path -LiteralPath $stubMarker)) 'a missing -Model does not execute the candidate'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256, '-Model', 'auto'
)
Assert-That ($result.ExitCode -ne 0) 'an auto -Model is refused'
Assert-That ($result.Output -match 'auto is refused') 'the auto refusal names the rule'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256, '-Model', 'auto',
    '-Run', '-ProbeRoot', (Join-Path $root 'auto-run')
)
Assert-That ($result.ExitCode -ne 0) 'an auto -Model with -Run is refused'
Assert-That (-not (Test-Path -LiteralPath $stubMarker)) 'an auto -Model with -Run does not execute the candidate'
Assert-That (-not (Test-Path -LiteralPath (Join-Path $root 'auto-run'))) 'an auto -Model with -Run creates no artifact root'
Assert-That (-not (Test-Path -LiteralPath (Join-Path $root 'stub-model-env-version.txt'))) 'an auto -Model with -Run is refused before the version sampling'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256, '-Model', '   '
)
Assert-That ($result.ExitCode -ne 0) 'a blank -Model is refused'
Assert-That ($result.Output -match 'model pin is required') 'the blank refusal names the pin requirement'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256, '-Model', ''
)
Assert-That ($result.ExitCode -ne 0) 'an empty -Model string is refused by parameter binding'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256, '-Model', ("auto`0x")
)
Assert-That ($result.ExitCode -ne 0) 'a model value carrying a control character is refused'
$runnerTokens = $null
$runnerErrors = $null
$runnerAst = [System.Management.Automation.Language.Parser]::ParseFile($RunnerPath, [ref]$runnerTokens, [ref]$runnerErrors)
if ($runnerErrors.Count) { throw 'Runner parser failed.' }
$runnerAssert = $runnerAst.Find({
    param($node)
    $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq 'Assert-ProbeModel'
}, $true)
if (-not $runnerAssert) { throw 'Runner Assert-ProbeModel missing.' }
. ([scriptblock]::Create($runnerAssert.Extent.Text))
$controlMessage = $null
try { $null = Assert-ProbeModel -Value ("auto`0x") } catch { $controlMessage = $_.Exception.Message }
Assert-That ($controlMessage -match 'control characters') 'the control-character refusal fires in-process with its named reason'
# 1. pin mismatch must fail closed and must not run anything.
$mismatchRoot = Join-Path $root 'mismatch'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd,
    '-ExpectedSha256', '0000000000000000000000000000000000000000000000000000000000000000',
    '-Run', '-ProbeRoot', $mismatchRoot
)
Assert-That ($result.ExitCode -ne 0) 'pin mismatch exits non-zero'
Assert-That ($result.Output -match 'pin mismatch') 'pin mismatch reports the pin'
Assert-That (-not (Test-Path -LiteralPath $mismatchRoot)) 'pin mismatch creates no artifact root'
Assert-That (-not (Test-Path -LiteralPath $stubMarker)) 'pin mismatch does not execute the candidate'

# 2. dry run must validate and print, and must not execute the candidate or create artifacts.
$dryRoot = Join-Path $root 'dryrun'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd,
    '-ExpectedSha256', $stubSha256, '-ProbeRoot', $dryRoot
)
Assert-That ($result.ExitCode -eq 0) 'dry run exits zero'
Assert-That ($result.Output -match 'dry run: scenario=provider-smoke') 'dry run reports the scenario'
Assert-That ($result.Output -match 'the candidate was NOT executed and no model call was made') 'dry run states that the candidate was not executed'
Assert-That ($result.Output -match 'versionText=<not sampled') 'dry run does not sample the version text'
Assert-That (-not (Test-Path -LiteralPath $stubMarker)) 'dry run does not execute the candidate'
Assert-That (-not (Test-Path -LiteralPath $dryRoot)) 'dry run creates no artifact root'
Assert-That (-not (Test-Path -LiteralPath (Join-Path $root 'stub-model-env-version.txt'))) 'a dry run never samples the version text'

# 3. a real run must produce the full artifact set and summarise it, and must never let the
# candidate inherit pre-existing model environment variables from the operator environment.
$runRoot = Join-Path $root 'run'
$savedModelEnv = @{}
foreach ($n in @('COPILOT_MODEL', 'COPILOT_PROVIDER_MODEL_ID', 'COPILOT_PROVIDER_WIRE_MODEL')) {
    $savedModelEnv[$n] = [Environment]::GetEnvironmentVariable($n, 'Process')
    [Environment]::SetEnvironmentVariable($n, 'auto', 'Process')
}
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd,
    '-ExpectedSha256', $stubSha256, '-Run', '-ProbeRoot', $runRoot
)
foreach ($n in @('COPILOT_MODEL', 'COPILOT_PROVIDER_MODEL_ID', 'COPILOT_PROVIDER_WIRE_MODEL')) {
    $restoreValue = $savedModelEnv[$n]
    if ($null -eq $restoreValue) {
        [Environment]::SetEnvironmentVariable($n, [NullString]::Value, 'Process')
    } else {
        [Environment]::SetEnvironmentVariable($n, $restoreValue, 'Process')
    }
}
Assert-That ($result.ExitCode -eq 0) 'stub run exits zero'
Assert-That (Test-Path -LiteralPath $stubMarker) 'a real run does execute the candidate'
foreach ($capture in @('stub-model-env.txt', 'stub-model-env-version.txt')) {
    $capturePath = Join-Path $root $capture
    $captureLines = if (Test-Path -LiteralPath $capturePath) { @(Get-Content -LiteralPath $capturePath) } else { @('missing') }
    Assert-That ($captureLines.Count -eq 3 -and ($captureLines | Where-Object { $_ -notmatch '=$' }).Count -eq 0) "$capture proves neither sampling nor the run inherits any model environment variable"
}
$artifacts = @(Get-ChildItem -LiteralPath $runRoot -File -ErrorAction SilentlyContinue)
foreach ($suffix in @('.argv.json', '.osargv.txt', '.stdout.json', '.stderr.txt', '.usage.json', '.result.json')) {
    Assert-That (($artifacts | Where-Object { $_.Name.EndsWith($suffix) }).Count -ge 1) "run writes a $suffix artifact"
}
$osArgv = Get-ChildItem -LiteralPath $runRoot -Filter '*.osargv.txt' | Select-Object -First 1
$osArgvText = if ($osArgv) { Get-Content -LiteralPath $osArgv.FullName -Raw } else { '' }
Assert-That ($osArgvText -match 'stub-candidate') 'OS argv capture sees the spawned stub process'
$argvPath = Get-ChildItem -LiteralPath $runRoot -Filter '*.argv.json' | Select-Object -First 1
$argvRecord = if ($argvPath) { Get-Content -LiteralPath $argvPath.FullName -Raw | ConvertFrom-Json } else { $null }
$modelIndex = if ($argvRecord) { [array]::IndexOf(@($argvRecord.args), '--model') } else { -1 }
Assert-That ($modelIndex -ge 0 -and $modelIndex + 1 -lt @($argvRecord.args).Count -and ([string]@($argvRecord.args)[$modelIndex + 1]) -eq 'gpt-5.3-codex') 'the recorded argv carries the pinned -Model value after --model'
$cValue = if ($argvRecord) {
    $index = [array]::IndexOf(@($argvRecord.args), '-C')
    if ($index -ge 0 -and $index + 1 -lt @($argvRecord.args).Count) { ([string]@($argvRecord.args)[$index + 1]).Trim('"') } else { '' }
} else { '' }
Assert-That ($cValue -ne '') 'the recorded -C value is not empty'
Assert-That ((('{0}' -f $cValue).TrimEnd('\')) -eq (((Join-Path $runRoot 'workspace')).TrimEnd('\'))) 'the recorded -C value points at the probe workspace'
$summaryPath = Get-ChildItem -LiteralPath $runRoot -Filter '*.result.json' | Select-Object -First 1
$summary = if ($summaryPath) { Get-Content -LiteralPath $summaryPath.FullName -Raw | ConvertFrom-Json } else { $null }
Assert-That ($summary -and $summary.exitCode -eq 0) 'summary records the exit code'
Assert-That ($summary -and $summary.premiumRequests -eq 1) 'summary records the premium requests'
Assert-That ($summary -and $summary.expectedReplyHits -ge 1) 'summary counts the expected reply marker'

# 4. the version text is informational by default and fatal only on request.
$versionRoot = Join-Path $root 'version'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
    '-ExpectedVersion', 'definitely-not-present', '-Run', '-ProbeRoot', $versionRoot
)
Assert-That ($result.ExitCode -eq 0) 'version text mismatch is informational by default'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
    '-ExpectedVersion', 'definitely-not-present', '-RequireVersionText', '-Run', '-ProbeRoot', (Join-Path $root 'version-required')
)
Assert-That ($result.ExitCode -ne 0) '-RequireVersionText turns a mismatch into a failure'
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
    '-RequireVersionText', '-ProbeRoot', (Join-Path $root 'version-required-dry')
)
Assert-That ($result.ExitCode -ne 0) '-RequireVersionText without -Run is refused'
Assert-That ($result.Output -match 'requires -Run') 'the refusal names the missing -Run gate'

# 5. the artifact root stays inside <repo>\tmp: no escape, no existing root, no reparse redirection.
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
    '-Run', '-ProbeRoot', (Join-Path $RepoRoot 'outside-probe-root')
)
Assert-That ($result.ExitCode -ne 0) 'a ProbeRoot outside tmp is refused'
Assert-That ($result.Output -match 'must stay inside') 'the refusal names the tmp subtree rule'
Assert-That (-not (Test-Path -LiteralPath (Join-Path $RepoRoot 'outside-probe-root'))) 'the refused root is not created'

$existingRoot = Join-Path $root 'existing'
New-Item -ItemType Directory -Force -Path $existingRoot | Out-Null
$result = Invoke-Runner -Arguments @(
    '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
    '-Run', '-ProbeRoot', $existingRoot
)
Assert-That ($result.ExitCode -ne 0) 'an existing ProbeRoot is refused'
Assert-That ($result.Output -match 'already exists') 'the refusal names the overwrite rule'

$junctionTarget = Join-Path $root 'junction-target'
New-Item -ItemType Directory -Force -Path $junctionTarget | Out-Null
$junction = Join-Path $root 'junction'
$junctionCreated = $true
try { New-Item -ItemType Junction -Path $junction -Target $junctionTarget | Out-Null } catch { $junctionCreated = $false }
if ($junctionCreated) {
    $result = Invoke-Runner -Arguments @(
        '-Scenario', 'provider-smoke', '-Model', 'gpt-5.3-codex', '-Executable', $stubCmd, '-ExpectedSha256', $stubSha256,
        '-Run', '-ProbeRoot', (Join-Path $junction 'child')
    )
    Assert-That ($result.ExitCode -ne 0) 'a ProbeRoot behind a reparse point is refused'
    Assert-That ($result.Output -match 'reparse point') 'the refusal names the reparse rule'
} else {
    Assert-That $false 'the reparse-point fixture could not be created (junction support missing)'
}

if (-not $KeepArtifacts) {
    Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue
    # Leave no empty scratch parent behind: remove tmp\b1-probe only when this run emptied it.
    $parent = Split-Path -Parent $root
    if ((Test-Path -LiteralPath $parent) -and -not (Get-ChildItem -LiteralPath $parent -Force)) {
        Remove-Item -LiteralPath $parent -Force -ErrorAction SilentlyContinue
    }
}

Write-Output ("selftest: checks=$checks failures=$($failures.Count)")
if ($failures.Count -gt 0) {
    $failures | ForEach-Object { Write-Output "failure: $_" }
    exit 1
}
exit 0
