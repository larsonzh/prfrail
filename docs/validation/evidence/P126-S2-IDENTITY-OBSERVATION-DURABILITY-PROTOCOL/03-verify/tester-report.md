# P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL ③ 测试工程师核验报告

- 日期：2026-12-16
- 角色：③ `prfrail-tester`
- 性质：只读 / 执行核验；仅写本报告（tmp），未修改任何 tracked 文件，未 commit / push。
- 输入：
  - `tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md`
  - `tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-v4pro.md`（采用案）
  - `tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contract-revision-record.md`、`contracts.diff`
  - `docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md`、`git diff`、`git status --porcelain -uall`

## 0 结论

- **结论：`TEST: PASS WITH FINDINGS`**
- 统计：**High = 0 / Medium = 0 / Low = 2**（见第 7 节）。
- 核心判定：A1–A5 / B1–B2 / C1 文本均按采用案**逐字落实**，无遗漏、无额外改动；守恒面与双语等价、编码、波及面、机械门禁全部通过。

## 1 修订落实核对（采用案拟句 vs 磁盘实际）

方法：用 Node 从 `01-design-v4pro.md` 机械抽取 `- CN/EN 现句/拟改/拟增` 文本，检查：
1. 每处拟增/拟改句在工作树 `docs/CONTRACTS{,_EN}.md` 中按原文出现；
2. 每处旧句（A1/A3）在 HEAD 中存在且工作树中已不存在；
3. **整文件重建对照**：以 `git show HEAD:` 原文为基础，仅施加 A1–A5/B1–B2/C1 八处编辑（CN/EN 各同样本），重建结果与磁盘工作树**逐字节全等**（CN = true，EN = true）。⇒ 证明无隐藏改动、无遗漏、无额外改动。

| 项 | 磁盘位置（当前行） | 采用案拟句 vs 磁盘实际 | 落实结论 |
|---|---|---|---|
| A1 | CN `:231` / EN `:225` | CN 仅将「后续子片协议先行定义」→「本节后续句协议先行定义」；EN 对应 `a later sub-slice` → `the sentences that follow in this section`；同句其余文字逐字保留 | 逐字一致 |
| A2 | CN `:231` 段尾 / EN `:225` 段尾 | 「身份观测域接入冻结锚装配与复验的形态：……」整句逐字一致 | 逐字一致 |
| A3 | CN `:235` / EN `:229` | CN「本域在此声明；生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。」逐字一致；EN 对应句逐字一致 | 逐字一致（EN 语法瑕疵见 L-2） |
| A4 | CN `:235` 段中 / EN `:229` 段中 | 「受管令牌来源与生命周期：……」/`Managed-token source and lifecycle: ...` 逐字一致 | 文本逐字一致；**插入位置与采用案/②记录所述「段尾或段首」不一致（见 L-1）** |
| A5 | CN `:237` 段尾 / EN `:231` 段尾 | 「在受管身份下执行 ACL 供给时，……」/`When ACL provisioning runs under a managed identity, ...` 逐字一致 | 逐字一致 |
| C1 | CN 新增 `:239` / EN 新增 `:233` | `**生产身份选择面边界**：……` / `**Production identity selection-surface boundary**: ...` 整段逐字一致；前后各一个空行 | 逐字一致 |
| B2 | CN `:243` 段尾 / EN `:237` 段尾 | 「本段的 Windows 升级路径与前置清单见本节「发布耐久等级与升级条件」；……」/`The Windows upgrade path and its prerequisite checklist for this paragraph ...` 逐字一致 | 逐字一致 |
| B1 | CN `:245` 段尾 / EN `:239` 段尾 | `**Windows 升级路径（协议前置清单）**：……` / `**Windows upgrade path (protocol prerequisite checklist)**: ...` 整句逐字一致；四重否定保险措辞齐备（前置不满足保持 `unproven`、`unresolved`/`disproven` 按 `unproven` 执行、不豁免 AT-23、B3b 分级不构成整体升级） | 逐字一致 |

补充核对：
- F-1（身份观测域不升版）：磁盘 `proofrail:agent-runner-policy-write-guard-identity:1\n` 保持 `:1`，全文件不存在 `identity:2`（CN/EN）。**符合**。
- F-2（`:243` 新句四重否定保险）：B1 拟句四重否定措辞完整落地。**符合**。
- F-3（K3.1 Pro 不入契约正文）：新增行检索 `Kimi` / `K3.1` / `kimi` / `7 槽` / `七槽` / `--identity` / `旗标` 均为 0 命中（`flag` 1 命中来自被修改行中的既有文字 `header-flag commit`，非新增内容）。**未引入对照案锚字段 / 7 槽向量 / 判定单元改造 / CLI 旗标设计**。
- 无额外改动：整文件重建比对 CN/EN 均 `true`；`git diff` 仅 5 个 hunk（CN：231/235/237/241/243；EN：225/229/231/235/237），无其它 hunk。

## 2 守恒核对

