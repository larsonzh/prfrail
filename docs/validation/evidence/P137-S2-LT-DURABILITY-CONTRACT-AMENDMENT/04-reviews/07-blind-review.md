结论：发现 2 项需改动问题（1 Medium，1 Low）；其余核查项通过，可判定 P137 当前版本总体“可审可追溯，但建议先补齐一致性与授权闭环”后再进入后续升级片。

1. 严重度：Medium  
定位：[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)  
逐字引用：  
“C6 指每 requestId 的 R/C 记录文件作为槽文件在首次派发前预建”  
“预建全集 = 该 requestId 全集的 R/C 槽与 L/T 槽”  
核查结论：同一规范段内先把 C6 定义为 R/C，再在后句扩展到 L/T，语义可推导但定义层不闭环，存在实现/审查时的解释歧义。  
修法建议：在 C6 定义句直接改为“R/C 与 L/T（launch-intent、terminal-intent）记录文件…”，或紧跟定义句补一条“本修订将 C6 覆盖扩展至 L/T”，CN/EN 同步镜像。

2. 严重度：Low  
定位：[docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md#L10)、[docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md#L29)  
逐字引用：  
“六处改动照 01-proposal-r1.md 草案全文执行。”  
“第七处（A-1 一致性修正…）…六处清单遗漏的机械一致性修正”  
核查结论：A-1 已落盘且与停点目标一致，但“六处”与“第七处”之间仍是事后披露关系，授权链条存在可追认但未明示追认的轻微治理缝隙。  
修法建议：在停点裁定或最终审查结论补一条“追认 A-1 属停点 1 裁定内的一致性修正”；若不追认则按记录中的回退分支执行。

3. 严重度：Info  
定位：[docs/CONTRACTS.md](docs/CONTRACTS.md#L243)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L245)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L310)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L237)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L239)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L298)  
逐字引用：  
“R/C 与 L/T 记录文件” / “R/C and L/T record files”  
“本表对 L/T 槽逐切点适用” / “This table applies to L/T slots cut point by cut point”  
核查结论：六处 + A-1 均已落盘，中英对应点齐全。  
修法建议：无需改动。

4. 严重度：Info  
定位：[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)  
逐字引用：  
“停下升级用户裁决，不得自行扩域。”  
“stop and escalate to the user for a ruling instead of widening the domain unilaterally.”  
核查结论：守恒句逐字保留，且在修订句中明确了“裁决落地”。  
修法建议：无需改动。

5. 严重度：Info  
定位：[docs/CONTRACTS.md](docs/CONTRACTS.md)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md)  
逐字引用：numstat 复核结果为“4 4 docs/CONTRACTS.md”“4 4 docs/CONTRACTS_EN.md”。  
核查结论：CN/EN 改动规模对称；关键短语计数均为单点落位。  
修法建议：无需改动。

6. 严重度：Info  
定位：[docs/CONTRACTS.md](docs/CONTRACTS.md#L245)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L239)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)  
逐字引用：  
“任一前置不满足即保持 unproven”  
“L/T 槽取证完成前 L/T 恒 unproven 拒绝维持”  
核查结论：未发现“已升级平台等级”或“已解锁门禁”宣称，语义仍是条件式与未解锁态。  
修法建议：无需改动。

7. 严重度：Info  
定位：[docs/validation/p136-s2-launch-terminal-durability.md](docs/validation/p136-s2-launch-terminal-durability.md#L95)、[docs/validation/t027-b3b-durability.md](docs/validation/t027-b3b-durability.md#L33)、[docs/validation/t027-b3b-durability.md](docs/validation/t027-b3b-durability.md#L122)  
逐字引用：  
“停下升级用户裁决”  
“本片不构成 AT-23 证据，不解锁 Windows first-dispatch”  
“C2 proven…其余 unresolved”  
核查结论：与 P136/B3b 参照口径一致，无外推成整体升级。  
修法建议：无需改动。
