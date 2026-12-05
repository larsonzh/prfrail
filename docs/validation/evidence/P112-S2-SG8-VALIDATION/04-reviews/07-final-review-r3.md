# ⑦ 终审主读 r3 回执（逐字归档 · GPT-6.2 Sol (copilot) Max · 2026-12-05 · 收窄读）

**P112-RESUME ⑦ r3：FINDINGS。M-2、M-3 已闭合；M-5、M-7 未闭合。**

- **M-5 — NOT-CLOSED**。安装目录勘误中的 `| Size / Version / MTime` 是占位写法，verifier 的完整 `Start-Process` 调用也未逐字记录。BYOK 勘误给出了 `cmdkey` 过滤命令，但 `foreach k in …:` 仍是伪代码。两件均保留摘要式 `COMMAND:`，包内未找到 §13.1.20 要求的 `anomalies.md` 勘误及派生 `index.json` 中的忠实命令与 `commandErrata` 指针。
- **M-7 — NOT-CLOSED**。冻结复核件存在，摘要清单确有 27 条。复核件记载了 `BAD=0`、冻结件 `0 M` 和 Neon `27/27`，但未找到可对照的复算输出、Git 状态输出或 Neon 原回执。复核件记录的正则只消费一个空格，清单用两个空格分隔，与终端上下文中的 `\s+` 不同。请主控补存实际命令及对应输出；目前是**读数未获独立核验**，不是发现冻结件被改动。
- **M-2 — CLOSED**。permit 说明和停报 §1 与代码一致：认领先于 Step 6b 冻结，已认领的 permit 即使拒绝也会耗用。拒绝返回行只用 `%w` 包装 `ErrInvalidConfig`，底层证明错误以 `%v` 进入文本。
- **M-3 — CLOSED**。账本 §6 将 NTFS 创建时间限定为文件级旁证，明确写明 C1-r2 行是否在执行前写入「无法事后独立核验」，不再声称行级可证。

本轮仅做只读复核，未执行命令，未修改文件。
