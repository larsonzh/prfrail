# P149 GLM 批量辅助 batch3 任务（台账 / DEV_PLAN / ADR 一致性核对）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：`deep-reasoner` + `GLM-5.3-Flash (glm)` · 日期 2027-01-02
- 只读：禁止修改、创建或删除任何文件；禁止执行命令/测试/构建；不得 commit/push。
- 输入（磁盘为准，只读）：
  - `docs/t027/REMAINING_SLICES.md` / `_EN.md`（P149 段、解锁链候选登记段）
  - `docs/DEV_PLAN.md` / `_EN.md`（P1.9 P149 条目）
  - `docs/ADR_REGISTER.md` / `_EN.md`（ADR-075、max 74→75）
  - `docs/validation/p149-s2-identity-closure-evidence.md` / `_EN.md`（报告对，§1–§15）
  - `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（MANIFEST/SHA256SUMS、包内 248 payload + 2 元数据）
  - `tools/gates/cjk-newwords.txt`（只读，核对未被改动/未扩白名单）
- 任务（一致性核对，不重审实现）：
  1. 核对 P149 台账 CN/EN：状态 `✅ 完成`、完成记录字段、停点 1、fix2–fix5 与 r2–r4、Neon/GLM、证据数字、D=1、⑧c/⑩ 收口、报告对与证据包路径；CN/EN 行数与关键字段一致（numstat 对称）。
  2. 核对解锁链候选段：追加「第二环已完成（P149）」注记、不销项、剩余 P150/P151/P152 登记存在且未启动。
  3. 核对 `docs/DEV_PLAN{,_EN}.md` P1.9 P149 行：`[x]` 完成态且与报告/台账一致。
  4. 核对 `docs/ADR_REGISTER{,_EN}.md` ADR-075：四要素/停点 1/K-1-A/② 升级条款未触发/审查链/D=1/只取证不接线边界；最大编号 75；CN/EN 对称。
  5. 核对报告对与台账/DEV_PLAN/ADR 数字与措辞：P149、50 轮、159 件、390/519 B、45.1%、D=1、`RE-REVIEW: PASS`、`CROSS-REVIEW: PASS`、`GLM-BATCH1: PASS`、`CHECKS: 121/121`、ADR-075；无互相矛盾。
  6. 核对包内 `MANIFEST.md` / `SHA256SUMS.txt` 条目集合与包内 payload 集合一致（只读枚举；248 payload + 2 元数据；`05-evidence/` 159 件、0 store）。
  7. 检查 G2 占位残留、G6-4 风险字面（新增 Markdown 行中的 `数字+行`、`数字+个?文件`、`共+数字`）、G1-a 表格 `||`；列出命中位置（如无写「无」）。
  8. 核对 `tools/gates/cjk-newwords.txt` 未被本片改动（无 diff/无新增）。
- 输出：发现格式 `SEVERITY | file:line | 问题 | 最小修复`；无发现写「无」。最后一行必须为 `GLM-BATCH3: PASS` 或 `GLM-BATCH3: FINDINGS`。最终消息由主控逐字转录落盘。
