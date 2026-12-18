**安全**
- **Medium｜比例盲审错计。** [DELIVERY_DIRECTIVE.md:1331](docs/DELIVERY_DIRECTIVE.md#L1331) 把 P120、P121、P123–P127 的七次「身份」语义必抽计入比例分子；[§7.7](docs/DELIVERY_DIRECTIVE.md#L904) 明写比例抽查在必抽之外。双语抽查块应分列两类，按最近四个已收尾正式切片重算，再登记抽或不抽；不能沿用「七次已超比例」的理由。
- **Medium｜OB-164 无依据排除 Copilot 预算。** [DELIVERY_DIRECTIVE.md:1314](docs/DELIVERY_DIRECTIVE.md#L1314) 与[英文镜像](docs/DELIVERY_DIRECTIVE_EN.md#L1314) 都写了「不占 Copilot 预算」，但[停点裁定](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md#L14)只确认 UI 单价与实付。两版应删掉豁免断言，改记「用户 UI 实读，本次实付 496.4 credits，单列，不与 USD 换算」。OB-164 的四要素、单片范围、不得作先例和不入白名单均已登记；① 额度例外第 2 例与 P126 对得上。

**架构一致性**
- **Medium｜字面是加法，权限不是。** [DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425) 把脚本产出的任务包正文一律视为产品工件，且未保留[既有编排例外](docs/DELIVERY_DIRECTIVE.md#L422)和[附录 C 报告例外](docs/DELIVERY_DIRECTIVE.md#L424)。应在新增段及 C.0bi 明写：按是否新增或改写**产品语义**判定，既有任务包、证据装配和附录 C 报告例外及其审查义务不变。
- **Medium｜升级边界复述不全且指错项。** [DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425) 遗漏 [§1.7.3](docs/DELIVERY_DIRECTIVE.md#L279) 的「预算 / 授权」，并把歧义处理指向 §1.7.2 末项；实际[歧义项](docs/DELIVERY_DIRECTIVE.md#L268)并非末项。两版新增正文和例表应直接引用该歧义项，不再缩写升级清单。
- 两份准则的七处修订同位，六形状一致，numstat 均为 `+30/-1`；原 §3.2 各句逐字未改。存档 diff 与 `HEAD` 到磁盘的差分字节一致，改前、改后 SHA-256 均对上。

**完整性**
- **Medium｜两次 ① 的最终消息正文缺件。** [MANIFEST.md:26](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md#L26) 所列 `04-reviews` 工件没有 ①；方案书与六字段回执不能替代[§11.3](docs/DELIVERY_DIRECTIVE.md#L1083) 要求的逐字最终消息。应从原始调用补归档两份正文，重建清单及哈希，后续列入 `artifacts`；不可恢复则标注「不可机械取证」，不得补造。
- **Medium｜台账多记一读。** [REMAINING_SLICES.md:3290](docs/t027/REMAINING_SLICES.md#L3290) 与[英文镜像](docs/t027/REMAINING_SLICES_EN.md#L3277) 写成 V4 Pro `1+1` 再加 Astra 一读。应改为「V4 Pro 主案 1 读 + Astra 对照 1 读，合计 2 读」；回执未显示第三读。
- **Low｜评估证据混用时点。** [OB-161 评估:19](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md#L19) 用当前[审计日志:3](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt#L3)支撑早期 3 件。应分列早期 P128 3 件与 `02:40:12` 的 8 件；后一时点三片合计 62 件，`retryOf` 非空 31 件。[Flash 评估:26](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/flash-1214-1-5-comparison.md#L26) 也应区分「无逐步骤 transcript 时耗」与 P128 已记录的两笔派单至落盘时差。
- **Low｜修订记录误写表形。** [directive-revision-record.md:20](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md#L20) 写「三栏」，实际是四栏；补上「受影响的在飞切片」。
- 33/33 个现存工件的路径、字节数、哈希和编码均匹配；显式不动清单及 sessbridge 均无工作树差分。三项评估未给出白名单结论，未落工具或改 R7.1。起跑件迟归档已登记 `D=1` 并获裁定接受，不视为事前合规；⑧a 报告尚未生成不计缺件。

**测试反例**
- **Medium｜原地行尾归一无法同时满足正文和例表。** 临时脚本把已跟踪文档从 CRLF 转为 LF、不改语义，[C.0bi](docs/DELIVERY_DIRECTIVE.md#L2727) 判为机械变换，[正文](docs/DELIVERY_DIRECTIVE.md#L425) 却限定工具脚本只经 stdout 返回。应明确保留已授权的机械落盘与原有校验，同时写明语义创作不能因改走 stdout 或临时文件而变成工具操作。
- 工作树只读复算：G4b `unknown=[]`，G6-3 至 G6-6 均通过；仅在内存恢复 `run 496.4` 和 `P128 行` 后，G6-3、G6-4 分别变红，白名单与判据本体未改。Go、npm 契约 `4/4`、fixtures `157` 和 SELFTEST `849/849` 为归档读数，本轮未重跑，也未修改工作区。

FINAL REVIEW: FINDINGS
