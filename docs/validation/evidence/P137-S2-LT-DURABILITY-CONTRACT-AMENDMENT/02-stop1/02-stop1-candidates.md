# P137 停点 1 五项候选（附推荐 + 风险标注；不得自行决定）

> 性质：真实停点。主控只报候选、推荐与风险；裁定权在用户。① 方案书见 `01-plan/01-proposal-r1.md`。

| 候选 | 内容 | 主控推荐 | 风险标注 |
|---|---|---|---|
| a 修订方案书 + ⑦ 锁定复核 | 机制选型（S1 槽容器扩展 / S2 flush 类新机制 / S3 其它）、允许集表形态（附件 C 扩展适用性 / 新附件）、三要件映射、独立评审计划、修订草案全文（CN/EN 六处改动）；⑦ 锁定复核 = `GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉必配（本消息已授权、不重开除非用户另裁） | 推荐 **S1（槽容器扩展：L/T 纳入 C6 预建槽容器）+ 附件 C 扩展适用性**（不复制表体、防漂移） | R1 预建全集 / `prebuild-set.jsonl` / 重开核验覆盖 L/T 槽路径需在契约句明确；R2 L 槽「预建但永不发布」与 allowed-set「未进入发布流程恒 absent」合并口径需冻结；R3 L/T 读取路径改为槽头判定属 P138 接线面；R4 P136 五十轮证据不得外推为 L/T 槽证据，S1 落地后 L/T 仍恒 unproven 直至各自槽证据满足三要件；S2 起点弱（B3b C3/C2C3 unresolved、前提 P′ 不覆盖物理机目标部署环境）；S3a 仅固化现状、不解决升级路径 |
| b 双语等价与守恒计划 | CONTRACTS CN/EN 逐句等价；`git diff --numstat` 严格对称（G3(a.1) 镜像硬门）；G4b `unknown=[]`（改写规避、不扩白名单）；G6-4 规避「数字 + 行」；未改动句逐字守恒（改动前/后 SHA256 + 每处 hunk 对照） | 采纳 | 改动 1/3 的 EN 句较长，逐句等价与锚点需 ③ G7-g 逐锚核；中文长句换行须保证 CN/EN 行数对称 |
| c 波及面与文档同步清单 | 必改：CONTRACTS{,_EN}.md（六处）、ADR_REGISTER{,_EN}.md（ADR-064：本片立项 + 停点 1 裁定 + ② 升级条款如触发）、报告对 `docs/validation/p137-s2-lt-durability-contract-amendment{,_EN}.md`（含 §12 回填槽）、证据包（MANIFEST + SHA256SUMS 同轮）、台账 P137 段 + 状态行 + 完成记录 + P138 接线片候选登记、DEV_PLAN{,_EN}.md P1.9、tools/gates/cjk-newwords.txt（按需、unknown 即停报）；不动：准则 v1.99、门表 s1-exit、schemas 与 fixtures（157）（仅当停点 1 裁定触及协议形状时属裁定面）、tools/gates/** 判据本体、v116 及更早快照、P125–P136 报告对与证据包（冻结）、README / INSTALLATION / OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读复用） | 采纳 | DEV_PLAN P137 行已登记为「进行中」，闭环时仅更新状态不扩写；schemas/fixtures 若裁定动须先停报确认；ADR 顺延 = ADR-064 |
| d 环境确认 | Windows 本机；docs-only；不开 Ubuntu VM、不开网络代理；探针 0；提升腿由用户本人执行（P135 先例，时点由用户定） | 确认 | 无额外风险；docs-only 按 §5.2 文档形态口径跑 `go build/vet/test` 与 npm contracts（157） |
| e 轮次确认 | ⑦ 锁定 = `GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环）；② 默认不派（docs-only 先例，修订执行由主控承担、⑧ 把关；仅当 ⑦ 复审额度用尽且残余缺口较大时可临时升 V4 Pro，须 ADR 登记、不得作先例）；①⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（单案不双打）；③ = `prfrail-tester` + Flash 必派 ≥1（G7-g）；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；盲审必抽 1（⑦ 前、不附清单、另计 +1、Codex 常规档、不推进窗口）；⑧ = `prfrail-documenter` + Flash 实派；批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3；K3.1 Pro 不派；探针 0；预设零额度例外 | 确认 | 全档不得加轮（② 临时升级条款为唯一例外且须 ADR 登记）；盲审授权 1 次，不得依据 P136 先例越界 |

## 待用户裁定

请对 a–e 逐项裁定（可整批采纳或逐项修正）；裁定后 ②→⑩ 无人值守执行，停于 ⑩ 报「N commit + N push」同轮授权（仅 origin SSH，绝不 gitee）。
