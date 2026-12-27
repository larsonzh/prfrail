## Section A 扫描范围与方法
只读复核了当前暂存集：58 个文件、无越界、基于 `git diff --cached` 与磁盘字节抽核。核验范围包含报告对、三因子、P122 §4、登记面、硬边界及证据留档。未运行构建、测试、门禁、探针、提交或推送。

## Section B 发现表
| # | SEVERITY | 位置 | 说明 |
|---|---|---|---|
| 1 | Medium | [CN 报告声明](docs/validation/p143-s2-sg1-reassessment.md#L6)、[EN 报告声明](docs/validation/p143-s2-sg1-reassessment_EN.md#L6)、[CN artifacts 行](docs/validation/p143-s2-sg1-reassessment.md#L341)、[SHA256 行](docs/validation/p143-s2-sg1-reassessment.md#L342) | 报告声称证据包包含 `MANIFEST.md` 与 `SHA256SUMS.txt`，且 artifacts 栅栏列出两者；但磁盘目录中不存在，暂存证据 50 件中清单/散列文件暂存数为 0。封包完成、G8-a 清零及完整证据包的声明目前无可复核支撑。 |

INDEPENDENT SCAN: FINDINGS
