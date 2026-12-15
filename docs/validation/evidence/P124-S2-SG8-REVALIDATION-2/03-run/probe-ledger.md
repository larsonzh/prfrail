# P124 S2-SG8-REVALIDATION-2 probe ledger

- Slice: P124 S2-SG8-REVALIDATION-2, role 3 (prfrail-tester).
- Budget: 20 paid probes for the whole slice (user ruling 2026-12-15); this role executes at most ONE paid probe (item 1, host-auth availability).
- Accounting rule: register BEFORE execution, settle AFTER; paid = whether a real provider request happened; a precheck refusal that never spawns is paid=no.

## Register (before execution)

| # | Purpose | Command shape | Paid | Consumption estimate | Remaining (before) | Status |
|---|---|---|---|---|---|---|
| 1 | host-auth `ai check` availability (item 1) | prfrail-p124.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json | yes (if prechecks pass) | 1 | 20 | registered |

## Settle (after execution)

| # | Purpose | Paid | Consumption | Remaining (after) | Verdict | Evidence |
|---|---|---|---|---|---|---|
| 1 | host-auth `ai check` availability (item 1) | **yes** | **1** (host-auth success probe is a fixed 1) | **19** | `exit=0`, `ok=true`, `status=available`, `requestsUsed=1`, DURATION=19985 ms; one real provider request on the pinned CLI with the explicit model `gpt-6-luna` (no `auto`); `profileConfigHash=sha256:a718e384...379a67c` identical to P112 C1-r2 / P121 | `01-stdout.txt` (stdout), `02-stderr.txt` (empty), `availability.json` (SHA256=251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE, 597 bytes) |

- Preconditions at execution time (all recorded in `03-precheck/`): pinned CLI SHA256 = DR-1 pin `D3F3BB7B...0F671EE2`, SIZE=144796448; host-auth credentials present (`--version` exit 0); install directory admin-owned read-only; `curl.exe -sI -m 12 https://api.github.com` = HTTP 200 (CURL_EXIT=0).
- Failures/retries: none (single attempt, no automatic retry). Remaining budget = 19, not spent by this slice without a further user ruling (§7.6).
