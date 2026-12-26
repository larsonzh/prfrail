# ProofRail S1 Windows 便携 ZIP 安装指南

[English](INSTALLATION_EN.md)

日期：2026-09-10。S1 安装模型已冻结为：Windows 11 amd64 便携 ZIP、手工解压到用户选择的独立目录、始终用 `prfrail.exe` 的显式路径运行，不修改 `PATH`、注册表或系统目录。ZIP 解压后只有一个 `prfrail/` 顶层目录，四个发行文件均在其中。正式 GitHub Release `v0.1.0` 已创建（2026-11-17，P78 `RELEASE-ZIP-BINDING`）；最终 ZIP 已按 §2 下载并复验通过，与最终发行物结构相同。

## 1. 环境要求与能力层次

| 项目 | 核心离线 CLI / CLI Agent | SessionBridge visible 黑箱候选 |
|---|---|---|
| 操作系统/架构 | Windows 11 amd64（x86-64）；S1 唯一正式支持候选 | 同核心要求；VS Code 与扩展也必须在该用户会话中运行 |
| CPU/内存 | 无独立 GPU 要求；尚无可据以承诺固定最低 CPU、内存的 S1 性能基准 | 另受 VS Code、Copilot Chat 和目标项目工具链需求约束 |
| 磁盘 | 可写安装目录，以及彼此分离且容量足够的源目录、run workspace、state/store 和备份目录 | 还需 SessionBridge 文件通道空间；证据与快照容量取决于项目规模 |
| ProofRail 运行依赖 | 便携 `prfrail.exe` 不要求 Go、Python、Node.js、数据库、Docker 或管理员权限 | 核心二进制要求不变 |
| 主机软件 | Windows PowerShell 5.1+ 仅用于本指南的解压/核验命令；浏览器或可选 GitHub CLI 用于下载。仅启用正式 AgentRunner 时，另需 GitHub Copilot CLI 1.0.83（Windows x64 当前固定候选） | VS Code 1.82+、已登录且可用的 GitHub Copilot Chat、SessionBridge 0.1.1 扩展；不要求安装 GitHub Copilot CLI |
| 项目工具 | `validate`/`preview` 不要求项目编译器；实际 harness 必须预装其声明的编译器、解释器、构建和测试工具 | 同左；ProofRail 不静默安装这些工具 |
| 网络 | 下载时访问 GitHub；下载和核验完成后，当前 `version`/`validate`/`preview` 可离线运行 | Copilot Chat 模型调用需要宿主可用网络、账号/订阅和模型权限 |

SessionBridge 不是核心离线 CLI 或 AgentRunner 的安装依赖。正式 AI 执行需另行安装 T026 能力矩阵支持且版本/摘要固定的 CLI Agent；当前 Windows x64 候选是 GitHub Copilot CLI 1.0.83。它不是运行 `version`、`validate`、`preview` 或其他核心离线命令的前置条件。仅当用户选择 `supervised-black-box` 时，才需要 VS Code、可用的 Copilot Chat 和 SessionBridge 0.1.1；该模式必须由用户监督，并在启动前确认 ProofRail 无法证明工具/命令、越界读取、网络、实际费用、全部后台进程、会话连续性及 commit/push/发布等外部副作用。ProofRail 只保证隔离和归还后的产物扫描、独立门禁、证据与评审。

### 1.1 正式 AgentRunner 的 GitHub Copilot CLI 条件依赖

仅计划启用正式 AgentRunner 的用户需要安装 GitHub Copilot CLI。Windows x64 当前固定并验证的候选版本为 1.0.83；后续版本不得仅因更高而自动视为兼容，仍须重新固定实际版本/可执行文件摘要并通过能力矩阵。CLI 模型调用还要求可用的 GitHub Copilot 账号/订阅、网络和模型权限，并可能产生用量或费用。1.0.83 不接受 classic PAT；必须在用户自己的终端按 CLI 官方流程登录，或使用 fine-grained PAT 等受支持凭据。不要把 token 发送给 ProofRail、AI 助手，或写入命令行、配置样例和日志。

推荐使用 Windows Package Manager；该包可能同时安装或要求 PowerShell 7，但 ProofRail 便携核心本身仍不依赖 PowerShell 7：

```powershell
winget install GitHub.Copilot
```

无法使用 winget 时，可使用已安装的 Node.js/npm：

```powershell
npm install -g @github/copilot
```

安装后重启终端并核验：

```powershell
copilot --version
Get-Command copilot
```

