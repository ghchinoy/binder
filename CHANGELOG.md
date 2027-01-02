# Changelog

## [0.11.1](https://github.com/ghchinoy/binder/compare/v0.11.0...v0.11.1) (2027-01-02)


### Bug Fixes

* **deps:** bump Go to 1.27.5, resolve domutils CVEs, and pin CI Node 22.23.4 ([90ae6d1](https://github.com/ghchinoy/binder/commit/90ae6d1cf5cc0566d591333732a0c98dfc66b220))
* **okf:** harden YAML alias expansion, gate supersession on deprecated status, and align validator codes ([b2df280](https://github.com/ghchinoy/binder/commit/b2df2803787c383ed92c97ce2bff92d5ec990d11))


### Build System

* bump the go-dependencies group across 1 directory with 3 updates ([#269](https://github.com/ghchinoy/binder/issues/269)) ([6ae8f63](https://github.com/ghchinoy/binder/commit/6ae8f6322e4e026a94fba222ae477390b3a944a4))
* **deps:** override css-what &gt;= 8.1.0 to resolve Dependabot alerts [#61](https://github.com/ghchinoy/binder/issues/61)-[#63](https://github.com/ghchinoy/binder/issues/63) ([8a77bf5](https://github.com/ghchinoy/binder/commit/8a77bf53e3c3e222af5c7e4ad8e17f3deb25724c))


### Continuous Integration

* bump the github-actions group across 1 directory with 2 updates ([#271](https://github.com/ghchinoy/binder/issues/271)) ([892f340](https://github.com/ghchinoy/binder/commit/892f340b12a43952956f49961d5173decb287b03))
* bump the github-actions group with 2 updates ([#274](https://github.com/ghchinoy/binder/issues/274)) ([241be3b](https://github.com/ghchinoy/binder/commit/241be3bd15d414ec582f79c7a8debefdbc667045))


### Documentation

* add vision and upstream OKF boundary principles, update okf interop docs ([0ddad4a](https://github.com/ghchinoy/binder/commit/0ddad4aa33e0153d60035c77c9da43cd5497971f))
* refresh transcript version literals for v0.11.0 ([baf023a](https://github.com/ghchinoy/binder/commit/baf023ad720c7be0bfa9b0a47b1584743dfabbba))

## [0.11.0](https://github.com/ghchinoy/binder/compare/v0.10.0...v0.11.0) (2026-12-12)


### Features

* **fs:** confine bundle walks and reads with stdlib os.OpenRoot ([7f86aca](https://github.com/ghchinoy/binder/commit/7f86aca8db4f767879be22bd03e883e35f63612b))
* **validate:** add upstream W108 footnote, W116 license/path-field, and W118 log-order advisories ([7801bbe](https://github.com/ghchinoy/binder/commit/7801bbe20418093b4f93060d54c261860a3b0124))
* **validate:** emit upstream finding codes and line numbers, add superseded_by chain walker, and tighten external computation checks ([ad883c7](https://github.com/ghchinoy/binder/commit/ad883c7ea9d5646e85d209ce72e77404da98bf59))
* **yaml:** switch to go.yaml.in/yaml/v3 and enforce E007 duplicate-key and nesting-depth checks ([9e3e905](https://github.com/ghchinoy/binder/commit/9e3e9053b86ec6aa3c46196b7d45162a1e57a655))


### Bug Fixes

* **validate:** advise when Attested Computation executor.receipt is missing or not a list (§10.2) ([49bf5ca](https://github.com/ghchinoy/binder/commit/49bf5ca1f9e6d02fa546db6ae63205b4121bd206))


### Documentation

* **plugin:** align okf-convert v1.3.0 and README with OKF v0.3 upstream skills and okf-migrate ([77ca6fa](https://github.com/ghchinoy/binder/commit/77ca6fad6d5f6528ab64b8f5d014198ae3b031ff))
* refresh transcript version literals for v0.10.0 ([37f9e84](https://github.com/ghchinoy/binder/commit/37f9e84e980edc1493a6b90952c68cee598f7bf3))
* **site:** update Starlight site, root CLI help, and concept docs from OKF v0.2 to v0.3 ([41826ed](https://github.com/ghchinoy/binder/commit/41826edbf4d14ed616a4233ab1ea37db31d6ac3a))

## [0.10.0](https://github.com/ghchinoy/binder/compare/v0.9.1...v0.10.0) (2026-11-29)


### Features

* add OKF v0.3 support, §8/§9 reserved-file validation, §6.4 path-field edges, astro-okf parity, and upstream spec watch ([#94](https://github.com/ghchinoy/binder/issues/94)) ([404b146](https://github.com/ghchinoy/binder/commit/404b14695a2910277ed3fe46d437f6194996b373))


### Build System

* bump pflag v1.1.0, goldmark v1.8.7, genai v1.77.0 and regenerate command docs ([6388f0b](https://github.com/ghchinoy/binder/commit/6388f0b81bc9b3c3e45f5f37828d6bbefb10d7c5))


### Continuous Integration

* bump actions/setup-go ([#264](https://github.com/ghchinoy/binder/issues/264)) ([91b8eb9](https://github.com/ghchinoy/binder/commit/91b8eb968df5f114f7cd2945e2832c88629685e8))
* bump astro from 7.4.2 to 7.4.13 ([#263](https://github.com/ghchinoy/binder/issues/263)) ([07b64f1](https://github.com/ghchinoy/binder/commit/07b64f1b588cd06af184663bbd4ebd8bbaaa4af3))

## [0.9.1](https://github.com/ghchinoy/binder/compare/v0.9.0...v0.9.1) (2026-10-28)


### Documentation

* refresh version transcripts for v0.9.0 ([#257](https://github.com/ghchinoy/binder/issues/257)) ([cf45fd4](https://github.com/ghchinoy/binder/commit/cf45fd42704c4c9e4f0b33ec43953135ebf17d8d))

## [0.9.0](https://github.com/ghchinoy/binder/compare/v0.8.0...v0.9.0) (2026-10-26)


### Features

* **review:** accept spec tiers and report shortfall reasons ([#248](https://github.com/ghchinoy/binder/issues/248)) ([2c145af](https://github.com/ghchinoy/binder/commit/2c145af9f5e44d3dad822def16e366821984f253))


### Bug Fixes

* resolve reserved links, dot-dirs, duplicate edges & add docs ([#254](https://github.com/ghchinoy/binder/issues/254)) ([2da2d61](https://github.com/ghchinoy/binder/commit/2da2d614836934df51ea69c793ce8a8068402b3d)), closes [#251](https://github.com/ghchinoy/binder/issues/251) [#252](https://github.com/ghchinoy/binder/issues/252) [#253](https://github.com/ghchinoy/binder/issues/253)


### Code Refactoring

* apply go-readability across walk, graph & tests ([#255](https://github.com/ghchinoy/binder/issues/255)) ([a3d01e6](https://github.com/ghchinoy/binder/commit/a3d01e6f3fc0edd2959fd53e06da6328f67f8cfa))


### Build System

* bump vite from 8.2.2 to 8.3.5 ([#249](https://github.com/ghchinoy/binder/issues/249)) ([68275a3](https://github.com/ghchinoy/binder/commit/68275a3b985cb83ecea4c475e71a4ab89396891c))


### Documentation

* apply technical-post-editorial polish & update versions ([#256](https://github.com/ghchinoy/binder/issues/256)) ([73fa4d5](https://github.com/ghchinoy/binder/commit/73fa4d5213842dcac6045e596f6e59734b92a6fd))
* **readme:** refine pitch, deduplicate normalization bounds, and align with editorial & README rubrics ([0876fe1](https://github.com/ghchinoy/binder/commit/0876fe193a41fb8161db04e7a13a1137373f428c))
* refresh version transcripts for v0.8.0 ([cbcb468](https://github.com/ghchinoy/binder/commit/cbcb4685aab737eb97b8a4420f72f846194cd8f1))
* update tutorial, concepts, and okf-convert plugin (v1.1.0) for v0.8.0 and editorial house style ([1c0dfb7](https://github.com/ghchinoy/binder/commit/1c0dfb7c1274809d18796dfec2316416cef6a073))

## [0.8.0](https://github.com/ghchinoy/binder/compare/v0.7.0...v0.8.0) (2026-10-18)


### Features

* **trust:** advise on missing verified[].at and add --require-tier ([#243](https://github.com/ghchinoy/binder/issues/243)) ([#244](https://github.com/ghchinoy/binder/issues/244)) ([b54bdb9](https://github.com/ghchinoy/binder/commit/b54bdb97b12b59f4d3ec45d3dfb9d19fe75f8a2d))


### Bug Fixes

* dedup verified stamps by actor, warn when linting a bundle, and mask indented code in HeadingSlugs ([#68](https://github.com/ghchinoy/binder/issues/68), [#96](https://github.com/ghchinoy/binder/issues/96), [#134](https://github.com/ghchinoy/binder/issues/134)) ([e200b24](https://github.com/ghchinoy/binder/commit/e200b24c7090bf30dcb0894106a5df3c9237ddc4))
* resolve backlog batch (Unicode slugs, multi-line flow colonspace, [#175](https://github.com/ghchinoy/binder/issues/175) conformance, wrapper fixture, config/envelope docs) ([#61](https://github.com/ghchinoy/binder/issues/61), [#63](https://github.com/ghchinoy/binder/issues/63), [#85](https://github.com/ghchinoy/binder/issues/85), [#86](https://github.com/ghchinoy/binder/issues/86), [#120](https://github.com/ghchinoy/binder/issues/120), [#175](https://github.com/ghchinoy/binder/issues/175), [#194](https://github.com/ghchinoy/binder/issues/194), [#206](https://github.com/ghchinoy/binder/issues/206), [#213](https://github.com/ghchinoy/binder/issues/213)) ([e91f703](https://github.com/ghchinoy/binder/commit/e91f7031e6ece456c38d9739c469429e5d572968))


### Build System

* bump the go-dependencies group with 5 updates ([#245](https://github.com/ghchinoy/binder/issues/245)) ([224cfa2](https://github.com/ghchinoy/binder/commit/224cfa2e836299cf8693ab29a857a7e77b3d3b7a))


### Continuous Integration

* bump actions/deploy-pages from 4.0.5 to 5.0.1 ([fbef987](https://github.com/ghchinoy/binder/commit/fbef987f2ff7cbfbf4ae5ba32a2ff0ee222fece3))
* bump actions/setup-go from 5.6.0 to 7.0.0 ([793f9c4](https://github.com/ghchinoy/binder/commit/793f9c4096a8e71049fd86930a794982dabc7e7b))
* bump actions/setup-node from 4.4.0 to 7.1.0 ([e016efe](https://github.com/ghchinoy/binder/commit/e016efec8d16a8afa5d4db3413bbbbeede70ae2d))
* bump googleapis/release-please-action from 4.4.1 to 5.0.0 ([035f356](https://github.com/ghchinoy/binder/commit/035f3569893dd2bfde733ebde541aada1d09ba2c))
* bump goreleaser/goreleaser-action ([a8b0c67](https://github.com/ghchinoy/binder/commit/a8b0c679ad3b17f54066469c873ea9aa3a75f9ea))


### Documentation

* document pkg/binder, pkg/okfproto, and ISO 8601 datetime support across README, guide, and Astro site ([7a59a3f](https://github.com/ghchinoy/binder/commit/7a59a3f63d034d40e5808491dbe836922d371613))
* refresh version transcripts for v0.7.0 ([ee11df5](https://github.com/ghchinoy/binder/commit/ee11df5dc56fb854d7a1201cd4181c82652bf8f5))

## [0.7.0](https://github.com/ghchinoy/binder/compare/v0.6.0...v0.7.0) (2026-10-17)


### Features

* **okfproto:** add pkg/okfproto bridge to ghchinoy/okf-proto and infer folder rules ([95192fa](https://github.com/ghchinoy/binder/commit/95192fa915d5161a8fe568e41cbe098d1bd5b53d))


### Code Refactoring

* apply Go readability improvements (strings.Cut, deduplicate parseKVPairs, t.Context, cmp.Diff) ([f6ff3ae](https://github.com/ghchinoy/binder/commit/f6ff3ae3c0c6c1b5844b7d30b0f6764936748817))


### Documentation

* **examples:** add examples/proto hybrid Protobuf + OKF knowledge graph showcase ([0884c00](https://github.com/ghchinoy/binder/commit/0884c00fee6b05f805dce1818ed8d26559525b55))
* refresh version transcripts for v0.6.0 ([e198276](https://github.com/ghchinoy/binder/commit/e198276e1598c0cc667e864dd80348a58a589dc9))

## [0.6.0](https://github.com/ghchinoy/binder/compare/v0.5.3...v0.6.0) (2026-10-17)


### Features

* **binder:** Phase 1 vertical slice — lint on the shared service core ([#223](https://github.com/ghchinoy/binder/issues/223)) ([27c772a](https://github.com/ghchinoy/binder/commit/27c772a22be52eb91db45c41bc6a43a00025b301))
* **binder:** Phase 2 read-side capabilities on service core ([#225](https://github.com/ghchinoy/binder/issues/225)) ([7ebd020](https://github.com/ghchinoy/binder/commit/7ebd0209bda94a2eff6bbb3e5ad673ef1084d9ed))
* **binder:** Phase 3 — convert/enrich/index on the shared service core ([#226](https://github.com/ghchinoy/binder/issues/226)) ([6e14237](https://github.com/ghchinoy/binder/commit/6e14237f51b3c1568f76a6993c5db7c07774f28a))
* **binder:** Phase 4 — infer + config on the shared service ([#224](https://github.com/ghchinoy/binder/issues/224)) ([3a94eef](https://github.com/ghchinoy/binder/commit/3a94eef7e6d5b04700f51f1f1c3a2861da64e98b))
* **lint:** advise on unquoted colon-space frontmatter scalars ([#93](https://github.com/ghchinoy/binder/issues/93)) ([#190](https://github.com/ghchinoy/binder/issues/190)) ([e2eb7b2](https://github.com/ghchinoy/binder/commit/e2eb7b276043996fa362168a2cb36f991d4e73ab))
* **okf:** support ISO 8601 datetime timestamps and bump okf interop to v0.5.0 ([8590e09](https://github.com/ghchinoy/binder/commit/8590e09a4edbef29441f8a0de4df0c4f35799d8f))
* **pkg:** publish curated surface under pkg/ and narrow okf ([#228](https://github.com/ghchinoy/binder/issues/228)) ([47adefd](https://github.com/ghchinoy/binder/commit/47adefdb4798d06b46bb11ea139dd3bf97f7c0c3))


### Bug Fixes

* **ci:** exempt release PRs from the docs-impact gate ([#188](https://github.com/ghchinoy/binder/issues/188)) ([b8e7316](https://github.com/ghchinoy/binder/commit/b8e73160831f90353243d2ceb898527216e15bed))
* **cli:** derive the actor exemplar from the live version ([#60](https://github.com/ghchinoy/binder/issues/60)) ([#196](https://github.com/ghchinoy/binder/issues/196)) ([203fd9f](https://github.com/ghchinoy/binder/commit/203fd9fae721434c599f090a06402c818388a296))
* **okf:** keep inter-entry lines when appending a verified stamp ([#189](https://github.com/ghchinoy/binder/issues/189)) ([1e82072](https://github.com/ghchinoy/binder/commit/1e8207288836c5345955df31c9892821ae0ee195))
* **okf:** reject cyclic YAML aliases, preserve leading sequence trivia, and add OrderedMap.Delete ([#191](https://github.com/ghchinoy/binder/issues/191), [#198](https://github.com/ghchinoy/binder/issues/198), [#230](https://github.com/ghchinoy/binder/issues/230)) ([3f4780d](https://github.com/ghchinoy/binder/commit/3f4780dd8f3d5c8a336c78e3bc52663d922f0f14))
* **plugins:** regenerate transcript version literals for v0.5.3 ([#183](https://github.com/ghchinoy/binder/issues/183)) ([8a0a83e](https://github.com/ghchinoy/binder/commit/8a0a83ec854cb60a8df95fb8f272f2b89557bc58))


### Continuous Integration

* add Dependabot github-actions ecosystem for SHA pin bumps ([#187](https://github.com/ghchinoy/binder/issues/187)) ([2b1436b](https://github.com/ghchinoy/binder/commit/2b1436be1fbb4dfd0715af5bef321c7cec33e83b))
* bump actions/checkout from 4.4.0 to 7.0.1 ([64d6968](https://github.com/ghchinoy/binder/commit/64d69680ac278c3f48ec3e8e6dc7c762d6e95044))
* bump actions/configure-pages from 5.0.0 to 6.0.0 ([440f47b](https://github.com/ghchinoy/binder/commit/440f47b5253dde0887506f2d098cc7473ad05cef))
* bump actions/setup-python from 5.6.0 to 7.0.0 ([da78bd6](https://github.com/ghchinoy/binder/commit/da78bd6bfcde6349c7b9b52e0600140f0d6104f3))
* bump actions/upload-pages-artifact from 3.0.1 to 5.0.0 ([af5f909](https://github.com/ghchinoy/binder/commit/af5f909f8ea7b879becfc2ef2c96f1e8d4dda99c))
* bump goreleaser/goreleaser-action from 6.4.0 to 7.2.3 ([ce82ad4](https://github.com/ghchinoy/binder/commit/ce82ad4968f64bc81a5cc2dc607b7c3591e0ab13))
* extend transcript version gate to docs/ and README ([#193](https://github.com/ghchinoy/binder/issues/193)) ([d9a6191](https://github.com/ghchinoy/binder/commit/d9a6191d764f9120bafff22232f3bf7e8fc17188))
* pin GitHub Actions by commit SHA ([#180](https://github.com/ghchinoy/binder/issues/180)) ([0066e2a](https://github.com/ghchinoy/binder/commit/0066e2ad403a9d693061bd955b3ed393a2ea000d))


### Documentation

* correct the YAML gloss on the colon-space contract comment ([#205](https://github.com/ghchinoy/binder/issues/205)) ([6ac4de0](https://github.com/ghchinoy/binder/commit/6ac4de00a65eb755fd1da28934940edacf9f1d7c))
* delete the false multi-line flow mechanism claim ([#214](https://github.com/ghchinoy/binder/issues/214)) ([537f79f](https://github.com/ghchinoy/binder/commit/537f79f57956dbb8b22e88241365fcfb8414c815)), closes [#212](https://github.com/ghchinoy/binder/issues/212)
* fix lone-CR bound pointers, colon-space YAML gloss, and ci.yml check label ([#195](https://github.com/ghchinoy/binder/issues/195), [#210](https://github.com/ghchinoy/binder/issues/210), [#222](https://github.com/ghchinoy/binder/issues/222)) ([e278cc1](https://github.com/ghchinoy/binder/commit/e278cc11245cfc0f07605848e0db9df79a047323))
* re-point OKF spec references to open-knowledge-format ([#186](https://github.com/ghchinoy/binder/issues/186)) ([80a9999](https://github.com/ghchinoy/binder/commit/80a99996b2704373f098aab49693f61b744b9c43))
* restore the differential-validation claim to the README ([#192](https://github.com/ghchinoy/binder/issues/192)) ([5467b48](https://github.com/ghchinoy/binder/commit/5467b4888336d344d4fc240058a8f15693dc9b5d)), closes [#100](https://github.com/ghchinoy/binder/issues/100)
* state the detector's trigger, not a false YAML rule ([#208](https://github.com/ghchinoy/binder/issues/208)) ([b8d0430](https://github.com/ghchinoy/binder/commit/b8d043088f199ae30287da78b90d31bb5c2831b5))

## [0.5.3](https://github.com/ghchinoy/binder/compare/v0.5.2...v0.5.3) (2026-08-31)


### Bug Fixes

* **plugindocs:** batch driftgate accuracy — [#172](https://github.com/ghchinoy/binder/issues/172) (over-report) [+ [#169](https://github.com/ghchinoy/binder/issues/169) to follow] ([#173](https://github.com/ghchinoy/binder/issues/173)) ([0ff0911](https://github.com/ghchinoy/binder/commit/0ff091106a7e9a45fd62a561968558394e366645))

## [0.5.2](https://github.com/ghchinoy/binder/compare/v0.5.1...v0.5.2) (2026-08-25)


### Bug Fixes

* **#106:** correct plugins/ JSON drift + add the missing derived-doc gate ([#166](https://github.com/ghchinoy/binder/issues/166)) ([06b1b71](https://github.com/ghchinoy/binder/commit/06b1b71ae16c949d8c47f4cefddeec00d2089752))
* **#89:** plugin-validate parses frontmatter with a real YAML parser and fails closed ([#165](https://github.com/ghchinoy/binder/issues/165)) ([481a58b](https://github.com/ghchinoy/binder/commit/481a58b9155a264b9450e791da1eae3cb7e5ad22))
* **bundle:** recover & disclose unparseable concepts and stop scraping root okf_version ([#161](https://github.com/ghchinoy/binder/issues/161), [#163](https://github.com/ghchinoy/binder/issues/163)) ([#168](https://github.com/ghchinoy/binder/issues/168)) ([85205b8](https://github.com/ghchinoy/binder/commit/85205b882f338e9fa6aae0391bb53f97d382c35d))
* stop citing/deriving from frontmatter that never parsed ([#162](https://github.com/ghchinoy/binder/issues/162), [#164](https://github.com/ghchinoy/binder/issues/164)) ([#167](https://github.com/ghchinoy/binder/issues/167)) ([f7dfc31](https://github.com/ghchinoy/binder/commit/f7dfc31d3c646e1b0cfc0bf5fd42a1624f43b55a))

## [0.5.1](https://github.com/ghchinoy/binder/compare/v0.5.0...v0.5.1) (2026-08-21)


### Bug Fixes

* **enrich:** stop --strict gating on the normalization advisory ([f300710](https://github.com/ghchinoy/binder/commit/f300710e1b775378f000cdcc16ab3a7ced453763))
* state all three enrich --strict gates, deploy docs on main ([#160](https://github.com/ghchinoy/binder/issues/160)) ([114cf1f](https://github.com/ghchinoy/binder/commit/114cf1f54034371724c7527e72f2e45cc356315c))


### Code Refactoring

* demote byte-faithfulness to an internal detail ([#153](https://github.com/ghchinoy/binder/issues/153)) ([285589b](https://github.com/ghchinoy/binder/commit/285589b8e7917cab8a4046b8440809bd76d78b54))


### Documentation

* correct enrich --strict advisory and gating claims ([#159](https://github.com/ghchinoy/binder/issues/159)) ([1a400aa](https://github.com/ghchinoy/binder/commit/1a400aa8443588a15668e6ab29aff8f74609becd))
* demote byte-faithfulness to an internal detail ([#158](https://github.com/ghchinoy/binder/issues/158)) ([6813222](https://github.com/ghchinoy/binder/commit/6813222c614c4ad400da0daeb5c1b16f6e2fed43))
* replace em-dash asides and filler adverbs in prose ([#151](https://github.com/ghchinoy/binder/issues/151)) ([30f109f](https://github.com/ghchinoy/binder/commit/30f109fb87593e2b3eb35f7a62fc9369ed8531a3))
* retire the recognised-fence and this-not-that tells ([#156](https://github.com/ghchinoy/binder/issues/156)) ([0ba3d49](https://github.com/ghchinoy/binder/commit/0ba3d499151b5cfec80989d756b923852c1992a4))

## [0.5.0](https://github.com/ghchinoy/binder/compare/v0.4.0...v0.5.0) (2026-08-21)


### Features

* **docs:** generate command reference from Cobra with drift gate ([#145](https://github.com/ghchinoy/binder/issues/145)) ([f7d6d01](https://github.com/ghchinoy/binder/commit/f7d6d01885545971ffc6014dff50f3b320627662))
* **site:** brand theme, homepage, and command reference nav ([#147](https://github.com/ghchinoy/binder/issues/147)) ([fe0ae1c](https://github.com/ghchinoy/binder/commit/fe0ae1c502038763970097a9bc5c4fb24d2bd64a))
* **site:** build-time version display and guardrail tests ([85c5e08](https://github.com/ghchinoy/binder/commit/85c5e0838060bceacd073b3357a09eaeb17dc8c7))
* **site:** full docs IA, concept pages, and asset sync ([#146](https://github.com/ghchinoy/binder/issues/146)) ([c110cc4](https://github.com/ghchinoy/binder/commit/c110cc43c5e710f99663259e70adbf6dd81019e7))
* **site:** scaffold Starlight site with one-doc vertical slice ([#143](https://github.com/ghchinoy/binder/issues/143)) ([ed91e68](https://github.com/ghchinoy/binder/commit/ed91e6813f2bb3b22703a5af6512e3157918981d))


### Bug Fixes

* **site:** resolve cross-page anchors and tighten fabrication gate ([4d22250](https://github.com/ghchinoy/binder/commit/4d222500ef624fe90d2549414e432b5ba24e6fc7))


### Continuous Integration

* **docs:** self-enable Pages via configure-pages enablement ([81e07db](https://github.com/ghchinoy/binder/commit/81e07db385b6890acf4795c865ff61a670ba14f7))

## [0.4.0](https://github.com/ghchinoy/binder/compare/v0.3.3...v0.4.0) (2026-08-18)


### Features

* add binder project offline property-graph DDL command ([#138](https://github.com/ghchinoy/binder/issues/138)) ([87f4779](https://github.com/ghchinoy/binder/commit/87f4779d6abbb14ceb87aa9fa1a584dc3b94d333)), closes [#35](https://github.com/ghchinoy/binder/issues/35)
* add NodeVerified provenance table and derivation view ([0d760ce](https://github.com/ghchinoy/binder/commit/0d760ce85436258294d0b670fb776f3adb341a8c))
* emit binder project loader row data + LOAD statements ([2ecd871](https://github.com/ghchinoy/binder/commit/2ecd871d0b284c86e43243a6c03a20cea1b274af))


### Bug Fixes

* recognise BOM/lone-CR frontmatter fences ([#124](https://github.com/ghchinoy/binder/issues/124)) ([769baf0](https://github.com/ghchinoy/binder/commit/769baf057b6eaca08805590567474b8176e34a6d))


### Documentation

* ground absolute safety and idempotence claims, add fifth residual bound ([#136](https://github.com/ghchinoy/binder/issues/136)) ([06ff510](https://github.com/ghchinoy/binder/commit/06ff5105d1ab302a2faebd618c0de9e59ac2e8c8))

## [0.3.3](https://github.com/ghchinoy/binder/compare/v0.3.2...v0.3.3) (2026-08-17)


### Bug Fixes

* correct block-scalar span undercount in frontmatter splice ([188372a](https://github.com/ghchinoy/binder/commit/188372ad1f83c4fa190be279950fd5775c85f56d))
* preserve all keys when frontmatter contains a lone CR ([#129](https://github.com/ghchinoy/binder/issues/129)) ([c6d1241](https://github.com/ghchinoy/binder/commit/c6d12416b11893a2a7b64df72b7208378eddbfd9)), closes [#123](https://github.com/ghchinoy/binder/issues/123)

## [0.3.2](https://github.com/ghchinoy/binder/compare/v0.3.1...v0.3.2) (2026-08-17)


### Bug Fixes

* preserve flow/map append entries; fix multi-line flow ([#119](https://github.com/ghchinoy/binder/issues/119)) ([a8ba6f8](https://github.com/ghchinoy/binder/commit/a8ba6f8020b1d6dcd20142bcdc123f93b04afc50))
* require explicit verifier to write verified stamp ([#118](https://github.com/ghchinoy/binder/issues/118)) ([fc3c8c9](https://github.com/ghchinoy/binder/commit/fc3c8c9bffdbff18bf391279807820c836ef0c13))


### Documentation

* bound preservation claims disproven by [#124](https://github.com/ghchinoy/binder/issues/124) ([#125](https://github.com/ghchinoy/binder/issues/125)) ([f3adcb8](https://github.com/ghchinoy/binder/commit/f3adcb8f840f5559d7d33e394b39efd53e37b19b))

## [0.3.1](https://github.com/ghchinoy/binder/compare/v0.3.0...v0.3.1) (2026-08-16)


### Bug Fixes

* key docs-impact gate on option text and declare bound ([#116](https://github.com/ghchinoy/binder/issues/116)) ([2548cf7](https://github.com/ghchinoy/binder/commit/2548cf7c6b29d11704334cf86a0f5087d3c8802b))
* preserve unchanged pre-existing keys byte-for-byte ([427503e](https://github.com/ghchinoy/binder/commit/427503e40b224d270a5d5a27eb2afb9cb99161c8))
* quote SKILL.md description so frontmatter is valid YAML ([#90](https://github.com/ghchinoy/binder/issues/90)) ([568b3c6](https://github.com/ghchinoy/binder/commit/568b3c608b8a6247d85816daabec03fbdf7bd093)), closes [#88](https://github.com/ghchinoy/binder/issues/88)
* stop code-region stray bracket from swallowing next link ([#117](https://github.com/ghchinoy/binder/issues/117)) ([8d47111](https://github.com/ghchinoy/binder/commit/8d4711168ecdecc88648c3f745c8292a996d2657))


### Continuous Integration

* enforce PR template docs-impact field ([#108](https://github.com/ghchinoy/binder/issues/108)) ([6bf1f0d](https://github.com/ghchinoy/binder/commit/6bf1f0db9178073b2724cf81f96e0e4d88e7f3b9))


### Documentation

* add in-memory labeled property graph primer ([#110](https://github.com/ghchinoy/binder/issues/110)) ([31769de](https://github.com/ghchinoy/binder/commit/31769deab3972ebc8f2cfc8e36a3bdc40784d99f))
* add okf cross-check step to tutorial, de-jargon pass ([#105](https://github.com/ghchinoy/binder/issues/105)) ([57579cb](https://github.com/ghchinoy/binder/commit/57579cb991300258900fb7b355a693bf82c45117))
* correct anchor slug rules and name which slug is which ([#91](https://github.com/ghchinoy/binder/issues/91)) ([62ea325](https://github.com/ghchinoy/binder/commit/62ea32537d9a554832fdb7e4f22c9f26d200d1da))
* editorial pass on the LPG primer and link it from the guide ([#114](https://github.com/ghchinoy/binder/issues/114)) ([80a8eb6](https://github.com/ghchinoy/binder/commit/80a8eb6516d8cac8562c609ec29d7248c070d2f6))
* fix false trust and contract claims in okf-convert skill ([#112](https://github.com/ghchinoy/binder/issues/112)) ([84116dc](https://github.com/ghchinoy/binder/commit/84116dcd18e9cc8736a6167d9cada555d57afc52))
* focus the README on using binder, not building it ([#98](https://github.com/ghchinoy/binder/issues/98)) ([7e2eb3c](https://github.com/ghchinoy/binder/commit/7e2eb3cb704b10821caf9cc2715a85e8c9ac6bfa))
* record validate's reserved-file scope in guide and tutorial ([#102](https://github.com/ghchinoy/binder/issues/102)) ([23a82a3](https://github.com/ghchinoy/binder/commit/23a82a300bc29226c773f6417ad14b231bebfd77)), closes [#97](https://github.com/ghchinoy/binder/issues/97)
* tidy download v-note and mark JSON output agent-ready ([#107](https://github.com/ghchinoy/binder/issues/107)) ([8ddc8a0](https://github.com/ghchinoy/binder/commit/8ddc8a06a9970c1cb611caf6b2569431cf017609))
* trim README to quickstart, rehome MCP parity to guide ([#111](https://github.com/ghchinoy/binder/issues/111)) ([b10b9ab](https://github.com/ghchinoy/binder/commit/b10b9ab2f2f3aa51808bae4daf0f312919a7ed4a))

## [0.3.0](https://github.com/ghchinoy/binder/compare/v0.2.1...v0.3.0) (2026-08-16)


### Features

* **convert:** --external-root suppresses advisories for known sibling workspaces ([#25](https://github.com/ghchinoy/binder/issues/25)) ([7c3174f](https://github.com/ghchinoy/binder/commit/7c3174f4709dd89dda2c7e82d2d025d7d2567b74))
* **enrich:** --overwrite-keys refreshes named keys in place, refusing trust keys ([#22](https://github.com/ghchinoy/binder/issues/22)) ([8fcf727](https://github.com/ghchinoy/binder/commit/8fcf727d44d16627b8342a4ecf05ebfa8939ef65))
* **graph:** read-only query_graph MCP tool with five traversal operations ([#33](https://github.com/ghchinoy/binder/issues/33)) ([bb383ae](https://github.com/ghchinoy/binder/commit/bb383ae62792ed9ad73bd3bc06199a1e9e89e822))
* **mcp:** expose external_root on convert and name all seven tools in help ([#62](https://github.com/ghchinoy/binder/issues/62)) ([8ea12b0](https://github.com/ghchinoy/binder/commit/8ea12b0e224d07c9cbfd287e416ff04c9f2ddad5))
* **review:** reclassify entrypoints vs orphans in review and lint ([#24](https://github.com/ghchinoy/binder/issues/24)) ([3546fda](https://github.com/ghchinoy/binder/commit/3546fdab22a69c59e96792b6aa7e6af943753d4c))
* **status:** validate --status-map vocabulary; opt-in canonicalization ([#23](https://github.com/ghchinoy/binder/issues/23)) ([7f4ca6b](https://github.com/ghchinoy/binder/commit/7f4ca6b4c8161b5abf90d61db1a6a20fd8e3f4ea))


### Bug Fixes

* **build:** canonicalize the version stamp to a single no-v form across all install paths ([e9df155](https://github.com/ghchinoy/binder/commit/e9df155f10243e89ff55d76ff4df4df0c887342c))
* **cli:** stop claiming root index.md is a recognized entrypoint ([b98f502](https://github.com/ghchinoy/binder/commit/b98f502fe554ade38bb7c83d718e96a56d346e7d)), closes [#73](https://github.com/ghchinoy/binder/issues/73)
* **cli:** usage errors exit 2 and infer emits stable empty arrays ([8b2083a](https://github.com/ghchinoy/binder/commit/8b2083afc8ca6c160408f4ec9c9384d41a83316c))
* **infer:** write the zero-mapping diagnostic to stderr so stdout stays machine-consumable ([#67](https://github.com/ghchinoy/binder/issues/67)) ([bcba1fd](https://github.com/ghchinoy/binder/commit/bcba1fd2f654e1e1c81a9d5e71d309b8bb50c386))
* keep underscores and hyphen runs in okf heading slugs ([#84](https://github.com/ghchinoy/binder/issues/84)) ([9b34a0f](https://github.com/ghchinoy/binder/commit/9b34a0ffe85f53e7c0e9dc00bd423db137a676c8))
* **lint:** stop electing a root index.md as an entrypoint ([#75](https://github.com/ghchinoy/binder/issues/75)) ([34c9483](https://github.com/ghchinoy/binder/commit/34c9483aa0ee5bc9ef17625c750e3633e8773adf)), closes [#71](https://github.com/ghchinoy/binder/issues/71) [#72](https://github.com/ghchinoy/binder/issues/72)
* make validate disclose unchecked reserved-file scope ([#83](https://github.com/ghchinoy/binder/issues/83)) ([6208383](https://github.com/ghchinoy/binder/commit/62083831b8cc18491561c800ac20d5fa912762c7))


### Documentation

* **clijson:** envelope keys are struct-order, not sorted ([948260e](https://github.com/ghchinoy/binder/commit/948260ef4d8cf215f713d92c572bf6bac5c308eb))
* correct entrypoints label, tutorial claims, MCP parity ([#78](https://github.com/ghchinoy/binder/issues/78)) ([69cd81f](https://github.com/ghchinoy/binder/commit/69cd81fc5664fc686f3164be9a0f66daade17039))
* correct README, tutorial and RELEASING against the shipped v0.3.0 binary ([#65](https://github.com/ghchinoy/binder/issues/65)) ([9df8eaf](https://github.com/ghchinoy/binder/commit/9df8eafe8ff615fd059b085cc1632c17372c57f4))
* **graph:** document the graph surface and ship a graph-format sample ([#36](https://github.com/ghchinoy/binder/issues/36)) ([1fb9284](https://github.com/ghchinoy/binder/commit/1fb928420fd59524b139d998e01a84d1fd946d55))
* **lint:** correct the divergence example in a doc comment ([#81](https://github.com/ghchinoy/binder/issues/81)) ([5bdc3e1](https://github.com/ghchinoy/binder/commit/5bdc3e117dd548dbd62225e1b6a2587f6088c15b))
* **readme:** correct lint/review agreement and root entrypoint claims ([#69](https://github.com/ghchinoy/binder/issues/69)) ([7bad872](https://github.com/ghchinoy/binder/commit/7bad87209ec2ea88e0b384a2d4841675d4834e7d))
* **user-guide:** correct and complete user guide for v0.3.0 ([#70](https://github.com/ghchinoy/binder/issues/70)) ([2293734](https://github.com/ghchinoy/binder/commit/2293734f2c353dfdbbf3d62a08e0931186281315))

## [0.2.1](https://github.com/ghchinoy/binder/compare/v0.2.0...v0.2.1) (2026-08-16)


### Features

* **config:** binder config get, set, unset — persistent settings in ./.binder.yaml, or in the user config with --global ([#47](https://github.com/ghchinoy/binder/issues/47)) ([a5a4eb9](https://github.com/ghchinoy/binder/commit/a5a4eb9cec613ebb8af111715919ce2016f3d1ac))

## [0.2.0](https://github.com/ghchinoy/binder/compare/v0.1.0...v0.2.0) (2026-08-16)


### Features

* **infer:** binder infer — propose type-map from corpus signals ([#38](https://github.com/ghchinoy/binder/issues/38)) ([#43](https://github.com/ghchinoy/binder/issues/43)) ([092a7dc](https://github.com/ghchinoy/binder/commit/092a7dc9bbc747c01b34ed0e335364d890834f62))

## 0.1.0 (2026-08-16)


### Features

* **#13:** --json machine-readable output + stable exit-code contract ([#16](https://github.com/ghchinoy/binder/issues/16)) ([5efa87b](https://github.com/ghchinoy/binder/commit/5efa87b3201f43911ab404015a37aab919ce6184))
* **#14:** okf-convert Agent Skill + Plugin bundle ([#26](https://github.com/ghchinoy/binder/issues/26)) ([341010b](https://github.com/ghchinoy/binder/commit/341010bf7f5140a7bcaec61b37d46ae74606eadd))
* **#15:** binder mcp — stdio MCP server (convert/validate/review/lint/graph) ([#27](https://github.com/ghchinoy/binder/issues/27)) ([b0d0d13](https://github.com/ghchinoy/binder/commit/b0d0d138fa40b66e0b57294c826f4d5fee6e7712))
* **#5:** binder enrich — in-place, frontmatter-only enrichment ([#21](https://github.com/ghchinoy/binder/issues/21)) ([e82566a](https://github.com/ghchinoy/binder/commit/e82566a23d6ef50e1497746d31e766c54bba24ee))
* **#6:** resolve workspace-relative file:// URIs as internal edges ([#17](https://github.com/ghchinoy/binder/issues/17)) ([2d6db9f](https://github.com/ghchinoy/binder/commit/2d6db9f3129f9fb5abdc41c4a4aec28ac753f1d8))
* **#7,#10:** declarative trust/lifecycle flags, binder config, and --strict mode ([#19](https://github.com/ghchinoy/binder/issues/19)) ([b64621c](https://github.com/ghchinoy/binder/commit/b64621ce5dd3bd0c5e35d78214d6db794bd52262))
* **#8:** binder lint — standalone source-corpus linter ([#20](https://github.com/ghchinoy/binder/issues/20)) ([7f00a86](https://github.com/ghchinoy/binder/commit/7f00a86e621405108457d9dbfb73702c0a033770))
* **#9:** type-grouped catalog + backlink/graph synthesis in root index.md ([#18](https://github.com/ghchinoy/binder/issues/18)) ([7993ce0](https://github.com/ghchinoy/binder/commit/7993ce0770bb18b2249e2765cddf9b8f41524b0b))
* **mcp:** add read-only list_graphs graph-introspection tool ([#15](https://github.com/ghchinoy/binder/issues/15) follow-on) ([#32](https://github.com/ghchinoy/binder/issues/32)) ([cd93ec6](https://github.com/ghchinoy/binder/commit/cd93ec6f75e6a89108cb41770fae51e90070e08f))
* native OKF v0.2 codec (yaml.v3 + goldmark); drop factile ([8269ee0](https://github.com/ghchinoy/binder/commit/8269ee09a629f7bacfcb466d5add4c5c09f09171))
* **okf:** shape-validate trust signals as advisories (actor/date/status/sources) ([87c043f](https://github.com/ghchinoy/binder/commit/87c043f604ee14b1ea91b1b2c81246f8ce9f91cc))
* Phase 1 vertical slice — okf model+interfaces, factileadapter, converter, CLI ([d223047](https://github.com/ghchinoy/binder/commit/d223047853dcf2f7c43551f1543c71e0afcdca54))
* Phase 2 relationship extraction, per-dir index, review & graph ([b363dd5](https://github.com/ghchinoy/binder/commit/b363dd57a0d9186690726768127ddc561965ad4e))


### Bug Fixes

* materialize fm-ref edges to body; coherent review of residual wikilinks & unterminated-fence recovery ([98cb0d4](https://github.com/ghchinoy/binder/commit/98cb0d41a330bd99b9f1e161f9044eeae43c4796))
* **native:** preserve nested/list order when stamping frontmatter (R1) ([cadab97](https://github.com/ghchinoy/binder/commit/cadab97bce5545cdd56ce55a4ee893dd50030541))
* never-reject unparseable frontmatter in convert; coherent review broken-link/recovery reporting ([fde7525](https://github.com/ghchinoy/binder/commit/fde752547a8b11baf11932cd8c6e1a0da88e82e5))
* **release:** remove package-name, reset manifest to 0.0.0, pin initial-version 0.1.0 ([#37](https://github.com/ghchinoy/binder/issues/37)) ([a0836d5](https://github.com/ghchinoy/binder/commit/a0836d5a2eb5922325266b153fea598263411028))
* report recovery from an explicit persisted marker, not a body-shape guess ([f200d89](https://github.com/ghchinoy/binder/commit/f200d89fcbbabf4dde1f6d5407edc7797eeeca6b))


### Continuous Integration

* add release pipeline (release-please + goreleaser) ([#30](https://github.com/ghchinoy/binder/issues/30)) ([11a6ac4](https://github.com/ghchinoy/binder/commit/11a6ac44d6f378bc1a31bd1b3131f915c86d91d5))
