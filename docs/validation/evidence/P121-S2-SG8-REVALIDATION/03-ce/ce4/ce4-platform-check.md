# ce4 platform-equivalence check (P121 S2-SG8-REVALIDATION, role 3)

Scope: every evidence item produced by this slice (steps 1-7), checked one by one.
Read-only check; zero execution, zero probes.

| Evidence item | Declared platform | Check |
|---|---|---|
| `03-precheck/01-pinned-cli-recheck.txt` | Windows local host | command runs on the local Windows host against `C:\Program Files\...`; no VM reference |
| `03-precheck/02-host-auth-credential-recheck.txt` | Windows local host | `cmdkey` is the local Windows Credential Manager; no VM reference |
| `03-precheck/03-install-source-precheck.txt` | Windows local host | `icacls` / Windows ACL semantics |
| `03-precheck/04-admin-install-dir-precheck.txt` | Windows local host | same |
| `03-precheck/05-connectivity-precheck.txt` | Windows local host | local `curl.exe` HEAD probe |
| `03-byok/00-byok-credential-recheck.txt` | Windows local host | process env on the local host only |
| `03-run/01-stdout.txt`, `02-stderr.txt`, `availability.json` | Windows local host | `probeId`/`probedAt` recorded by the local `prfrail-p121.exe` run; `probedAt=2026-12-10T21:56:43.145Z` |
| `03-run/probe-ledger.md`, `seven-items.md` | Windows local host | written by this role on the local host |
| `03-ce/ce2/ce2-*.txt` | Windows local host (Windows test binaries) | tests carry the `...Windows` suffix and run on the local Windows kernel |
| `03-ce/ce3/ce3-*.txt` | Windows local host | guard probe built and run locally (`windows/amd64`) |
| `05-elevated/run-elevated.ps1`, `README.md` | Windows local host (pending user execution) | PowerShell/Windows ACL host only; no output yet |

Cross-host / cross-platform facts:
- No VM (Ubuntu C host) evidence exists in this slice; the VM is not opened.
- No CI evidence exists during execution: this slice is not committed, so no GitHub Actions run (including the `ubuntu-latest` leg) has been produced or cited. The CI leg can only appear after a commit.
- No Windows assertion in this slice cites a non-Windows evidence item. The Linux/unix build-tag tests are not used here as Windows evidence.

Citations:
- `docs/CONTRACTS.md:228`: a VM, emulator, or CI runner may serve as complete enforcement evidence for a target platform only when it proves equivalence of the target kernel, architecture, file system, process, permission, and network boundaries; otherwise it is development feedback or capability probing only and must not produce a formal compatible conclusion.
- P114 §6 risk table (`docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md`, "证据链跨主机 | Medium | C | 仅验证宿主；禁止等价声称（F17/C 判据）").

Conclusion: all items above are Windows local-host evidence; no cross-host equivalence is claimed; no evidence item was written with a platform label it was not produced on. The elevated leg was subsequently executed by the user and is green: `ok=true`, `guardExit=0`, `a1Exit=0`, `passFound=true`, `skipFound=false`, `residue=[]` (see `tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json`).
