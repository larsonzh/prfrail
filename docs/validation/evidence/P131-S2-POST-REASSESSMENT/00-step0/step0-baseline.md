# P131 步骤 0 基线读数（2026-12-19）

| 锚点 | 期望（起跑消息） | 实测 |
|---|---|---|
| `HEAD` / `origin/main` | `e78f9c2` | `e78f9c27b817004345fc39f2b2b1df478c60bed1` / 同值 |
| `git status --porcelain` | 0 | 0（步骤 0 编辑前实测） |
| 准则版本 | v1.99 | v1.99 |
| `SELFTEST` | 849/849 | `SELFTEST: PASS 849/849`（日志 `step0-selftest.txt`） |
| 三作用域（编辑前基线） | `TOTAL_FAIL=0` | tree `changed=0` `TOTAL_FAIL=0`；index `changed=0` `TOTAL_FAIL=0`；ci `changed=4` `TOTAL_FAIL=0` |
| `tmp` 顶层 | `.gitkeep` + `gates-cache` | `.gitkeep` + `gates-cache`（切片目录随后建立） |
| 滚动窗口 v109 / v110 / v111 | 253 / 255 / 256 | 253 / 255 / 256（LF 计数；CN 与 EN 两侧同值） |
| 机械读数 | ADR max 57 / OB max 164 / DR max 23 / 顺延 33 | ADR-057 / OB-164 / DR-23 / 第 33 次（v111 §五 照录） |

## 说明

- `step0-tree.txt` / `step0-index.txt` / `step0-ci.txt` 为台账 P131 段落盘后捕获的本地原始输出：`step0-tree.txt` 实测 `changed=2`、`TOTAL_FAIL=0`；`step0-index.txt` 实测 `changed=0`、`TOTAL_FAIL=1`（仅 `G5(f)` 要求工作区干净所致）；`step0-ci.txt` 实测 `changed=4`、`TOTAL_FAIL=0`。
- 编辑前实测基线（未落盘原始日志）：tree `changed=0` `TOTAL_FAIL=0`、index `changed=0` `TOTAL_FAIL=0`、ci `changed=4` `TOTAL_FAIL=0`。终态以 ⑨ 的暂存读数复核（`gate-final-index.txt`）。
- 滚动窗口读数 = v109 / v110 / v111 三快照对 `docs/t027/` 的 LF 计数（no-tail 口径），CN 与 `_EN` 逐项同值。
