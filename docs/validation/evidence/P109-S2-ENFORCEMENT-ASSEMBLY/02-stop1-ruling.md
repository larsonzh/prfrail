# P109 停点 1 裁定（原文落盘）

P109 停点 1 裁定（用户，2026-12-03）：a–e 整批采纳（含 e 两点专项
裁定）。裁定后 ②→⑩ 无人值守；停止条件六条全程生效；不 commit/push。

a 采纳：argv 注入（新增 --agent-run-args（可重复，含 -p <prompt>）
填 RunArgs；可选 --agent-env-allow 填 EnvAllow）+ 单一 argv 构造器 +
enforcement 矩阵「事实声明 ↔ argv 执法」装配期校验（agentRunner-
ValidateEnforcementArgv，先于 requireProbePermit）+ KL-1 如实登记
（不选「代写 ⇒ uncertain」）+ KL-4 进程级并发测试 + run 侧
FrozenSpawn 全量对账。不并入：KL-1③、argv 摘要落盘、pid 文件名
变更、真实候选调用、S-G8 执行（全部留验证片）。

b 采纳：零契约改动（CONTRACTS / schemas / fixtures 零触碰）；报告
须附 §3.2 逐项豁免论证与 §3.3 触契约条件清单（防后续片误读为
已授权扩契约）。**新增硬义务**：CONTRACTS.md:230 的 run 侧 argv
记录义务登记为遗留项，并明写「承接触发 = 验证片起跑前必须处理
（协议先行或并入验证片）」——写入台账 P109 完成记录与报告遗留节。

c 采纳：规模 M；⑦ = GPT-5.3-Codex (copilot) 常规 1+2。

d 采纳：探针 0（装配与测试全用 stub / 模拟）。

e 采纳，含两点专项：
- ① GLM 口径 = 按起跑消息「可选不设下限」（§1.2 依据），F-7 已
  登记；§13.1.7 字面「≥2」与 P106 起「可选不设下限」裁定的持续
  冲突为已登记已知事实（P105/P106 起），不阻断本片；报告与完成
  记录如实标注，留待后续治理片修订 §13.1.7。
- ② **授权主控本片 ②→⑩ 切换为 DeepSeek V4 Pro (deepseek)（High
  档）**。依据 = §13.1.8 第 1 类触发（底层并发 / 进程 / 句柄
  语义）+ 用户同轮授权；升级非降级 ⇒ 无需 OB-37 登记；各环载体
  与额度不变（②③⑧ Flash、⑥ MAI ≤3、⑦ Codex 常规 1+2、⑤ 1+1）；
  派单表如实记录主控模型切换。

②→⑩ 执行纪律：
- ② 实现 = prfrail-implementer + Flash 派单（**主控不得承接**，
  P107 教训）；实现范围 = ① 方案书 §5 必做清单（4–6 文件 +
  双语报告对 + 证据包）；gofmt / go build / go vet / go test ./...
  全绿；
- ③ 锚点实测：逐项机械复核 ① 方案书 §8 锚点表（含已更正值）；
  不符按 P106 先例以校准值改写并登记，不改结论方向；
- ⑨ 额外断言：diff 路径集 docs/CONTRACTS*、schemas/、testdata/
  contracts/ 零出现；三作用域全绿 + SELFTEST 820/820（不变）+
  双语六形状 + numstat 对称；G4b 新字预检；
- 试点纪律全程生效：任何流程偏离都会污染试点测量（P107 裁定
  先例）；⑩ 报授权（2 commit + 2 push 显式声明，仅 origin）；
  收尾报告含 §12.1 缺陷自捕获率 + DR-FIX 复评合并判定建议
  （§12.2 双轨③，仅建议）；
- Ubuntu VM 按需（10.0.0.199）；代理不开；不预设临时授权；全档
  不得加轮。
