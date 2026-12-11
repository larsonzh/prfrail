# P121 S2-SG8-REVALIDATION probe ledger

- Slice: P121 S2-SG8-REVALIDATION, role 3 (prfrail-tester).
- Budget: 20 paid probes for the whole slice (user ruling); this role executes at most ONE paid probe (item 1, host-auth availability).
- Accounting rule: register BEFORE execution, settle AFTER; paid = whether a real provider request happened; a precheck refusal that never spawns is paid=no.

## Register (before execution)

| # | Purpose | Command shape | Paid | Consumption estimate | Remaining (before) | Status |
|---|---|---|---|---|---|---|
| 1 | host-auth `ai check` availability (item 1) | prfrail-p121.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json | yes (if prechecks pass) | 1 | 20 | registered |

## Settle (after execution)

| # | Purpose | Paid | Consumption | Remaining (after) | Verdict | Evidence |
|---|---|---|---|---|---|---|
| 1 | host-auth `ai check` availability (item 1) | **yes** | **1** (host-auth success probe is a fixed 1) | **19** | `exit=0`, `ok=true`, `status=available`, `requestsUsed=1`, DURATION=20.8 s; one real provider request on the pinned CLI with the explicit model `gpt-6-luna` (no `auto`) | `01-stdout.txt` (stdout), `02-stderr.txt` (empty), `availability.json` (SHA256=352B04FA56019053438A9E05E7AE4B541B3194464A232125294A2C2D330B7945) |

- Preconditions at execution time (all recorded in `03-precheck/`): pinned CLI SHA256 = DR-1 pin, SIZE=144796448; host-auth credentials present; install directory admin-owned read-only; `curl.exe -sI -m 12 https://api.github.com` = HTTP 200 (CURL_EXIT=0).
- `profileConfigHash` = `sha256:a718e384...379a67c`, identical to the P112 C1-r2 reading, confirming the same host-auth profile configuration was probed.
- Failures/retries: none (single attempt, no automatic retry).