`copilot --version` 必须返回计划固定的版本。VS Code 可能把自己的 `copilot.ps1` bootstrap 放在 PATH 前面，因此 `Get-Command copilot` 显示该脚本不等于真实 CLI 缺失；只要版本命令能成功转发，ProofRail 后续 preflight 仍会解析并固定最终原生可执行文件摘要。不要把 `--help`、版本输出或提示词承诺当作非交互、权限、网络、会话恢复、停机和用量能力已经通过的证据；这些能力必须由 T026 运行探针验证。更新 CLI 后必须重新运行 preflight，不能沿用旧摘要。

版本核验不验证认证状态。若运行日志报告 `Classic PATs are not supported`，请在自己的终端移除或替换注入给 Copilot CLI 的 classic PAT，并重新完成受支持的认证；不要把凭据值粘贴到诊断、工单或聊天中。认证修复后仍须重新取得模型调用授权并运行 T026 preflight，不能把登录成功等同于能力矩阵通过。

Copilot CLI 的模型选择独立于 VS Code 聊天输入框。单次非交互运行可用 `--model <name>` 选择该 CLI 版本和账号当前支持的模型，或用 `--model auto` 交给 CLI 路由；不传参数时使用 CLI 自身的 `model` 配置或默认值。模型可用性、倍率和计费由账号、订阅和当时的 GitHub Copilot 服务规则决定，ProofRail 不应硬编码“某模型免费”或沿用 VS Code UI 的选择。

不要混淆客户端程序与运行时通道：AgentRunner 直接调用固定 CLI Agent；SessionBridge 内置客户端和可选诊断客户端通过文件 IPC，通道目录默认在 Windows 为 `%TEMP%\sessbridge`，目标 VS Code 实例由 PID 选择。黑箱候选固定 `mode=visible`、`legacy=false`；visible 回执只证明界面投递，用户必须显式归还隔离 workspace。`silent` 仅用于辅助分析，`auto` 不进入正式流程。

SessionBridge 独立联调可验证 visible 投递、`@sbr-review` 和 silent 多轮；它们不证明 ProofRail 产品完成。黑箱模式只能由用户显式选择，绝不作为 AgentRunner 或 silent 失败后的自动回退；风险确认不能豁免隔离、秘密扫描、独立门禁和评审。

当前 ProofRail 尚未实现 AgentRunner 与正式 CLI Agent adapter；黑箱模式所需的 visible 投递、TUI 风险确认与显式归还流程已由 T028 实现（产品侧），但真实 CLI 端到端仍依赖 T027-B 的 visible 通道接线，尚不可运行发布。`internal/adapters/sessbridge.go` 只有消费方提供的 `SilentClient` 接口；安装扩展不等于任何 AI 闭环可用，不能把 noop-only `run` 扩大解释为 AI 已能自动改码。

当前发行候选没有图形窗口或完整统一 TUI。`prfrail.exe` 使用普通终端中的逐行 CLI 文本，默认无 ANSI 颜色，并为自动化提供 `--json`；T025 已提供 `interactions list/respond/tui` 聚焦交互收件箱。它可直接在 Windows Terminal、PowerShell 或 VS Code 集成终端中运行。Bubble Tea v1.3.4 仅完成过隔离可行性原型，尚未链接进当前二进制。S1 优先用“一个终端、短命令、可复制路径”降低学习成本，而不把原型界面冒充已交付功能。

### 1.2 受管身份提升运行的特权前置

以 `dedicated` 身份启动受管进程（提升运行）时，提升令牌须持有 `SeAssignPrimaryTokenPrivilege`；该特权在 Windows 默认只授予 LOCAL SERVICE 与 NETWORK SERVICE，Administrators 默认不持；缺失时受管进程启动以 `CreateProcessAsUserW` 的 1314 错误 fail-closed，绝不回落当前操作员令牌；环境处置 = 授予该特权（LSA 授权）并注销重登刷新登录令牌；其余受管身份相关特权未实测、不在此声明。
## 2. 下载与离线核验

从 [S1 自托管证据](validation/s1-selfhost.md) 选择已通过可信矩阵的 GitHub Actions run。run 页的 `head_sha` 是 verifier commit，不是 candidate commit；必须同时核对证据报告中的 run ID、verifier commit、candidate commit 和全部 job 结论。

浏览器方式会保留 ZIP：登录 GitHub，打开 `https://github.com/larsonzh/prfrail/actions/runs/<run-id>`，在页面底部 **Artifacts** 区点击 `prfrail-Windows-<full-candidate-commit>`。下载文件通常名为 `prfrail-Windows-<full-candidate-commit>.zip`。

