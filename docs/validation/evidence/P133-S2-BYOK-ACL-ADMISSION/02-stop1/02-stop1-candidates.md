# P133 `S2-BYOK-ACL-ADMISSION` 停点 1 候选（2026-12-20，待用户真实裁定）

> ① 方案书已归档：`tmp/P133-S2-BYOK-ACL-ADMISSION/01-plan/01-proposal-r1.md`（`DESIGN: DONE`）。
> 本件仅为候选与推荐，不构成裁定；任何自动回复不构成裁定（§1.7.5）。

## 候选 a：实现方案（含 ⑦ 已锁定复核）

**推荐：整包采纳 ① 方案书**：
- 四槽 deny 施加顺序：run root deny（本层、无 `(OI)(CI)`）→ 策略目录双 deny（`(OI)(CI)` + 文件掩码 `(OI)(IO)` InheritOnly）→ 制品/锚显式 deny → workspace `(OI)(CI)M`。
- 唯一 ACL 写入路径：原样复用 `tools/agent-probe/s2-acl/` 四脚本（含 `p116-acl-lib.ps1`）；不新增 icacls 调用面；新增 `Set-P133AdmissionState.ps1` 只写准入状态、不写 ACL。
- 实树目标：一次性真实目录 `tmp/P133-S2-BYOK-ACL-ADMISSION/real-tree/run-root/`（与生产逐槽对齐；不指向源码树/卷根/主目录）；成对 apply/revert + 幂等 + 精确逆 + 残留零四类；终态 real-tree 与临时件清理，准入状态文件与 BYOK 凭据/配置作为声明性持久状态保留（另列清单）。
- 准入证明采集：新增 Windows-only test-only 提升腿 `internal/adapters/p133_admission_proof_windows_test.go`；使用真实 dedicated 账户 + 生产 `proofrail/agent-runner` 凭据派生同一绑定受管令牌；调用 `VerifyManagedIdentityWriteGuardHandles`（`:1` 身份域）与 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（`:2` 四槽域），四槽 0 rights + 有效摘要封存；注入单权 grant / 去 deny ⇒ `ErrManagedAgentPolicyWriteProof` + 非空摘要，只作拒绝证据。
- BYOK：secret 腿先行；用户写非秘密 profile 模板与 `secretRef`，在本机无回显终端执行 `prfrail secret set --ref windows-credential:ProofRail/byok/copilot-api-key`；验收用 `secret status exists=true`、`cmdkey` 计数匹配专属前缀 `ProofRail/byok/`、`prfrail validate` 通过；探针 0，不做 `ai check`；父 env 五键 `PRESENT=True` 默认不作硬验收（若要求字面成立，需用户另供 env 或另裁）。
- ② 转真形态 C1-a′：准入证明经 `Set-P133AdmissionState.ps1 -Set` 原子写 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`；门禁在 windows 上对非 current 选择严格校验该状态文件（schema/SID/kind/双摘要/`refusal=false`），失败一律 false；current 路径先短路、零文件读、零足迹；非 windows 恒 false；状态有效时 windows 非 current 仅缺前置③ `(platform x premise) publication durability not proven`（三前置 = 真/真/假），仍被 C1 拒绝，不宣称解锁；`cli.go` 与生产构造零改动。
- ⑦ 已锁定复核确认：`GPT-6.2 Sol (copilot)` Max 深度档 1+2（第 2 次复审收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1 同环（起跑消息已授权；不重开除非用户另裁）。

**风险标注（a）**：
1. R6（Medium+）：② 状态是机器级「纪律已生效」证据，不绑定具体 run root；日后 ③ 转真后，未供给树被放行风险必须由 A3「逐 run 重供给 + 重观测 + 生产选择面重裁」封死，本片仅在注释与测试钉住语义。
2. 状态主体绑定缺口（供裁定关注）：① 方案 §4/§6 只校验状态文件 SID 非操作员/非 Everyone，尚未把状态中的 `subjectSid` 与本次非 current 选择的 `spec.Account`/SID 绑定；建议采纳时要求 ② 实现补上主体一致绑定（或在报告中显式接受由 Step 6b 逐 run 观测兜底）。
3. R8（Medium）：实际 BYOK 子进程注入键为 `COPILOT_MODEL`，而 P124 五键预检以 `COPILOT_PROVIDER_MODEL` 为键名；本片不改生产代码，须在报告显式登记并裁定是否另立对齐片。
4. R2/R1（Medium）：真实 dedicated 账户/凭据与 BYOK API Key 须由用户本人执行；缺失时分类留证、准入状态不落盘、② 保持 false、停报而不冒充通过。
5. R4（Medium+）：owner 隐式权 / icacls 合并改写内核语义沿用 P116 定案形态，以真实 dedicated 令牌逐权观测作为定案本身。

## 候选 b：双语等价与守恒计划

**推荐：采纳（照 P132 口径）**：报告对逐句镜像六形状全等 + numstat 对称 + G4b 新字改写规避（`unknown=[]`）+ G6-4「数字 + 行」规避 + 每处 hunk 改前/改后 SHA256；不改冻结件。

## 候选 c：波及面与文档同步清单

**推荐：采纳**：报告对 `docs/validation/p133-s2-byok-acl-admission{,_EN}.md`；证据包 `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮）；台账 P133 段 + 状态行 + 完成记录；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P133 条目（§1.8.2）；门表 `docs/validation/s1-exit{,_EN}.md` 零改动声明（五件机械证据）；ADR 按需 ADR-059（体例 ADR-052）；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。

## 候选 d：环境与用户执行腿确认

**推荐：确认采纳**：Windows 本机、不开 VM/代理、探针 0；A1 提升腿执行人 = 用户本人、不并入 ACL 成对；BYOK secret 腿执行人 = 用户（本机无回显终端），时点 = 停点 1 后、② 实现前（P114 裁定 a 先行）；同时请裁定是否要求父 env 五键 `PRESENT=True` 作硬验收（推荐：否，按产品 profile + SecretStore 路径验证，并登记 `COPILOT_MODEL` 键名差异）。

## 候选 e：试点与轮次确认

**推荐：确认采纳**：不挂 `[PILOT]`（试点候选按 P132 裁定推迟 A3）；本片非试点、无顺延（登记位 33 不变）；⑦ 锁定确认同上；探针 0；预算与轮次按起跑消息不变。

## 等待裁定

- 停点 1 真实停点：等待用户对 a–e 的真实裁定；在用户明确裁定前不进入 ② 实现、不执行提升腿、不写凭据、不改机器状态。
