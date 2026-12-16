P126 ⑦ 首轮发现两处身份准入问题、一处 Windows 耐久措辞问题，以及一处输入证据缺项。三项缺口都已有对应条款，但本轮不能通过。以下反例是静态推演，不是现行生产故障。

**发现**
1. **High｜A5/C1 把同一个 `REFUSED` 用作拒绝证据和准入证据。** [CONTRACTS.md:235](docs/CONTRACTS.md#L235) 写「给受管主体授予任一 mutation right 时，观测仍必须判 REFUSED」，而 [A5](docs/CONTRACTS.md#L237) 写「供给完成后必须经身份观测域（而非仅四槽域）判定 REFUSED，方可作为该身份的准入证据」，[C1 英文](docs/CONTRACTS_EN.md#L233) 也沿用该结果。**反例：**其余两条前置成立，ACL 已供给，但复验仍发现一项 mutation right。此时 `REFUSED` 必须阻断准入，不能满足 C1 第二项。**最小修法：**双语 A5 改为「仅当以同一绑定的受管令牌完成观测，并证明受保护对象上的适用 mutation rights 均被拒绝，才可作为 ACL 准入证据；观测自身因发现 mutation right 而返回的 `REFUSED` 不得用于准入」。C1 第二项直接引用 A5 的准入判据，保留原拒绝句。

2. **High｜A2 用摘要缺失推定未接入，无法区分旧锚和漏封存。** [CONTRACTS.md:231](docs/CONTRACTS.md#L231) 写「不携带身份观测摘要的锚按未接入形态仅按四槽域对证」，[英文镜像](docs/CONTRACTS_EN.md#L225) 同义；但[采用案](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-v4pro.md#L35) 明定「缺失不得读作『身份观测通过』」。**反例：**本次装配应接入身份域，封存却遗漏摘要，重入仍可能仅凭四槽对证结束。**最小修法：**双语明确「只有能独立确认本次装配未接入时，才可仅按四槽域对证；本次适用接入时必须封存身份摘要，复验缺失、不可重建、不一致或无法确认接入状态，一律拒绝」。不新增锚字段，不迁移或补签既有锚。

3. **Medium｜B2 的拒绝期限弱于 B1 的全量前置。** [CONTRACTS.md:243](docs/CONTRACTS.md#L243) 写「任一升级前置达成前」，[英文](docs/CONTRACTS_EN.md#L237) 写 `until any upgrade prerequisite is met`；[B1](docs/CONTRACTS.md#L245) 则写「任一前置不满足即保持 `unproven`」。**反例：**仅完成协议修订与独立评审，区分力门仍未满足；B2 英文可能被读作拒绝义务已到期，而 B1 仍要求拒绝。**最小修法：**只改 B2 新增句，中文用「在全部升级前置均满足之前」，英文用 `until all upgrade prerequisites are met`。不改 B1 或既有门禁。

4. **Medium｜快照只证明 `tree`，不能作为三作用域全绿的证据。** [快照](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r3.md#L21) 只列 `gate --all --skip-base --scope=tree`，其 [G3(a) 读数](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r3.md#L31) 仍含 `"lines":false`、`"head":false`、`"backticks":false`；npm 的四个子测也不是 157 个 fixtures 的独立计数。这是证据缺项，不是门禁判红。**最小修法：**本轮标注「仅 `tree` 已取证」；⑨ 按[停点裁定](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md#L10) 补同版三作用域原文、fixture 计数及本次 hunk 的六形状对照，不把整文件历史差异改成全真。

**已核查、非问题**
- **Info｜守恒。** [VM 等价句](docs/CONTRACTS.md#L228)、[四槽域](docs/CONTRACTS.md#L233)与 [C6 判定路径](docs/CONTRACTS.md#L247)均不在变更 hunk 内。原文「既有锚不迁移」「跨版本摘要不得比较为相等」「仅 R/C 记录采用槽容器」及既有 fail-closed 句保留；身份域仍为 `:1`，四槽域 `:2` 恒等。无需改这些守恒段。
- **Info｜三缺口联动与冻结。** 对照 [P124 §7](docs/validation/s2-sg8-revalidation-2.md#L74) 和 [P125 §4.6](docs/validation/s2-gate-reassessment.md#L130)，三缺口均有对应条款。[C1](docs/CONTRACTS.md#L239) 的「任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行」在中英两版都成立；需修的是第二项的证据含义，不是三项合取。[B1](docs/CONTRACTS.md#L245) 明定「不豁免 AT-23」且 B3b 分级「不构成整体升级」。Windows 仍为 `unproven`，S-G8 与 T027 冻结结论不变。无需改这些边界句。
- **Info｜制品与基线。** [修订记录](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contract-revision-record.md#L204) 的「r1 整改后（现行）」两笔 SHA256 与[快照](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r3.md#L16)一致，旧哈希和两前置文本是历史记录。双语各 `+7/-5`；所列变更不含 schemas、fixtures 或生产代码。快照记录 Go build/vet/test 均退出 `0`、npm `4` 通过、`SELFTEST: PASS 849/849`。无需改历史记录；这些基线读数不代替上述反例。

只读审查，未执行命令、未修改文件、未另读审查清单。修订记录本身保留了[历史整改来源](tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contract-revision-record.md#L189)，输入摘要宜如实记为「未另附清单」，不写成「未暴露任何历史发现」。

FINAL REVIEW: FINDINGS
