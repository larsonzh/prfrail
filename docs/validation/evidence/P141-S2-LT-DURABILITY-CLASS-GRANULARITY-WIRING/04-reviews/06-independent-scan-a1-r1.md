## Section A
只读审查契约修订 diff、修订记录、停点裁定、CN/EN 原文及实际工作区差异；基线 `HEAD fd66f086`，未修改文件。

## Section B
Low | docs/CONTRACTS.md:257 ; docs/CONTRACTS_EN.md:251 | “维持既有回收纪律 / keeps the existing reclaim discipline” | 相对草案分别少“本节”/“of this section”；括号内回收纪律逐字保留、CN/EN 对称、语义不变，可接受为编辑性偏差，不阻断门 A1 的 Medium+ 条件。

## Section C
- 四处追加定位与既有字符核验：CN 257、263；EN 251、257；四行均 `prefixIntact=true`，其余行逐字一致。
- 两文件行数不变：CN 417/417，EN 409/409；numstat 均为 `+2/-2`。
- P140 五名闭集与 R2 兜底句：CN 245、EN 239 `same=true`；附件 C：CN 310、EN 298 `same=true`。
- EN 锚点逐字命中：`docs/CONTRACTS_EN.md:257`：`postflight acceptance is out of scope for this protocol.`。
- 追加句逐字符比对：CN 263 与 EN 257 完全等于草案；CN 257/EN 251 仅分别少“本节”/“of this section”，余文本相同。
- launch 侧独立门控、terminal 侧三门与结算 fail-closed 方向均落文，未与 P140 覆盖边界或 C6 框架矛盾；无悬空引用发现。
- 编码核验：CN/EN 均 BOM=true、doubleBOM=false、CR=0、末字节 LF；G4b `unknown=[]`、`TOTAL_FAIL=0`。
- 当前 SHA256：CN `157e0337…263d1`；EN `c12d31f5…892f`。
- 变更集：契约 diff 仅两份 CONTRACTS；其他六份跟踪修改均为 ADR/DEV/台账 P141；无准则、门表、schemas、fixtures、gates 判据、`internal/**` 或 sessbridge 改动。

## Section D
- 可推翻：追加位置、逐行前缀完整性、P140/R2/附件 C 守恒、EN 锚点、BOM+LF、numstat、句数等价、四处草案逐字差异、契约 diff 文件边界及启用后 fail-closed 方向均可由本扫描数据推翻。
- 不可推翻：②b 实装接线、运行时/并发行为、A2 全量测试、P135 提升腿状态及后续证据取证结论均不在本门 A1 扫描范围。

## Section E
- 未验证部分：②b 后生产解析器接线、测试和实际门控实现，以及门 A2 全量三审。
- 推翻本门结论的条件：发现未闭合 CRITICAL/HIGH/MEDIUM；P140 五名闭集或 R2/附件 C 任一变化；EN 锚点缺失；新增未知 CJK；契约外出现准则、门表、schemas、fixtures、gates 判据或代码改动。
- 当前 Low 为唯一独立发现；它不构成门 A1 Medium+ 阻断，可通过草案回填或修订记录登记闭合。

INDEPENDENT SCAN: FINDINGS
