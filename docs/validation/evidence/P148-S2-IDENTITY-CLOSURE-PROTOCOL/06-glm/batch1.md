# 归档件 — GLM batch1 修订案与既有契约一致性（deep-reasoner / GLM-5.3-Flash）（逐字转录）

- 档案：`06-glm/batch1.md`；回执：`06-dispatch-receipts/14-glm-batch1.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 4649 行（assistant.message，逐字转录、未改写）
- 说明：本件为 GLM 批量辅助批次的原样输出；结论行与严重度口径以本件为准（处置见回执与报告 §7.1）。

---

核对完成。所有材料已独立验证：契约磁盘态（SHA256 与修订记录一致）、diff 全 hunks、方案书 §4 草案、停点 1 裁定、P137/P140 既有裁定、生产代码锚点。以下为 batch1 结论。

---

# P148 `S2-IDENTITY-CLOSURE-PROTOCOL` GLM batch1 — 修订案与既有契约一致性核对报告

## 一、编号清单（要点 → 结论 + 证据）

1. **修订 1–7 与方案书 §4 草案的执行一致性** — **PASS**。`01-proposal-r1.md` §4.1–§4.7 草案文本与磁盘落地逐句一致：修订 1（CN `:245` / EN `:239` 五名闭集全体 + 互不外推 + 恒拒且恒 `unproven`）、修订 2（接缝范围句，CN `:247` / EN `:241`）、修订 3（C6 定义五名闭集）、修订 4（预建全集六槽 / requestId）、修订 5（槽容器格式四槽路径）、修订 6（identity/closure 槽取证映射新句）、修订 7（附件 C 表头四处改写）。授权链完整：停点 1 裁定选项 A「按 §4 草案全文执行」+ ADR-074 已登记（`docs/ADR_REGISTER.md:85`）。
2. **修订 8（盲审整改）** — **PASS**。槽发布可见性句 CN `:243`「**R/C 与 L/T、`launch-identity` 与 `terminal-closure` 记录文件**」↔ EN `:237`「**R/C and L/T, `launch-identity` and `terminal-closure` record files**」对称；余句逐字守恒（Unix 构造器、B3b 分级、durability 门等 diff 上下文零改动）。
3. **修订 9/10（⑦ 整改）** — **PASS**（本体）。CN `:247` / EN `:241` 均含「槽路径激活按记录类分别成立…仅携带 R/C 与 L/T 四槽实现的构建不激活该两类槽」与「读取方按槽头 payloadLen…预建、发布可见性与读取均按实际激活的记录类分别适用（旧四槽构建只激活 R/C 与 L/T 四槽…）」；方案书 §10 / §10.1 补记与修订记录 §1 逐条对应，披露完整。
4. **三要件 / 解锁边界 / 平台等级分层 / 证据映射守恒** — **PASS**。CN `:245`（(a)(b)(c) 三要件、三态口径、解锁边界句主体）与 CN `:247` 尾部（平台等级分层、非 Windows 零影响、逐项取证、L/T 槽取证映射）逐字保留；EN 对应段（`:239`、`:241` CH7–CH9）逐句镜像。P139 统计分辨率口径（0/5 丢失 95% 单侧上界约 45.1%）在 identity/closure 取证映射句中照录，双侧一致。
5. **launch 回执段 / 终局发布段** — **PASS**。CN `:257`↔EN `:251`、CN `:263`↔EN `:257` 句级完整对应；「`launch-identity` 独立门控、在取得各自证据覆盖前恒拒」「`terminal-closure` 独立门控…恒拒」与修订 1 的恒拒口径一致，与五类扩展无矛盾。
6. **附件 C** — **PASS**。CN `:310` ↔ EN `:298` 表头注记四处改写对称；表体（切点表）不在 diff 改动行内（4 hunks = 243/245/247/310），逐字未改、未新增附件，符合裁定「表体逐字守恒」。
7. **P137 已裁事项无未经授权重开** — **PASS**。P137 迁移范围（L/T 两项、identity/closure 禁迁）经契约内「停下升级用户裁决」出口由用户 2026-12-29 裁定（选项 A）正式扩展，P148 接缝范围句显式引用两次裁定（P137/ADR-064、P148/ADR-074）；P137 恢复句「生产构造器对 `terminals/` 适用与 `launches/` 同等…纪律」CN `:247` / EN `:241` 均在位。
8. **P140 已裁事项守恒** — **PASS**。五名闭集枚举句（记录类闭集 = 五名 + 路径括注）逐字未动；「记录类互不外推，非槽路径观测不得折抵槽取证」保留；「按记录类分别判定…不因此对已满足前置的其它记录类新增拒绝」保留；R2 兜底句「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」双侧在位；B3b 收尾句保留。「不在本覆盖范围 → 须各自证据覆盖（恒拒且恒 `unproven`）」为停点 1 明文授权的语义加强，非重开。
9. **残留旧口径扫描** — **1 处残留（见发现 1）**。`R/C 与 L/T 记录文件`（旧加粗口径）CN/EN 均已 0 命中；「五类记录」余 2 处均在接缝范围句（其一即发现 1）；「仍按普通记录路径」旧接缝表述已被「ownership 等其余 store-local 记录保持原发布与原读取逐字节不变」+「五名闭集之外的 store-local 记录仍按普通 no-replace 发布」替换，无残留。
10. **「四槽观测域」语义漂移** — **PASS（无漂移）**。CN `:247` 的「四槽观测域」= 受管身份写保护观测域观察向量 `[策略目录 | 父目录 | 制品 | 锚]`（CN `:233`/`:235`/`:239` 定义域 `proofrail:agent-runner-policy-write-guard:2`），与 replay 槽容器槽数无关；方案书 §9 M-3 不采纳处置与此一致，停点 1 裁定亦确认。
11. **术语定义先使用** — **PASS**。「五名闭集」在 C6 定义句与覆盖边界句均内联枚举；「六槽路径」由预建全集句「共六槽 / requestId」先定义后使用；「已激活记录类」在修订 9/10 句内联定义激活条件。
12. **生产锚点一致性** — **PASS**。`agentRunnerLaunchID` 为真实生产函数（`internal/adapters/agent_runner_pinned_cli.go:178`、`agent_runner_replay_dispatcher.go:208`），派生 `launch-<requestId>` 与测试锚（`agent_runner_pinned_cli_test.go:255` "launch-request-one"）一致；`evidence.ValidID(identity.LaunchID)` 生产校验在位（`agent_runner_launch_receipt.go:368`）；identity/closure 槽路径函数 `launchIdentityPath`（`agent_runner_replay_store_launches.go:282`）/ `terminalClosurePath`（`agent_runner_replay_store_terminals.go:267`）与契约路径一致；当前生产确为「仅携带 R/C 与 L/T 四槽实现」（identity/closure 为既有 plain 记录），与修订 9/10 的旧四槽构建口径吻合。
13. **CN/EN 句级对应完整性** — **PASS**（计数差均有解释）。`launch-identity` CN 21 / EN 22：EN 多 1 处为 "the unproven-launch-identity gap is recorded truthfully" ↔ CN「launch 身份未证缺口如实记录」（`EN:251` ↔ `CN:257`），句义等价；`四槽` 14 / `four-slot` 12：EN 以 "the R/C and L/T slots" 译「L/T 四槽」致 -1，另 1 处为 "six-slot-path" 连字符不计；`六槽` 3 / `six slot` 2 同理。无单侧漏句、无错位。
14. **磁盘完整性** — **PASS**。CN SHA256 `f0ae7f31…`、EN `9a8a21b6…` 与修订记录改后值逐字节一致；numstat CN +4/-4、EN +4/-4 与 4 hunks 相符；CJK-空格-CJK 39 处命中均为 `×`/`⇒`/`→`/`①` 等合法符号序列，无编码污染。

## 二、发现清单

```text
Medium | docs/CONTRACTS.md:247（接缝范围句）；docs/CONTRACTS_EN.md:241 | 「激活槽路径时，五类记录均走槽内头标志提交（既有 R/C 槽行为不变）」未按修订 9/10 的按记录类激活语义加限定：当前生产构建仅携带 R/C 与 L/T 四槽实现、identity/closure 走既有普通 no-replace 发布（launchIdentityPath/terminalClosurePath 普通 record 路径在位），按字面读与同段槽容器格式句「仅携带 R/C 与 L/T 四槽实现的构建不激活该两类槽」矛盾；P137 r3 N-3 原句「仅 L 与 T 记录走槽内头标志提交」的排除限定在扩为五类时被整体上收，⑦ r2 只闭环了读取主体（修订 10），写入主体未同步 | 建议改为「激活槽路径时，已激活记录类走槽内头标志提交（既有 R/C 槽行为不变），未激活记录类维持既有普通记录发布」；EN 同步（"readers of the activated record classes" 定式可复用）；属裁定草案文本的遗留不一致，修正属句级一致性整改、按 P137「追加一致性修正（逐处披露）」先例登记即可
Low | docs/CONTRACTS.md:247；docs/CONTRACTS_EN.md:241 | 同段两种称谓并存：「已激活记录类」（修订 10 主体句）与「实际激活的记录类」/EN "per actually activated record class"（修订 10 括注）指同一对象 | 统一称谓（如均作「已激活记录类」/ "activated record classes"），消除后续逐锚核验的歧义源
Info | docs/CONTRACTS.md:247；docs/CONTRACTS_EN.md:241 | 预建全集句「上述五类槽（共六槽 / requestId）与 R/C 槽同为首次派发前一次性预建」中「与 R/C 槽同为」系 P137 措辞残留（当时主语为 L/T），现主语已含 R/C，自包含、无矛盾 | 后续修订可简化为「上述五类槽（共六槽 / requestId）首次派发前一次性预建」
Info | docs/CONTRACTS.md:257 vs docs/CONTRACTS_EN.md:251 | CN「launch 身份未证缺口如实记录」↔ EN "the unproven-launch-identity gap is recorded truthfully"：token 计数差（CN `launch-identity` 21 / EN 22）源于该译法，句级语义等价 | 仅登记，不需修正
```

## 三、结论

修订 1–10 与既有契约条款（三要件、解锁边界、平台等级分层、launch 回执/终局发布拒绝句、四槽观测域、接缝范围、预建全集、附件 C）自洽；对 P137/P140 的变更均经停点 1 用户裁定 + ADR-074 授权，守恒句逐字在位；CN/EN 句级对应完整；生产锚点全部核实。唯一实质问题是接缝范围句写入主体未随修订 9/10 闭环（Medium）。

GLM-BATCH1: FINDINGS
