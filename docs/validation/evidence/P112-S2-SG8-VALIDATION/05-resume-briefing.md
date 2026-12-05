# P112-RESUME 复跑起跑消息原文（05-resume-briefing · 用户 2026-12-05）

> 本件为 P112 复跑起跑消息原文落盘。原裁定（03-ruling.md / 04-ruling-blocked.md）全部沿用，不再重议；本件仅记录复跑起跑事实与复跑范围。

## 起跑消息原文（逐字）

切片：P112-RESUME S2-SG8-VALIDATION 复跑（P113 修复后自 C1 续跑
· 中高风险 · M 档 · 原裁定全部沿用 · 停于 ⑩ 不提交）
=====================================================================
（本片与 P112/P113 同一主控会话接力，上下文已有则不得跳过步骤 0
锚点核对；本消息原文必须落盘为证据件 `05-resume-briefing.md`。
若上下文接近 100K 或出现压缩提示 ⇒ 按 §13.1.17 先报再结片，不得
硬撑。）

【〇·零】记忆唤醒
你是 VS Code 主控（DeepSeek V4 Pro (deepseek)，Max 档（中高风险：
真实候选 / 机器状态 / 计量；2026-12-03 档位策略全程 Max；用户本轮
点名即 §13.1.8 同轮授权，不静默））。
本片 = P112 复跑（同片续跑，非新切片），M 档验证 / 执行片。目标 =
Windows 本机以真实 pinned Copilot CLI 执行 P108 §4.3 七项验收口径
C1–C8，产出 S-G8 重评证据。前置已变 = P113 `dac8a33` 把绑定上限
64→256 MiB（CI 双绿），C1 的 `cli_unavailable` 阻断应已解除。

关键锚点（步骤 0 实测核对）：
- HEAD / origin = 4f8a5c6；porcelain = 0；准则 = v1.95（本片不改）
- SELFTEST = 820/820；三作用域 TOTAL_FAIL=0
- 机械读数 ADR 51 / OB 157 / DR 21 / 顺延 33
- tmp 顶层三件：.gitkeep / gates-cache / P112-S2-SG8-VALIDATION
- P112 证据包 29 件已随 `dac8a33` 冻结入库：旧件（02-win/c1 失败件、
  c2 凭据探针）一律不动；新证据落 02-win/c3–c8 新子目录

〇 原裁定沿用（不再重议，全部出自 03-ruling.md / 04-blocked-2-
adjudication.md）
- a 执行矩阵 C1–C8（C8 保留）；b 探针额度 = 8 次付费、premium 上界
  190（复跑从 0 计，全额度可用）；c 三态与负例口径、KL-4 并入
  C3/C7；d 规模 M+高风险；R-1（BYOK 条件可执行、不伪造）；R-3
  （C8 降级条件照旧）；环境 = Windows 本机。
- **⑦ 配置（两行，勿混）**：
  · ⑦ 终审链 = **深度档**：`GPT-6.2 Sol` Max 主读 + `Gemini 4 Neon`
    Extra High 交叉复核；额度 = 高风险行 1 终审 + 3 复审（复跑从 0
    计）。**双腿同环排期（P113 教训，硬要求）：Sol 与 Neon 同一环
    排期，不得「Sol 闭环后再跑 Neon」。**
  · 盲审 = **常规档**（另计 +1、不占 1+3）：⑦ 前追加、不附清单、
    `GPT-5.3-Codex`；理由 = 履行 §7.7 必抽（停机 + 身份双语义）与
    按比例抽查窗口义务——P112 原裁定，复跑履行。
- ⑥ = MAI Code 2 Flash ≤3（复跑从 0 计）；①⑤ = 1+1；②③⑧ = Flash。
- D = 1 延续（② 模型偏离已登记）；主控漂移计数延续 = 1，再 1 次
  触发停止条件⑥。
- 停止条件六条沿用（① Medium+ 设计风险或准则/契约冲突；② ⑤⑥⑦
  Medium+ 原位重跑未清零；③ R 达 2；④ 临时件 D 达 3（续计）；⑤
  ⑦ 额度用尽；⑥ 主控连续漂移 ≥2 次）。

一 复跑步骤链
0 → 步骤 0（锚点 + 台账 P112 段「挂起」→「复跑中」双语 + R=0/D=1
续计 + 02-win 探查：pinned CLI sha256 复核、host-auth 凭据复核、
**安装来源判据预检（WRITE_DAC 次级阻断是否仍在）**）→ C1 预检
（先记账后执行）→ C2–C8 → ③ → ④ → ⑤ → ⑥ → ⑦ → ⑧a → ⑨ →
⑧b → ⑧c → ⑩（暂存不提交）。

二 次级阻断处置
- 安装来源判据仍拒（隐式 WRITE_DAC）⇒ 停下报用户，由您本机管理员
  权限准备只读安装目录（复制已 pin 1.0.83，不下载新版）后继续；
  不得自行提权、不得绕过判据。
- C1 非安装来源原因失败 ⇒ 按原口径停下升级。

三 纪律：每次真实调用先记账后执行（§7.6），premium 逐行入
02-probe-ledger；每次 runSubagent 传 agentName + 限定名 model；
代理不开；不做 gitee；不 commit/push。

四 文档同步：必改 = 台账 P112 段复跑状态与完成记录（双语）+ 报告对
s2-sg8-validation{,_EN}.md（新增）+ 02-win/c3–c8 证据件与 MANIFEST /
SHA256SUMS 增量 + 本消息落盘 `05-resume-briefing.md`。不动 =
DELIVERY_DIRECTIVE（v1.95）、门表、CHECKLIST_v95 及更早、已冻结
29 件旧证据、CONTRACTS / schemas、tools/gates/**。

五 回执：首行 P112-RESUME: STARTED + 四要素（裁决人 = 用户；日期 =
2026-12-05；理由 = P113 修复后 S-G8 证据产出续跑，S2 主线关键路径；
依据 = 本消息 + 04-blocked-2-adjudication.md + P113 闭环 `dac8a33`）；
C1 完成即报（读数 + 计量）；⑩ 报授权不提交。

## 主控落盘注记

- 步骤 0 锚点实测核对结果（2026-12-05，详见 `02-win/00-resume-probe/00-resume-probe.md`）：HEAD / origin = `4f8a5c6`、porcelain = 0、准则 v1.95、SELFTEST `PASS 820/820`、三作用域 `TOTAL_FAIL=0`（tree / index / ci）、机械读数 ADR 51 / OB 157 / DR 21 / 顺延 33、tmp 顶层三件（`.gitkeep` / `gates-cache` / `P112-S2-SG8-VALIDATION`）、P112 证据包 29 件冻结在位——全部相符。
- 复跑范围内新增证据件一律落 `02-win/` 下**新**子目录与**新**文件名，旧 29 件只读不动。
- R/D 基线维持 R = 0、D = 1（续计）；本片主控漂移计数 = 1（延续，再 1 次触发停止条件⑥）。
