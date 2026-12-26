## Section A 扫描范围与方法
基于基线 `HEAD=b660943e4e19e48782f31918b234ff02da76feb3` 的 r2 盲审复核，只读核验共享输入、整改后快照、停点裁定、③ 报告及工作区原文。硬约束复述：不宣称 S-G1/S-G8 解锁；门表、CONTRACTS、准则 v1.99 零改动；生产代码、门禁、Schema、fixtures、冻结证据包、P135 tmp 工作集零改动；探针 0、提升腿未重跑、不提交、不推送、不做 gitee。

## Section B 发现表
| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
(no findings)

## Section C 核验细节
- 台账旧口径在工作区原文已闭合：[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3691)、[docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md#L3678)；中英文均为 M 档 1+2、无额度例外、无 OB-37 降档登记。四份实际文件中未检出旧口径残留。
- DEV_PLAN 状态已改为停点 1 已裁定、进行中：[docs/DEV_PLAN.md](docs/DEV_PLAN.md#L247)、[docs/DEV_PLAN_EN.md](docs/DEV_PLAN_EN.md#L248)，双语状态一致。
- A2 哈希已订正：[③ 报告](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-verify/03-fact-check-report.md#L15)期望与实测均为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CBV?`? 实际64字符为 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`，与原件及 tmp 原件 SHA256 相等，未检出其他66字符误串。被冻结快照中保留的旧66字符串只存在于 [05-input-changes.diff](docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/04-reviews/05-input-changes.diff)，属于原样保留的整改前快照，live报告与整改后快照均无此串。
- numstat 对称：ADR/OB/DEV 各 CN/EN `+1/-0`，INSTALLATION 各 `+3/-0`，台账各 `+26/-0`。双语表格扫描未发现列数破损，`〔〕` 无管道字符影响。
- 编码核验：主文档及新增 `.md` 均 BOM+LF；`03-transcript` 等 txt 与 JSON 无 BOM+LF。`probe-main.raw.txt` 的 CRLF 与源件逐字相同，由既有 raw.txt保真规则处理，源/目标 SHA256 相等；不构成新编码缺陷。
- Node UTF-8 对账检出未知新 CJK 字符数为 0；仓库 G6 门 `TOTAL_FAIL=0`，其中 G6-4 PASS。
- P1 真、P2 假、P3 假保持不变；⑥ 裁定为部分；推翻条件④首命中仍成立，公式 `S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`，维持 S-G8 blocked、不宣称解锁。
- 暂存范围未命中 CONTRACTS、门表、准则、生产代码、门禁、Schema、fixtures、冻结切片报告或 P135 tmp 工作集；HEAD 与基线一致，未执行提交或推送。

## Section D 可证伪性
- 若工作区四份改动行重新出现旧口径、或 DEV_PLAN 对 P142 的状态被改回待裁定，即本轮口径同步结论反转。
- 若 policy-anchor 实测、③ 期望与 live 原文任何一处哈希不一致，A2 结论反转。
- 若新提交流中出现禁止目录、冻结报告或门表改动，或 G3/G4b/G6 门禁失败，PASS 结论反转。
- 若 launch-identity/同身份实证补齐且 P3 七项口径全部可执行通过，P2/P3 可重评；当前仍不改变整体公式 false。

## Section E 未验证部分与推翻条件
- P135 提升腿未重跑，VM/代理、网络探针及真实矩阵均未新增；仅复核既有证据。
- MANIFEST 与 SHA256SUMS 仍待 ⑧a 收口；其缺失不转为本轮新增缺陷。
- r1 probe 复制件更名的 Low 映射由既定 ⑧a 残余与清单收口，本轮不要求改文件。
- 推翻条件①②③未命中，④仍首命中；未发现可维持解锁的新证据。
- 未验证部分不得被用于宣称解锁、门表解锁或 S-G1/S-G8 重判。

INDEPENDENT SCAN: PASS
