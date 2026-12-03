# P110 输入清单（① 方案书与后续环节共用）

切片：`PILOT-PASS-RECORD`（P110）。日期：2026-12-03。类型：治理记录（docs-only）、S 档。

## 必读文档

1. `docs/t027/CHECKLIST_v93.md`（§一 当前锚点 / §二 P109 事实包 / §五 观察项 / 附段 A 义务传递）
2. `docs/DELIVERY_DIRECTIVE.md` §0.2（版本与变更、自我验证声明）/ §0.3（变更日志）/ §12.1（试点要求与五项指标）/ §12.2（回退条款与双轨优先规则）/ §12.4（观察项台账，OB-14 行与 OB-156 行）
3. `docs/validation/s2-enforcement-assembly.md`（P109 报告对：§10 试点收尾 / §14 提交与 CI 注记）
4. `docs/ADR_REGISTER.md`（ADR-049 / ADR-050 体例；ADR-051 候选位）
5. `docs/DELIVERY_DIRECTIVE_EN.md`（同上节号的镜像侧）
6. `docs/ADR_REGISTER_EN.md`（同上体例的镜像侧）
7. `docs/t027/REMAINING_SLICES.md`（P109 段体例；P110 段新建）
8. `docs/CODING_CONVENTIONS.md`（编码 / 行尾 / Git 纪律）

## 判据与门禁面（只读，不改）

- `tools/gates/gate.js`（`--all --skip-base --scope=index|tree|ci`、`--selftest`）
- §6.3 的 G1（状态标记一致性）/ G3（双语对称与六形状）/ G4a（BOM+LF）/ G4b（CJK 新字差集）/ G5（变更集契约）/ G6（含 G6-4 过期字面量）/ G7（审查包完整性）/ G8（证据包自洽）/ G9（临时件）

## 只读事实来源（步骤 0 实测）

- `git rev-parse --short HEAD` 与 `origin/main`（两者相等性）
- `git status --porcelain -uall`（起跑基线为空）
- `docs/DELIVERY_DIRECTIVE.md` 头部版本行（起跑基线 v1.93）
- `tmp/` 顶层清单（起跑基线两件：`.gitkeep` + `gates-cache`）
