# P136 步骤 0 基线

- 日期：2026-12-23（起跑裁定消息日期 2026-12-22）。
- HEAD = origin/main = `a91e256`；porcelain 0。
- 准则 v1.99；SELFTEST `PASS 849/849`。
- 三作用域（`--all --skip-base`）：tree changed=0 / index changed=0 / ci changed=3，均 `TOTAL_FAIL=0`（tree / index 为步骤 0 三件落盘前的空变更集读数；ci changed 为 `HEAD^1..HEAD` 实测值）。
- tmp 顶层：`.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（〇.5 工作集，本片只读复用、⑧c 不清除）+ 本片临时件 `P136-S2-LAUNCH-TERMINAL-DURABILITY/`。
- 滚动窗口：v113=258 / v114=259 / v115=269（no-tail 口径，CN / EN 对称）。
- 机械读数：ADR 62 / OB 166 / DR 23 / 试点顺延 33。
- sessbridge 零改动。
- 环境：Windows 本机（PowerShell）、非提升会话、不开 VM / 代理、探针 0。
- R/D 基线：R = 0、D = 0。
