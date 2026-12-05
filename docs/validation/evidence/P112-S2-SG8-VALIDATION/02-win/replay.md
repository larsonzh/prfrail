# P112 S2-SG8-VALIDATION · 02-win 重建与复现（replay）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）· 日期：2026-12-05
- 用途：让 ③/⑤/⑥/⑦ 能在**不依赖本次终端状态**的前提下重建每一个读数，以及为后续解锁切片保留**构造件**的重建步骤（§5）。
- 纪律：本片所有 `tmp/` 下的脚本与诊断程序**用完即删**，因此其源码在此逐字留档（§3/§4）；证据包内的 `.md` 为 UTF-8 with BOM + LF，`.json` 与 `.txt` 为 UTF-8 without BOM + LF。

## 1 C1 复现（已执行的唯一付费候选调用，实际 0 付费）

前置：
1. 在仓库根构建：`go build -o tmp/prfrail-p112.exe ./cmd/prfrail`。
2. 链配置 = `02-win/chain-host.json`（本片自带；`validate` 已 ok）。
3. pinned CLI = `%APPDATA%\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe`（sha256 `D3F3BB7B…0F671EE2`、144,796,448 字节、版本 1.0.83）。

命令（逐字，与 `c1/01-stdout.txt` 的 `COMMAND:` 行一致）：

```powershell
"D:\LZProjects\prfrail\tmp\prfrail-p112.exe" ai check `
  --chain D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\chain-host.json `
  --channel agent-runner-cli `
  --copilot C:\Users\妙妙呜\AppData\Roaming\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe `
  --max-requests 1 `
  --out D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\c1\availability.json `
  --workspace D:\LZProjects\prfrail\docs\validation\evidence\P112-S2-SG8-VALIDATION\02-win\c1\ws `
  --json
```

预期复现：`exit=1`，stdout 为 `{"command":"ai check","ok":false,"exitCode":1,"error":"AI probe receiver binding invalid: hash the probe executable: bound artifact exceeds its byte bound: copilot.exe is 144796448 bytes at the 67108864 byte bound","errorClass":"cli_unavailable"}`，stderr 空，`c1/availability.json` **不生成**。

> 复现注意：`--out` 目标必须不存在；若上一次复现已留下同名文件，产品会以「already exists」拒绝，读数即不具可比性。

## 2 步骤 0 复现（pinned CLI 身份）

```powershell
Get-ChildItem "$env:LOCALAPPDATA","$env:APPDATA" -Filter 'copilot*.exe' -File -Recurse -ErrorAction SilentlyContinue |
  Where-Object { $_.Length -eq 144796448 } |
  ForEach-Object { $_.FullName; $_.Length; (Get-FileHash -Algorithm SHA256 -LiteralPath $_.FullName).Hash }
```

## 3 安装来源校验器差分（临时程序，源码逐字留档）

`tmp/p112-verify/main.go`（位于模块内，故可 import `internal/...`；**本片未修改任何生产代码**）：

```go
package main

import (
	"fmt"
	"os"

	"github.com/larsonzh/prfrail/internal/adapters"
)