### 2.1 指定段落逐字节守恒

| 守恒项 | CN 核对 | EN 核对 | 结论 |
|---|---|---|---|
| `:228` VM 等价句 | HEAD L228 ↔ NOW L228，整行逐字节相同 | HEAD L222 ↔ NOW L222，逐字节相同 | PASS |
| `:233` 四槽域 `:2` 整段 | HEAD L233 ↔ NOW L233，整行逐字节相同（含 `proofrail:agent-runner-policy-write-guard:2\n`、四槽向量、`∅` 占位、槽序/槽数、跨版本摘要不等式） | HEAD L227 ↔ NOW L227，逐字节相同 | PASS |
| `:245` C6 判定路径整段 | 内容逐字节未变；因 C1 插入 2 行，行号漂移 HEAD L245 → NOW L247（`indexOf` 找到且整行相同） | HEAD L239 → NOW L241，整行相同 | PASS |
| 既有锚不迁移句 | `既有锚不迁移` 计数 HEAD 1 → NOW 2（原句保留 + A2 重申「既有锚不迁移、不追溯补签」）；原句 `字段缺失或取值未知一律拒绝（fail-closed），既有锚不迁移` 保留 | `existing anchors are not migrated` HEAD 1 → NOW 2 | PASS |
| 跨版本摘要不等式句 | `跨版本摘要不得比较为相等` HEAD 1 → NOW 1 | `digests from different domain versions are never compared as equal` HEAD 1 → NOW 1 | PASS |
| fail-closed 句 | 以下关键句计数均 HEAD 1 → NOW 1：`身份派生失败绝不回落操作员令牌`、`观测仍必须判 REFUSED（守恒语义不得弱化）`、`appcontainer … fail-closed（不可观测）`、`空白或非法 SDDL 一律拒绝`、`不入本段任何摘要域`、`绝不返回 first-dispatch`、`零值也不得绕过此门禁`、`稳定的 C-without-R 是真正孤儿，必须 fail-closed`、`不豁免 AT-23`（1→2：B1 新增第二处，符合 B1 拟句）、`平台等级升级必须协议先行修订本节、证据可追溯并通过独立评审`、`Windows 平台发布耐久等级仍为 unproven` | 对应 EN 关键句均保留（`blank or invalid SDDL is always refused`、`enters no digest domain of this section`、`existing anchors are not migrated` 等 1→1/1→2） | PASS |

### 2.2 域版本与选择面

- 身份观测域 `:1` 未升版：CN/EN 均为 `policy-write-guard-identity:1\n`，无 `:2`。**PASS**。
- 四槽域 `:2` 恒等：CN/EN 该段零改动。**PASS**。
- 生产选择面新段 C1 只声明契约形状，明确「不扩生产实现」；未引入实现/CLI 旗标设计。**PASS**。

## 3 双语等价核查

### 3.1 逐处对应关系

- A1–A5 / B1–B2 / C1 共 8 处，CN/EN 均为采用案成对拟句，逐句语义同型：
  - A1：后续子片 → 本节后续句 / `a later sub-slice` → `the sentences that follow in this section` — 对应。
  - A2：携带身份摘要须本域重建逐字节对证、缺失按未接入形态、既有锚不迁移不追溯补签、边界句指针 — 对应。
  - A3：本域在此声明、接入前不产摘要、接入后摘要义务由接入语义句定义 — 对应。
  - A4：受管令牌同源同绑定、绑定不一致 fail-closed、用完即关、不跨 run 复用、派生失败不回落操作员令牌 — 对应。
  - A5：ACL 供给目标 SID = 受管身份 SID、须经身份观测域判 REFUSED、不改既有恢复判定句与 fail-closed 句 — 对应。
  - B1：Windows 升级路径前置清单 (i)(ii)(iii)、四重否定保险、只改变该平台该前提覆盖环境内取值、不改变既有判定单元与解锁边界 — 对应。
  - B2：指针句 + 前置达成前 Windows `RecordRequest` 耐久门维持既有拒绝语义逐字不变 — 对应。
  - C1：选择面闭集/默认 `current`/实现由后续子片/双前置生效/fail-closed 不静默降级/只声明契约形状 — 对应。
- 未发现漏译、增译或术语漂移；`unproven` / `unresolved` / `disproven` / `RecordRequest` / `first-dispatch` / `IdentityKind` / `fail-closed` / `selection-surface` 等术语在 CN/EN 两侧一致。

### 3.2 对称与形状

- `git diff --numstat`：
  - `docs/CONTRACTS.md`：`+7/-5`
  - `docs/CONTRACTS_EN.md`：`+7/-5`（严格对称）
  - `docs/t027/REMAINING_SLICES.md`：`+17/-0`；`_EN`：`+17/-0`（严格对称，进入本片前已存在的主控台账修改）
