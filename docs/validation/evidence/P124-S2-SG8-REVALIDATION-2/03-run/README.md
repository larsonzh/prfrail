# P124 03-run 证据说明

- `chain-host.json` 为 `prfrail ai check --chain chain-host.json ...` 的输入链文件；其顶层 `chain.id` 已为 `p124-sg8-host`，但 `tasks[0].id`（L9）、`tasks[0].steps[0].id`（L13）、`reason`（L15 附近，含 P121 字样）、`workspace.components[0].id`（L23）与 `languageScopes[0].id`（L27）沿用了 P121 模板的 `p121` 命名。这是盲审 Low #1 指出的命名漂移。
- 该文件在探针①执行时即为现状；`availability.json`、`01-stdout.txt` 与 `probe-ledger.md` 均绑定该次执行。为避免重复消耗探针（停点 1 裁定 c：余 19 不自行动用），本片**不重跑**探针，仅如实登记命名漂移；标签不参与 `ai check` 的可用性判定，且显式模型 `gpt-6-luna`、`channel=agent-runner-cli`、`max-requests=1` 的读数与 P112 C1-r2/P121 一致。
- 探针执行记录见 `probe-ledger.md`；stdout 包装与原始件见 `01-stdout.txt` / `01-stdout.raw`；stderr 见 `02-stderr.txt`（包装件）与 0 B 的 `02-stderr.raw`。
- 二进制 `prfrail-p124.exe` 与 `ws/` 为运行残留，**不迁入**证据包（仅保留生成/运行脚本与读数）；`tmp/` 由 ⑧c 清理。