命令行下载会先检测已安装且已认证的 GitHub CLI：可用时，`gh run download` 会把 artifact 自动解压到 `--dir`，不会保留外层 ZIP；下载后四个文件位于 `$DownloadDir\prfrail`，因此跳过下方的 `Expand-Archive`。没有可用 `gh` 时，脚本改用 GitHub Actions REST API 下载 ZIP，再执行下方的 `Expand-Archive`。API 回退要求把具有该仓库 Actions 读取权限的 token 放入进程环境变量 `GH_TOKEN` 或 `GITHUB_TOKEN`；不要把 token 写进脚本、命令行参数或日志。SSH 密钥不能认证 GitHub REST API。

```powershell
$Repository = 'larsonzh/prfrail'
$RunId = '<run-id>'
$CandidateCommit = '<full-candidate-commit>'
$Artifact = "prfrail-Windows-$CandidateCommit"
$DownloadDir = Join-Path '<user-selected-independent-directory>' $CandidateCommit

$ghCommand = Get-Command gh -ErrorAction SilentlyContinue
$ghReady = $false
if ($ghCommand) {
    gh auth status *> $null
    $ghReady = ($LASTEXITCODE -eq 0)
}

if ($ghReady) {
    gh run view $RunId --repo $Repository
    gh run download $RunId --repo $Repository --name $Artifact --dir $DownloadDir
    if ($LASTEXITCODE -ne 0) {
        throw "Artifact download failed: $Artifact"
    }
    $InstallDir = Join-Path $DownloadDir 'prfrail'
    $Archive = $null
} else {
    $Token = $env:GH_TOKEN
    if (-not $Token) { $Token = $env:GITHUB_TOKEN }
    if (-not $Token) {
        throw 'GitHub CLI is unavailable or unauthenticated; set GH_TOKEN or GITHUB_TOKEN for the REST fallback'
    }

    $Headers = @{
        Authorization = "Bearer $Token"
        Accept = 'application/vnd.github+json'
        'X-GitHub-Api-Version' = '2022-11-28'
        'User-Agent' = 'ProofRail-install-guide'
    }
    $ListUri = "https://api.github.com/repos/$Repository/actions/runs/$RunId/artifacts?name=$Artifact"
    $Response = Invoke-RestMethod -Method Get -Uri $ListUri -Headers $Headers
    $Matches = @($Response.artifacts | Where-Object { $_.name -eq $Artifact })
    if ($Matches.Count -ne 1) {
        throw "Expected exactly one artifact named $Artifact in run $RunId; found $($Matches.Count)"
    }
    if ($Matches[0].expired) {
        throw "Artifact has expired: $Artifact"
    }

    New-Item -ItemType Directory -Path $DownloadDir -Force | Out-Null
    $Archive = Join-Path $DownloadDir "$Artifact.zip"
    $DownloadUri = "https://api.github.com/repos/$Repository/actions/artifacts/$($Matches[0].id)/zip"
    Invoke-WebRequest -UseBasicParsing -Uri $DownloadUri -Headers $Headers -OutFile $Archive
}
```

以下是浏览器或 REST API 下载 ZIP 后的解压路径；`gh` 分支已经自动解压，应跳过本段。将三个值替换为实际下载文件、完整 candidate commit 和当前用户可写的独立目录；若刚执行 REST 分支，则保留已经设置的 `$Archive`，不再执行第一行：

```powershell
$Archive = (Resolve-Path '.\prfrail-Windows-<full-commit>.zip').Path
$CandidateCommit = '<full-commit>'
$InstallRoot = '<user-selected-independent-directory>'
$ExtractDir = Join-Path $InstallRoot $CandidateCommit
$InstallDir = Join-Path $ExtractDir 'prfrail'

New-Item -ItemType Directory -Path $ExtractDir -Force | Out-Null
Expand-Archive -LiteralPath $Archive -DestinationPath $ExtractDir

Push-Location $InstallDir
try {
    foreach ($line in Get-Content -LiteralPath '.\SHA256SUMS') {
        if ($line -notmatch '^([0-9a-f]{64})  ([^\\/]+)$') {
            throw "Invalid SHA256SUMS line: $line"
        }
        $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $Matches[2]).Hash.ToLowerInvariant()
        if ($actual -ne $Matches[1]) {
            throw "SHA-256 mismatch: $($Matches[2])"
        }
    }
    Get-Content -Raw -LiteralPath '.\sbom.spdx.json' | ConvertFrom-Json | Out-Null
    Get-Content -Raw -LiteralPath '.\licenses.json' | ConvertFrom-Json | Out-Null
    $version = & '.\prfrail.exe' version --json | ConvertFrom-Json
    if ($version.data.version -ne "0.1.0+$CandidateCommit") {
        throw "Candidate version mismatch: $($version.data.version)"
    }
} finally {
    Pop-Location
}
```

