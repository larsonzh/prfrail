FINAL REVIEW: FINDINGS

## 一、审查范围与输入

P138 ⑦ 第 1 读，基线 `HEAD = 82c5913`。审阅了工作区与暂存区相对 `HEAD` 的 14 个跟踪路径差异，对照中英文契约、P137 F-3/F-4/F-7、P138 停点 1 裁定、前序评审及现有门禁日志。独立复核了索引、编码、`git diff --check` 和 `gofmt -l`；未重跑 Go 测试、原生矩阵或提升腿。未修改文件，未提交或推送。

## 二、逐项结论

1. **契约符合性：主接线成立，槽读取仍有两项缺口。** 发布复用 `PRSLOT1\0` + `uint64le payloadLen` 的 16B 头，载荷与普通路径同为 canonical JSON 加 LF。F-3 由构建位、本 store 激活位和 hook 共同实现；F-7 按精确路径分派，identity、closure、ownership 和预建记录仍走普通路径。稳定空槽和未提交残留读作 absent，已提交载荷走严格解码和 requestId 校验。[C6 中文契约](docs/CONTRACTS.md#L247)与[英文镜像](docs/CONTRACTS_EN.md#L241)未改。附件 C 的 L、T 必须按各自单槽、各场景复算，不能用 R/C 状态或 P136 plain-link 成绩替代；`slot-created` 通知是写者确认空槽，不单独证明预建原语执行。实际创建、两次 flush、头提交和区分力证据仍归 P139。
2. **行为守恒：成立，未解锁。** 默认构建仍走原读写路径，预建为 no-op；[耐久解析器](internal/adapters/agent_runner_replay_store.go#L103)和证据集未改，[激活函数](internal/adapters/agent_runner_replay_store_c6_enable.go#L108)仍只影响 R/C。Windows L/T 仍为 `unproven`；先读已有、再拒绝新写的门禁不变，`AgentRunner replay store publication durability unproven: launch receipt publication` 逐字未改。终局新链仍在结算前拒绝，已有完整链仅可零写重放。P135 的阻断条件仍成立，不报为本轮提升实测。
3. **并发、锁序与崩溃窗口：未通过。** 写方保持 `store.mu → 单槽锁`，不嵌套槽锁；头提交前可截断回收，提交后不重写。L/T 碰撞环仍只读收敛，但无锁读取会把正常竞争误判为 corruption；槽叶节点也未得到同句柄核验。详见 F-1、F-2。
4. **预建生命周期：除 F-2 外符合。** 每 ID 派生 R/C/L/T 四路径；`prebuild-set` 的 7 字段、版本 `"1"`、摘要和漂移判定未改。首建全部核验或创建后才发布集合；有集合而缺槽则拒绝、不补建。集合丢失时按首建核验或补齐，失去旧计划漂移检测，但不放松 R/C 绑定、孤儿和 runID 校验。M-2 的旧两槽拒绝，与现有同形集合缺 L/T 的测试等价。首次失败不激活；已激活实例复验失败仅降 R/C 耐久、保留槽读取，是 [P134 回归](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L319)明确钉住的旧行为。
5. **测试：磁盘实数为 10 个新增测试，另有 4 个 `TestC6Prebuild*` 扩展。** 字节对照、空槽、损坏、混存及重开断言有效，但顺序重放和直接原语 `fs.ErrExist` 不等于双实例实际命中碰撞环。[控制台零 spawn 断言](internal/console/runtime_agent_e2e_test.go#L626)现要求精确 L/T 槽名、16B 空头和空 `runs/`，I-1 已闭合；已有 c6slot console 包日志为 `ok`。P136 helper 按 M-1 不预建、走 plain-link；⑥ r1 记载过 50 轮 PASS，但短日志不能确认最终快照执行了哪些原生用例，⑨ 仍需保留聚焦执行明细。
6. **范围、编码与文档：范围和编码通过。** 新测试已在索引，P138 证据包仍未跟踪；契约、准则、门表、schemas、fixtures、`tools/gates/**`、P136 rig 和冻结证据零改动。10 个 Go 文件无 BOM、使用 LF；4 个双语文档及 27 个证据 Markdown/JSON 编码检查通过。台账的“进行中”正确，DEV_PLAN 的停点措辞滞后，见 F-5。现有三作用域 `TOTAL_FAIL=0` 是基线，不是最终 ⑨ 门禁。
7. **独立新增：两项 Medium，未发现新的 High。** 两项都来自共享原语，但由本片新接入 L/T；目前不造成生产 spawn 或结算放行，却已影响重开核验或待取证路径的正确性，不能仅登记为覆盖缺口。

## 三、发现清单

- **F-1｜Medium｜槽读取把正常竞争误报为损坏。** [头读取](internal/adapters/agent_runner_replay_store_c6_windows.go#L357)把第二句柄在排他字节锁期间的读失败直接包装为 corruption；L/T 初读、碰撞尾读和预建复验都会提前退出。即使没有读失败，[总长比较](internal/adapters/agent_runner_replay_store_c6_windows.go#L371)也可能把提交前 `Stat` 得到的 16B 与解锁后读到的已提交头配对。建议用同一已验证头确定有界读取长度，避免跨提交混用观察值；对临时锁冲突有界收敛，耗尽报 convergence/uncertain，稳定坏槽仍报 corruption。补双实例 L/T 回归，覆盖持锁和提交跨越两种窗口。
- **F-2｜Medium｜预建与重开未核验槽叶节点是否为普通文件。** [路径复检](internal/adapters/agent_runner_replay_root.go#L204)覆盖目录和 ownership，不覆盖 intent 叶节点；[槽打开](internal/adapters/agent_runner_replay_store_c6_windows.go#L381)会跟随末端重解析点。稳定存在的异常叶节点就能使预建核验检查到别的文件，并非已登记的目录检查后 TOCTOU 残余；该路径将来获准提交时，又会原地修改所打开的对象，而非像普通 no-replace 那样保留已有名字。建议槽打开不跟随叶节点，并在同一已打开句柄上拒绝非普通文件或重解析点；验证首建、重开均拒绝，且不启用该实例。
- **F-3｜Low｜③ F-1 定性成立。** [槽分类](internal/adapters/agent_runner_replay_store_c6_windows.go#L344)是短文件、magic、empty、bound、总长；与契约列举顺序有字面差异，但稳定坏槽均 fail-closed。登记旧边界即可，不为对齐诊断顺序改契约。
- **F-4｜Low｜部分断言弱于其声明。** [拒绝串测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L501)只比子串；[幂等测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L263)的字节相等不能排除同内容重建。建议比完整错误串，并以创建接缝或文件身份验证重开不重建。实现 diff 本身未改拒绝串。
- **F-5｜Low｜双语计划状态滞后。** [DEV_PLAN 中文](docs/DEV_PLAN.md#L243)和[英文](docs/DEV_PLAN_EN.md#L244)仍写停点 1 待裁定，与[已落盘裁定](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md#L7)不符。⑧ 同步改为已裁定；切片未闭环前保留未勾选。

## 四、结论摘要

③ F-2 已修，盲审的未入索引阻断已解除；M-2 已获授权。⑥ I-1 已闭合，I-2 是冻结边界，I-3 是既有终局重放语义，I-4 是 P134 已钉住的降级行为，均不重开。⑤ R-3、R-6 保留登记；R-7 的物理注入仍归 P139，但不能用共享结构替代 F-1 的并发正确性验证。

**暂不进入 ⑧。** 下一读收窄至 F-1/F-2 的槽读分类、叶节点核验和对应 Windows 反例，并回归 P134 降级、L/T 零写拒绝、默认构建及 c6slot console。若整改需动用共享原语并影响冻结的 R/C 行为，先由 Sol 确认授权边界；不重开契约，不重建 P136 证据，不提升 L/T 耐久等级。

FINAL REVIEW: FINDINGS
