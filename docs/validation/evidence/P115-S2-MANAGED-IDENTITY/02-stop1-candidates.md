# P115 `S2-MANAGED-IDENTITY` · 02-stop1-candidates（停点 1 候选回执材料）

## 0 四要素（STARTED 回执）

- 裁决人 = 用户；日期 = 2026-12-08；理由 = P114 路线图子片 1、S-G1/S-G8 解锁第一步、§13.1.8 第 1 类升档；依据 = 本起跑消息 + v97 快照 §四 队列 + P114 报告对。

## 1 步骤 0 锚点核对（全部通过）

| 项 | 实况 | 预期 |
|---|---|---|
| HEAD / origin | `b4a20f1` / `b4a20f1` | 相符 |
| porcelain | 0 | 相符 |
| 准则版本 | v1.95 | 相符（本片不改） |
| SELFTEST | PASS 820/820 | 相符 |
| 三作用域 | index / tree / ci `TOTAL_FAIL=0` | 相符 |
| 机械读数 | ADR 51 / OB 157 / DR 21 / 顺延 33 | 相符 |
| 快照行数 | v95 229 / v96 243 / v97 236（双语对称，BOM+LF） | 相符 |
| tmp 顶层 | .gitkeep + gates-cache（步骤 0 后新增本片目录） | 相符 |

- 台账 P115 段双语新增：`REMAINING_SLICES{,_EN}.md` 各 +22/-0，BOM 保持、无 CR。
- 批量辅助 GLM 实派 2 次（符号枚举 + 锚点核对）；锚点核对结论 = 唯一漂移 `CONTRACTS.md:231`（观测域句实况 `:233`，与四槽向量同行），以校准值 `:233` 记录。
- ① 方案书已产出（`DESIGN: FINDINGS`），逐字归档于 `01-arch-design.md`。

## 2 停点 1 五项候选回执（推荐 + 风险标注；裁定权在用户）

### a 令牌派生方案

- 推荐：A1 = `LogonUserW(LOGON32_LOGON_BATCH)` + 凭据（operator 侧 Windows Credential Manager generic credential，target 建议 `proofrail/agent-runner`，不回显不入日志）；A1 与 B1 **同片落地**（共用身份描述字段与 fail-closed 框架；B1 = `CreateRestrictedToken` deny-only + restricted SID + 去特权，无需特权）；S4U / 服务令牌给否定依据（本地账户无域 KDC / 令牌不可直接取用）；A2 AppContainer 仅保留 kind 枚举、本片 fail-closed。
- 风险（Medium，待裁定）：**R1** 凭据落点 / 命名 / 轮换责任；**R3** 本机建删测试账户的机器状态纪律。

### b guard API 与观测切换形态

- 推荐：`ProcessSpec` 新增嵌套字段 `Identity ProcessIdentitySpec{Kind IdentityKind; Account string; DenyOnlySIDs, RestrictedSIDs []string}`，闭集 `current/dedicated/appcontainer/restricted`，零值 = current（既有调用面零改动）；`StartManaged` 派生失败 wrap `ErrSpawnOwnership` 零启动、**绝不回落操作员令牌**（单测钉住）；Windows 入口换 `CreateProcessAsUserW`，Job 锚属性表与 `CREATE_SUSPENDED` 纪律不变、令牌句柄派生后即关；观测切换 = **真实令牌 impersonate 逐项探测**（LockOSThread + RevertToSelf，复用 T3 原语族，内核级忠实）优于 SID 求值（owner 隐式权建模 = P114-B 未证同源）；观测面 API 在 adapters 包内加受管身份参数 + 测试缝，生产装配本片仍以 current 调用（真实接入留子片 4），digest 域 / 四槽零变化。
- 风险（Medium，待裁定）：**R2** CreateProcessAsUserW + Job 锚 + 挂起创建为仓库首用、须平台单测实证；**R4** 观测 impersonate 依赖 `SE_IMPERSONATE`。

### c 测试夹具与机器状态纪律

- 推荐：B1 测试零机器改动常跑；A1 测试用真实本地账户（前缀 `pfrail_t_<pid>_<rand>`、随机密码、成对 apply/revert、缺席即 `t.Skip`），CI ubuntu 腿不受影响、Windows CI 腿无账户 secret 时 A1 真账户测试一律 skip、本机为唯一真实环境；必须真实账户的用例 = A1 派生成功 / 观测按受管身份判定 / A-neg 守恒反例；本机预检清单 = 账户存在性 / 密码策略 / LogonUser 许可 / CredRead 可用。
- 风险：本机账户供给方式与密码策略待裁定（R3 同源）。

### d §12.1 试点逐条判定 + ⑦ 档位确认

- 逐条：中等复杂度 ✓、行为变更 ✓、真门禁真审查 ✓、成本可控 ✓；**试点序列已由 P109 双轨① 终结（ADR-051）** ⇒ 推荐 **`[SLICE]`**（不挂试点指标）；⑦ 档位 = 起跑已定深度档 Sol Max 1+3 + Neon 交叉 1，停点 1 只确认不改、无升档需求。

### e 模型与轮次

- 确认起跑配置（①⑤ 1+1、⑥ ≤3 必做、⑦ 1+3+Neon 1 同环双腿、盲审 Codex 常规档 1、GLM ≥2、主控 Max 全程一档）；声明不得中途升档。

## 3 停止条件与后续

- 停点 1 五项候选已按上节回执，不自行决定；待用户裁定后进入 ② 实现（无人值守）。
- 本片当前进度：步骤 0 完成 + ① 完成；停在停点 1；未 commit / push；临时件 `tmp/P115-S2-MANAGED-IDENTITY/` 只增不删。
