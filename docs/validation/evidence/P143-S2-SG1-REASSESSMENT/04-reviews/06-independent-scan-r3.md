## Section A 扫描范围与方法

只读复核了当前暂存集：62 个文件（登记文档 8 件、证据包 54 件），未修改文件，未运行构建、测试、门禁或探针。
核对了结论形态、三因子、P122 §4 触发条件、硬边界、双语镜像、封包清单与暂存范围。

## Section B 发现表

无

## Section C 核验细节

- 结论形态一致：建议维持 S-G1「不通过」，待用户裁定，不构成门表更新，不附 PARTIAL 中间态，不宣称解锁。
- 三因子均未成立，P122 §4 合取触发条件未完全发生：前置满足，permit 与 R 已满足，launch-intent→identity、completed 与计费记录均未满足。
- 基线 origin/main 为 `84a9594a8cf98f1d44ff82e331fd507043599c5e`，与报告基线一致。
- 门表、CONTRACTS、准则及生产代码无暂存 diff；暂存路径完全落在声明的文档与证据包范围内。
- [报告对](docs/validation/p143-s2-sg1-reassessment.md) 与 [EN 镜像](docs/validation/p143-s2-sg1-reassessment_EN.md) 均为 319 行新增、结构镜像差异为 0。
- ADR/DEV_PLAN/台账 numstat 分别对称为 `1/0`、`1/0`、`28/0`；报告 artifacts 栏精确覆盖全部 62 个暂存路径。
- [MANIFEST.md](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/MANIFEST.md)、[SHA256SUMS.txt](docs/validation/evidence/P143-S2-SG1-REASSESSMENT/SHA256SUMS.txt) 均含 52 个 payload，集合一致；无缺失、额外项、SHA 不一致或字节数差异。
- 编码与行尾核验通过；基线门表及 CONTRACTS 的 4 个 SHA256 与报告记录逐字一致。

## Section D 可证伪性

- 若 launch-intent→identity、completed 与计费记录同时成立且 P3 七项可执行并通过，则 P122 §4 触发结论可被推翻。
- 若 P135/P142 磁盘工件、三因子证据或门表基线散列与报告冲突，则结论需重核。
- 若受保护目录出现暂存 diff 或结论被改写为肯定式解锁、PARTIAL 状态或门表自更新，则硬边界结论失效。

## Section E 未验证部分与推翻条件

- 本轮未运行构建、测试、门禁、探针或提升腿。
- 未执行 ⑧b 定稿、⑨ 最终三作用域复跑、⑧c 收尾及提交/推送。
- P135 外部工作集无法由 git 完全证明目录级零改动，报告仅核验了已引用工件与转录散列。
- ⑥ r3 输出尚未归档；本轮结论仅对当前暂存快照有效。

INDEPENDENT SCAN: PASS
