# P112 S2-SG8-VALIDATION · 02-win 步骤 0（环境与前置事实）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）
- 执行环境：**Windows 本机**（用户 2026-12-05 裁定 b；Ubuntu VM `10.0.0.199` 退役本片角色）
- 日期：2026-12-05 · repo HEAD = `b95b4be`（未做任何 git 写操作）

## 1 主机与工具链

| 项 | 读数 | 证据 |
|---|---|---|
| 主机 / 用户 | `lzhpsx360\妙妙呜` | `whoami` |
| 令牌完整性 | `Mandatory Label\Medium Mandatory Level`（`Administrators` 组为「只用于拒绝」） | `whoami /groups` |
| Go | `go1.27.0 windows/amd64` | `go version` |
| Node | `v24.17.0` | `node --version` |
| 构建 | `go build -o tmp/prfrail-p112.exe ./cmd/prfrail` ⇒ BUILD-OK，9,048,064 字节 | 终端读数 |
| 工作区状态 | `git status --porcelain -uall` = 14 项（本片证据件 + `docs/t027/REMAINING_SLICES{,EN}.md` 步骤 0 台账改动） | 终端读数 |

说明：Medium 令牌是**有意的**运行条件——它决定安装来源 ACL 判定中「本用户令牌」的实际权限面（见 §3）。

## 2 pinned Copilot CLI 定位与身份（DR-1 pin 复核）

本机按「144,796,448 字节 + `copilot*.exe`」检索命中两处，**sha256 逐字节一致**，均与 DR-1 pin `D3F3BB7B…0F671EE2` 相符：

| 路径 | 大小 | sha256 | 版本 |
|---|---|---|---|
| `%APPDATA%\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe` | 144,796,448 | `D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2` | 1.0.83 |
| `%LOCALAPPDATA%\Microsoft\WinGet\Packages\GitHub.Copilot_…\copilot.exe` | 144,796,448 | 同上（逐字节一致） | 1.0.83 |

原始读数：`00-step0/01-pinned-cli-identity.txt`。**未下载任何新二进制、未改动既有安装。**

## 3 决定性前置事实：产品对探针可执行文件的 64 MiB 上限

产品在三个位置以 `copilotCLIExecutableMaxBytes = int64(64 << 20)`（67,108,864 字节）为上界绑定探针可执行文件：

| 位置 | 作用 |
|---|---|
| `internal/adapters/ai_probe_copilot_executor.go:29` | 常量定义 |
| `internal/adapters/ai_probe_copilot_executor.go:36-43` `CopilotCLIExecutableHash` | 接收方绑定的摘要计算（`evidence.OpenBoundFile(path, bound)`，`:41`） |
| `internal/adapters/ai_install_proof.go:431` | 安装来源证明的叶节点打开（`evidence.OpenBoundDirFile(..., bound)`） |
| `internal/guard/executable_binding.go:35` | `managedExecutableMaxBytes` 同一 64 MiB 上限（spawn 守卫侧） |

pinned CLI 为 **144,796,448 字节 = 2.16 × 上限**。用产品自身的校验器直接验证（`00-step0/02-install-source-verifier.txt`）：

```
PATH=C:\Users\<user>\AppData\Roaming\npm\...\copilot.exe
  ERR=AI install source is not proven immutable: ... bound artifact exceeds its byte bound:
      copilot.exe is 144796448 bytes at the 67108864 byte bound
PATH=C:\Users\<user>\AppData\Local\Microsoft\WinGet\Packages\...\copilot.exe
  ERR=同上
PATH=C:\Windows\System32\cmd.exe
  WINDOWS_DENIES=true  ACLHASH=sha256:a0207e07...
  OK
```

**差分结论**：校验器本身在本机工作正常（SYSTEM 归属路径 `cmd.exe` 判 OK），失败点**不是** ACL 判据，而是**字节上限**。该上限与宿主、凭据、安装位置均无关 ⇒ pinned 候选在任何宿主上都无法通过。

