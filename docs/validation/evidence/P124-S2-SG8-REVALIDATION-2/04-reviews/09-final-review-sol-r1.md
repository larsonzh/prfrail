FINAL REVIEW: FINDINGS

High | [report-draft-zh.md:35](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L35) | 「按 P123 口径成立」不符合 P114 的「观测切换为受管身份」。P123 只接通装配半面，生产仍走 current 观测。 | §1、§3 改为「装配半面已证，P1 整体不成立」；总判定仍为 false。

Medium | [run-elevated.ps1:125](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L125) | `$residualCreds = @()` 把枚举异常写成零残留；`cmdkey` 未检查退出码，目录枚举也静默忽略错误。 | 检查失败必须令 `ok=false`，保留失败读数；修正后再交用户执行。

Medium | [p116_acl_rehearsal_windows_test.go:207](internal/adapters/p116_acl_rehearsal_windows_test.go#L207) | `rehearsalDir := filepath.Join(repoRoot, "tmp", "P116-S2-ACL-PROVISION", "rehearsal-guard")` 指向他片目录，排练会重建其 `tree`、`state`。 | 提升前隔离到 P124；若需改既有测试，按停点裁定先派②，否则保留待执行并报裁定。

Medium | [report-draft-zh.md:94](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L94) | 「tracked 仅」缺少 §11.3 所需的范围实证；`+17/-0` 只能证明数量。 | 固化双语台账改前后文本、统一 diff 和归一化前后版本的 SHA256，列入证据清单。

Medium | [report-draft-zh.md:93](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L93) | 「Go 1.27.0 本机 / go.mod 1.22 工具链语义，CI 对齐」与 CI 的 `GO_VERSION: "1.22.12"` 不符。 | 区分模块声明与实际工具链，按停点裁定用 1.22.12 补验，或登记用户批准的偏离。

Medium | [report-draft-zh.md:6](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L6) | 「盲审与⑦主读 `GPT-6.2 Sol (copilot)`」混写了两环；台账指定盲审为 `GPT-5.3-Codex (copilot)` 常规档。 | 按授权分列；实派模型以 transcript 为准。

Medium | [02-host-auth-credential-recheck.txt:12](tmp/P124-S2-SG8-REVALIDATION-2/03-precheck/02-host-auth-credential-recheck.txt#L12) | `User:` 与相邻 `Target:` 含未消毒用户名，违反 §7.3。 | 审查与归档副本只保留目标存在性或计数，不转录账户标识。

Medium | [report-draft-zh.md:79](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L79) | 「审查链记录（待审查完成后回填）」之外，缺 §11.3 的流水线、异常、输入隔离、自查、可证伪性、清洁和先例核对。 | 按阶段补章及五列派单表；区分当前读数与⑨成稿验证。

Low | [report-draft-zh.md:68](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L68) | 「grant 一个 right 即 REFUSED」实际是单条 `W` 授权，不是逐权实测；该旁证也不覆盖待执行的 dedicated ACL 供给。 | 限定实测范围；④写明 Step 6b 未执行，不记成运行失败。

**阻断结论：High／Medium 项阻断终审通过。** 据主控落盘捕获，①耗 1/20，②及③–⑦未冒充通过；提升腿仍待执行。同实例摘要与拒因一致，不证明跨实例等值。SELFTEST 849/849、本地测试 15 包 `ok`；tree 仅覆盖两侧台账，index 因未暂存为 `TOTAL_FAIL=1`，均不是成稿门禁。未见生产、契约或门表越界迹象，零触仍待范围证据闭合。S-G8 不解锁，三项缺口交 S2 前重评。本轮未执行命令、未写文件。