# P113 FIX-AGENT-CLI-EXEC-BOUND · ⑦ 终审 r2（第 1 次复审 · 04-reviews · 逐字归档 · 2026-12-05）

> 载体 = `independent-reviewer` + `GPT-6.2 Sol (copilot)`（深度档 Max）。额度 = 高风险行 1 终审 + 3 复审；本轮 = 第 1 次复审（收窄输入）。**本件为补落归档**：r2 回执当时未即时落盘（主控归档纪律缺口，已在澄清回执与报告如实登记），现按原始消息逐字落盘。

P113 ⑦ 第 1 次复审（高风险额度：1 次终审 + 3 次复审）。**M1、M2、L1 已闭合；M3 仍为 Medium，阻断本轮通过。** 本轮只读核对，没有重跑测试或变异，也没有修改文件。

| 项 | 状态 | 核验结果 |
|---|---|---|
| M1 | CLOSED | 守卫负例同时断言空句柄和打开阶段的精确文案。仅将守卫调用的 `false` 改为 `true`，会走到 `Hash` 的 `digest refused for`；外层错误类型和空句柄不变，但文案断言会失败。静态证实，未见该单点变异的失败日志。 |
| M2 | CLOSED | 准入子例确实调用生产入口。仅将入口实参退回 `64 << 20`，两个准入尺寸都会在打开阶段被拒，子例变红，不依赖常量哨兵。未见该单点变异的失败日志。 |
| M3 | OPEN · Medium | 最终 diff 含六个跟踪文件的差异和两个新增测试全文；抽查的变更点与当前源码一致。测试记录显示聚焦测试及三包均通过。但哈希、P112 基线和 ⑥ 归档仍不能完成对账。 |
| L1 | CLOSED | 守卫测试只在 Windows 用 rename 验证释放；Linux 已删除无关的 `Close` 对照，改为静态核对。余下的 32 字节样本只用于区分摘要拒绝与超限拒绝，不充当释放证据。 |
| L2 | OPEN · Low | 两侧注释已正确说明由字面量哨兵捕获常量漂移，准入哈希量级分别约 `512 MiB`、`1 GiB`。但适配器和守卫开头仍断言 `Both images are sparse`，与后文的 NTFS 限定冲突。可改为 `The tests extend the files with Truncate and do not require sparse allocation.` |
| L3 | OPEN · 仅登记，⑧ 落实 | 方案书 §4.3 仍写「唯一变化 = 错误文本中的字节数」。旧新上限之间的对象现在可继续校验。保留方案书，⑧ 写明「不改变协议约束，但改变部分输入的可观察准入结果」；英文：`The protocol constraints are unchanged, but the observable admission outcome changes for some inputs.` |
| I1 | OPEN · 仅登记，⑧ 落实 | ③ 原件的「`requireSameExecutableFile` 零 diff」与实际差异不符。保留原件，⑧ 附勘误：「判定逻辑不变；有界打开调用改用导出的上限常量。」英文：`The comparison logic is unchanged; the bounded-open call now uses the exported limit constant.` |

**M3 本轮发现**
- 哈希读数错标。机械读数的八个值均为 40 位十六进制；生成脚本实际调用 `git hash-object`。这不能当作文件字节的 SHA-256。请以磁盘原字节重算 64 位 SHA-256，并与测试记录绑定到同一快照。
- 完整清单和 P112 基线未证成。变更清单不含快照的 `04`、`05`，也未注明采集边界。P112 读数只证明采集时列出 27 条未跟踪路径；修改任一文件内容后它仍是 `??`，`modified=0` 不变。请用起跑时可信的路径与摘要清单做双向对照；若无该基线，不得写「27 件零改动」。
- 两份 ⑥ 归档已存在，但不能据此认定合规闭环。r1 的 Section B 不符合 §7.2.2 的固定发现格式；r2 的首个结论行在 Section A 之前，照录进 `sixstage` 会违反 G7-f。r2 所述 Linux `Close()` 对照是整改前的历史状态，不是最终快照的覆盖证据。请先对账原始最终消息，保留原件，勿为过门禁改写原文。这不等于 ⑥ 未执行。

**防漂移判定：不触发盲审重议。** 可见差异改变了可进入证明流程的对象大小，但未改变探针的 FileID／摘要复检、守卫的同句柄摘要／身份比较或 `allowTruncation=false`。未发现身份或所有权判定逻辑变更，无 High；全树零越界仍待 M3 补证。

RE-REVIEW: PARTIAL
