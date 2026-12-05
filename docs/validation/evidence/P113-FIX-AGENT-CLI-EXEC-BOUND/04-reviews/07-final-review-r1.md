# P113 FIX-AGENT-CLI-EXEC-BOUND · ⑦ 终审 r1（04-reviews · 归档 · 2026-12-05）

> 载体 = `independent-reviewer` + `GPT-6.2 Sol (copilot)`（深度档 Max，起跑同轮授权）。额度 = 高风险行 1 终审 + 3 复审。本轮 = 终审轮。结论 = FINDINGS（3 Medium + 3 Low + 1 Info）。

**发现**
- **Medium M1｜守卫负例未锁住打开阶段的拒绝。** 守卫测试只匹配 `byte bound`。若仅将守卫的 `NewBoundFile` 调用改为允许截断，`Hash` 的超限分支仍会返回同样包含 `byte bound` 的错误，外层仍是 `ErrExecutableBinding`，且句柄会被关闭。因此当前断言、小文件对照和 Windows rename 都可继续绿。最小修复：匹配打开阶段特有的 `is <size> bytes at the <bound> byte bound`，同时断言返回句柄为 `nil`；只变异守卫入参 `false → true`，该负例必须红。
- **Medium M2｜适配器准入测试绕过了 P112 的实际阻断入口。** 准入子例直接调用 `evidence.OpenBoundFile`。若只把生产 `CopilotCLIExecutableHash` 的入参退回 64 MiB，两枚常量哨兵、新适配器用例和 console 的超限负例仍可通过，但 pinned CLI 会再次被拒。最小修复：让准入子例走 `CopilotCLIExecutableHash`，保留底层超限负例，并抽查这一单调用点变异。
- **Medium M3｜最终快照与审查链尚无法对账。** §7.3 要求派单前物化 diff 和读数。当前证据包未见最终 diff，审查目录仅见⑤；③ 的 `4/4 PASS` 早于新增哨兵与等号边界，不能证明⑥整改后版本已通过。这不等于⑥未执行。主控须归档⑥两轮原文，并补同一快照的八文件 diff（含新测试）、聚焦测试及格式/编码读数、完整变更清单和 P112 基线对照；在此之前不能认证八文件外零代码改动、保护路径零触碰或⑥闭环。首轮输入列入了中间回执，本回执仅将它们用于核对审查链；Neon 交叉复核应使用隔离后的输入。
- **Low L1｜Linux 分支未验证拒绝路径释放。** 该分支对另一个 32 字节文件的句柄调用两次 `Close`。即使超限拒绝漏关原句柄，这项检查也会绿。保留 Windows rename；删去无关对照并明确 Linux 释放仅作静态核对，或直接观测被拒的原句柄。
- **Low L2｜变异与耗时注释需要校正。** 适配器注释和守卫注释仍称调低常量会使准入例红；实际上尺寸随常量移动，抓回退的是两枚字面量哨兵。新增等号边界后，两包准入例分别流式哈希约 512 MiB、1 GiB；`Truncate` 不保证 Windows 上为稀疏文件。建议更正注释，并按最终快照记录双平台耗时。
- **Low L3｜契约结论成立，论证措辞过宽。** 方案 §4.3 的「唯一变化 = 错误文本中的字节数」只适用于**新旧均因超限而拒绝、且透传诊断**的对象。旧新上限之间的对象现在可继续校验，CLI 的拒绝结果也可能改变。CONTRACTS 冻结的是安装来源、身份和摘要证明；本片不改变记录、摘要输入或拒绝分类闭集。维持 §1.4 不触发，在⑧报告中改为「不改变协议约束，但改变部分输入的可观察准入结果」。
- **Info I1｜回执措辞勘误。** ③ 的「`requireSameExecutableFile` 零 diff」应表述为「判定逻辑零变化，绑定调用实参随常量改名」。保留③原件，在报告中附勘误。

**防漂移判定：不触发盲审重议**
探针保留原句 `if actualFileID != approvedFileID {` 和 `if actualHash != approvedHash {`，并继续向守卫传递 `ExecutableFileID: approvedFileID`。守卫仍执行 `if actual != spec.ExecutableDigest {` 和 `if actualID != spec.ExecutableFileID {`。所阅路径仍使用 Windows Job 停机与 Linux 进程组停机。变化的是对象可进入证明流程的大小，不是证明规则；全树差异仍待 M3 补证。

**核验记录**
两常量均为 `int64(256 << 20)`；搜索未见旧小写标识符残留，console 断言引用导出常量 `+1`。144,796,448 B 已落入新的大小准入区间，但不等于真实候选已通过其他校验。打开时仍以 `!allowTruncation && info.Size() > bound` 拒绝并关闭句柄；哈希时仍有界流读并在超过上限时拒绝出摘要。
② 回执记录 Windows build/vet 退出 0、全量测试 15 包通过；⑤ 回执的旧版准入用例耗时为 0.35 s／0.71 s。上述均非最终快照读数；本轮只读，未执行命令或改文件。整改后用第 1 次复审核闭合；第 2 次仅收修复 diff、前轮发现和机械读数，第 3 次只核上一轮 Medium+。

FINAL REVIEW: FINDINGS
