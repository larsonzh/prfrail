# P149 GLM 批量辅助 batch2 任务（报告对双语镜像比对）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：`deep-reasoner` + `GLM-5.3-Flash (glm)` · 日期 2027-01-02
- 只读：禁止修改、创建或删除任何文件；禁止执行命令/测试/构建；不得 commit/push。
- 输入（磁盘为准，只读）：
  - `docs/validation/p149-s2-identity-closure-evidence.md`（CN 报告，558 行）
  - `docs/validation/p149-s2-identity-closure-evidence_EN.md`（EN 报告，558 行）
  - `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（MANIFEST/SHA256SUMS 与包内证据，供数字对照）
  - `docs/t027/REMAINING_SLICES.md` / `_EN.md`、`docs/DEV_PLAN.md` / `_EN.md`、`docs/ADR_REGISTER.md` / `_EN.md`（交叉参考）
- 任务（双语镜像比对，不重审证据实现）：
  1. 逐节比对 CN 与 EN 报告：章节数/标题顺序、表格数量与每表行列数、数字/哈希/路径/代码标识符/结论句是否一一对应；EN 是否漏译/错译/无对应数字。
  2. 检查编码与行尾：两份报告 `.md` 必须 UTF-8 with BOM + LF（CR=0）；检查是否有 BOM 缺失、CRLF、孤立 CR。
  3. 检查 `sixstage` 围栏结构（Section A–E 顺序、闭合）与 CN/EN 两侧一致性；artifacts 围栏路径行数是否两侧一致、是否与磁盘实际文件集合一致（只读列举）。
  4. 检查禁用词/占位：`TODO`、`TBD`、`FIXME`、`待填`、`待补`、`占位` 等；G6-4 风险字面（`数字+行`、`数字+个?文件`、`共+数字`）在新增 Markdown 行中的命中（若命中请给出位置；围栏内原文按门禁豁免说明）。
  5. 检查 CN/EN 是否都如实保留：45.1% 统计边界、非断电/`TerminateProcess`、只取证不接线/identity-closure 恒 `unproven`、D=1、已知限制、P150–P152 后续链节。
- 输出：发现格式 `SEVERITY | file:line | 问题 | 最小修复`；无发现写「无」。最后一行必须为 `GLM-BATCH2: PASS` 或 `GLM-BATCH2: FINDINGS`。最终消息由主控逐字转录落盘。
