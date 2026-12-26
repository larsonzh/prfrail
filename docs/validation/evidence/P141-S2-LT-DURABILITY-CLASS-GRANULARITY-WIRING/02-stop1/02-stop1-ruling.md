【P141 停点 1 裁定 · 用户真实裁定 · 2026-12-26】

a 采纳：枚举形态 A（五值拆值）+ 兼容层 C1。连带：旧字段语义收窄须在
注释中显式改写（名实一致）；c6_lt_active 两处聚合访问器断言机械改（非
冻结件）；若整改触及 P136/P139 冻结 rig ⇒ 停报回炉。
b 采纳：§3 门控重映射表与 publisher 三门顺序（TerminalIntent 原串 →
TerminalClosure 新串 → R/C 原串）。**裁定认可两条新 closure 拒绝串**
（"terminal publication requires proven terminal closure publication
durability" / "terminal recovery requires proven terminal closure
publication durability"）：c6slot 构建下 publisher 的可观测变化、fail-
closed 方向、默认构建与 Unix 零变化；新串须钉住测试逐字断言。EN 改动 2
锚点按磁盘原文修正 = "postflight acceptance is out of scope for this
protocol."（EN :257 段尾句号后、:259「Chain terminal routing (A4)」段前），
「之前段落句尾」笔误一并修正；②a 落盘前由 ③ 逐锚核 CN/EN 四处插入位。
c 采纳：§4 三条证据条目（request-completion + launch-intent +
terminal-intent）+ P139 证据包仅引用（原包零改动）；P134 注释 needle
逐字保留；TestP134 len==1→3 属预期改钉。
d 采纳：耦合契约修订形态 A（单片内协议先行 + §7 分段子门：②a 契约落盘
→ 门 A1（③+⑤r1+⑥r1 仅审契约 diff，三审无 Medium+ 未闭合才放行）→
②b 接线 → 门 A2 全量链）+ §8 修订草案（含 b 的 EN 锚点修正）；ADR-067
登记本片立项 + 停点 1 裁定（必登）。
e 采纳：§6 钉住测试矩阵 + §9 审查链配额映射；TestP136 改钉须精确
（intent 两值在本文件仅断言 other-premise 与 linux unproven，windows ""
留 c6slot 测试正例；identity/closure 保留恒 unproven 臂）。

执行要求：本裁定转录落盘
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/
02-stop1/02-stop1-ruling.md；裁定后 ②a→门 A1→②b→门 A2→⑨→⑩ 无人值守
（门 A1 任一审报 Medium+ 未清零 ⇒ 停报不触接线）；停于 ⑩ 报「N commit +
N push」同轮授权（仅 origin SSH、绝不 gitee）。P135 提升腿维持阻断、
§7.5 挂账维持。任何自动回复不构成裁定。
