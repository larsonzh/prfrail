# P117 `P116-FIX-SUMMARY-HYGIENE` 证据包 MANIFEST

- 切片：P117（`P116-FIX-SUMMARY-HYGIENE`）；日期：2026-12-09；性质：P116 收尾修复片。
- 证据根：`docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/`；配套报告：`docs/validation/validation-report-P117.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <file>`，包内相对路径）。

## 1 证据摘要

- 两条残留的修复与判据见方案书 §2 / §3 / §7；非提升证据见 `mechanics-smoke.txt`（29 条 True、0 条 False、`restoral: zero-difference`、`SMOKE_OK`）。
- 提升双腿（真实 token 写探针 / guard 拒写注入 / marker read-error 端到端）**尚未执行**，属外部动作：待用户在本机提升 PowerShell 运行 `run-elevated.ps1` 后，把 `elevated-guard-test.txt`、`elevated-summary.json`、`elevated-marker-read-error.txt` 并入本包并回填本清单与 `SHA256SUMS.txt`。

## 2 交付代码（包外，路径即锚点）

| 文件 | 本片改动 |
|---|---|
| `tools/agent-probe/s2-acl/p116-acl-lib.ps1` | 末尾追加 `Test-P116MarkerOwned`（match / mismatch / absent / read-error，含 reparse-point 拒绝）与 `Write-P116ResultOrStdout`（写盘或 stdout `<Kind>-json:` 兜底，无返回值） |
| `tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1` | 首次 marker 读取改 helper；catch 内二次读取 + 拒写兜底统一（`summary-json:` 先于 `rehearsal-failed:`、`exit 1`）；两处残留枚举 / 计数加 `-Force` |
| `docs/t027/REMAINING_SLICES.md` / `_EN.md` | P116 状态改 ⛔ 终止 + 终止记录段；新增 P117 段（各 +40/-0） |

## 归档条目清单

| 路径 | 说明 |
|---|---|
| `00-briefing.md` | 步骤 0 简报：锚点实测表、步骤链、停点 1 五项候选、边界 |
| `01-fix-design.md` | ① 修复方案书（§1 事实核对 / §2 Medium 设计 / §3 Low 设计 / §4 复测计划 / §5 提升承接 / §6 风险 / §7 验收判据 / §8 停点候选 / §9 停点 1 裁定登记） |
| `Path2-audit.md` | 证据文件 |
| `diag-acl-dump.ps1` | 证据文件 |
| `diag-acl-dump.txt` | 证据文件 |
| `elevated-guard-test.txt` | 证据文件 |
| `elevated-marker-read-error.txt` | 证据文件 |
| `elevated-summary.json` | 证据文件 |
| `freedom-list.md` | 执行自由度清单（首版，⑥ 后定稿） |
| `input-list.md` | 步骤 0 输入清单与关键事实摘录 |
| `mechanics-smoke.ps1` | 非提升机制 smoke 脚本（29 条断言） |
| `mechanics-smoke.txt` | smoke 输出原文（29 True、0 False、restoral: zero-difference、SMOKE_OK） |
| `nonElevated-runner.txt` | 非提升运行 runner 的输出（提升门拒绝，exit 2） |
| `run-elevated.ps1` | 提升双腿 runner（TokenElevation 门 + cmd /c 字节落盘 + PASS 锚定 + marker read-error 腿） |
