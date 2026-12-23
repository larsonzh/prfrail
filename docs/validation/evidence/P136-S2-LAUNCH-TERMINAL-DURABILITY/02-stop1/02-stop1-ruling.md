# P136 停点 1 用户裁定转录（2026-12-22 作出；主控照录）

> 性质：用户真实裁定（停点 1 真实停点已过）。本转录按裁定原文逐项照录，不改写裁定实体。
> 依据：停点 1 五项候选 `02-stop1/02-stop1-candidates.md` + ① 方案书 `01-plan/01-proposal-r1.md`。

## 裁定（逐项）

### a 方案书与机制裁决

**裁定 = D（honest unresolved）。**

- **否决 A 的依据**：CONTRACTS「Windows 升级路径」前置 (i)（协议先行修订 + 独立评审）为硬前置；C6 接缝范围句仅 R/C 槽且显式禁止其它记录迁入槽容器；附件 C 仅 C6 槽表（前置 (ii) 字面不满足）；B3b 已冻结 C1（`os.Link` + Windows 父目录步 no-op）「永不 proven」。A 在本片内落地 = 代码 / 证据先行、协议后补，越出本片边界。
- **目标重述**：
  - **① 保留**——按 A7 五条件生产 L/T 两矩阵（方案 ii = 50 轮：每类首记录 receipt/intent × 5 阶段 × 5 轮；identity/closure 显式 UNCOVERED），`verdict = unresolved`；定案口径 = 「plain link 路径在契约语义下不构成持久化机制（契约只承认槽 flush / fsync 类机制），机制证据缺失 ⇒ unresolved；record-linked 可见性只作观察事实注释、不作等级」。
  - **② 撤销增填**——解析器零改动（`publicationDurabilityProductionEvidence` 不增 L/T 条目）；B7 钉住测试维持或仅补 L/T 恒 unproven 负断言，反外推守恒。
  - **③ 重述**——机械验证 = c6slot 构建 `PublicationDurabilityFor(windows,"",Launch)==unproven` 且 `Terminal==unproven` + 默认构建同口径 + 无跨类跨平台外推。
  - **④ 撤销**——P135 提升腿维持阻断（RecordLaunchReceipt 不放行）、本片不代执行、不写 PASS、不宣称解锁。
- **后续登记（不启动）**：协议修订候选片入台账队列（编号顺延建议 P137，标识建议 `S2-LT-DURABILITY-CONTRACT-AMENDMENT`：L/T 发布耐久协议先行修订 + 独立评审 + C6 接缝范围句「停下升级用户裁决」落地；修订闭环后再另立接线片）。
- **ADR-063** 按本裁定登记（机制 D + 目标重述 + 修订片候选）。

### b 双语等价与守恒计划

**采纳**（G6-4 / G4b 规避；报告对 / 台账对 / DEV_PLAN 镜像）。

### c 波及面与文档同步清单

**采纳**（零 CONTRACTS / 准则 v1.99 / schemas / fixtures 157 / `tools/gates/**` 判据本体 / 门表 s1-exit；冻结件零触）。

### d 环境确认

**确认**（Windows 本机、kill 矩阵本机、提升腿由用户执行、探针 0、不开 VM / 代理）。

### e 轮次确认

**⑦ = Sol Max 深度档 1+2 + Neon 交叉可选**（D 形态无生产解析器深水轮 ⇒ M 档查表 §7.5；本项为停点 1 e 重裁、覆盖起跑消息锁定 1+4，属停点裁定非额度例外）；其余照起跑消息锁定：盲审 Codex 常规档必抽 1（停机触发词）、⑥ MAI ≤3、①⑤ V4 Pro 1+1（单案不双打）、②③⑧ Flash、GLM ×3、探针 0、预设零额度例外、主控 Flash Max 全程一档、② 临时升级条款维持。

## 裁定后果（主控照录的执行口径）

- 停点 1 通过 ⇒ 进入 ② 按本裁定执行；②→⑩ 无人值守；⑩ 暂存报授权（N commit + N push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；⑨ 门禁与起跑消息一致（SELFTEST 849 起、三作用域 TOTAL_FAIL=0、gofmt/build/vet/linux vet/go test ./...、npm contracts 157、双语六形状、numstat 对称、G4b unknown=[]）。
