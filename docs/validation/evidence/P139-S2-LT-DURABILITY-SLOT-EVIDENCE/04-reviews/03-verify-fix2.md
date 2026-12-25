**③ tester — P139 fix2（R2-4）完成报告**

- 变更范围：仅 `internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go`（`??` 状态，未暂存；未触碰 `sessbridge`、生产/文档/证据/账本/ADR，无 git 写操作；UTF-8 无 BOM、LF）。
- 变更函数/行号：
  - 新增碰撞夹具（175–334 行）：`c6LTSlotPublishCollisionRig`（175）、`c6LTNewSlotPublishCollisionRig`（194）、`publish`（219，计数目标槽 publish 进入次数与真实 `errors.Is(err, fs.ErrExist)` 碰撞数）、`beforePayloadWrite`（242，首个获槽锁写者在 `slotBeforePayloadWriteFn` 暂停，发 `paused`、等 `release`）、`releaseAll`（255，`sync.Once` 关闭 release）、`cleanup`（262，defer 释放+有界回收+恢复原 hook 与 `slotBeforePayloadWriteFn = nil`）、`waitEnteredAndPaused`（282）、`waitWorkers`（300）、`requireCollisions`（317）。
  - `TestC6LTActiveSamePayloadCollisionRing`（336）：L/T 两臂均安装夹具并以 `paused`/`allEntered` 5s 有界等待驱动，断言 entries==workers 且 collision≥workers−1。
  - `TestC6LTActiveDivergentPayloadCollisionRing`（482）：L/T 两臂、每轮迭代以闭包作用域安装/恢复夹具（避免跨轮 hook 叠加），同样断言 entries==workers 且 collision≥workers−1。
  - 同步说明：入口栅栏放在包装后的 publish hook 内（初始记录读之后、`writeReplaySlotNoReplace` 之前）。因暂停写者持有独占槽锁，若在其持锁后才启动其余 worker，它们会在初始槽读上反复命中 `ERROR_LOCK_VIOLATION` 而到不了发布点；先栅栏到齐再让任一写者取锁，可保证全部非首写者真正调用 `writeReplaySlotNoReplace` 并收到真实 `fs.ErrExist`。
- 实际观测碰撞计数（`-v` 日志）：
  - same-payload L：entries=8，真实 `fs.ErrExist` collisions=7；T：entries=8，collisions=7。
  - divergent L iter0：entries=6，collisions=5；iter1：entries=6，collisions=5。
  - divergent T iter0：entries=6，collisions=5；iter1：entries=6，collisions=5。
- 命令读数：
  - `gofmt -l internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go` → 空输出。
  - `go test -count=1 -tags "c6slot" -run '^TestC6LTActive' -v ./internal/adapters` → 三项测试及 L/T 子测试全 PASS，`ok github.com/larsonzh/prfrail/internal/adapters 4.532s`（EXIT=0）。
  - `go test -count=2 -tags "c6slot" -run '^TestC6LTActive' ./internal/adapters` → `ok ... 3.562s`（EXIT_COUNT2=0）。
  - `go test -count=1 -tags "c6slot" -run '^TestC6LTSlotReadNeverReportsCorruptionDuringCommitWindow$' ./internal/adapters` → `ok ... 4.304s`（EXIT_WINDOW=0）。
  - 附加：`go test -count=1 -tags "c6slot" -run '^TestC6LT' ./internal/adapters` → `ok ... 10.073s`（EXIT=0）；BOM=False，CR=False。

TEST: DONE