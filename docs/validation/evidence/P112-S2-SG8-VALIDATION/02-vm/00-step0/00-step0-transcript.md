# P112 S2-SG8-VALIDATION · 02-vm 步骤 0 探查转录（原始读数）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`）
- 日期：2026-12-05 · VM：`10.0.0.199`（LZUbuntuLTS，Ubuntu 24.04，用户 `larson`）
- 本件为步骤 0 五次探查的**逐字转录**（SSH `bash -lc` 执行），供 ③ 核对与 ⑤⑥⑦ 审查锚定。
- 结论摘要：**VM 上不存在 pinned Copilot CLI 二进制，不存在任何 Copilot host-auth 凭据，无 sudo / 无 node / 无 npm** ⇒ 命中停止条件 ②，C1 预检无法执行。

## 1 探查一：p112_step0.sh（连通性 / go1.22 / repo / pinned CLI / 凭据名）

```text
=== STEP0 2026-12-05T02:12:34Z ===
--- identity ---
larson
LZUbuntuLTS
Linux LZUbuntuLTS 6.8.0-85-generic #85-Ubuntu SMP PREEMPT_DYNAMIC Thu Sep 18 15:26:59 UTC 2025 x86_64 x86_64 x86_64 GNU/Linux
--- go1.22 ---
go version go1.22.12 linux/amd64
--- repo ---
dc785ed607989b61cf1e75c970ca6f1b2dcfdc0e
PORCELAIN-COUNT=6
 M internal/adapters/bounddir_escape_unix_test.go
 M internal/adapters/bounddir_unix.go
?? internal/adapters/bounddir_escape_payload_unix_test.go
?? internal/adapters/bounddir_escape_redbaseline_test.go
?? internal/adapters/bounddir_failclosed_unix_test.go
?? internal/adapters/bounddir_symlink_storm_test.go
--- pinned CLI candidates (known paths) ---
--- big files under HOME (size+sha) ---
BIG /home/larson/下载/code_1.70.2-1660629410_amd64.deb size=85205320 sha256=b100a81cef25ce4045500c85607bf5812cc9557390fac933ae2493973a3326c8
BIG /home/larson/LZShare/Outline/Outline-Client.AppImage size=98546329 sha256=32a81465d3a2aed972308af51ab707d74e6d40391675028b93f10a34572d5079
BIG /home/larson/Outline/Outline-Client.AppImage size=98546329 sha256=32a81465d3a2aed972308af51ab707d74e6d40391675028b93f10a34572d5079
BIG /home/larson/LZScripts/LZ_Koolshare_Articles.zip size=56362571 sha256=affe31b2c3a1c7a4b964539ec27c45a0fae6d17268eb4abcc2e8d06011a8aa23
--- .copilot dir ---
drwx------  4 larson larson 4096  8月 28 04:25 .
-rw-------  1 larson larson  131  8月 28 04:25 config.json
drwx------  2 larson larson 4096  8月 28 04:30 ide
drwxrwxr-x  2 larson larson 4096  9月  1 15:09 logs
--- COPILOT_* env KEY NAMES only (no values) ---
--- other provider env key names ---
--- credential store probe (names only) ---
NO-SECRET-TOOL
=== STEP0 END ===
```

解读：go1.22.12 就位；repo 在 `dc785ed6` 且有 6 项 P53 时代未提交遗留（bounddir 系）；已知路径无 pinned CLI；`~/.copilot` 仅 IDE 旧配置（无 CLI 凭据）；env 无任何凭据键。

## 2 探查二：p112_step0_deep.sh（全盘搜 CLI / npm / node / 遗留）

