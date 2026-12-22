# P134 GLM batch1 输入（2026-12-22，核 fix6 diff + 残余清单）

- 切片：P134 `S2-DURABILITY-EVIDENCE-PRODUCTION`（Windows 耐久证据生产 + 生产解析器接线；`[SLICE]`，M 档，中高风险；当前停于 r4 前的整改轮）。
- 背景：⑦ r3（Sol Max 收窄复审）返回 `FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 4 Medium + 1 Low）；用户 2026-12-21 停止态裁定：fix6 类级整扫（类 A 删除/替换安全 C1/H1/M4；类 B 复算真值 H2/M3；类 C 路径判定 M1/M2；LOW 头注释）+ 追加最后一次 ⑦ 收窄复审 r4。fix6 后另做两处 minor 加固（归档发布瞬态重试；IDE 告警清理：默认测试 tag 中性化/生产标志改进、gopls 配置为本地忽略文件）。
- 待核 diff（fix6 相对 r3 快照的 delta）：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.diff`（19 文件）与 `07-r4.numstat.txt`。
- r3 残余清单原文：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r3-review-findings.md`。
- 机械读数：`04-build-fix6/` 下日志（实现者 fix6 验证：gofmt/build/vet/linux vet/c6slot vet exit 0；默认 adapters 454.413s + console 38.312s PASS；c6slot adapters 433.913s + console 38.170s PASS；Test-P134Rig PS5.1/pwsh7 各 73/73；矩阵 50 轮 verdict=proven；归档 309 文件；pin 测试 PASS）。协调者在 fix6 后补的 IDE 清理改动已重跑 gofmt/build/vet/linux vet/linux c6slot vet exit 0、目标测试双变体通过，并重跑 50 轮矩阵（`05-evidence-fix6b`，双 shell verdict=proven）与归档 `-Replace` 到 `05-evidence`（309 文件，双 shell PASS）；full Go 测试复跑与 rig 复跑进行中。

## 请核（只读，不改文件）

1. 逐项核对 r3 的 8 项发现（C1/H1/H2/M1/M2/M3/M4/LOW）在 fix6 中是否真实闭合，尤其：
   - C1：`New-P134Evidence.ps1` `-Replace` 精确白名单（最后两分量精确为 `P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence`）与 04-reviews 负例；
   - H1：`P134BoundDirectory` 句柄绑定（DELETE 访问、share READ|WRITE 无 FILE_SHARE_DELETE、SetFileInformationByHandle rename/disposition）、发布/回滚/清理路径是否有新的竞态或误删面；以及协调者后补的 `Move-P134StagingIntoPlace` 重试（是否破坏非覆盖语义）；
   - H2/M3：`Get-P134Verdict.ps1` 严格读取器、null/缺字段不跳过对账、严格整数类型（拒 double/decimal；FILETIME 精度）；
   - M1：严格绝对路径（拒 drive-relative/UNC/root-relative）在所有使用点；
   - M2：`p134NearestExistingPath` 仅白名单 not-exist 上溯 + 悬空 junction fail-closed；
   - M4：`p134SnapshotFile` 单句柄同读元数据/字节/身份。
2. 检查 fix6 diff 是否引入新问题（Critical/High/Medium），包括 IDE 清理改动：`replayStoreC6SlotBuild` 运行时标志（c6slot init 置 true）与 `replayStoreInitialPublicationDurability` 共享化、默认测试 tag 中性化+运行时 skip、公共 console 测试 helper、删除两个旧测试文件，是否改变生产行为或留下测试盲区。
3. 输出：发现清单（按 CRITICAL/HIGH/MEDIUM/LOW 分组，带 file:line 与失效场景）+ 逐项闭合结论 + 简短总结。只读，不要改任何文件。