预期解压根目录只含 `prfrail/`，该目录只含 `prfrail.exe`、`SHA256SUMS`、`sbom.spdx.json` 和 `licenses.json`。校验和只证明文件与清单一致，不认证发布者身份；run/verifier/candidate 必须从受信发布记录独立核对，包内 `version --json` 必须绑定同一 candidate commit。不要执行平台或 commit 不匹配的二进制。Actions artifact 可能过期，它不是长期正式下载入口。

正式下载入口为 GitHub Release `v0.1.0` 的资产 `prfrail-Windows-c93571352f456a275d6e71ce3e084c9f96360e86.zip`（`https://github.com/larsonzh/prfrail/releases/tag/v0.1.0`）；下方 Actions run 下载路径保留为 CI 证据下载路径。

## 3. 五步快速上手

以下路径先验证无副作用的核心 CLI，不要求 SessionBridge，也不会调用 AI：

1. 按上一节下载、解压并核验四个发行文件。
2. 在独立测试 workspace 执行 `init`，生成最小 `proofrail.chain.json`。
3. 执行 `validate`，确认配置有效及当前 CLI 是否可运行。
4. 执行只读 `preview`，核对权限边界、unknown 和零调用计数。
5. 仅对 noop-only 链执行 `run`，随后用 `report` 查看结果；不要从此推断 executable/AI 闭环已可用。

```powershell
$PrfRail = Join-Path $InstallDir 'prfrail.exe'
$Workspace = '<empty-test-workspace>'
$RunRoot = '<separate-run-root>'
$RunDir = Join-Path $RunRoot 'quickstart'

New-Item -ItemType Directory -Path $Workspace, $RunRoot -Force | Out-Null

& $PrfRail init --workspace $Workspace
& $PrfRail validate --chain (Join-Path $Workspace 'proofrail.chain.json')
& $PrfRail preview --chain (Join-Path $Workspace 'proofrail.chain.json')
& $PrfRail run --chain (Join-Path $Workspace 'proofrail.chain.json') --run-id quickstart --run-dir $RunDir
& $PrfRail report --run-dir $RunDir
```

## 4. 首次运行检查

不把安装目录加入 `PATH`。在独立测试 workspace 中使用完整路径：

```powershell
$PrfRail = Join-Path $InstallDir 'prfrail.exe'
& $PrfRail version --json
& $PrfRail validate --chain 'C:\path\to\workspace\proofrail.chain.json' --json
& $PrfRail preview --chain 'C:\path\to\workspace\proofrail.chain.json' --json
```

`preview` 是离线只读操作。当前 `run` 仅支持 noop-only 任务链；executable `code/build/verify` step 会 fail-close。运行目录、state/store 和源目录必须显式分离。

## 5. 升级与回滚

1. 停止所有 ProofRail 写者，完成并验证 state/store 备份。
2. 按第 1 节把新 ZIP 解压到新的 commit 目录；不得覆盖旧目录。
3. 核验新版并用新版完整路径执行只读 `version`、`validate` 和 `preview`。
4. 升级通过后，后续命令改用新版完整路径；旧目录保留为回滚点。
5. 回滚时停止写者，改回旧版完整路径，并以只读方式核验历史 run。不要用旧程序写入已由不兼容新版本迁移的数据。

升级边界（P84 起）：P84 之前的版本把资源租约锁实现为 `<租约记录路径>.lock` 目录（Mkdir 目录锁）。本版改为同名锁文件上的 OS 级锁，因此首次 `Claim`/`Reclaim` 若返回 `ErrLeaseLockPathIsDirectory`（错误文本含 `legacy lock directory`），说明该路径仍被旧版遗留目录占用。本版既不自动删除也不盲迁：请先按第 1 步证明旧 run 已停机，再人工移除 `<租约记录路径>.lock` 遗留目录后重试；旧 run 未确认停机前不得移除，否则两个写者可能同时持有同一资源。

没有自动更新、`current` 链接或隐式版本切换。每次切换都由操作员显式选择二进制路径。

## 6. 卸载

确认没有运行中的 ProofRail 进程后，只删除对应版本的二进制目录。由于安装从未修改 `PATH`、注册表或系统目录，无需恢复这些设置。证据、配置、run 和 store 默认保留；删除它们需要单独授权并先确认保留/审计要求。

本页 §2 命令已于 2026-11-17 用最终 ZIP `prfrail-Windows-c93571352f456a275d6e71ce3e084c9f96360e86.zip` 复验通过，并在 [S1 exit 报告](validation/s1-exit.md)、[支持矩阵](S1_SUPPORT_MATRIX.md)和[发行说明](S1_RELEASE_NOTES.md)中绑定：版本 `v0.1.0`、candidate commit `c93571352f456a275d6e71ce3e084c9f96360e86`、CI run `44043705691`、文件名 `prfrail-Windows-c93571352f456a275d6e71ce3e084c9f96360e86.zip`。