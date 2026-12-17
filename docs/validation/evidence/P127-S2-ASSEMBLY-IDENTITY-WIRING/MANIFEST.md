# P127 S2-ASSEMBLY-IDENTITY-WIRING 证据包 MANIFEST

- 切片：P127；日期：2026-12-17；性质：实现类（internal 生产代码 + Windows 平台原语证据；CONTRACTS 零修订）。
- 证据根：`docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/`；配套报告：`docs/validation/s2-assembly-identity-wiring-2.md`（+ `_EN.md`，P123 同名报告保留于 `s2-assembly-identity-wiring{,_EN}.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；归档字节哈希，不含 `MANIFEST.md` 与校验件自身）。
- 编码归一：源件位于 `tmp/`，为 CRLF / 无 BOM；归档时按类型归一（`.md` = UTF-8 with BOM + LF；其余 = UTF-8 without BOM + LF），下表逐件保留原始字节与归档字节两列 sha256。

## 后缀与编码映射

| 原始路径 | 归档路径 | 原始字节 sha256 | 归档字节 sha256 | 说明 |
|---|---|---|---|---|
| `00-briefing.md` | `00-briefing.md` | `c96adabd257b79f3fa59fef4c841de29e2876f750bd25384c09e8aed177ebb92` | `2ecc7b62434ea82a583dd6e547d0b8c170bfe167a6fbae6748abc163f70e4cf9` | 归档件 |
| `01-design/01-design-plan.md` | `01-design/01-design-plan.md` | `096ae0458eb2bec879967655de4d834a434ac5de9df69e6a082aacf2c4797f29` | `096ae0458eb2bec879967655de4d834a434ac5de9df69e6a082aacf2c4797f29` | 归档件 |
| `02-stop1/02-stop1-candidates.md` | `02-stop1/02-stop1-candidates.md` | `c3cb70a93c19cc29be6f051b8dd4a5eef04d906790defd176f26ab62f61edbcb` | `218ed79339af6bd706dc1057f709164abae2edfb915e595dfec144b6e07a31a8` | 归档件 |
| `02-stop1/02-stop1-ruling-2.md` | `02-stop1/02-stop1-ruling-2.md` | `ee5bdf412e2ca2f6b2732fd0db8c193b7f1d464e81e841d32accd76484dc1c85` | `e0788770adae0ac826cbc61fa4a9c2dde6f86112c4a8cd3837d5925afeeed56d` | 归档件 |
| `02-stop1/02-stop1-ruling-3.md` | `02-stop1/02-stop1-ruling-3.md` | `0b9403a04077e3fd6fa5e2c4508d58747a7e8482d29dcc7f0c5e550672eb9163` | `c93a11bfd8a6a5082deb48a38d8b7aaf7ae688764b17cbcd9e9f5253789aa646` | 归档件 |
| `02-stop1/02-stop1-ruling.md` | `02-stop1/02-stop1-ruling.md` | `39da5efd41417a06228b0ad02f01b0743fdb113cc7608148083bda7c6bf77228` | `f33f465f5e9dbdf3474611ba6003d63c8f9fe938c581fe725aa0fc5a21744b10` | 归档件 |
| `03-verify/tester-report.md` | `03-verify/tester-report.md` | `cf6f1cd86204048a635e2c53ca0fa4f5af296a3afa537c04b31064d4f9397193` | `8bb693ff27177f096ff595d399c69a69634104b4af87dbf7a83d3677565c9c9a` | 归档件 |
| `04-reviews/05-pre-review-r1.md` | `04-reviews/05-pre-review-r1.md` | `a00419e258f061aa0c41699d468c86ff15d8b30b4ff6eb99662db68ad8e7a60f` | `48a1c93214c4023fc302725a1a9d739c46a8de5379ffb62d9ece0c37ffac9412` | 归档件 |
| `04-reviews/07-cross-review-neon.md` | `04-reviews/07-cross-review-neon.md` | `ccea9234f81f0fa92657037845e5230291bb568447f9f20dd844330c3f1846b8` | `75842aacd393becfd82754aa0e05b892c5dd9ded1ff0b923420c6fd9b9eff1f3` | 归档件 |
| `04-reviews/07-re-review-sol-r4.md` | `04-reviews/07-re-review-sol-r4.md` | `0f45ba3c3c62513a5d0ca82895160158b8a9de248eefa8788aa2a0a4394b35d4` | `0b3032c65a86710735e4d988a0b8fcf655fc722881add53efafff59781016bf9` | 归档件 |
| `04-reviews/07-re-review-sol-r5.md` | `04-reviews/07-re-review-sol-r5.md` | `bf37065c7444abd1df650029f18ef0c1137c97c2b6772a3731efba4ad1085f21` | `27438fc838c89307ac78313a1d61f95a590f2f847cd311437a1943fff9bf3af3` | 归档件 |
| `04-reviews/07-sol-r5-input.md` | `04-reviews/07-sol-r5-input.md` | `bce9fe757f91f55bcb6b05320f3f7964fe4ff3e9ea9cf5f6951439de6708ec97` | `6b8dac3b0624b8e323ca4a95c48c608339f0df7e88c5d8806f349aed59f0c686` | 归档件 |
| `04-reviews/review-snapshot-r1.md` | `04-reviews/review-snapshot-r1.md` | `d723eeb7745d28f3e10540fa8ac2c9beebfcc17a2ac7482e27fa47c847cf8db7` | `1eba61e876d4f97f4f51d9d896d5f6d9faac19e1599035e4265a141aa224e06a` | 归档件 |
| `05-gates/code-changes-r1.diff` | `05-gates/code-changes-r1.diff` | `a8c2f155f7b1d4c50a545b285f394a76e612a1000c916bce60affe045e5454f1` | `a8c2f155f7b1d4c50a545b285f394a76e612a1000c916bce60affe045e5454f1` | 归档件 |
| `05-gates/code-changes.diff` | `05-gates/code-changes.diff` | `7501af2cf4693e41ee894d6417127b4234c28b849663c4208e598312f7351caa` | `7501af2cf4693e41ee894d6417127b4234c28b849663c4208e598312f7351caa` | 归档件 |
| `05-gates/code-hunks-r1.txt` | `05-gates/code-hunks-r1.txt` | `6e14b5381dbe77ddaef98d59b98b2be95b3f86ea4758f8a35968018d883c2157` | `6e14b5381dbe77ddaef98d59b98b2be95b3f86ea4758f8a35968018d883c2157` | 归档件 |
| `05-gates/code-hunks.txt` | `05-gates/code-hunks.txt` | `1e0851188f931e5bfa7be7156dbd703a270eab14d0719bc00815252d8ee38c42` | `1e0851188f931e5bfa7be7156dbd703a270eab14d0719bc00815252d8ee38c42` | 归档件 |
| `05-gates/code-revision-hashes-r1-stale.md` | `05-gates/code-revision-hashes-r1-stale.md` | `292635721df31daf36996cf5098ebeeeabb14ae615e6e18aea78bdcf239b5c12` | `acbb3e732388f69caf0e5ddee491eb223be7e348ad041c65ac92b85d2274091d` | 归档件 |
| `05-gates/code-revision-hashes.md` | `05-gates/code-revision-hashes.md` | `016de4d7413f91cfe3063bbaee0e07826918ce03125e135f77f31439488f8888` | `a3c49d4369d5358946281ab3755d9de1bdaac2dd602677ccd8e1b6b560a53850` | 归档件 |
| `05-gates/gate-baseline-ci.txt` | `05-gates/gate-baseline-ci.txt` | `fa6358b3abfa78a79a444fe1157ca37e8063b5531caae8e4b390f49d62e46b89` | `1a21177b33eabdb1065a7afea4c67b415c4920e16e86c03053a04640ca41103e` | 归档件 |
| `05-gates/gate-baseline-index.txt` | `05-gates/gate-baseline-index.txt` | `38bb6c8ef5ba73c0d7422eebbe7a793b68e51eb559e9a6340f4edd84c34cb87f` | `5003affa76abba0c22b685a4f3d4befb0ba3ea62d23200b2f683698c11a3f778` | 归档件 |
| `05-gates/gate-baseline-tree.txt` | `05-gates/gate-baseline-tree.txt` | `f62093ac224a726a574769361e0f53f4d55b7060da4dcecfb6b41c2a8e5d667e` | `044f6ee514c4f9d6b622d46050766bcad95c27f7cfeac06b5a0c7b854698bb12` | 归档件 |
| `05-gates/gate-final-ci.txt` | `05-gates/gate-final-ci.txt` | `fa6358b3abfa78a79a444fe1157ca37e8063b5531caae8e4b390f49d62e46b89` | `1a21177b33eabdb1065a7afea4c67b415c4920e16e86c03053a04640ca41103e` | 归档件 |
| `05-gates/gate-final-index.txt` | `05-gates/gate-final-index.txt` | `a0c1d4a6072f17fe52207624ce933175a093920ecc883d9f5d4046731c997c3c` | `eaccd6f064b3e58b5e86856bc7987b8a47c080218c47a4dfc943ba52124db522` | 归档件 |
| `05-gates/gate-final-tree.txt` | `05-gates/gate-final-tree.txt` | `254a6e27e946a65fe88af478a48a7d191bc9a480a17f448c8b88341b3e5d158c` | `24b577a89a2fe409fe20dcf3b49d45e17662c81ca0d1c6163fda4892e3c1d20d` | 归档件 |
| `05-gates/gate-index-pre-review.txt` | `05-gates/gate-index-pre-review.txt` | `206f7ff5193dfe80f23332cfad20d76851bbfdec3a1206bc0851207691365048` | `d1078f9a42d4406f1deb800d477849fc84ca337d1399017a6651d244d3a71f2d` | 归档件 |
| `05-gates/gate-tree-pre-review.txt` | `05-gates/gate-tree-pre-review.txt` | `eb898bc97b2c08b6ee9825fce25dcd21983dd8a21d499949e7339819ba72cfa4` | `3bfb6f220603e9a485c9b39692c53d15a0c50b94ddc1507490e6c5b16f26ca93` | 归档件 |
| `05-gates/gate-tree-stop.txt` | `05-gates/gate-tree-stop.txt` | `eb898bc97b2c08b6ee9825fce25dcd21983dd8a21d499949e7339819ba72cfa4` | `3bfb6f220603e9a485c9b39692c53d15a0c50b94ddc1507490e6c5b16f26ca93` | 归档件 |
| `05-gates/local-validation-run1-flake.txt` | `05-gates/local-validation-run1-flake.txt` | `7271e83ca9a88464e2ed827c950c039be6e2320944dbe0e924395cecd595866b` | `9132a6934ab34cf724d1aa9a95e59b77c250b23a7c0835157e0fca95ac4edad2` | 归档件 |
| `05-gates/local-validation-run2-flake.txt` | `05-gates/local-validation-run2-flake.txt` | `d3c1e7e6bfc403e6e870df337845cd86978a9d66b80f0254f1b9e399a572dc6b` | `67853effda9d85776ff0f9be611cebf0601c6cd12d20e96dae5df9f1c19bdc07` | 归档件 |
| `05-gates/local-validation.txt` | `05-gates/local-validation.txt` | `56d580d1b3018a66c49f466b2c819b06d14600dcb18be5d537389359f3595de1` | `c73ebcecc328155ff95c7e64984cb535ac6756f29db86943674db38498e4acfe` | 归档件 |
| `05-gates/selftest-baseline.txt` | `05-gates/selftest-baseline.txt` | `d9a913af00dc5865c72b724987033d62d8a61179080d44ba07ead1d9a7f008bf` | `8696b3be9ab5106235b57c9d044189512da0487db54503e30389701f3824cd39` | 归档件 |
| `05-gates/selftest-final.txt` | `05-gates/selftest-final.txt` | `d9a913af00dc5865c72b724987033d62d8a61179080d44ba07ead1d9a7f008bf` | `8696b3be9ab5106235b57c9d044189512da0487db54503e30389701f3824cd39` | 归档件 |
| `05-gates/tmp-tree.txt` | `05-gates/tmp-tree.txt` | `e3900177aaf1ce676886d068d3fb4eaeee86e5492a85eb3587de5e418cec46ec` | `f3c56da8793bd124c74ddcaff23d3b18b9cc6ef101a1958a7a3960a96011f3dd` | 归档件 |
| `06-dispatch-receipts/01-design.json` | `06-dispatch-receipts/01-design.json` | `b2ebb7ffe8c4f7e6cd16f55bbcd02967eddf8ac91f597bedc8f220efd843aff7` | `a2e6e76efb422277a7800ae227f2c7b2db5a1b88207ef86d04318379c0726858` | 归档件 |
| `06-dispatch-receipts/02-implement-fix1.json` | `06-dispatch-receipts/02-implement-fix1.json` | `2691c478bced6b506d9ba547bd936689a12f8fd5637f8f79f31bf6ae61a59b3d` | `125bd69d2ad07057e660fbe88c5fd574402b00f3323fbd7ff44426e4f380248b` | 归档件 |
| `06-dispatch-receipts/02-implement-fix2.json` | `06-dispatch-receipts/02-implement-fix2.json` | `e8706576fb27d3d5ceec1dfbf6198f5d3b76ec50c889e6973c722fe2f4ab40bb` | `1942e125bf2b3b71b461c6a48cd2ca75bdd4b99eb4f8472bc31ecff899b88803` | 归档件 |
| `06-dispatch-receipts/02-implement-fix3.json` | `06-dispatch-receipts/02-implement-fix3.json` | `50bf528814781117cbea247416c441d657e00502fac27dbb9b623ba9aea1fc91` | `db7d671fc8436d52dbeba37ef41a34f1158e47da1658acaf730ebaf4ee64fda8` | 归档件 |
| `06-dispatch-receipts/02-implement-fix4.json` | `06-dispatch-receipts/02-implement-fix4.json` | `305280bfe10792e5e30e99f1c4bc6e6977ff628ecbf100bbe292940c781387b2` | `29beb1d48475862bd9e12a416161491935394a9c9b2841bc6ddf8d3f6ffcafb9` | 归档件 |
| `06-dispatch-receipts/02-implement-fix5.json` | `06-dispatch-receipts/02-implement-fix5.json` | `97091011db8bdb1de0c628b813298216d113bc1825d6b3e695815552ce862861` | `c4edeb1f79dabf3d289496b9cbeaa31f2d3dd04de56aae140c6196e7459dddb7` | 归档件 |
| `06-dispatch-receipts/02-implement-fix6.json` | `06-dispatch-receipts/02-implement-fix6.json` | `29005b34f69cac570f212885c27e18d9b22b4219279368c0bcae71128461ba30` | `255af433e4d47c7c6f27a3a06e1a01e5e47ef9b98b2836f4121b3f6e39429a55` | 归档件 |
| `06-dispatch-receipts/02-implement-fix7.json` | `06-dispatch-receipts/02-implement-fix7.json` | `d4414c4eafe0d9c9acf5f100a3b0b9465111f5f4df0d6383ae3e5d66fc4d901f` | `992069e3797d733097ee4c54d5ac18f977d9f93c48b4fef4cee336bcef96fe64` | 归档件 |
| `06-dispatch-receipts/02-implement-fix8-m2.json` | `06-dispatch-receipts/02-implement-fix8-m2.json` | `6fca7948d95d745fb6d9e66cf3d83dfbb6f8aa7c1ef21b0c21506696396309df` | `c42e4b28747f9efa99094197238aad303254db103a89b09fc253c320fe5ab1b8` | 归档件 |
| `06-dispatch-receipts/02-implement-fix9-dc-gate.json` | `06-dispatch-receipts/02-implement-fix9-dc-gate.json` | `cf331030a129cb3adb9817cecc2e76026e0da1c9a9447f595c6c7f4d94ef3c93` | `873844f4689b635d98452dcc2eb9e564ab608c8dc9360b2395be9cad4163e87b` | 归档件 |
| `06-dispatch-receipts/02-implement.json` | `06-dispatch-receipts/02-implement.json` | `f6c7fc4e2b67f4df278927b5e65c7d8860d08cd7eab64707365539c0e9be2ace` | `3d9261b53816e80f6bbafe9ce2fbe4352dca9cbe60a0e6ab7f851c43d69bdb7a` | 归档件 |
| `06-dispatch-receipts/03-verify-r2.json` | `06-dispatch-receipts/03-verify-r2.json` | `1c390fb0c2260683a6e09dfe6b9489b3fae290480a0217d0baf0c97092992faa` | `96a645bf64d2d95d19b5bf76be306c5fac601769dea5b8abf26ea2fea97f7b21` | 归档件 |
| `06-dispatch-receipts/03-verify-r3.json` | `06-dispatch-receipts/03-verify-r3.json` | `90561e7838fcd9cd53bb13da2f36dbd7b76b8ee93918a97300c272e1db6043b9` | `626dc09c5f93c76ddccc1d818fe1e960f6aa780270a89d13aef33d02ba464b81` | 归档件 |
| `06-dispatch-receipts/03-verify-r4.json` | `06-dispatch-receipts/03-verify-r4.json` | `71229b7b0a7db285b25f57ce85f770d5d25f523d7ce43a06edc37d7a5c3a332e` | `e854b106e69cbb3ec9331b8204964a239034e47f274101159ef53a01c76db507` | 归档件 |
| `06-dispatch-receipts/03-verify.json` | `06-dispatch-receipts/03-verify.json` | `3b24edd0ea347f9898c8fbe54afdb103fd85a112980d7a0aa9db9269752c4bd1` | `c7f2fdcb0edd829d8355089c1a43b057b0235148e4bd4b43186b575c916170c7` | 归档件 |
| `06-dispatch-receipts/05-pre-review-r1.json` | `06-dispatch-receipts/05-pre-review-r1.json` | `57e80c86e74795ba6f3afef3109ff1f7f4250bde4ea81589640ce6b2c4dae5cf` | `cbaa6a0abe33081fba340e4a78b61ad6c1c4f735f21ac0f26fcb9b79eac0f95f` | 归档件 |
| `06-dispatch-receipts/05-pre-review-r2.json` | `06-dispatch-receipts/05-pre-review-r2.json` | `fc8d0ca5813b7f13122cdcd1f5972425e1b48cd464b092bd30c579fdc6c69912` | `cd32c221d2db64ca6a20fdaced44ef37ffcec05a360f51ff90ab80c464f5a6e9` | 归档件 |
| `06-dispatch-receipts/06-glm-batch1.json` | `06-dispatch-receipts/06-glm-batch1.json` | `c93cec6ae95b96dcfe160a02a7f32df775511da13120c642d6390f87e8be66c1` | `3108a0063718cd52e27941f31adc10e071842976fb90febf81118fcbfa9250ea` | 归档件 |
| `06-dispatch-receipts/06-glm-batch2.json` | `06-dispatch-receipts/06-glm-batch2.json` | `481b0fa80bd08b7ec1a2d966b9047b402bd969e822e0b1234a4f639197810272` | `b6957a3ddeb3a9a3be688cef7607a71cf3c5e5fbf123c923c551575c5287d9d2` | 归档件 |
| `06-dispatch-receipts/06-glm-batch3.json` | `06-dispatch-receipts/06-glm-batch3.json` | `0f583184f0c8ae01692ec6b77e3ce1c2024f4dac8aff3ef236de27e1723dc004` | `501a609cc69b04cba601ec73bce1784788dc2b08e199f30ba58305a4870db18d` | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r1.json` | `06-dispatch-receipts/06-independent-scan-r1.json` | `8cb05a6da3c792eceed9dba72d78114595ef2643501d569090f98012e4c85de2` | `bebe9e43483d126dabc1b0bf706627421a57e31396e0b57cd6f639ed197180a3` | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r2.json` | `06-dispatch-receipts/06-independent-scan-r2.json` | `7ab2a5b86f09f9b5e6044970719e80222073ee23759e0ffcf7fc32b21f4a79d5` | `8be568a307e4efc401d0b1fb4344378decca827cd2e5b54b64898aa5e5c924df` | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r3.json` | `06-dispatch-receipts/06-independent-scan-r3.json` | `0b983941e6d83b868e328f7cf008212938659627202cd190a4b4d1cc1780a6cd` | `4040ed371419debe9b47d28585aea7f337e0347d8fe32c1a5301e8c5d4bde903` | 归档件 |
| `06-dispatch-receipts/07-blind-review.json` | `06-dispatch-receipts/07-blind-review.json` | `7e07d22e8cffac27e1986f603ad4e8f0ae494260734855ca60cd1c98e27bdafd` | `360bef30f49c9c0d7a8d8889730b15701b69cf24adbb8e10fc15370134afd57a` | 归档件 |
| `06-dispatch-receipts/07-cross-review-neon.json` | `06-dispatch-receipts/07-cross-review-neon.json` | `9fca7386afce0c8ecdf9d0eb6e5b37b09f47605216ceef576de6031b3084da24` | `e8ea884b37527b2faf8ac74af7966ad65ad26028338b40ddfbeabef9e9a2a7ad` | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r1.json` | `06-dispatch-receipts/07-final-review-sol-r1.json` | `d7a3c8b28cc5fc1ce9316d5102546b21c77ba0a72e89dd96dda706400d61cf7c` | `cda194b0d60107a7f49bd6aa95b28d21a074e43d853edc54826211c2a760b28b` | 归档件 |
| `06-dispatch-receipts/07-re-review-sol-r2.json` | `06-dispatch-receipts/07-re-review-sol-r2.json` | `53073154110176674ffe88998d94f912cef0e182704264eb9c0c13df92cb34a2` | `249af569c3891d0284585c485629b5664837e097f48228442c5c0fb58c60473e` | 归档件 |
| `06-dispatch-receipts/07-re-review-sol-r3.json` | `06-dispatch-receipts/07-re-review-sol-r3.json` | `f72a8d4cb33efa4adac263969bba4e0d2b5d468844795570598f02e8552131aa` | `915f2e2a607f4f93b4fbc85fd4b417182c1ab89f7f7fdfd2246e5f81c595da56` | 归档件 |
| `06-dispatch-receipts/07-re-review-sol-r4.json` | `06-dispatch-receipts/07-re-review-sol-r4.json` | `4e3f70f99c5441d864580f3909b1b54539d4b82cfdfe81c3fd9b21b86ab575e0` | `a7df6c09d812c6d43a92990e635cba21356cb4712aebf52458cf4c8944e0a39f` | 归档件 |
| `06-dispatch-receipts/07-re-review-sol-r5.json` | `06-dispatch-receipts/07-re-review-sol-r5.json` | `b45df4b2506ac8177699340937d7c0ce47523f4f371e9f50e8e25924409bd96b` | `ab41e4757a792f1526de7b1a2b83782e87434808099ec9bfd3a9aad1ca1a6add` | 归档件 |
| `06-dispatch-receipts/08a-documenter.json` | `06-dispatch-receipts/08a-documenter.json` | `1d667921edf6ca0c29165659bcbfcb1ccef22f824577577d231d73d55abb6614` | `fb121312c693a56a547363d1c96389b3d96e57e970a0e9d2058fd8c0003d60db` | 归档件 |
| `06-dispatch-receipts/08b-documenter.json` | `06-dispatch-receipts/08b-documenter.json` | `98c2242e19a7a7dbacd8eb3d95eb3689e85c1c6fee875c9d38912938718eab15` | `2cca5da9a52b7cf832775580185fc297e08c15eec0b437680938a786a2ba26df` | 归档件 |
| `freedom-list.md` | `freedom-list.md` | `30117649e21e57c3899407e3012cb3d441ec034b6ebb165f5ad242f2f3565d6f` | `d0e5daca56ac4a3a79aa0c7df9a221090deae378254e981a2a073841402640cf` | 归档件 |
| `input-list.md` | `input-list.md` | `2277b0b1de6287ed1865ddb90227469beaa228cbcaf991b492007fb2b6f9ebf3` | `507e4aca55212116b6619304c0efccec681e63f049ec897ec313b63a0fe800da` | 归档件 |

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 10225 | 起跑消息原文（逐字） |
| `01-design/01-design-plan.md` | 44335 | ① 三缺口实现方案书 |
| `02-stop1/02-stop1-candidates.md` | 4437 | 停点 1 候选与推荐（a–e 与三项子裁定） |
| `02-stop1/02-stop1-ruling-2.md` | 2121 | 第二轮停报处置裁定转录（2026-12-17） |
| `02-stop1/02-stop1-ruling-3.md` | 2516 | M2 终裁转录（2026-12-17） |
| `02-stop1/02-stop1-ruling.md` | 2235 | 停点 1 裁定转录（2026-12-17） |
| `03-verify/tester-report.md` | 17581 | ③ 契约事实核对报告 r1 |
| `04-reviews/05-pre-review-r1.md` | 9443 | ⑤ 预审 r1 报告 |
| `04-reviews/07-cross-review-neon.md` | 11020 | ⑦ 交叉 Neon 复核报告（1 读） |
| `04-reviews/07-re-review-sol-r4.md` | 3273 | ⑦ 主读 Sol r4 发现摘要（1+3 末读） |
| `04-reviews/07-re-review-sol-r5.md` | 1942 | ⑦ 主读 Sol r5 收窄读（额度外、F-17） |
| `04-reviews/07-sol-r5-input.md` | 1866 | ⑦ r5 收窄读输入包 |
| `04-reviews/review-snapshot-r1.md` | 4722 | 审查快照 r1（事实读数） |
| `05-gates/code-changes-r1.diff` | 77387 | r1 快照 diff（留存） |
| `05-gates/code-changes.diff` | 330323 | 终态代码 diff |
| `05-gates/code-hunks-r1.txt` | 10437 | r1 快照 hunk 清单（留存） |
| `05-gates/code-hunks.txt` | 15091 | 终态 hunk 清单 |
| `05-gates/code-revision-hashes-r1-stale.md` | 6298 | r1 快照哈希表（留存） |
| `05-gates/code-revision-hashes.md` | 7011 | 终态逐文件改前/改后 SHA256 |
| `05-gates/gate-baseline-ci.txt` | 5006 | 步骤 0 ci 基线 |
| `05-gates/gate-baseline-index.txt` | 4038 | 步骤 0 index 基线 |
| `05-gates/gate-baseline-tree.txt` | 4042 | 步骤 0 tree 基线 |
| `05-gates/gate-final-ci.txt` | 5006 | 终态 ci 门禁读数 |
| `05-gates/gate-final-index.txt` | 7210 | 终态 index 门禁读数 |
| `05-gates/gate-final-tree.txt` | 7213 | 终态 tree 门禁读数 |
| `05-gates/gate-index-pre-review.txt` | 4268 | 审查前 index 门禁读数 |
| `05-gates/gate-tree-pre-review.txt` | 4139 | 审查前 tree 门禁读数 |
| `05-gates/gate-tree-stop.txt` | 4139 | 停报时 tree 门禁读数 |
| `05-gates/local-validation-run1-flake.txt` | 2821 | ④ 本地验证 run 1（环境 flake 留存） |
| `05-gates/local-validation-run2-flake.txt` | 2400 | ④ 本地验证 run 2（环境 flake 留存） |
| `05-gates/local-validation.txt` | 2258 | ④ 本地验证终次读数 |
| `05-gates/selftest-baseline.txt` | 83298 | 步骤 0 门禁自测基线 |
| `05-gates/selftest-final.txt` | 83298 | 终态门禁自测（849/849） |
| `05-gates/tmp-tree.txt` | 4136 | tmp 目录 tree 门禁读数 |
| `06-dispatch-receipts/01-design.json` | 426 | 派单回执：01-design |
| `06-dispatch-receipts/02-implement-fix1.json` | 341 | 派单回执：02-implement-fix1 |
| `06-dispatch-receipts/02-implement-fix2.json` | 380 | 派单回执：02-implement-fix2 |
| `06-dispatch-receipts/02-implement-fix3.json` | 432 | 派单回执：02-implement-fix3 |
| `06-dispatch-receipts/02-implement-fix4.json` | 433 | 派单回执：02-implement-fix4 |
| `06-dispatch-receipts/02-implement-fix5.json` | 465 | 派单回执：02-implement-fix5 |
| `06-dispatch-receipts/02-implement-fix6.json` | 411 | 派单回执：02-implement-fix6 |
| `06-dispatch-receipts/02-implement-fix7.json` | 423 | 派单回执：02-implement-fix7 |
| `06-dispatch-receipts/02-implement-fix8-m2.json` | 468 | 派单回执：02-implement-fix8-m2 |
| `06-dispatch-receipts/02-implement-fix9-dc-gate.json` | 455 | 派单回执：02-implement-fix9-dc-gate |
| `06-dispatch-receipts/02-implement.json` | 386 | 派单回执：02-implement |
| `06-dispatch-receipts/03-verify-r2.json` | 299 | 派单回执：03-verify-r2 |
| `06-dispatch-receipts/03-verify-r3.json` | 348 | 派单回执：03-verify-r3 |
| `06-dispatch-receipts/03-verify-r4.json` | 283 | 派单回执：03-verify-r4 |
| `06-dispatch-receipts/03-verify.json` | 389 | 派单回执：03-verify |
| `06-dispatch-receipts/05-pre-review-r1.json` | 327 | 派单回执：05-pre-review-r1 |
| `06-dispatch-receipts/05-pre-review-r2.json` | 321 | 派单回执：05-pre-review-r2 |
| `06-dispatch-receipts/06-glm-batch1.json` | 269 | 派单回执：06-glm-batch1 |
| `06-dispatch-receipts/06-glm-batch2.json` | 226 | 派单回执：06-glm-batch2 |
| `06-dispatch-receipts/06-glm-batch3.json` | 224 | 派单回执：06-glm-batch3 |
| `06-dispatch-receipts/06-independent-scan-r1.json` | 233 | 派单回执：06-independent-scan-r1 |
| `06-dispatch-receipts/06-independent-scan-r2.json` | 348 | 派单回执：06-independent-scan-r2 |
| `06-dispatch-receipts/06-independent-scan-r3.json` | 377 | 派单回执：06-independent-scan-r3 |
| `06-dispatch-receipts/07-blind-review.json` | 281 | 派单回执：07-blind-review |
| `06-dispatch-receipts/07-cross-review-neon.json` | 354 | 派单回执：07-cross-review-neon |
| `06-dispatch-receipts/07-final-review-sol-r1.json` | 280 | 派单回执：07-final-review-sol-r1 |
| `06-dispatch-receipts/07-re-review-sol-r2.json` | 404 | 派单回执：07-re-review-sol-r2 |
| `06-dispatch-receipts/07-re-review-sol-r3.json` | 403 | 派单回执：07-re-review-sol-r3 |
| `06-dispatch-receipts/07-re-review-sol-r4.json` | 434 | 派单回执：07-re-review-sol-r4 |
| `06-dispatch-receipts/07-re-review-sol-r5.json` | 389 | 派单回执：07-re-review-sol-r5 |
| `06-dispatch-receipts/08a-documenter.json` | 313 | 派单回执：08a-documenter |
| `06-dispatch-receipts/08b-documenter.json` | 330 | 派单回执：08b-documenter |
| `freedom-list.md` | 2228 | 自由度清单（含 F-17） |
| `input-list.md` | 1860 | 输入清单 |

## 未入库文件清单

- `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/` 下的过程脚本（`run-local-validation.ps1`、`make-scope-evidence.js`、`make-scope-evidence-v2.js`、`fix-ledger.js`、`refresh-pack.js`、`regen-sums.js`、`verify-pack.js`）与 `06-report/`（报告内容已落 `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md`）不归档，⑧c 后清除。
