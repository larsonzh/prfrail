# freedom-list（P121 S2-SG8-REVALIDATION）

> 本片执行自由度清单（步骤 0 落盘；⑧c 前只增不删）。清单由 ⑦ 复核其审查输入包中的同一清单；判 in-bounds 口径同 §1.7.3。

- F-1 死代码删除仅限 `identityTestSealDirectory`（:231 函数 + 其文档注释），连带检查后共用函数（`identityTestSealDirectoryForDedicatedSubject` / `identityTestRunICACLS` / `identityTestCleanupResetACL`）一律保留；删除后 `go build/vet/test ./...` 全绿。判 in-bounds。
- F-2 七项验收口径每项落「环境 + 命令形态 + 实测读数 + 判定」四列证据行；预算内不可执行项以结构性归因收口（fail-closed 引用），不以「未执行」冒充「通过」。判 in-bounds。
- F-3 四反例按 P114 停点 1 裁定 b 全量执行（守恒 / 身份回归 / S1 同身份对照 / 平台等价）；每反例 REFUSED / 摘要证据固化（hunk + SHA256，§11.3 审计证据形态段）。判 in-bounds。
- F-4 探针额度 20（用户 2026-12-11 裁定），逐次记账（消耗数 / 剩额）；用尽仍有项未跑 ⇒ 停下报用户追加，不超支。判 in-bounds。
- F-5 机器状态改动一律成对 apply/revert 且经停点 1 裁定；提升腿由用户执行（P115 / P116–P118 先例）。判 in-bounds。
- F-6 不开 Ubuntu VM、不开网络代理；C 对照由 CI ubuntu 腿 + 平台等价反例文书核对覆盖；真实候选 API 直连不可达 ⇒ 停点 1 报用户裁定。判 in-bounds。
- F-7 不宣称 S-G8 解锁、不自判重评（退出 = 证据包交子片 5 重评建议）；零门表、零准则（v1.96 不动）、零 S-G 断言改写、零 CONTRACTS 改动。判 in-bounds。
- F-8 不 commit / push，仅 origin，绝不 gitee；停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填）。判 in-bounds。
- F-9 审查整改轮次内的最小面保持：不扩实现面（装配身份接线等新实现不在本片范围；执行中若发现「真实 dispatch 面不可达」，如实归因并在报告登记，不回落到扩范围自改）。判 in-bounds。

## 主控亲修登记（补充纪律 2026-12-11 · 三分类口径本片生效）

> 口径：编排件（门禁读数 / diff / 日志 / probe-ledger / 台账 / 主控自身根因件）⇒ 主控亲修；子代理产出件 ⇒ Medium+ 派产出该件的角色修复，Low/Info 或纯机械纠错（行号 / 指针 / 算术 / 编码 / 与用户裁定原文对齐的措辞）主控可亲修并逐条登记本表；硬边界清单（生产代码 / 测试代码 / CONTRACTS / schema / fixtures / 报告正文）⇒ 任何等级一律派对应子代理。脚本手段判定：只读查询 / 机械变换（编码 / 行尾 / 格式化 / 哈希 / 锚点提取 / 台账模板回写）⇒ 工具、放 tmp/ 用完清除；产出承载语义内容 ⇒ 派对应角色创作；需入库脚本 ⇒ 走 ② + 审查链。

| 件 | 产出角色 | 修复性质 | 触发发现 | 等级 | 登记 |
|---|---|---|---|---|---|
| `03-run/seven-items.md` ③ 行 | ③ | 机械纠错（根因指针改 ce3-03 + FileID 行号 + 显式措辞） | ⑤ r1 F1 | Medium | 主控亲修，不追记 D（用户 2026-12-11 裁定） |
| `02-impl/deadcode-removal.md` §1 | ② | 算术纠错（函数体行数 13→14） | ⑤ r1 F2 | Low | 主控亲修 |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | 主控（创作件） | 行号纠错（FileIDAt :807/:836、观测行渲染 :848 起） | ⑤ r1 F3 | Low | 主控亲修（创作主体 = 主控，报告审查链段登记） |
| `03-run/03-tester-report.md` | ③ | 追加主控覆盖注记（原文逐字不动） | ⑦ r1 L1 | Low | 主控亲修 |
| `03-ce/ce4/ce4-platform-check.md` | ③ | 结论句状态同步（提升腿全绿） | ⑦ r1 L2 | Low | 主控亲修 |

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P121 段执行要点行补句（GLM batch3 观测级镜像偏差）= 主控编排件自改，不属上表。
