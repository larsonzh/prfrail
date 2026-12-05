# P112 S2-SG8-VALIDATION · 02-vm 步骤 0 探查脚本逐字存档

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者 · 日期：2026-12-05
- 本件存档步骤 0 在 VM 上执行的五个脚本的**逐字内容**（`bash`，ASCII），供 replay 与审计；执行方式 = `scp` 上传 `~/p112-sg8-work/` 后 `ssh larson@10.0.0.199 'bash -lc "bash ~/p112-sg8-work/<script>"'`。
- 脚本在 VM 落点：`~/p112-sg8-work/p112_step0{,_deep,_baseline,_lastchance,_shim}.sh`。

## 1 p112_step0.sh

```bash
#!/usr/bin/env bash
set -u
echo "=== STEP0 $(date -u +%Y-%m-%dT%H:%M:%SZ) ==="
echo "--- identity ---"
whoami; hostname; uname -a
echo "--- go1.22 ---"
if [ -x "$HOME/go1.22/bin/go" ]; then
  "$HOME/go1.22/bin/go" version
else
  echo "GO1.22-MISSING"
fi
echo "--- repo ---"
git -C "$HOME/LZProjects/prfrail" rev-parse HEAD 2>&1
echo "PORCELAIN-COUNT=$(git -C "$HOME/LZProjects/prfrail" status --porcelain -uall | wc -l)"
git -C "$HOME/LZProjects/prfrail" status --porcelain -uall | head -40
echo "--- pinned CLI candidates (known paths) ---"
for p in "$HOME/copilot-cli" "$HOME/copilot-cli/copilot" "$HOME/.local/bin/copilot" "$HOME/bin/copilot" /usr/local/bin/copilot; do
  if [ -f "$p" ]; then
    echo "CAND $p size=$(stat -c%s "$p") sha256=$(sha256sum "$p" | cut -d' ' -f1)"
  fi
done
echo "--- big files under HOME (size+sha) ---"
find "$HOME" -maxdepth 3 -type f -size +50M 2>/dev/null | while read -r f; do
  echo "BIG $f size=$(stat -c%s "$f") sha256=$(sha256sum "$f" | cut -d' ' -f1)"
done
echo "--- .copilot dir ---"
ls -la "$HOME/.copilot" 2>/dev/null || echo "NO-DOT-COPILOT"
echo "--- COPILOT_* env KEY NAMES only (no values) ---"
env | grep -io '^[A-Za-z_]*COPILOT[A-Za-z_]*=' | sed 's/=$//' || echo "NO-COPILOT-ENV"
echo "--- other provider env key names ---"
env | grep -io '^\(OPENAI\|ANTHROPIC\|GOOGLE\|GEMINI\|DEEPSEEK\)[A-Za-z_]*=' | sed 's/=$//' || true
echo "--- credential store probe (names only) ---"
which secret-tool 2>/dev/null || echo "NO-SECRET-TOOL"
echo "=== STEP0 END ==="
```

## 2 p112_step0_deep.sh

```bash
#!/usr/bin/env bash
set -u
echo "=== DEEP $(date -u +%Y-%m-%dT%H:%M:%SZ) ==="
echo "--- which npm/node ---"
which npm node npx 2>/dev/null; npm --version 2>/dev/null; node --version 2>/dev/null
echo "--- npm global roots ---"
npm root -g 2>/dev/null
ls -la /usr/lib/node_modules 2>/dev/null | head -20
echo "--- find copilot binaries (fs-wide, size>1M) ---"
find / -xdev \( -path /proc -o -path /sys -o -path /snap -o -path /home/larson/.cache \) -prune -o -type f \( -iname '*copilot*' \) -size +1M -print 2>/dev/null | head -40
echo "--- find under npm caches ---"
find /home/larson/.npm /root/.npm /tmp -maxdepth 6 -type f \( -iname '*copilot*' \) -print 2>/dev/null | head -40
echo "--- npx cache ---"
ls -la /home/larson/.npm/_npx 2>/dev/null | head -10
echo "--- repo diff (bounddir leftovers) ---"
git -C "$HOME/LZProjects/prfrail" diff --stat
echo "--- untracked test files heads ---"
for f in internal/adapters/bounddir_escape_payload_unix_test.go internal/adapters/bounddir_escape_redbaseline_test.go internal/adapters/bounddir_failclosed_unix_test.go internal/adapters/bounddir_symlink_storm_test.go; do
  echo "== $f =="; head -5 "$HOME/LZProjects/prfrail/$f" 2>/dev/null
done
echo "--- disk space ---"
df -h /home | tail -1
echo "=== DEEP END ==="
```

## 3 p112_step0_baseline.sh

