param(
    [Parameter(Mandatory = $true)][string]$Section
)

$ErrorActionPreference = 'Stop'

# Force UTF-8 (no BOM) for both the pipeline output and native-command decoding
# so the captured .raw files stay UTF-8 on this non-English Windows host.
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
[Console]::OutputEncoding = $utf8NoBom
$OutputEncoding = $utf8NoBom

# Keep Windows PowerShell 5.1 able to auto-load its own modules even when the
# caller (pwsh 7) exported a PSModulePath that does not contain $PSHOME\Modules.
$hostModules = Join-Path $PSHOME 'Modules'
$currentModules = ($env:PSModulePath -split ';')
if (($PSVersionTable.PSVersion.Major -lt 6) -or ($currentModules -notcontains $hostModules)) {
    $env:PSModulePath = (@($hostModules, (Join-Path $env:ProgramFiles 'WindowsPowerShell\Modules')) -join ';')
}

$cli = 'C:\Program Files\prfrail-copilot\copilot.exe'
$installDir = 'C:\Program Files\prfrail-copilot'

switch ($Section) {
    'pinned' {
        $item = Get-Item -LiteralPath $cli
        Write-Output ('PATH=' + $item.FullName)
        Write-Output ('SHA256=' + (Get-FileHash -Algorithm SHA256 -LiteralPath $cli).Hash)
        Write-Output ('SIZE=' + $item.Length)
        Write-Output ('VERSION=' + $item.VersionInfo.FileVersion)
        Write-Output ('MTIME=' + $item.LastWriteTimeUtc.ToString('o'))
    }
    'hostauth' {
        $versionOut = & $cli --version 2>&1
        $versionExit = $LASTEXITCODE
        Write-Output ('VERSION_EXIT=' + $versionExit)
        foreach ($line in $versionOut) { Write-Output ('VERSION_OUT=' + $line) }
        Write-Output 'CMDKEY_GITHUB_COPILOT:'
        $keyLines = & cmdkey /list 2>&1
        $hits = @($keyLines | Select-String -Pattern 'github|GitHub|Copilot')
        if ($hits.Count -eq 0) {
            Write-Output '  (none)'
        }
        else {
            Write-Output ('  MATCHES=' + $hits.Count + ' (account and target identifiers redacted per DELIVERY_DIRECTIVE 7.3)')
        }
    }
    'install' {
        Write-Output ('ICACLS_DIR=' + $installDir)
        & icacls "$installDir" 2>&1 | ForEach-Object { Write-Output ('  ' + $_) }
        Write-Output ('ICACLS_EXE=' + $cli)
        & icacls "$cli" 2>&1 | ForEach-Object { Write-Output ('  ' + $_) }
        Write-Output ('OWNER_DIR=' + (Get-Acl -LiteralPath $installDir).Owner)
        Write-Output ('OWNER_EXE=' + (Get-Acl -LiteralPath $cli).Owner)
    }
    'connectivity' {
        Write-Output 'CURL_HEAD=https://api.github.com'
        $curlOut = & curl.exe -sI -m 12 https://api.github.com 2>&1
        $curlExit = $LASTEXITCODE
        foreach ($line in $curlOut) { Write-Output ('  ' + $line) }
        Write-Output ('CURL_EXIT=' + $curlExit)
    }
    'byok' {
        $keys = @(
            'COPILOT_PROVIDER_TYPE',
            'COPILOT_PROVIDER_BASE_URL',
            'COPILOT_PROVIDER_API_KEY',
            'COPILOT_PROVIDER_MODEL',
            'COPILOT_PROVIDER_WIRE_API'
        )
        Write-Output 'ENV_PRESENCE (presence only; values are never read):'
        foreach ($key in $keys) {
            $value = [Environment]::GetEnvironmentVariable($key, 'Process')
            $present = ($null -ne $value) -and ($value.Length -gt 0)
            Write-Output ('  ' + $key + ' PRESENT=' + $present)
        }
        Write-Output 'CMDKEY_PROOFRAIL:'
        $keyLines = & cmdkey /list 2>&1
        $hits = @($keyLines | Select-String -Pattern 'ProofRail')
        Write-Output ('  MATCHES=' + $hits.Count + ' (identifiers not transcribed per DELIVERY_DIRECTIVE 7.3)')
    }
    default {
        Write-Output ('UNKNOWN_SECTION=' + $Section)
        exit 3
    }
}
