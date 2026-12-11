# 06-independent-scan-r1（⑥ 独立扫描第 1 读 · 逐字归档）

> 性质：⑥ 独立扫描回执原文（§13.1.13）。本件为归档件，不改写。

## Section A 范围

`INDEPENDENT SCAN: PASS`

盲隔离扫描实现面、七项口径、四反例、提升证据、账目及判定台账。

## Section B 发现

`(no findings)`

未发现能推翻本片证据包的材料性缺口；CE3 摘要漂移已如实保留，未冒充通过。

## Section C 证据与推理

- [实现文件](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go)：HEAD→现状精确为 `47875→46969` 字节、仅 `0 添加/19 删除`；SHA 与交付件一致；精确符号残留数为 `0`，保留函数、常量仍存在且被引用。
- 七项：①与 [availability.json](tmp/P121-S2-SG8-REVALIDATION/03-run/availability.json) 对齐，付费 `1`、剩余 `19`；②为 R-1；③–⑦均写结构性不可执行，未替代为 PASS。
- CE1：[提升摘要](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json) 为 `ok=true`、零 SKIP、零 residue。
- CE2：[非提升结果](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt) 为 `19 PASS/2 elevation-SKIP`；提升腿补绿；绝不回落由实现和测试共同证实。
- CE3：摘要包含路径、对象 FileID、DACL 等输入；[实现](internal/adapters/agent_runner_policy_write_guard_windows.go#L654) 与 [观测行](internal/adapters/agent_runner_policy_write_guard_windows.go#L807) 能支撑跨实例不恒等根因；同实例确定性及双形态 REFUSED 已实测。
- CE4 为纯 Windows 本机证据，无跨平台等价声称；P121 台账明确“不宣称解锁”，与判定式一致。

## Section D 可证伪性审计

上述结论可由现状残留、SHA、提升摘要、账目或台账回写逐项反驳。CE3 跨实例漂移是预期证据，若后续证明其拒因或双形态口径并非恒定，才构成判定缺陷。

## Section E 无法验证与推翻条件

未在本轮重新发起付费探针或提升进程；核验依赖原始捕获件。若精确调用残留非零、保留符号失效、提升摘要非绿、账目与可用性不一致，或台账改称解锁，即推翻 PASS。
