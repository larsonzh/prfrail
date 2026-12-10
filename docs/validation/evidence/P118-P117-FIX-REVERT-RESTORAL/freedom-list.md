# P118 执行自由度清单（§1.7.3）

切片：`P117-FIX-REVERT-RESTORAL`（P118）。基线：R = 0、D = 0（步骤 0 登记）。

本清单首版于步骤 0 建立，在 **⑥ 之后、⑦ 之前**定稿并随 ⑦ 输入包交付（OB-48 时序说明）。

## 一、已声明的自由度（起跑消息授权范围内）

| # | 自由度 | 依据 | 约束 |
|---|---|---|---|
| F-1 | 停点 1 五项候选（a/b/c/d/e）的推荐倾向与风险标注 | 起跑「〇 切片标识与停点 1」 | 只报候选与推荐；**裁定权在用户**，不得自行落地 |
| F-2 | revert 修复的实现形态（在 `Invoke-P116RestoreDacl` 内加固 / 在 revert 主循环内加二遍刷新 / 两者组合） | 「六 执行要点」只修 revert 恢复逻辑 | 不得改 apply、ACL 矩阵、主体闸、供给语义；不得新增测试腿 |
| F-3 | 诊断重放脚本的形态（tmp 内一次性脚本，dump 各阶段全对象 SDDL） | P117 `diag-acl-dump.ps1` 先例 + 起跑 a「必须给出 diag 级证据」 | 只 dump 与清理；不改产品代码；树落在 `C:\pfrail-p118-*`，结束即删 |
| F-4 | 第四次提升 runner 的参数与输出名 | 「〇 b」+ P117 runner 形态 | TokenElevation 门 + `cmd /c` 字节落盘 + PASS 锚定 + SKIP 非零化；输出落本片 tmp |
| F-5 | 报告对与证据包内部命名与分批落盘 | §13.1.16 + P117 先例 | `docs/validation/p117-fix-revert-restoral{,_EN}.md` + `docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/`，齐备 MANIFEST / SHA256SUMS |
| F-6 | P117 终局记录与 P118 段的措辞（只记事实） | 「七 文档同步」 | 不改 P117 已完成面；不撤销 ⛔ 终止 / 🔁 收束记录 |

## 二、裁定后的实际行使

| # | 实际行使 | 依据 | 是否越出授权 |
|---|---|---|---|
| — | 待停点 1 裁定后登记 | — | — |

## 三、边界声明

- 零契约、零 schema、零门表、零准则改动；只改 `tools/agent-probe/s2-acl/revert-policy-acl.ps1`（必要时 `p116-acl-lib.ps1` 的恢复 helper）。
- 不重开 P116/P117 已闭面；不改 `apply-policy-acl.ps1`；不改 `internal/`。
- 不 commit / push、不做 gitee、探针 0、全档不得加轮；任何加读请求一律停下。
