# P146 停点 1 裁定转录（用户真实裁定，2026-12-28）

a–e 五项整批采纳（推荐全采）：

a 方案书：
- R-1 = 案 A（仅 PS 侧写入门）：Gate 1 提升校验（复用 p116-acl-lib.ps1:94 Test-P116Elevated，非提升输出既有拒绝串逐字）+ Gate 2 受管令牌绑定校验（CredEnumerateW 仅枚举、不读 secret；UserName 与 proof.subjectAccount OrdinalIgnoreCase 相等）+ witness 交叉核对钉（elevated / managedTokenBound 与调用方事实核对，11 字段闭集不变）；生产 Go 读取面零改动、p116-acl-lib.ps1 零改动、schemas 零改动；4 处非提升 -Set 成功子例按「条件化」处理（提升分支保留原成功断言、非提升分支改拒绝断言），新增 N-1..N-4 伪造防护断言。
  - ② 任务包硬锚（本裁定补充）：Gate 2 的 targetName 匹配必须处理 `LegacyGeneric:target=` 前缀——本机 cmdkey 实测目标 = `LegacyGeneric:target=proofrail/agent-runner`、用户名 = `pfrail-agent`；实现须做前缀归一 + OrdinalIgnoreCase 后缀匹配，不得逐字等值。
  - 新增受管绑定拒绝串采纳建议措辞：`the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`。
- R-8 = 案二维持并登记销项（不改冻结件/准则/生产；落点 ADR-072 + 报告 §7 + 台账 + 前瞻注记）；runRoot 维持不校验并登记。
- ⑦ 锁定复核：维持预设 Sol Max 1 终审 + 2 复审（第 2 次收窄输入）+ Neon Extra High 交叉 1——本裁定不另裁 1+4；低于 §7.5 M 档行 1+4 字面、系用户 2026-12-28 裁定（预算背景 = Copilot Max 已用 99% + 额外 0%），按 OB-37 元规则由 ADR-072 独立登记、如实标注、不得作先例。
- 盲审 §7.7：确认步骤 0 判定 = 命中「身份」触发词 ⇒ 必抽 1（⑦ 前、不附清单、另计 +1、Codex 常规档）。

b 双语等价与守恒计划：照采（报告对镜像 + numstat 对称 + G3(a.1) 六形状；G6-4/G4b 规避、不扩白名单；拒绝串与 SHA256 长串机械化镜像比对）。

c 波及面与文档同步清单：照采（§七 全清单 + ADR-072 预登记位；CONTRACTS/INSTALLATION/OPERATIONS/SECURITY 预判零改动，连带即停报）。

d 环境确认：照采（Windows 本机、不开 VM/代理、探针 0；提升腿成功面与 N-2/N-4 由用户本人提升会话执行——本机凭据 `proofrail/agent-runner` 已存在，无需新建；执行前按 P133 `05-elevated/run-elevated.ps1` 口径）。

e 轮次确认：照采（② prfrail-implementer + Flash 必派 + 升级条款三要件口径维持起跑消息原文；③ Flash 必派 ≥1；⑤ V4 Pro 1+1；⑥ MAI ≤3 必做；⑦ 按预设；⑧ Flash 实派；GLM ×3；探针 0；K3.1 Pro 不派；全档不得加轮，② 升级条款为唯一例外且须 ADR-072 登记）。

本裁定即授权：裁定后按 ② → ③ → ④ → ⑤ → ⑥ → 盲审 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 无人值守执行；停于 ⑩ 报「N commit + N push」同轮授权（主提交 + §11.2 回填 + 台账补记如发生，仅 origin SSH、绝不 gitee）。停止条件与代裁禁令维持起跑消息原文；裁定原文由主控转录落盘 02-stop1-ruling.md。
