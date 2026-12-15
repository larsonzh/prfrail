# ce4 平台等价检查（P124 S2-SG8-REVALIDATION-2）

> 文书核对（只读、零执行、零探针）：逐件核对本片证据的平台标注，确认无跨主机等价声称。

| 证据件 | 声明平台 | 核对 |
|---|---|---|
| `03-precheck/01-pinned-cli-recheck.txt` | Windows local host | 本机 `C:\Program Files\...`；无 VM 引用 |
| `03-precheck/02-host-auth-credential-recheck.txt` | Windows local host | 本机 Windows Credential Manager；无 VM 引用 |
| `03-precheck/03-install-source-precheck.txt` / `04-admin-install-dir-precheck.txt` | Windows local host | `icacls` / Windows ACL 语义 |
| `03-precheck/05-connectivity-precheck.txt` | Windows local host | 本机 `curl.exe` HEAD 请求 |
| `03-byok/00-byok-credential-recheck.txt` | Windows local host | 本机进程环境变量；无秘密值 |
| `03-run/01-stdout.txt` / `02-stderr.txt` / `availability.json` | Windows local host | 本机 `prfrail-p124.exe` 的 `probeId`/`probedAt` 产物（`probedAt=2026-12-15T05:52:59.448Z`） |
| `03-ce/ce1/*` | Windows local host | Windows test binary（restricted token / icacls 语义） |
| `03-ce/ce2/*` | Windows local host | `...Windows` 测试名、本机内核 |
| `03-ce/ce3/*` | Windows local host | `windows/amd64` 本机构建与运行 |
| `05-elevated/*` | Windows local host | 命令包已在非提升会话验证拒绝（exit 2）；四腿待用户执行回传 |

- 本片无 Ubuntu VM / C 宿主证据；无提交前 CI 证据（未提交）；任何 Windows 面断言均未引用非 Windows 证据。
- 跨主机/跨平台口径：`docs/CONTRACTS.md:228`（VM/模拟器/CI runner 仅在证明内核、架构、文件系统、进程、权限、网络边界等价的条件下可作正式 compatible 证据）；P114 §6「证据跨主机」同样禁止等价误读。
- 结论：全部证据为 Windows 本机面；无跨主机等价声称；提升腿待用户执行（不宣称完成）。
