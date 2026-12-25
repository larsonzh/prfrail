# P140 停点 1 五项候选（附推荐 + 风险标注；不得自行决定）

> 性质：真实停点。主控只报候选、推荐与风险；裁定权在用户。① 修订方案书见 `01-plan/01-proposal-r1.md`（`DESIGN: DONE`，2026-12-26）。

## 机制裁决候选（候选 a 的核心）

| 候选 | 内容 | ① 推荐 | 风险标注 |
|---|---|---|---|
| G1 粒度拆分 | 记录类闭集与槽记录文件对齐五名：`request-completion`（R/C 槽记录文件）/ `launch-intent`（L 槽记录文件）/ `launch-identity`（`launches/identity.<launchId>.jsonl` 记录）/ `terminal-intent`（T 槽记录文件）/ `terminal-closure`（`terminals/terminal-closure.<requestId>.jsonl` 记录）；C6 槽机制证据覆盖 = 前三名（R/C 槽与 L/T 槽记录文件）；`launch-identity`、`terminal-closure` 不在覆盖、独立门控恒拒；附件 C 表头注记扩展适用（不改表体）；P141 接线时 enum 拆五值 + 证据条目按新粒度填写 + 门控重映射 + B7 两件钉住测试改钉 | **推荐** | R1「launch-intent 可发布并允许 spawn」解锁边界句在 identity 门恒 unproven 下的语义张力（① 将该句列守恒、耦合由 P141 契约化；若裁定须本片同步改写该句 ⇒ 草案回炉）；R2 修订生效至 P141 接线前，契约五名与解析器 3 值窗口张力（以「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」句兜底）；R3 B7 两件钉住测试随 P141 改钉（本片零 diff）；R4 五名闭集新词 G4b / G6-4 预检需 ③ 逐锚核；另：① 草案替换句沿用现行「经本修订扩展后」措辞，执行 / 评审阶段须核是否改为指代本次修订 |
| G2 intent-only 作用句 | 保留 3 值 enum；契约新增作用句：`launch` / `terminal` 证据作用面仅限 launch-intent / terminal-intent 槽发布门，launch-identity / terminal-closure 维持独立门控、须各自证据覆盖；P141 须门控分离（identity / closure 从同门控拆出） | 备选（不推荐） | 与解析器现实现「同门控」张力须靠兜底句；表述属补丁式映射，后续仍需 P141 门控分离（等同 G3c），存在二次修订风险 |
| G3 其它 | G3a 固化现状（不改契约、L/T 恒 unproven、另立 identity/closure 证据片后再统一修订）；G3b 扩展覆盖（把 identity/closure 纳入 C6 槽覆盖）；G3c 证据条 sub-scope（= G2 的接线实现形态） | 不推荐（G3b 不成立） | G3a 与 P139 H-1 消解目标冲突（仅当用户裁定暂停消解时成立）；G3b 无 identity/closure 证据且推翻 P137 禁迁裁定 ⇒ 不成立，若裁定 ⇒ 停报；G3c 本质 = G2 |

## 停点 1 五项候选

| 候选 | 内容 | 主控推荐 | 风险标注 |
|---|---|---|---|
| a 修订方案书 + ⑦ 锁定复核 | 机制选型（G1 粒度拆分 / G2 intent-only 作用句 / G3 其它）+ 允许集表形态（附件 C 表头注记扩展适用 / 新附件 / 不改）+ 三要件映射 + 独立评审计划 + 修订草案全文（CN/EN：覆盖边界句整体替换 + 附件 C 表头注记追加）；⑦ 锁定复核 = `GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉必配（本消息已授权、不重开除非用户另裁） | 推荐 **G1（粒度拆分）+ 附件 C 表头注记扩展适用（不改表体）** | R1–R4（见上表）；改动 1 EN 句较长 ⇒ ③ G7-g 逐锚核 + numstat 对称；⑥⑦ 若报 Medium+ 须原位重跑清零，未清零 ⇒ 停报 |
| b 双语等价与守恒计划 | CONTRACTS CN/EN 逐句等价；`git diff --numstat` 严格对称（G3(a.1) 镜像硬门）；G4b `unknown=[]`（改写规避、不扩白名单）；G6-4 规避「数字 + 行」；守恒句逐字不动（三要件本体句、三态口径、解锁边界句、B3b 分级句、C6 段既有句、launch 回执段、终局发布段、附件 C 表体与规则句；P139 结论既有句 = 守恒对象） | 采纳 | ① 草案新增「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」句须与 P139 结论一致并由 ③ 逐字核；任何守恒句被改动 ⇒ 停报 |
| c 波及面与文档同步清单 | 必改：`docs/CONTRACTS{,_EN}.md`（改动 1 + 改动 2）、报告对 `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md`（双语镜像，含 §12 回填槽）、证据包 `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`（MANIFEST + SHA256SUMS 同轮）、台账 P140 段 + P141 接线片候选登记（不启动）、`docs/DEV_PLAN{,_EN}.md` P1.9、`docs/ADR_REGISTER{,_EN}.md` 按需 ADR-066、cjk-newwords.txt 按需（unknown 即停报）；不动（显式列全）：准则（v1.99）、门表 s1-exit、schemas 与 fixtures（157）（仅当停点 1 裁定触及协议形状时属裁定面，否则零改动——P137 口径）、`tools/gates/**` 判据本体、生产代码 `internal/**`（接线另立 P141）、v118 及更早快照（冻结）、P125–P139 报告对与证据包（冻结不追改；含 P136 rig 与 P139 证据）、README、INSTALLATION{,_EN}、OPERATIONS{,_EN}、ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、SECURITY（若连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}（本片不动——v119 快照片届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES（未到发布，不涉）、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用） | 采纳 | schemas / fixtures 若裁定动须先停报确认；ADR 顺延 = ADR-066（停点 1 裁定后按需登记）；零生产代码声明随报告 |
| d 环境确认 | Windows 本机；docs-only；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849 起 + gofmt/build/vet/linux vet/go test ./... + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b unknown=[] | 确认 | 无额外风险；docs-only 按 §5.2 文档形态口径跑 build/vet/test 与 npm contracts（157） |
| e 轮次确认 | ⑦ 锁定 = `GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环）；② 默认不派（docs-only 先例，修订执行由主控承担、⑧ 把关；临时升级条款仅当 ⑦ 复审额度用尽且残余缺口较大且裁定需派时触发，须 ADR-066 登记、不得作先例）；①⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（单案不双打）；③ = `prfrail-tester` + Flash 必派 ≥1（G7-g）；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；盲审必抽 1（⑦ 前、不附清单、另计 +1、Codex 常规档、不推进窗口）；⑧ = `prfrail-documenter` + Flash 实派；批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3；K3.1 Pro 不派；探针 0；预设零额度例外 | 确认 | 全档不得加轮（② 临时升级条款为唯一例外且须 ADR 登记）；盲审授权 1 次，不得越界 |

## 待用户裁定

请对 a–e 逐项裁定（可整批采纳或逐项修正）；机制选型请在 G1 / G2 / G3 中明确（如不另行指定，按候选 a 的推荐 G1 执行）；裁定后 ②→⑩ 无人值守执行，停于 ⑩ 报「N commit + N push」同轮授权（仅 origin SSH，绝不 gitee）。