```bash
#!/usr/bin/env bash
set -u
echo "=== BASELINE $(date -u +%Y-%m-%dT%H:%M:%SZ) ==="
BK="$HOME/p112-sg8-work/vm-dirty-backup"
mkdir -p "$BK"
R="$HOME/LZProjects/prfrail"
for f in internal/adapters/bounddir_escape_unix_test.go internal/adapters/bounddir_unix.go internal/adapters/bounddir_escape_payload_unix_test.go internal/adapters/bounddir_escape_redbaseline_test.go internal/adapters/bounddir_failclosed_unix_test.go internal/adapters/bounddir_symlink_storm_test.go; do
  mkdir -p "$BK/$(dirname "$f")"
  cp -p "$R/$f" "$BK/$f" 2>/dev/null && echo "BACKED-UP $f" || echo "MISSING $f"
done
echo "--- network probes ---"
curl -s -o /dev/null -w 'npm-registry HTTP %{http_code} time %{time_total}s\n' --max-time 15 https://registry.npmjs.org/@github/copilot 2>&1 || echo "NPM-REG-FAIL"
curl -s -o /dev/null -w 'github HTTP %{http_code} time %{time_total}s\n' --max-time 15 https://github.com 2>&1 || echo "GITHUB-FAIL"
echo "--- gh / git auth on VM ---"
which gh 2>/dev/null && gh --version 2>/dev/null | head -2 || echo "NO-GH"
ls -la "$HOME/.config/gh" 2>/dev/null | head -8 || echo "NO-GH-CONFIG"
env | grep -io '^GH[A-Z_]*=' | sed 's/=$//' || echo "NO-GH-ENV"
ls -la "$HOME/.config/github-copilot" 2>/dev/null || echo "NO-GITHUB-COPILOT-CONFIG"
echo "--- fetch origin ---"
git -C "$R" fetch origin 2>&1 | tail -3
echo "--- checkout -f b95b4be ---"
git -C "$R" checkout -f b95b4be 2>&1 | tail -3
git -C "$R" rev-parse HEAD
echo "--- remove untracked leftovers (already backed up) ---"
cd "$R" && rm -f internal/adapters/bounddir_escape_payload_unix_test.go internal/adapters/bounddir_escape_redbaseline_test.go internal/adapters/bounddir_failclosed_unix_test.go internal/adapters/bounddir_symlink_storm_test.go
echo "PORCELAIN-COUNT=$(git -C "$R" status --porcelain -uall | wc -l)"
echo "=== BASELINE END ==="
```

## 4 p112_step0_lastchance.sh

```bash
#!/usr/bin/env bash
set -u
echo "=== LASTCHANCE $(date -u +%Y-%m-%dT%H:%M:%SZ) ==="
echo "--- sudo passwordless? ---"
sudo -n true 2>/dev/null && echo "SUDO-NOPASS-OK" || echo "SUDO-NOT-AVAILABLE"
echo "--- copilot anywhere in PATH/opt/usr ---"
which copilot 2>/dev/null; ls -la /opt 2>/dev/null | head; ls /usr/bin | grep -i copilot || echo "NO-COPILOT-IN-USRBIN"
echo "--- auth/config files (existence only) ---"
for p in "$HOME/.config/gh" "$HOME/.config/github-copilot" "$HOME/.config/copilot" "$HOME/.copilot" "$HOME/.npmrc" /root/.copilot /root/.config/gh; do
  if [ -e "$p" ]; then echo "EXISTS $p"; ls -la "$p" 2>/dev/null | head -6; else echo "ABSENT $p"; fi
done
echo "--- node/npm via apt? ---"
apt-cache policy nodejs npm 2>/dev/null | head -12 || echo "NO-APT-CACHE"
echo "--- snap ---"
which snap 2>/dev/null && snap list 2>/dev/null | head -12 || echo "NO-SNAP"
echo "--- npx/node in other homes ---"
ls /usr/local/bin 2>/dev/null | head -20
echo "=== LASTCHANCE END ==="
```

## 5 p112_step0_shim.sh

```bash
#!/usr/bin/env bash
set -u
echo "=== SHIM $(date -u +%Y-%m-%dT%H:%M:%SZ) ==="
echo "--- shim strings (copilot-related) ---"
strings /usr/share/code/bin/copilot-shim/copilot 2>/dev/null | grep -iE 'copilot|npm|npx|\.local|PATH|GH_' | head -30
echo "--- shim run with no args (exit code) ---"
/usr/bin/copilot; echo "EXIT=$?"
echo "--- env vars shim may honor (names only) ---"
strings /usr/share/code/bin/copilot-shim/copilot 2>/dev/null | grep -oE '[A-Z][A-Z0-9_]{2,}' | sort -u | grep -E 'COPILOT|GH|NODE|NPM' | head
echo "--- vscode extensions with bundled copilot binary ---"
find "$HOME/.vscode" "$HOME/.vscode-server" -maxdepth 4 -type f \( -iname 'copilot' -o -iname 'copilot*' \) 2>/dev/null | head -20
find /usr/share/code/resources -maxdepth 4 -iname '*copilot*' 2>/dev/null | head -10
echo "--- is VS Code installed / version ---"
ls /usr/share/code/bin/ 2>/dev/null | head
/usr/share/code/bin/code --version 2>/dev/null | head -2
echo "=== SHIM END ==="
```

## 6 补充命令（未脚本化，逐条转录）

- `ls -la /usr/bin/copilot; readlink -f /usr/bin/copilot; sha256sum /usr/bin/copilot; stat -c%s /usr/bin/copilot` → 符号链接 40 字节 → `/usr/share/code/bin/copilot-shim/copilot`。
- Windows 主机：`Get-FileHash %APPDATA%\npm\node_modules\@github\copilot\node_modules\@github\copilot-win32-x64\copilot.exe` → `D3F3BB7B8BBF68357AD29F514A179D09F76135483D8BFB643131B8600F671EE2`（144,796,448 字节，与 DR-1 记录逐字一致）；`@github` 作用域下仅 `copilot-win32-x64` 平台包。