func main() {
	for _, path := range os.Args[1:] {
		facts, err := adapters.VerifyAIInstallSource(path)
		fmt.Printf("PATH=%s\n", path)
		fmt.Printf("  FILEID=%s\n", facts.FileID)
		fmt.Printf("  HASH=%s\n", facts.ExecutableHash)
		if facts.Immutability.Windows != nil {
			fmt.Printf("  WINDOWS_DENIES=%v ACLHASH=%s\n", facts.Immutability.Windows.DirACLDeniesWriteDelete, facts.Immutability.Windows.ACLEvidenceHash)
		}
		if err != nil {
			fmt.Printf("  ERR=%v\n", err)
		} else {
			fmt.Printf("  OK\n")
		}
	}
}
```

```powershell
go run .\tmp\p112-verify "<npm copilot.exe>" "<winget copilot.exe>" "C:\Windows\System32\cmd.exe"
```

原始读数：`00-step0/02-install-source-verifier.txt`。要点：两处 pin 均在**打开/摘要**阶段被 `67108864` 字节上限拒绝；`cmd.exe` 判 `OK`（`WINDOWS_DENIES=true`）。

## 4 ACL 能力探针（临时程序，源码逐字留档）

`tmp/p112-aclprobe/main.go`：

```go
package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func probe(name string, directory bool) {
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		fmt.Println("encode err:", err)
		return
	}
	attrs := uint32(syscall.FILE_ATTRIBUTE_NORMAL)
	if directory {
		attrs = syscall.FILE_FLAG_BACKUP_SEMANTICS
	}
	rights := []uint32{0x00000002, 0x00000004, 0x00000010, 0x00000040, 0x00000100, 0x00010000, 0x00040000, 0x00080000}
	for _, r := range rights {
		h, err := syscall.CreateFile(ptr, r, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, attrs, 0)
		switch {
		case err == nil:
			_ = syscall.CloseHandle(h)
			fmt.Printf("%-60s 0x%08x GRANTED\n", name, r)
		case errors.Is(err, syscall.ERROR_ACCESS_DENIED):
			fmt.Printf("%-60s 0x%08x DENIED\n", name, r)
		default:
			fmt.Printf("%-60s 0x%08x ERR %v\n", name, r, err)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: aclprobe <dir>")
		return
	}
	dir := os.Args[1]
	probe(dir, true)
	probe(dir+`\payload.exe`, false)
}
```

构建与清理（**必须成对执行**，否则会在 `C:\` 根留下只读目录）：

```powershell
New-Item -ItemType Directory -Path 'C:\p112-acl-probe' -Force | Out-Null
Copy-Item tmp\prfrail-p112.exe C:\p112-acl-probe\payload.exe -Force
icacls C:\p112-acl-probe /inheritance:r /grant:r "SYSTEM:(OI)(CI)F" "Administrators:(OI)(CI)F" "Users:(OI)(CI)RX"
go run .\tmp\p112-aclprobe "C:\p112-acl-probe"
# --- cleanup: restore owner rights (implicit WRITE_DAC), then delete ---
icacls C:\p112-acl-probe /grant "妙妙呜:(OI)(CI)F"
Remove-Item -LiteralPath 'C:\p112-acl-probe' -Recurse -Force
Test-Path 'C:\p112-acl-probe'   # 期望 False
```

本次已按上述顺序清理，`SCRATCH-EXISTS=False`（见执行终端读数）。原始读数：`00-step0/03-acl-capability-probe.txt`。

## 5 构造件重建步骤（**本片未执行**，留档给解锁后的切片）

> 本片 C4–C8 均未执行，故**没有任何构造件**落盘。以下为方案书 §3 规定的构造方式与本机适配命令，供解锁后按序重建；执行前须重新声明额度（额度未动用）。

| 编号 | 构造件 | 本机命令（PowerShell） |
|---|---|---|
| C4 缺失态 | 删除两份 pid 报告 | `Remove-Item -LiteralPath "<run>\agent-runner-replay\runs\<requestId>\stub.pid","<run>\agent-runner-replay\runs\<requestId>\stub-child.pid" -Force` |
| C5 非空态 | 覆盖写伪造 pid 列表 | `Set-Content -Path "<run>\agent-runner-replay\runs\<requestId>\stub-child.pid" -Value '999999' -NoNewline -Encoding ascii` |
| C6 日志截断 | 提示词令候选输出 > 1 MiB（`agentRunnerDefaultMaxLogBytes = 1<<20`，`internal/console/runtime_agent.go:46`） | 沿用 `--agent-run-args -p --agent-run-args "<长输出提示词>"` |
| C7 外部 stop | 第二会话终止子进程树 | `taskkill /PID <childPid> /T /F`（或 `Stop-Process -Id <childPid> -Force`） |
| C8 超时 | 允许 shell + 诱导长任务，墙钟 30 分钟 | 断言 `agentRunnerDefaultRunTimeout` 触发，终态 `uncertain` |

- 注入窗口 = 子进程运行期：写点在 `internal/adapters/agent_runner_run.go:109-113`（spawn 后恒定写空子报告）；注入前须留 `stat` + 时间戳快照。
- C5 的伪造字节必须与「空报告摘要」可区分（第六枚事实摘要覆盖注入字节），本片未验证此断言。
- C7/C8 需在**第二会话**执行终止，避免污染被测 run 的终端证据。

## 6 文本件规范化（本片统一做法）

- `.md`：写入后统一转为 **UTF-8 with BOM + LF**，并机械核验首三字节 `EF BB BF`、正文无 `0x0D`。
- `.json` / `.txt`：UTF-8 **without BOM** + LF；捕获件首行为 `COMMAND: <真实 argv>`，随后 `EXIT:` / `STARTED:` / `FINISHED:` / `DURATION_MS:` / `CWD:`。
- 以**磁盘字节**为准（node 读取核验），不以编辑器视图为准。
