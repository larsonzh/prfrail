# ⑤ 预审 r1 原文（transcribed verbatim, 2026-12-02）

载体：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；输入包：`tmp/P107-OB59-A-REPORT-INJECTION/inputs/05-context.md` + `05-impl.diff`（首次快照）。

核验完成。已读齐五份必读输入 + 方案书 + 门禁读数，并对照工作区磁盘上的 `agent_runner_run.go` / `agent_runner_evidence.go` / `agent_runner_replay_root.go` / `agent_runner_pinned_cli.go` / `agent_runner_process_registry.go` 逐条复核。

PRE-REVIEW: PASS WITH FIXES

**关键问题逐项回答**
1. 「写入失败或报告缺失仍可 completed」——**不存在**。`agentRunnerTerminalStatus` 中 completed 要求 `treeStatus=="stopped"`，而 `treeStatus=="stopped"` 要求 `agentRunnerVerifyTreeGone` 返回 true，其实现（`agentRunnerVerifyTreeGoneWith`）在报告 `!present` 时直接 `return false, nil`；同时 `collectAgentRunnerPidReports` 在子报告缺失时不置 `PidReportsComplete`。双重 fail-closed，缺失报告只能走到 `uncertain`（无冻结事实、带 gap 摘要证据），A-neg1 已红绿钉死。
2. 写失败不返回 error **满足 A6 口径**。A6 原句允许「写入失败 ⇒ 报告可缺失且必须按证据缺口 fail-closed（uncertain）」，并未要求中止 Run；本实现吞错后由既有采集与树验证降级为 `uncertain` 且携带 `agent-runner-pid-reports-gap` 错误证据，行为与 A6 逐字一致。
3. O_EXCL **不截断**候选已写列表：`O_WRONLY|O_CREATE|O_EXCL` 原子独占创建，`os.ErrExist` 即视为成功返回；候选的自写（含 spawn 模式的覆盖写）发生在退出之前、采集读取在退出之后，两种交错（Run 先建→候选后覆盖；候选先写→Run 得 ErrExist）都不丢列表。A-neg2 以 `"4242\n"` 内容钉死非截断。
4. 契约覆盖核查「不须动 CONTRACTS」**成立**。逐句对照 A6：文件名（同一常量 `stub-child.pid`）、恒定写（每次启动后一次尝试）、0 字节语义、失败即缺失、三态不互推、六枚事实口径均未变；A6 写入口径句以「执行到写入点时」行文、未固定写入方，写入方换手落在该措辞内，文件名重评义务已在本片执行（结论＝维持现名）。
5. A-pos/A-neg1/A-neg2 **均真可证伪**：red-a-pos 显示现码缺文件报错（真红）；A-pos 若实现未写报告/写了非 0 字节即失败；A-neg1 若把写失败改成 `return err` 即失败；A-neg2 若把 O_EXCL 换成 O_TRUNC，`"4242\n"` 断言即失败。均非同义反复。

**发现清单**
- Low | internal/adapters/agent_runner_run.go:97-100 | `RunEvidenceDir` 从退役之后（旧位置）上移到 Start 之后、Wait 之前：该调用报错时直接 `return`，未经 `releaseLaunch`/`StopAgentRunnerProcess` 退役 launch；内存注册表 `live()` 无过期机制，本进程后续 launch 将永久 `ErrAgentRunnerLaunchConflict`（违反该文件自身「两条停机路径均不得遗留 live/claimed 状态」的不变量） | 最小修复：在该错误路径返回前先退役 launch（`StopAgentRunnerProcess` 或 `releaseLaunch`），或把 evidenceDir 获取并入容错路径降级为 `uncertain` 而非提前返回
- Info | internal/adapters/agent_runner_run.go:107-111 | 写失败被静默吞掉且错误仅包装为 `ErrInvalidAgentRunnerRun`（分类误导）、无日志；吞错本身合规（A6 允许缺失 + 下游 fail-closed），注释已说明理由 | 无必需修复；仅提示后续勿把 `_ =` 改为直接 `return`，如需返回应换用准确哨兵
- Info | tmp/P107-OB59-A-REPORT-INJECTION/inputs/05-context.md 主张 3 | 「不存在『写失败仍 completed』的路径」字面过强：候选 CLI 自写报告成功而 Run 侧写失败时报告不缺失，completed 合法可达（A6 只约束「缺失 ⇒ uncertain」，不约束写失败本身） | 修正主张措辞为「不存在『报告缺失仍 completed』的路径」
- Info | docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/01-arch/design-r1.md §2.3 | Run 侧先写空文件可能把「候选派生子进程但未覆盖报告」从缺失（fail-closed uncertain）变为空报告假事实「无子进程」；系预裁定 b 已接受的已知限制，非本片新增缺陷 | 本片无动作；S2 接入真实 CLI 时须重新评估文件名与写入方

**无法验证的部分**
- 无法运行 `git status`/全仓 diff：`05-impl.diff` 仅覆盖 `internal/adapters`，无法自证其它路径（`tools/b4-e2e`、docs、门禁配置等）零改动；仅确认该 diff 与工作区磁盘上 `agent_runner_run.go` 及两个测试文件的当前内容一致。
- 未亲自执行 `go build/vet/test`、`gofmt` 与门禁脚本：全绿结论基于提供的读数（gate-tree-2.txt 无 FAIL、selftest-1.txt `PASS 820/820`、red/green 三份与 vm-linux-leg 文本）。
- O_EXCL 与候选 CLI 写入的竞态交错仅静态推演，未在真实多进程环境下复现；平台级行为（Windows CreateFile/CREATE_NEW 原子性）依赖 Go 工具链保证。
- 红绿读数与当前实现 diff 的时序绑定无法核验：`SHA256SUMS.txt` 不含 `tmp/inputs/` 下的 diff 文件哈希。
