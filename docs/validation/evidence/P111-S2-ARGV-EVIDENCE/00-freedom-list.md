# P111 `S2-ARGV-EVIDENCE` 执行自由度清单（步骤 0 初稿；① 定稿、⑧b 收口）

> 依据 `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.7（执行自由度与升级边界）。初判一律 `in-bounds`，越界项必须停下升级。

| 编号 | 自由度内容 | 边界判定 | 依据 |
|---|---|---|---|
| F-1 | argv 摘要的域字符串命名（候选 `proofrail:agent-runner-launch-argv:1\n`） | `in-bounds` | 与探针侧 `proofrail:copilot-cli-availability-probe:1\n` 同构；域名选择属本片裁定 b 的范围 |
| F-2 | 摘要字段的放置位置（launch-intent、identity 或双侧） | `in-bounds`（须停点 1 a 裁定） | `CONTRACTS.md:251` 字段闭集由本片协议先行修订后生效 |
| F-3 | 脱敏形态（全 argv 摘要 + 长度，或逐 token 分类） | `in-bounds`（须停点 1 a 裁定） | `:230` 只要求「脱敏形式」，不指定形态 |
| F-4 | 有效 argv 的取值来源（`launch.Args` 为空时回落 `config.RunArgs`） | `in-bounds`（须停点 1 a 裁定） | 记录必须对应实际 spawn argv，否则是假记录 |
| F-5 | 承载摘要的 Go 类型（复用既有 record 结构或新增窄结构） | `in-bounds` | 纯内部实现，不改 wire |
| F-6 | 聚焦测试矩阵广度（正例 / 反例 / 变异检验） | `in-bounds` | §5.3 既有要求 |
| F-7 | 文档措辞与行号引用方式 | `in-bounds` | 既有惯例 |
| F-8 | `schemas/**` 与 `testdata/contracts/**` 的同步范围 | `in-bounds`（须停点 1 c 裁定） | 两个 launch 记录均为 store-local、不进 wire，可能零改动 |

## 明确越界（不得自行执行）

- 改动 `CONTRACTS.md` 与 `:230` 义务无关的语义。
- 把 launch-intent / identity 记录迁入 wire 或并入 R/C 的 recordHash。
- 真实候选端到端、S-G8 验证本体、S2 前重评。
- 新增 commit / push / gitee 操作。
- 超出既定模型与轮次额度（全档不得加轮）。
