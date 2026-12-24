残留仅为切片既有目录 `tmp/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT`(非本次产物)，我的临时 diff 文件已清空。

---

## P137 中英句级等价核对报告(只读)

改动 = 4 行：CN:243/245/247/310 ↔ EN:237/239/241/298,共含六处修订 + A-1 + C6 定义句整改。

**① CN:243 ↔ EN:237(记录类扩展句)— PASS**
CN「仅 R/C」→「R/C 与 L/T 记录文件」；EN "record files only" → "and L/T record files"。两侧同为可见性主语的记录类扩展，上下文句(头标志提交为准/目录项预建/未激活维持)逐句对应。

**② CN:245 ↔ EN:239(覆盖边界改写)— PASS**
六小句一一对应：经本修订扩展后/after this amendment →覆盖 R/C+L/T 槽记录类→禁止 R/C→L/T 与 L/T→R/C 双向外推→各记录类各自取证→launch-identity、terminal-closure 及其它超范围→升级前置清单不列未覆盖类。无增减。

**③ CN:247 ↔ EN:241(C6 判定路径大段)— PASS**
逐小节核对(63 对小节，括号切分偏移不影响对应)：
- **C6 定义句整改**：R/C 与 L/T 预建为槽文件、目录项一次性建立、发布四步(payload+data flush+头标志提交+头 flush)、可见性以槽内头标志、两处出处引用——CN/EN 等价。
- 预建生命周期/推翻 r1 High 6/`runtime_agent.go:148→:181`/`PrebuildReplaySlots` 触发与签名/全集不分批——等价。
- **修订·预建全集段**(新增)：全集=R/C+L/T 槽、L/T 各自路径、一次性预建永不重建、持久化记录与重开核验同口径、未发布(payloadLen=0)恒 absent 不判 corruption——四句逐句等价。
- 失败/重开/适用边界/激活语义/身份+四槽观测域——原有句未动，等价。
- **A-1(A7 偏离登记)**：偏离点=预建由装配层而非 bootstrap 内部触发、不改结构性优势——等价。
- 预建全集持久化(prebuild-set.jsonl/漂移按 corruption/降级 2026-11-04 用户裁定)——等价。
- **修订·接缝范围**：槽容器收窄至 R/C+L/T、发布点受限、`writeReplayRecordNoReplace` 不动、残留三类(ownership/launch-identity/terminal-closure)逐字节不变、禁迁+停下升级用户裁决、**裁决落地句**(用户停点 1 裁定、裁定外禁迁)——CN/EN 等价。
- 槽容器格式/未提交中间态①②③/三时点/仲裁/失败重试/关系与引用纪律(C2 proven 完整括注)/前置条件/逐项取证 (a)(b)(c)——等价。
- **修订·L/T 槽路径句**：L/T 路径、PRSLOT1 容器、payload 逐字节一致、状态与核验/三时点/仲裁/重试逐项沿用、读取方按 payloadLen 判发布——等价。
- **修订·L/T 槽取证映射**(新增)：注入点/区分力门载荷不混算/机制令牌/变异臂拒绝/判据缺失即 unresolved/L/T 恒 unproven/launch 回执与终局发布段不变——等价。
- 平台等级分层/非 Windows 零影响/守卫行——等价。

**④ CN:310 ↔ EN:298(附件 C 表头)— PASS**
CN「本表对 L/T 槽逐切点适用(允许集不变)；三类槽轮各自独立复算，禁止跨记录类混算」↔ EN 同义四小句逐句对应。

**标点/句界差异(非语义)**
- 「」↔ 引号、全角↔半角标点：惯例差异。
- 接缝范围裁决落地句 CN 以冒号连为一长句，EN 拆为两句("…for a ruling: … remains forbidden"),语义等价。
- CN「L/T 两项」↔ EN "L/T only":计数表述更具体，语义一致(均限定迁移范围)。

**结论**：六处修订 + A-1 + C6 定义句整改，CN 与 EN 全部逐句语义等价，无实质语义缺失或增添；仅存翻译惯例性标点/句界差异与一处无害计数措辞差。BILINGUAL:PASS。
