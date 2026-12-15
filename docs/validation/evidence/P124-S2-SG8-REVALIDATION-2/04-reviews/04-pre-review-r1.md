所有核对完成。以下为 ⑤ 预审最终报告。

---

**PRE-REVIEW: PASS WITH FIXES**

**发现清单**

- `INFO | tmp/.../03-run/seven-items.md（及 03-tester-report.md、03-ce/ce*，均无行号命中） | 停点 1 裁定明文要求报告结论形态含「推翻条件核查 + 协议先行子片立项建议」，执行证据件中未见专门章节（仅 plan §2/§7 有提及，未固化） | 最小修复：报告（⑧a/⑧c 产物）增设「推翻条件核查」小节（四推翻条件逐项核查）+「协议先行子片立项建议」小节（R-2/R-3 输入，锚 CONTRACTS.md:231）。本条为待报告落实项，执行证据本身不判缺陷。`

**一致项（逐项核实）**

1. **执行未偏离裁定**：a1+a4 零生产实现成立——tracked 仅 `docs/t027/REMAINING_SLICES{,_EN}.md`（G3(a) changed=2、各 +17/-0，台账 P124 段行数吻合）；④ 本地验证 gofmt 空、build/vet/test 15 包 ok、GOOS=linux vet/build exit 0、npm contracts 4/0；② 未派有据。b 七项全量：③–⑦ 四列结构归因 fail-closed、不写 PASS。c 探针 1/20 剩 19、无重试。d 提升腿 `05-elevated` 命令包齐备、非提升 exit 2 REFUSED 实测、`elevated-summary.json` 未产生、未冒充。e 无升档/加轮痕迹。
2. **结构归因锚点全部实测命中**：`cli.go:721`（`AgentRunnerCLIOptions` 无 Identity）、`agent_runner_policy.go:768/:775/:986/:987`（current wrapper）、`runtime_agent.go:380`（Step 6b freeze）先于 `:499`（chain.New）、`agent_runner_replay_store.go:382`（RecordRequest）`:386-387`（耐久门）、`_windows.go:5-8`（unproven）、`process_linux.go:63-69`（非 current 拒绝）、`CONTRACTS.md:231`（协议先行）。无一处漂移。
3. **探针①/② 读数与原始捕获一致**：stdout EXIT=0/ok/available/requestsUsed=1/DURATION=19985、profileConfigHash `a718e384…379a67c`；`availability.json` 字段与 stdout 互洽；② 五键 PRESENT=False、ProofRail MATCHES=0，如实 R-1。
4. **四反例证据充分**：① ce1 raw 2/2 PASS（0 rights ACCEPT；grant 一个 mutation right 即 REFUSED），提升面 pending 如实；② guard-leg raw 14 PASS+1 elevation-only SKIP 逐名核对一致，console P123 raw 3 PASS，never-falls-back PASS；③ ce3 三份 raw 实核：同实例两次摘要 `4185ae84…55694` 逐字节恒等、异路径 `57e835cc…49db` 不同、name/handle 两形态 REFUSED 且拒因恒同（5+5 rights）；根因锚 `:654`（Digest）/`:807`/`:836`（FileIDAt）/`:848-849`（观测行含 path）全部命中 ⇒ 跨实例逐字节恒等结构性不可行标注成立，P112 冻结值仅历史记录；④ ce4 全 Windows 本机面、无跨主机等价声称。
5. **零契约/准则/门表/schema**：changed=2 与声明范围相符，无越权、无未披露 tracked 改动；tmp 探针/二进制均在 `tmp/`（gitignore）。
6. **结论形态适配**：不宣称 S-G8 解锁；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false；剩余缺口三项（生产选择面 / Step 6b 身份感知观测接入 / Windows RecordRequest 耐久升级）在 seven-items 与 tester-report 中明确列出。
7. **提升腿 pending 判级**：按裁定 d 如实记录（README §4 / ce1 §2 / tester-report §6 均「待用户执行回传、不得写成 PASS」），**不阻碍报告结论成立**——前提是报告如实标注反例① 提升面 pending、非提升面成立，且不得以 P121/P123 历史 PASS 冒充本片实测（现有证据件均做到）。

**结论依据**

执行证据与停点 1 裁定 a1+a4/b/c/d/e 全数一致，七项口径未执行冒充通过为零，代码/契约原句行号经磁盘实读无一漂移，四反例原始捕获与主张互洽，tracked 边界未越权。唯一缺口是裁定明文要求的「推翻条件核查 + 协议先行子片立项建议」两节在现有执行证据件中尚未固化——按审查重点 5 指为待报告落实项，判 `PASS WITH FIXES`，要求报告（⑧a/⑧c）落盘前补齐该两节，否则不得宣告本片收束。

（本预审全程只读：未创建/修改/删除任何文件，未执行命令，未做 git 写操作。）