- G3(a) 六形状：PASS；CONTRACTS 对整文件形状位 `{"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false}`，其中 false 为历史既有整文件差异（行数 CN-EN 差恒为 8、反引号差恒为 2），修订前后差值完全不变：
  - HEAD delta(CN-EN)：`lines=8, head=0, bold=0, bars=0, blank=0, backticks=2`
  - NOW delta(CN-EN)：`lines=8, head=0, bold=0, bars=0, blank=0, backticks=2`
  - 新增行形状 CN 与 EN 完全相同：`7 lines, 30 bold, 0 bars, 1 blank, 138 backticks`。⇒ 本次修订引入形状漂移 = 0。
- 修改后编码与哈希：
  - `docs/CONTRACTS.md`：UTF-8 **with BOM**（BOM=true），LF（CRLF=false），SHA256 `7618aed3d3b9cdc5c3f9cb887a478a22ffabe9f45309404297aeb86944e53945`（与 ② 记录改后哈希一致；改前 HEAD 哈希 `79ae1dce…` 亦一致）。
  - `docs/CONTRACTS_EN.md`：UTF-8 **with BOM**，LF，SHA256 `2072f33f2395b0c296949073d0f22eb6440b76c22d7e21f24ed9e2f079b913f9`（与 ② 记录一致；改前 HEAD 哈希 `6b4a6f56…` 一致）。

## 4 波及面零改动核查

- `git status --porcelain -uall`（仅 4 个预期文件，无 untracked）：
  ```
   M docs/CONTRACTS.md
   M docs/CONTRACTS_EN.md
   M docs/t027/REMAINING_SLICES.md
   M docs/t027/REMAINING_SLICES_EN.md
  ```
- `git diff --name-only` 同上 4 文件；`git diff --cached --name-only` 为空（无暂存）。
- 指定零改动范围命令：
  `git status --porcelain -uall -- schemas testdata/contracts internal docs/DELIVERY_DIRECTIVE.md docs/DELIVERY_DIRECTIVE_EN.md docs/ADR_REGISTER.md docs/ADR_REGISTER_EN.md`
  输出为空（exit 0）⇒ `schemas/**`、`testdata/contracts/**`、`internal/**`、准则对、ADR 对均零改动。另 `tools/gates/cjk-newwords.txt` 未在变更列表中（白名单未扩）。
- 台账对 17 行为既有主控 P126 段登记（新增 `### P126 — ...` 表格段，双语同形），不属于 ② 契约修订产出。

## 5 机械门禁原始输出

```
> node tools/gates/gate.js --check=G3-a --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

```
> node tools/gates/gate.js --check=G4a --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

```
> node tools/gates/gate.js --check=G4b --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=510 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

```
> node tools/gates/gate.js --check=G1-a --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G1-a
PASS  G1-a table structure :: no `||` on added rows
TOTAL_FAIL=0
```

```
> node tools/gates/gate.js --check=G2 --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G2
PASS  G2 placeholder residue :: none
TOTAL_FAIL=0
```

## 6 G6-4「数字 + 行」措辞核查

对 `git diff --unified=0 -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 的全部新增行（共 14 行 = CN 7 + EN 7）运行正则 `\d{2,}\s*行`：

- 命中数：**0**（PASS）。
- 新增行内容为句段/新段文本，未写入任何「数字 + 行」形式；行号引用只出现在设计/报告等非契约正文（本片契约句用术语指针）。

## 7 发现清单

### High

无。

### Medium

无。

### Low

- **L-1（Low，位置/记录描述偏差）**：采用案 A4 要求「追加于 `:235` 段尾或 `:237` 段首」，② 修订记录也写「CN `:235` 段尾 / EN `:229` 段尾；改前：无（段尾同段追加）」。磁盘实际将 A4 插在 CN `:235` / EN `:229` 的**段中**（紧接 A3 改后句之后、在「闭集定义可命名的身份种类……」句之前，见当前 CN L235 / EN L229）。A4 文本本身与采用案逐字一致，语义、去向和边界均不受影响；仅为插入位置与记录描述不符。建议：保留现文本，回写 ② 记录描述或在后续文档修订时移动至段尾（不阻塞）。
- **L-2（Low，英文语法瑕疵，源自采用案拟句逐字落地）**：
  - EN `:229`：`... (the P115 evidence is four-slot-domain evidence); This domain is declared here; ...` 分号后 `This` 首字母大写（同句其余部分与采用案逐字一致）。
  - EN C1 `:233`：`the default and the zero value is \`current\`` 主谓单复数（采用案拟句原样）。
  均为英文润色级问题，不影响语义，不影响本次修订核对结论；如后续文档微调可在非本片轮次处理。

## 8 不可测 / 备注

- **不可测：运行时/编译类验证（`go build` / `go vet` / `go test` / 提升腿等）**——原因：本阶段为 docs-only 契约修订（`schemas/**`、`testdata/contracts/**`、`internal/**` 零改动），无代码改动，按本片范围不适用。
- 未执行任何 commit / push；未触碰 gitee。
- 核验辅助脚本仅存在于本 tmp 目录且已清理（目录内仅保留本报告）。

TEST: DONE