```text
=== DEEP 2026-12-05T02:13:18Z ===
--- which npm/node ---
--- npm global roots ---
--- find copilot binaries (fs-wide, size>1M) ---
/home/larson/.config/Code/CachedExtensionVSIXs/github.copilot-chat-0.45.1
--- find under npm caches ---
--- npx cache ---
--- repo diff (bounddir leftovers) ---
 internal/adapters/bounddir_escape_unix_test.go | 272 ++++++++++++++++++++-----
 internal/adapters/bounddir_unix.go             | 170 ++++++++++++++--
 2 files changed, 382 insertions(+), 60 deletions(-)
--- untracked test files heads ---
== internal/adapters/bounddir_escape_payload_unix_test.go ==
//go:build !windows && !darwin

package adapters

import (
== internal/adapters/bounddir_escape_redbaseline_test.go ==
//go:build !windows && !darwin

package adapters

// P53 FIX-GAP-77-SYMLINK-ESCAPE - RED BASELINE VARIANT (runtime gated).
== internal/adapters/bounddir_failclosed_unix_test.go ==
//go:build !windows && !darwin

package adapters

// P53 FIX-GAP-77-SYMLINK-ESCAPE: the fail-closed half of the seam contract and the
== internal/adapters/bounddir_symlink_storm_test.go ==
//go:build linux && amd64

package adapters

// P53 FIX-GAP-77-SYMLINK-ESCAPE: the two red-team counterexamples that the fix's
--- disk space ---
/dev/sda3        78G   43G   32G   58% /
=== DEEP END ===
```

解读：VM 无 node / npm / npx；全盘（`-xdev`）唯一 copilot 命中是 VS Code 扩展缓存 `github.copilot-chat-0.45.1`（VSIX，非 CLI）；脏文件确认为 P53 `FIX-GAP-77-SYMLINK-ESCAPE` 时代的未提交遗留。

## 3 探查三：p112_step0_baseline.sh（备份遗留 → fetch → checkout b95b4be）

```text
=== BASELINE 2026-12-05T02:14:33Z ===
BACKED-UP internal/adapters/bounddir_escape_unix_test.go
BACKED-UP internal/adapters/bounddir_unix.go
BACKED-UP internal/adapters/bounddir_escape_payload_unix_test.go
BACKED-UP internal/adapters/bounddir_escape_redbaseline_test.go
BACKED-UP internal/adapters/bounddir_failclosed_unix_test.go
BACKED-UP internal/adapters/bounddir_symlink_storm_test.go
--- network probes ---
npm-registry HTTP 200 time 2.173413s
github HTTP 200 time 0.867405s
--- gh / git auth on VM ---
NO-GH
NO-GITHUB-COPILOT-CONFIG
--- fetch origin ---
来自 https://github.com/larsonzh/prfrail
   e35e50f2..b95b4bed  main       -> origin/main
 * [新标签]            v0.1.0     -> v0.1.0
--- checkout -f b95b4be ---
之前的 HEAD 位置是 dc785ed6 docs: backfill P52 CI run and publish the v42 snapshot with the P53 queue
HEAD 目前位于 b95b4bed docs: add the v95 checklist snapshot after P111 closeout
b95b4bed59a78013d3d506c0a43380630f7362ce
--- remove untracked leftovers (already backed up) ---
PORCELAIN-COUNT=0
```

解读：六件遗留已备份至 VM `~/p112-sg8-work/vm-dirty-backup/` 后清理；repo 已对齐 `b95b4be`、porcelain 0；网络（npm registry / github）可达；**VM 无 `gh`、无 `~/.config/gh`、无 `~/.config/github-copilot`** ⇒ 无任何 CLI 可用凭据。

## 4 探查四：p112_step0_lastchance.sh（sudo / 备选路径 / apt 候选）

