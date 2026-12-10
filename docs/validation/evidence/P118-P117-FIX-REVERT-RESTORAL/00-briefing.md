# P118 `P117-FIX-REVERT-RESTORAL` 步骤 0 简报

- 切片：P118（`P117-FIX-REVERT-RESTORAL`）；日期：2026-12-09；分级 `[SLICE]`；类型：修复（脚本小修 + 承接验收）；规模 S；中风险（机器状态执行属既有裁定范围，成对纪律不变）。
- 主控：`DeepSeek V4.1 Flash (deepseek)` High（§13.1.8 四触发均不成立，全程一档、不升 V4 Pro）。
- 停点：停点 1 = 修复方案裁定（真实停点）；裁定后无人值守推进 ②–⑦，第四次提升由用户执行、主控只读核验。

## 1 步骤 0 实测锚点

| 锚点 | 实测 | 判定 |
|---|---|---|
| HEAD / origin/main | `3ed5ff4` / `3ed5ff4` | 一致 |
| porcelain（含暂存） | **25 项**（P117 全部交付已暂存：2 台账 + 2 报告 + 14 证据件 + test-only + 四脚本 + P116 test） | 照录不清理 |
| 准则版本 | v1.95 | 本片不改 |
| SELFTEST | `PASS 820/820` | 与基线一致 |
| 三作用域 | tree / index / ci 均 `TOTAL_FAIL=0`（P117 收束态） | 一致 |
| ADR / OB / DR 最大 | 51 / 157 / 21 | 与 v98 基线一致 |
| 试点顺延 | 第 33 次（OB-156） | 一致 |
| tmp 顶层 | `.gitkeep` / `gates-cache` / `P116-S2-ACL-PROVISION` / `P117-P116-FIX-SUMMARY-HYGIENE` | 证据目录保留 |

## 2 本片要修的事实（第三次提升实测，2026-12-09 20:16）

`elevated-guard-test.txt`：

```
p116_acl_rehearsal_windows_test.go:350: revert must restore the baseline, exit 1: revert-diff: artifact: sddl-changed
    anchor: sddl-changed
    workspace: sddl-changed
```

- guard 腿全过：3b 三槽 REFUSED（含新增 `artifact` / `anchor` 断言）、3c 收窄探针、注入 1 REFUSED。
- **唯一失败** = 步骤 5 的首次 revert 零差异：`artifact` / `anchor` / `workspace` 三对象 `sddl-changed`；`run-root` 与 `policy-directory` 零差异。
- `readError` 腿仍 `readErrorOk=true`；`ok=false`、`guardExit=1`、无 PASS 无 SKIP（停得对）。

## 3 待验证的根因候选（① 负责定案）

1. **继承未刷新（stale inherited ACE）**：apply 在 policy 目录写的 `(OI)(CI)` / `(OI)(IO)` deny 会继承进 artifact/anchor；3b 的 `runRoot (OI)(CI)M` 会继承进 workspace。revert 逐个回写**显式** DACL 后，若 Windows 未重新计算子对象的继承 ACE，子对象会留下**陈旧继承 ACE** ⇒ 三个失败对象恰好是「带继承来源变化」的对象，而自带显式变化的 run-root / policy-dir 反而不差分。
2. **回写语义（SetNamedSecurityInfo vs TreeSetNamedSecurityInfo）**：`Invoke-P116RestoreDacl` 用 `Set-Acl` + `SetSecurityDescriptorSddlForm($explicitDacl)`，可能不含传播标志，导致父目录的继承 ACE 不会向既有子对象重算。
3. **快照口径**：基线 `slot.sddl` 为「完整 SDDL（含继承 ACE）」，而 `slot.dacl` 为「显式 DACL」；比较用完整 SDDL（仅 AI 归一化）⇒ 只要继承 ACE 未精确复原就会判 `sddl-changed`，即使显式部分已复原。
4. 次级候选：恢复顺序（父先子后已满足，需核实 workspace 是否在 run-root 之后）、保护位 `P` 与 `AI` 组合、`D:` 空 DACL 的 null/empty 语义。

## 4 步骤链

0 → ① 修复方案书（根因 + 修法 + diag 级证据方案）→ **停点 1** → ② 修复 → ③ 复测 → ④ → ⑤ 1+1 → ⑥ ≤3 → ⑦ 1+1 → 用户执行第四次提升 → 证据并入 → ⑨ → ⑧a/⑧b/⑧c → ⑩（暂存不提交）。

## 5 停点 1 五项候选

- a revert 零差异根因定案与修法（候选：继承刷新 / 回写语义 / 快照口径 / 恢复顺序）
- b 提升承接方式（第四次执行，复用既有 runner 形态，输出落 `tmp/P118-P117-FIX-REVERT-RESTORAL/`）
- c 台账衔接（P117 终局记录 + P118 段 + 引用链）
- d ⑦ 档位确认（起跑已定 Codex 常规 1+1，只确认不改）
- e 模型与轮次（不得中途升档、不得加读）

## 6 边界

- 只修 revert 恢复逻辑；不重开 P116/P117 已闭面；不改 ACL 矩阵、主体闸、供给语义。
- 零契约 / 零 schema / 零门表 / 零准则；不 commit / push；不做 gitee；探针 0；全档不得加轮。
- 机器状态改动仅第四次提升（用户执行、成对纪律）。
- 停止条件：任一命中即停下报终态（方案书 Medium+ 设计风险 / ⑤⑥⑦ Medium+ 未清零 / R=2 / D=3 / ⑦ 额度用尽 / 主控漂移 ≥2 / 任何加读请求 / 第四次 FAIL 或 SKIP）。
