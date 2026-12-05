# P112-RESUME · 02-win 复跑步骤 0 探查（00-resume-probe · 2026-12-05）

- 切片：P112-RESUME `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）
- 执行环境：**Windows 本机**（原裁定 b；VM 退役本片角色）· repo HEAD = `4f8a5c6`（步骤 0 实读）
- 依据：起跑消息（落盘 `05-resume-briefing.md`）；03-ruling.md / 04-ruling-blocked.md 原裁定沿用
- 本目录为复跑新增证据；旧件（`00-step0/`、`c1/`、`c2/`、`02-*.md` 等 27 件冻结）一律未动。

## 1 步骤 0 锚点核对（实测）

| 锚点 | 起跑消息声明 | 实测 | 结论 |
|---|---|---|---|
| HEAD / origin | `4f8a5c6` | `git rev-parse --short HEAD` = `4f8a5c6`；`origin/main` = `4f8a5c6` | ✔ |
| porcelain | 0 | `git status --porcelain -uall` = 0 | ✔ |
| 准则版本 | v1.95（本片不改） | `DELIVERY_DIRECTIVE.md` 头部 = v1.95、CN 正文冻结 | ✔ |
| SELFTEST | 820/820 | `node tools/gates/gate.js --selftest` = `PASS 820/820` | ✔ |
| 三作用域 | TOTAL_FAIL=0 | tree / index / ci 均 `TOTAL_FAIL=0`（`--all --skip-base`） | ✔ |
| 机械读数 | ADR 51 / OB 157 / DR 21 / 顺延 33 | ADR 表最大编号 51；OB 表最大编号 157；DR 表最大编号 21；`顺延第 N 次` 最大 33 | ✔ |
| tmp 顶层 | 三件：`.gitkeep` / `gates-cache` / `P112-S2-SG8-VALIDATION` | 实测同左（P112 目录当时为空） | ✔ |
| P112 证据包 | 29 件冻结入库 | MANIFEST 27 件正文 + MANIFEST/SHA256SUMS 自洽在位 | ✔ |

## 2 pinned CLI 身份复核（DR-1 pin 复验）

- npm 路径 `%APPDATA%\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe`：SIZE=144796448、SHA256=`D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2`、版本 1.0.83、MTIME=2026-09-10T10:12:22.9955681Z。
- 与 DR-1 pin 及旧件 `00-step0/01-pinned-cli-identity.txt` **逐字节一致**；未下载任何新二进制、未改动既有安装。
- 原始读数：`01-pinned-cli-recheck.txt`。

## 3 host-auth 凭据复核（只读，键名存在性）

- `cmdkey /list`：`LegacyGeneric:target=https://github.com:larsonzh.copilot-cli` 在位、`LegacyGeneric:target=git:https://github.com` 在位 ⇒ host-auth 凭据前提**成立**。
- BYOK 四必需键（`COPILOT_PROVIDER_TYPE`/`COPILOT_PROVIDER_BASE_URL`/`COPILOT_PROVIDER_API_KEY`/`COPILOT_PROVIDER_MODEL`）与可选键 `COPILOT_PROVIDER_WIRE_API` 均 `PRESENT=False`，`ProofRail/*` 凭据目标不存在（C2 口径维持「条件可执行」，到 C2 时复核）。
- 原始读数：`02-host-auth-credential-recheck.txt`（只记键名存在性，未读取任何密钥值）。

## 4 安装来源判据预检（256 MiB 二进制 · 新阻断定位）

用当前源码重建的 `prfrail-p112.exe`（P113 修复后）做两次预检：

1. **字节上限阻断已解除** ✔：不再出现 `bound artifact exceeds its byte bound` 错误（旧件 c1 的失败文案消失）。
2. **新阻断 = DELETE 权探测（0x00010000）在祖先目录 `C:\Users\妙妙呜` 上的共享冲突**：`VerifyAIInstallSource` 走到逐权探测阶段后，对组件 **`C:\Users\妙妙呜`（用户主目录，非 copilot.exe 叶节点）** 的 DELETE 探测失败——`The process cannot access the file because it is being used by another process`（ERROR_SHARING_VIOLATION）。三次重复均失败（持久，非瞬时）。SYSTEM 归属控制组 `C:\Windows\System32\cmd.exe` 仍判 OK（`WINDOWS_DENIES=true`），本机自有文件（`D:\` 用户树）走到「mutation right granted」判拒（与旧件 ACL 探针结论一致：所有者隐式 WRITE_DAC）。
3. 原始读数：`03-install-source-precheck.txt`（npm / winget / cmd.exe / 本机控制组 / 持久性复测，全部原始输出；字节级重定向捕获，路径无编码损失）。

**判读**：C1 在绑定摘要（字节上限）之后、spawn 之前会命中同一安装来源判拒；阻断已从「产品字节上限」变为「本机环境状态（主目录句柄共享冲突）+ 用户级安装的 WRITE_DAC 事实」。两条均属安装来源判据范畴 ⇒ 按起跑消息「二 次级阻断处置」第 1 条停下报用户。

## 5 重放步骤（§13.1.20）

- 探针源码 `tmp/P112-S2-SG8-VALIDATION/verify-install-source/main.go` 全文如下（仅调用 `adapters.VerifyAIInstallSource`，零 spawn、零付费）：

```go
// Command verify-install-source is a throwaway probe that calls
// adapters.VerifyAIInstallSource directly, exactly the check the ai check
// command performs for the install-source proof stage. It spawns nothing
// and costs nothing. Reproduced verbatim in the resume probe note for
// replayability (section 13.1.20).
package main

import (
	"fmt"
	"os"

	"github.com/larsonzh/prfrail/internal/adapters"
)

func main() {
	for _, path := range os.Args[1:] {
		facts, err := adapters.VerifyAIInstallSource(path)
		if err != nil {
			fmt.Printf("PATH=%s\n  ERR=%v\n", path, err)
			continue
		}
		fmt.Printf("PATH=%s\n  HASH=%s\n  FILEID=%s\n  PLATFORM=%s/%s\n", path, facts.ExecutableHash, facts.FileID, facts.Platform.OS, facts.Platform.Arch)
		if facts.Immutability.Windows != nil {
			fmt.Printf("  WINDOWS_DENIES=%v ACLHASH=%s\n", facts.Immutability.Windows.DirACLDeniesWriteDelete, facts.Immutability.Windows.ACLEvidenceHash)
		}
		if facts.Immutability.Linux != nil {
			fmt.Printf("  LINUX_UNWRITABLE=%v\n", facts.Immutability.Linux.UnwritablePath)
		}
		fmt.Printf("  OK\n")
	}
}
```

- 构建：`go build -o tmp\P112-S2-SG8-VALIDATION\verify-install-source.exe .\tmp\P112-S2-SG8-VALIDATION\verify-install-source`
- 运行（字节级重定向捕获）：`Start-Process verify-install-source.exe -ArgumentList '<path>' -RedirectStandardOutput <out> -NoNewWindow -Wait`
- 产品侧等价命令：`tmp\P112-S2-SG8-VALIDATION\prfrail-p112.exe ai check --channel agent-runner-cli --copilot <path> --max-requests 1 --out <out> --chain 02-win\chain-host.json --json`（C1 执行件见 `c1-resume/`）。