```text
=== LASTCHANCE 2026-12-05T02:16:32Z ===
--- sudo passwordless? ---
SUDO-NOT-AVAILABLE
--- copilot anywhere in PATH/opt/usr ---
/usr/bin/copilot
drwxr-xr-x  8 root root 4096 10月 24  2025 VBoxGuestAdditions-7.0.20
copilot
--- auth/config files (existence only) ---
ABSENT /home/larson/.config/gh
ABSENT /home/larson/.config/github-copilot
ABSENT /home/larson/.config/copilot
EXISTS /home/larson/.copilot
ABSENT /home/larson/.npmrc
ABSENT /root/.copilot
ABSENT /root/.config/gh
--- node/npm via apt? ---
nodejs:
  已安装：(无)
  候选： 18.19.1+dfsg-6ubuntu5
npm:
  已安装：(无)
  候选： 9.2.0~ds1-2
--- snap ---
/usr/bin/snap
（snap 列表从略：firefox 等常规项，无 node/copilot）
=== LASTCHANCE END ===
```

解读：sudo 不可用（无法 apt/snap 安装 node）；发现 `/usr/bin/copilot`（符号链接）——见探查五，其非 pinned CLI 本体；所有 CLI 凭据路径均缺失。

## 5 探查五：p112_step0_shim.sh（/usr/bin/copilot 身份 + 捆绑二进制搜索）

```text
ls -la /usr/bin/copilot
lrwxrwxrwx 1 root root 40 12月  2 23:07 /usr/bin/copilot -> /usr/share/code/bin/copilot-shim/copilot
file: /usr/bin/copilot: symbolic link to /usr/share/code/bin/copilot-shim/copilot
sha256sum /usr/bin/copilot -> （40 字节符号链接本体）
stat -c%s /usr/bin/copilot -> 40
cat（shim 本体头部）: ELF…
运行 /usr/bin/copilot --version：
GitHub Copilot CLI was not found. Run copilot in a terminal to install it, or see
https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli
运行 /usr/bin/copilot（无参）：同文案，EXIT=127
shim strings 关键项：
  "GitHub Copilot CLI was not found. Installing it from VS Code is turned off by the …"
  "GitHub Copilot CLI was not found, and it can't be installed automatically on this system. To install it manually, see …"
  "The install-only command requires an interactive terminal to install it; run it in a terminal, or see …"
  "Install GitHub Copilot CLI? [y/N]"
  "Downloading GitHub Copilot CLI... "
  VSCODE_COPILOT_RUST_SHIM_V1 / VSCODE_COPILOT_SHIM_VERBOSE / /etc/vscode/policy.json
捆绑二进制搜索：
  /usr/share/code/resources/app/node_modules.asar.unpacked/@microsoft/copilot-sdk-linux-x64
  /usr/share/code/resources/app/extensions/copilot
VS Code 版本：1.149.0（fd90a6deb021003d28f232fd2199a70348aa3d28）
```

解读：`/usr/bin/copilot` 是 **VS Code 1.149.0 的 Rust shim（自动安装器）**，非 pinned CLI 本体；本体需经交互式终端或自动下载安装，且 VM 无任何已装 CLI；`@microsoft/copilot-sdk-linux-x64` 是 Copilot Chat 的 SDK，不是 CLI。

## 6 Windows 主机侧核实（与方案书环境事实对照）

- 方案书所称 sha256 `D3F3BB7B…0F671EE2`（144,796,448 字节）文件**在 Windows 主机找到**：`%APPDATA%\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe`，SHA-256 逐字一致（`D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2`）。
- 该文件是 **Windows 平台二进制**（包名 `copilot-win32-x64`），不可在 Linux 执行；主机 `@github` 作用域下**仅 `copilot-win32-x64` 一个平台包**，无任何 Linux 二进制可 scp。
- Windows 主机 `gh` 已登录 larsonzh（令牌仅主机本地，未读取、未传输）；该令牌**未经用户授权不得**注入 VM。

## 7 结论锚点

- 停止条件 ② 命中：**CLI 不可用 + 凭据不可得**（pinned 二进制不存在；host-auth 凭据四路径全缺；sudo/apt 不可用）。C1 预检无法执行，C2–C8 全部随停。
- 付费调用实际执行 **0 / 8**；premium credits 实际消耗 **0 / 190**。
- 无任何读数被伪造；本片未对生产代码做任何改动（VM repo 仅执行切片内授权的 fetch + checkout）。
