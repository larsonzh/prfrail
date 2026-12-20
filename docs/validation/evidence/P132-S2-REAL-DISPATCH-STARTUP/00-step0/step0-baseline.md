# P132 步骤 0 基线

- 日期：2026-12-20。
- HEAD = origin/main = `e50906e`；porcelain 0。
- 准则 v1.99；SELFTEST `PASS 849/849`。
- 三作用域（`--all --skip-base`）：tree changed=0 / index changed=0 / ci changed=2，均 `TOTAL_FAIL=0`。
- tmp 顶层：`.gitkeep` + `gates-cache`；sessbridge 零改动。
- 滚动窗口：v110=255 / v111=256 / v112=257（no-tail 口径，CN/EN 对称）。
- 机械读数：ADR 57 / OB 164 / DR 23 / 试点顺延 33。
- 台账 P132 段落盘后 numstat：`+26/-0`（CN / EN 对称）；G4b `unknown=[]`；tree 门禁 `TOTAL_FAIL=0`。
- 违纪与恢复：步骤 0 中 `docs/t027/CHECKLIST_v112.md` 被改（numstat 3/3）⇒ 用户 2026-12-20 裁定 `git restore` 恢复；`git diff` 空；恢复后 tree 门禁 `TOTAL_FAIL=0`（证据：`05-gates/restore-v112.txt`）。