> 编码说明：`02-install-source-verifier.txt` 中 `C:\Users\` 后的中文用户名显示为乱码，是 Go 以 UTF-8 向 GBK 控制台输出造成的**显示**现象；同一次调用已成功打开该路径的绑定目录（错误信息同时给出目录对象身份 `win32:1825482194:1835008:849795`），且 `c1/01-stdout.txt` 的 `COMMAND:` 行（PowerShell 直写 UTF-8）中文完好，故 argv 传递无编码损失。

## 4 次级前置事实：用户归属安装目录的 ACL 判据（若上限解除，仍会阻断）

即使把字节上限提高到超过 144 MiB，用户级安装路径仍会被 `verifyInstallSourceImmutability` 拒绝：该判据要求「本用户令牌」在**整条祖先链**上对 `FILE_ADD_FILE / FILE_ADD_SUBDIRECTORY / FILE_DELETE_CHILD / FILE_WRITE_ATTRIBUTES / DELETE / WRITE_DAC / WRITE_OWNER` 全部被拒。实测（`00-step0/03-acl-capability-probe.txt`，目录所有者 = 当前用户、DACL 仅授 `Users:(OI)(CI)RX`）：

```
C:\p112-acl-probe            0x00040000 GRANTED   <-- FILE_WRITE_DAC
C:\p112-acl-probe\payload.exe 0x00040000 GRANTED  <-- FILE_WRITE_DAC
（其余六项均 DENIED）
```

原因：Windows 访问检查对**对象所有者**隐式授予 `READ_CONTROL` 与 `WRITE_DAC`。因此**任何由本用户创建的目录/文件都不可能通过该判据**；可通行路径必须是管理员/SYSTEM 归属、且对本用户只读的安装目录（例如 `C:\Program Files\…`，其祖先 `C:\` 的 `Authenticated Users:(AD)` 创建权按 `installSourceVolumeRootMutationRights` 已被显式排除）。

本机 `%APPDATA%`、`%LOCALAPPDATA%` 两处 pin 均为用户级安装 ⇒ 属第 2 类阻断。

## 5 主机认证与 BYOK 前置（只读探查）

| 项 | 读数 | 意义 |
|---|---|---|
| Windows 凭据管理器 | 存在 `LegacyGeneric:target=https://github.com:larsonzh.copilot-cli`、`target=git:https://github.com` | host-auth 凭据**在位**（C1 的凭据前提成立） |
| BYOK 四键 env | `COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL/WIRE_API` 均 `PRESENT=False` | BYOK 四键未设置 |
| ProofRail 专用密钥 | `cmdkey /list` 无 `ProofRail/*` 目标 | `windows-credential:ProofRail/deepseek` 未配置 |
| `%USERPROFILE%\.copilot` | 存在 | 与凭据在位一致 |

原始读数：`c2/00-credential-probe.txt`（只记键名存在性，**未读取任何密钥值**）。

## 6 链配置与 CLI 旗标自检

- `prfrail validate --chain 02-win/chain-host.json --json` ⇒ `ok=true`、`exitCode=0`、`taskCount=1`、`stepCount=1`、`warnings=[]`。
- `ai check` / `run` / `ai verify` 的 `--help` 原始读数：`00-step0/04-cli-flags.txt`；与方案书 §1 的命令形态**逐旗标一致**（`--channel/--copilot/--max-requests/--out/--chain/--json/--workspace`；run 侧 `--request-record/--capability-record/--enforcement-record/--availability-record/--agent-cli/--agent-version/--agent-run-args/--agent-env-allow/--probe-permit/--authorization-ledger/--cost-ledger/--run-dir/--run-id`）。

## 7 结论

步骤 0 的**前置条件**（工具链、pinned CLI、host-auth 凭据、链配置）全部到位；但产品侧的 64 MiB 可执行文件上限使 pinned CLI **在任何宿主上都无法被该探针绑定**。C1 据此执行并取得权威拒绝读数，见 `02-execution-notes.md`。
