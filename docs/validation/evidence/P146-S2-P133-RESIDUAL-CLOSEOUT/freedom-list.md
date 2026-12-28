# freedom-list（P146 S2-P133-RESIDUAL-CLOSEOUT 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（随证据包留痕，⑧c 不清除证据包），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P141/P142/P144/P145 先例（00-briefing / freedom-list / input-list），落在证据包根；00-briefing 逐字落原起跑消息；另落 `00-step0/` 基线读数（`selftest-baseline.txt` + `gate-baseline-{tree,index,ci}.txt` + `tools-gates-baseline-sha256.txt` + `protected-baseline-sha256.txt` + `counts-baseline.txt` + `baseline-summary.md`） | in-bounds（§13.1） |
| F-2 | 台账 P146 段的字段粒度 | 沿近期实现片全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 起跑登记；完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 方案书的呈现粒度 | ① 单案（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，1+1 单案不双打）呈列：R-1 硬化三案（A 仅 PS 侧 / B 仅生产侧 / C 双侧）与风险标注 + 推荐；R-8 键名对齐（对齐工具/文档侧 vs 维持并登记）证据与推荐；runRoot 维持不校验并登记；验收断言清单；⑦ 锁定复核（预设 1 终审 + 2 复审 + Neon Extra High 交叉 1，如实标注系用户裁定、不得作先例）；盲审 §7.7 判定（必抽 1）；停点 1 五项候选只给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 起跑消息关于 §7.5 引用处的口径 | 起跑消息〇③ 提及「§7.5 修订触发段同款硬要求」指本片「目标」字段必须含可机械核验验收断言；该要求以起跑消息原文为直接依据，不改变准则任何条文 | in-bounds（起跑消息〇③ / 六） |
| F-6 | 双语等价与守恒计划 | 报告对 CN/EN 逐句等价、numstat 对称、G3(a.1) 镜像硬门、G6-4/G4b 规避（unknown 即停报、不扩白名单） | 待停点 1 裁定（候选 b） |
| F-7 | 零改动边界机械证据形态 | 00-step0 记录基线 SHA256（门表 CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`；CONTRACTS CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`；准则 CN `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / EN `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`；`tools/gates/**` 101 文件清单）；⑨ 复读 + diff 为空机械核对；schemas（38）/fixtures（17）SELFTEST 849/849 恒等核对；P133 冻结报告对与证据包 SHA256 恒等 | in-bounds（起跑消息〇④ / 六 / 七） |
| F-8 | 波及面与文档同步 | 报告对 + 证据包（MANIFEST + SHA256SUMS 同轮）+ 台账 P146 段 + DEV_PLAN P1.9 P146 行 + ADR-072（停点 1 裁定后登记）+ cjk-newwords（按需）；门表 / CONTRACTS / 准则 / INSTALLATION / OPERATIONS / SECURITY / schemas / fixtures（17）/ `tools/gates/**` 判据本体预判零改动（若方案揭示连带 ⇒ 停点 1 呈列、越界即停报） | 待停点 1 裁定（候选 c） |
| F-9 | 临时件与 Git 纪律 | 临时件仅 `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「N commit + N push」授权，仅 origin SSH、绝不 gitee；`git add <具体文件>` 禁 `-A` | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-10 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① V4 Pro 1+1、② 必派、③ Flash 必派 ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3 必做、盲审按 §7.7 判定 = **必抽 1**（身份触发词）、⑦ Sol Max 实际预设 1 终审 + 2 复审 + Neon Extra High 交叉 1 同环、⑧ 实派、GLM ×3 实派、探针 0、K3.1 Pro 不派），停点 1 只确认不升档、全程不加轮；⑦ 实际预设低于 M 档行 1+4 字面（用户 2026-12-28 裁定，预算背景 = Copilot Max 已用 99% + 额外 0%；如实标注、不得作先例；用户可同轮另裁为 1+4） | in-bounds（起跑消息二 / 八；用户同轮裁定锁定） |
| F-11 | ② 整改角色临时升级条款 | 仅当 ⑦ 复审额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可由 Flash 临时升 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR-072 登记（比照 ADR-061 / ADR-063 / ADR-064 / ADR-065 / ADR-066 / ADR-067 / ADR-068 / ADR-069 / ADR-070 / ADR-071）、回执如实标注、不得作先例；其余角色与档位不变 | in-bounds（起跑消息二预授权） |
| F-12 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿（含 Race 腿）补真实测试 | in-bounds（起跑消息三 / 六 / 八） |
| F-13 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/`（⑧a 归档进证据包） | in-bounds（起跑消息四） |
| F-14 | §7.7 盲审判定（步骤 0 判定并回执申报） | 判定 = **必抽 1 次**：三触发词之一「身份」成立（PS setter 验证提升 / 受管令牌绑定 = 调用方令牌身份语义；新增伪造防护断言）；「所有权」「停机」不在本片核心语义（不新增所有权或停机行为）。按 §7.7 必抽规则：⑦ 前、不附任何清单、另计 +1、Codex 常规档；独立于按比例窗口（不计入按比例分子）。§12.4 ⑬ 为 P135 起唯一权威口径 | in-bounds（§7.7 + 起跑消息二） |
| F-15 | 锚点漂移登记 | 步骤 0 逐项复测起跑消息锚点；若实测与起跑消息不一致，按「漂移先登记」如实登记于 00-step0 基线摘要，不追改冻结件；本片实测全部一致（无漂移） | in-bounds（起跑消息四「锚点（磁盘实测，漂移先登记）」） |
| F-16 | 停点 1 停止条件⑦（降级形态） | 若用户裁定「R-1 维持 RESIDUAL、R-8 维持登记」⇒ 本片降为登记型收口并如实申报（不实现硬化、不宣称闭合） | 待停点 1 裁定（起跑消息〇停止条件⑦） |
