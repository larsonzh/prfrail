# P112 S2-SG8-VALIDATION · 02-vm replay（VM 状态重建与构造件重建步骤）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者 · 日期：2026-12-05
- 本件按 §13.1.20 给出本片证据的可重放重建步骤。**本片无构造件**（无任何付费调用执行、无注入、无伪造 pid 列表），重建步骤仅覆盖 VM 基线状态。

## 1 VM repo 基线重建（可重放）

前提：VM `10.0.0.199`（用户 `larson`），SSH 须 `bash -lc`；本机 go1.22.12 在 `~/go1.22`。

```bash
# 1) 备份既有未提交遗留（本片实际处理：6 件 bounddir 遗留 → ~/p112-sg8-work/vm-dirty-backup/）
mkdir -p ~/p112-sg8-work/vm-dirty-backup
#    cp -p <每件脏文件> ~/p112-sg8-work/vm-dirty-backup/<同路径>
# 2) 对齐切片基线（本片执行；fetch/checkout 属切片指示动作，无 commit/push）
git -C ~/LZProjects/prfrail fetch origin
git -C ~/LZProjects/prfrail checkout -f b95b4be
# 3) 移除未跟踪遗留（已备份后；普通 rm，非 git 操作）
#    rm -f internal/adapters/bounddir_escape_payload_unix_test.go …（共 4 件）
# 4) 验证
git -C ~/LZProjects/prfrail rev-parse HEAD   # = b95b4bed59a78013d3d506c0a43380630f7362ce
git -C ~/LZProjects/prfrail status --porcelain -uall | wc -l   # = 0
```

## 2 步骤 0 探查脚本重建

- 脚本逐字存档：`02-vm/00-step0/01-probe-scripts.md`（五件）。
- 执行方式：`scp <script> larson@10.0.0.199:~/p112-sg8-work/` 后 `ssh larson@10.0.0.199 'bash -lc "bash ~/p112-sg8-work/<script>"'`。
- 原始读数：`02-vm/00-step0/00-step0-transcript.md`。

## 3 构造件（§13.1.20）

- **无**。本片未执行 C4/C5（缺失态删除注入、非空态 `printf '999999\n' > stub-child.pid` 覆盖注入）与 C6/C7/C8 负例构造；环境解锁后执行时再按方案书 §3 口径逐件登记重建步骤与 `COMMAND:` 捕获。

## 4 清理状态

- VM 侧：`~/p112-sg8-work/`（探查脚本 + `vm-dirty-backup/`）保留备查，未写入仓库；解锁后可复用或删除。
- 仓库侧：无 git 写操作（无 commit / 无 push / 无暂存）；Windows 主机 `gh` 令牌未被读取值、未被传输。
