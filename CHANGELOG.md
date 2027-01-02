# Changelog

## [0.1.0-alpha.13](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.12...v0.1.0-alpha.13) (2027-01-02)


### Features

* **collections,srs:** add Remove from Study flow, learner-friendly copy, and review fixes ([ce49700](https://github.com/vulpeculaconst/momiji/commit/ce49700df78e8051a99c71f391e6af838b767f61))
* **collections:** add Enroll, status badges, and overflow menu to hub rows ([fe7ede4](https://github.com/vulpeculaconst/momiji/commit/fe7ede496bee6d402fa2fae2b8364ce72bae69ff))
* **ui,collections:** add animated Collapsible primitive and prioritize SRS panel ([6d73b63](https://github.com/vulpeculaconst/momiji/commit/6d73b63f61b7a84ba71b86996e0b1f89b0885a32))
* **ui,react:** add Menu.Item link support and shared collection hooks ([da23693](https://github.com/vulpeculaconst/momiji/commit/da236939abf44cc1f3b54a1548096aaf59337fd2))


### Refactoring

* **collections:** share deck overflow menu and export action ([c2032a1](https://github.com/vulpeculaconst/momiji/commit/c2032a1262fb38e2e2d76021a8f347bee73ae4bc))

## [0.1.0-alpha.12](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.11...v0.1.0-alpha.12) (2026-12-30)


### Features

* **collections:** add portable deck JSON export endpoint ([89562f0](https://github.com/vulpeculaconst/momiji/commit/89562f0ee38713569563a04505e89f5d87c04faa))
* **collections:** add portable deck JSON import endpoint ([10d0f89](https://github.com/vulpeculaconst/momiji/commit/10d0f89f756b7a0e65dfa18f9d194fc4c5d6c8d1))
* **core,react,icons:** add deck import/export client, helpers, hooks, and i18n ([61b4a10](https://github.com/vulpeculaconst/momiji/commit/61b4a10f051d43b9cb1e33d9285ed6e5fe94c934))
* **web:** add deck JSON export action and import dialog ([bd69dce](https://github.com/vulpeculaconst/momiji/commit/bd69dce7fe16866dffcd747c36330212554b1f05))


### Bug Fixes

* **collections,web:** harden import invariants and refine import dialog UX ([e0730bd](https://github.com/vulpeculaconst/momiji/commit/e0730bd29403cbef1364dca2aa473591c25da28d))
* **web:** promote deck Enroll action to header primary CTA ([b5bc159](https://github.com/vulpeculaconst/momiji/commit/b5bc1596e36eab7c81fb9ce0c18752e16c819809))

## [0.1.0-alpha.11](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.10...v0.1.0-alpha.11) (2026-12-29)


### Features

* **richtext:** add callout block node across Go, core, renderer, and editor ([3772fc7](https://github.com/vulpeculaconst/momiji/commit/3772fc765d759da8891c787be2b2790a57a250af))
* **richtext:** add ruby furigana node across Go, core, renderer, and editor ([7c633bb](https://github.com/vulpeculaconst/momiji/commit/7c633bbd26093b6717ff9f7ed58eaf44b3cfe7a0))


### Bug Fixes

* **richtext,web:** resolve Slice 2 review findings ([107d8e4](https://github.com/vulpeculaconst/momiji/commit/107d8e48e436cd80272cea66d7eb1ed06487405a))
* **web:** improve caret contrast and selection clarity in rich-text highlights ([3d54b2e](https://github.com/vulpeculaconst/momiji/commit/3d54b2e2967605bd19cd87e67cab6379bb61ecd3))


### Refactoring

* **richtext,web:** make core specs declarative and modularize RichTextEditor ([e4c8ad6](https://github.com/vulpeculaconst/momiji/commit/e4c8ad6b08346fe48a79fb5f40e14223e4a99f3f))

## [0.1.0-alpha.10](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.9...v0.1.0-alpha.10) (2026-12-29)


### Bug Fixes

* **ci:** split Go lint/test jobs and guard release PR freshness ([f77004e](https://github.com/vulpeculaconst/momiji/commit/f77004eb0a00bca7ff29cceb3b012bb763a12543))
* **web:** emit `popover="manual"` on toasts only when native Popover API is available and add explicit accessible-name spacing in `Tabs`, `EntryRow`, and study chips ([c19d46e](https://github.com/vulpeculaconst/momiji/commit/c19d46e8a1141def200083051e0acfbcb19119fb))


### Dependencies

* **deps:** bump `react-router` from 7.18.7 to 8.5.5 ([15da32f](https://github.com/vulpeculaconst/momiji/commit/15da32f0e2658d4cf7a124a231f3ca6f381b8fcb))
* **deps:** bump `@testing-library/jest-dom` from 6.9.1 to 8.0.0 ([a87d2bd](https://github.com/vulpeculaconst/momiji/commit/a87d2bd949027964a4fee6849d2e646da0c4bbc6))
* **deps:** bump `jsdom` from 26.1.0 to 31.3.0 ([c19d46e](https://github.com/vulpeculaconst/momiji/commit/c19d46e8a1141def200083051e0acfbcb19119fb))

## [0.1.0-alpha.9](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.8...v0.1.0-alpha.9) (2026-12-28)


### Features

* **db:** add 00020_init_srs migration, sqlc queries, and isolation checks ([5f49b14](https://github.com/vulpeculaconst/momiji/commit/5f49b1477b232963ef7a519a5e8b99037c186db4))
* **fsrs:** add go-fsrs/v4 FSRS-6 scheduler adapter and depguard boundary ([9e3236a](https://github.com/vulpeculaconst/momiji/commit/9e3236ae8fe7154f67374f05d1a55b68969a16bf))
* **srs:** add bilingual FSRS guide and locale-aware settings numbers ([f18890f](https://github.com/vulpeculaconst/momiji/commit/f18890f92d8b2b8174fe58fe1a30a36a825cd075))
* **srs:** add core/react SRS API client, domain helpers, hooks, and i18n ([e013924](https://github.com/vulpeculaconst/momiji/commit/e0139243e2ff8d843d92faeb4319e9d8406de0c0))
* **srs:** add FSRS-6 review queue, grading, sibling burying, and card management ([a0446d9](https://github.com/vulpeculaconst/momiji/commit/a0446d9ad6d39566d4496c5f71e94beeefdb9c1c))
* **srs:** add Huma v2 /api/v1/srs endpoints, OpenAPI contract, i18n keys, and integration tests ([8094739](https://github.com/vulpeculaconst/momiji/commit/809473971a54865a9b6beee337bf8c4bafae912c))
* **srs:** add lesson intro, guided stroke trace, learn-check quiz, and graduation ([4f1addb](https://github.com/vulpeculaconst/momiji/commit/4f1addbcf06e0a8c2f5f1f413b8d297ff5892045))
* **srs:** add lesson triage and 3-table lesson session engine ([c42555e](https://github.com/vulpeculaconst/momiji/commit/c42555ed6c8e8a3f40afe297a45577e37a5cbca4))
* **srs:** add prerequisite graph and lesson candidate selection ([7f4f74b](https://github.com/vulpeculaconst/momiji/commit/7f4f74b61af283cff7004e4ac9d2bf640a55acdd))
* **srs:** add settings, deck enrollments, rollover, and coverage summary services ([97f3d2c](https://github.com/vulpeculaconst/momiji/commit/97f3d2caed31b3e19e9528e68a7cdf869df34a65))
* **srs:** add SRS review runner and FSRS settings panel ([c422949](https://github.com/vulpeculaconst/momiji/commit/c422949d8a33fb742f4f97b94fb7aa9a057ce1f3))
* **srs:** add targetFacets to lesson intro DTO and promote SRS icons ([f18275b](https://github.com/vulpeculaconst/momiji/commit/f18275b4f375c739b6511bc232f0d1e8622522ba))
* **srs:** add web SRS home dashboard, deck configure, and lesson picker ([c358678](https://github.com/vulpeculaconst/momiji/commit/c3586782c6223ce65d9936a49736102f987e3b40))
* **srs:** auto-detect initial timezone and add searchable timezone picker ([3a6f04a](https://github.com/vulpeculaconst/momiji/commit/3a6f04ad673e8a51eb9852883ff309d363fb989c))


### Bug Fixes

* **deps:** bump the npm-production group with 3 updates ([b4d1683](https://github.com/vulpeculaconst/momiji/commit/b4d168326c22839469a535a0d46c93bd7536ccef))
* **srs:** address architect-review gate findings ([09d4e3c](https://github.com/vulpeculaconst/momiji/commit/09d4e3c058b054e1521110154a80defcd5ceb7c4))
* **srs:** address architect-review gate findings ([b6a2712](https://github.com/vulpeculaconst/momiji/commit/b6a2712ef54414c40c13045a6174c021f6723f61))
* **srs:** polish live design review findings and writing review test ([dc8e983](https://github.com/vulpeculaconst/momiji/commit/dc8e983103b624a46530a8212a057c6378c18071))
* **study:** show only selected vocab meanings on card backs ([70e971c](https://github.com/vulpeculaconst/momiji/commit/70e971c152feda74ed7334ba79de97ec7378a449))


### Refactoring

* **study:** extract shared studycard engine and card payload DTOs ([a7189d5](https://github.com/vulpeculaconst/momiji/commit/a7189d5b94d431bd7778f324d77345875250467b))

## [0.1.0-alpha.8](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.7...v0.1.0-alpha.8) (2026-12-23)


### Bug Fixes

* **collections,overlays:** expose canonical vocab meanings in deck overlays ([b87d227](https://github.com/vulpeculaconst/momiji/commit/b87d227b2d9f82a15a49c183bc228a227a455b3c))

## [0.1.0-alpha.7](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.6...v0.1.0-alpha.7) (2026-12-23)


### Features

* **web:** open deck entry overlay on row click ([4f37eff](https://github.com/vulpeculaconst/momiji/commit/4f37eff85dd6090dffd1439fbc84309bb6ecd32c))

## [0.1.0-alpha.6](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.5...v0.1.0-alpha.6) (2026-12-23)


### Features

* **api:** convert prose fields to RichDoc v1 across 7 backend slices ([6ed57fe](https://github.com/vulpeculaconst/momiji/commit/6ed57fe88a5d715b21c7e3164c177952e0b744a5))
* **core,icons:** add RichDoc v1 helpers, i18n keys, and editor icons ([31e591a](https://github.com/vulpeculaconst/momiji/commit/31e591acfd8652b30d6b91bcae283773b2d4e01c))
* **db,search:** migrate prose columns to RichDoc v1 and index plain text in FTS5 ([f13906a](https://github.com/vulpeculaconst/momiji/commit/f13906a1e02f1bf90878d75cfdbd214fddf7ba94))
* **richtext,core:** add termHighlight mark for radical, kanji, vocab, and reading ([a23c91c](https://github.com/vulpeculaconst/momiji/commit/a23c91ceada4df9f7ea2d047e3dfaf1de3a45c36))
* **richtext:** add RichDoc v1 validator, Huma adapter, and golden fixtures ([cfe2e16](https://github.com/vulpeculaconst/momiji/commit/cfe2e169adfef206fb90d53ecacbd31edb5a09d4))
* **ui,icons:** add termHighlight renderer and toolbar picker ([fd913e2](https://github.com/vulpeculaconst/momiji/commit/fd913e27f6c7cd833e481b59a31d288afdd9b49b))
* **ui:** add RichTextRenderer and lazy TipTap v3 RichTextEditor ([b1646f5](https://github.com/vulpeculaconst/momiji/commit/b1646f52e3957c7ddfdfd256a65d72b8ea1f6c21))
* **web,docs:** roll out RichDoc v1 to decks, bookmarks, and architecture docs ([94eba0d](https://github.com/vulpeculaconst/momiji/commit/94eba0dcccf4d2009429c92727229d7a4b2322be))
* **web:** roll out RichDoc v1 to monographs, overlays, and study cards ([973ea1b](https://github.com/vulpeculaconst/momiji/commit/973ea1bb1f2d9747a1c6eabbd4d573030972dcc3))


### Bug Fixes

* **api,richtext:** harden JSON/URL parity, fix LIKE search, and add tests ([95222ff](https://github.com/vulpeculaconst/momiji/commit/95222ffb9d4e5bd85249d5f449b741bf4caa084b))
* **core:** keep URL validation pure ES2023 without global URL ([284d1ba](https://github.com/vulpeculaconst/momiji/commit/284d1bafcc6d61693696cf203bab97944c7b6738))
* **db,lexicon:** make migration 00019 sqlc-compatible and update test fixtures ([05a890e](https://github.com/vulpeculaconst/momiji/commit/05a890e4cc29fa3ba890aaf3a686734017cd7e29))
* **ui:** keep TipTap extensions out of main bundle barrel ([d71dbec](https://github.com/vulpeculaconst/momiji/commit/d71dbec9ed1747b6e1fadb02c4fd342730535833))
* **web,core:** update remaining RichDoc v1 types, demos, and tests ([3d94b98](https://github.com/vulpeculaconst/momiji/commit/3d94b9843176fef4b581adb34f54a0cbddb57576))
* **web,styles:** refine toolbar spacing, Clear button, selection, and click focus ([db25a8e](https://github.com/vulpeculaconst/momiji/commit/db25a8ef422c01329039735e269f49720f72d949))
* **web:** fix roving tabindex, lazy dialog mount, popover flip, and polish ([2a4a622](https://github.com/vulpeculaconst/momiji/commit/2a4a622f8b003d1a226866861a41592bd116fb9e))
* **web:** forward editor Escape to dialog and tint selected header cells ([aeaf5ee](https://github.com/vulpeculaconst/momiji/commit/aeaf5ee3621f7d6f7d9bec680ddfc9817c5f2256))
* **web:** polish rich-text editor and viewer visual craft ([3705e60](https://github.com/vulpeculaconst/momiji/commit/3705e6017f6cb99110338a8832732c04e5500af4))

## [0.1.0-alpha.5](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.4...v0.1.0-alpha.5) (2026-12-23)


### Features

* **collections:** expose effective deck-resolved meanings on item overlay summaries ([e18a267](https://github.com/vulpeculaconst/momiji/commit/e18a267772f77f7bc372fdb8c3a782bbb690f74d))
* **entryoverlay:** add PrimaryDisplayMeaning and ConciseDisplayMeanings helpers ([26b6d0d](https://github.com/vulpeculaconst/momiji/commit/26b6d0d49534560aa556d26f35e7f588dd966181))
* **lexiconsync:** add German gloss quality ranking and okurigana kanji fallback ([ca0bc70](https://github.com/vulpeculaconst/momiji/commit/ca0bc70fa169c673298a50f6aba6d5d517b75750))
* **lexiconsync:** add WaDoku sync source migration, config, and XZ fetcher support ([ebd556d](https://github.com/vulpeculaconst/momiji/commit/ebd556dd7711d736d170c811c5a57b8469142f98))
* **lexiconsync:** integrate streaming WaDoku XML parser, sync, and attribution ([b4e1dd2](https://github.com/vulpeculaconst/momiji/commit/b4e1dd25e63c58df8436a601073852548a63505e))
* **study:** resolve deck-overridden meanings on card-back and writing-hint chips ([3939bf3](https://github.com/vulpeculaconst/momiji/commit/3939bf3fdac1fd94741c4fe23ec6960983edc3c8))
* **web:** render deck-resolved meanings in deck rows and DnD labels ([a3b6c6f](https://github.com/vulpeculaconst/momiji/commit/a3b6c6f553ea5c127adb5df35e59a3ae7316ef72))


### Bug Fixes

* **collections:** open lexicon directly when clicking deck kanji specimen ([39d8bde](https://github.com/vulpeculaconst/momiji/commit/39d8bde7043af83d303b1570504f89a9f9238363))
* **collections:** populate canonical radical meanings in deck item summaries ([4d845f6](https://github.com/vulpeculaconst/momiji/commit/4d845f6feaa9cf8fcb6ba651ab5b9b1f0d2f5f09))
* **collections:** raise Quick Add multi-kanji paste cap to 100 with guards ([0c0d010](https://github.com/vulpeculaconst/momiji/commit/0c0d0105f3eaff0627ff4aa4bafe467a15b8718d))
* **lexiconsync:** harden WaDoku nesting, gloss ranking, and URL redaction ([711a0dd](https://github.com/vulpeculaconst/momiji/commit/711a0dd4614dd3159e4ce9cbfd6b83d9074f05c9))
* **overlays:** prevent inline composer Enter keys from submitting parent forms ([d854596](https://github.com/vulpeculaconst/momiji/commit/d854596a8ec2e4038f1acae9b0e49f57f95d208c))
* **web:** polish Quick Add batch accessibility, subtitle cap, and review tests ([c4707a8](https://github.com/vulpeculaconst/momiji/commit/c4707a80cbe71d0d91a3dda4841c546f8bd284be))

## [0.1.0-alpha.4](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.3...v0.1.0-alpha.4) (2026-12-22)


### Features

* **collections,study:** add component preview, exclusion, parent_role nesting, and study order ([31c3f7d](https://github.com/vulpeculaconst/momiji/commit/31c3f7d4e9b103be3ba4bc0979f111b69a66c7ee))
* **collections:** add kanji-vocab composition, anchor readings, and smart suggestions ([73b9589](https://github.com/vulpeculaconst/momiji/commit/73b9589aa66b99d889119d12e8ab018ec2a53a5a))
* **collections:** add Practice CTA to deck hub rows ([1c5fc27](https://github.com/vulpeculaconst/momiji/commit/1c5fc27ea181a3f87ba851e65c84a0c556aa2687))
* **core,react:** add vocabulary domain helpers, query hooks, and i18n catalogs ([5217dda](https://github.com/vulpeculaconst/momiji/commit/5217ddac30d17d528ae8d2290687a45db96a5f53))
* **core:** add study API client, evaluator, synonym helper, and en/de catalogs ([c190919](https://github.com/vulpeculaconst/momiji/commit/c190919063aca4436633ec86c19477f9535f8ca7))
* **db,lexiconsync:** add kanji-vocab nesting schema and furigana alignment ([f3f3552](https://github.com/vulpeculaconst/momiji/commit/f3f3552baa06f4261ac765fa0afebaf69802f21f))
* **db:** add study sessions schema and sqlc queries ([e79bb42](https://github.com/vulpeculaconst/momiji/commit/e79bb427a9d04a4303ca4fed4210622f7404afb8))
* **db:** add vocabulary schema, FTS5 index, and sqlc queries ([44bb7ca](https://github.com/vulpeculaconst/momiji/commit/44bb7ca0f6d781bbfe22662271dc128afb1ef81e))
* **icons:** add study mono icons and deduplicate token-suggest-btn CSS ([cd71036](https://github.com/vulpeculaconst/momiji/commit/cd71036263a9def32598c5f19a1c08e1e5eb1bd5))
* **lexiconsync:** add streaming JMdict vocab sync and vocab scope config ([d816638](https://github.com/vulpeculaconst/momiji/commit/d81663895748489e58481ed35e597b971f5e35c9))
* **lexiconsync:** extract KanjiVG structural components with KRADFILE fallback ([6dd72c3](https://github.com/vulpeculaconst/momiji/commit/6dd72c3e969365cace1952a9d26b372f745054d1))
* **overlays,collections:** integrate vocabulary into unified overlays and decks ([8a63b9b](https://github.com/vulpeculaconst/momiji/commit/8a63b9b1ff63861295129c620101fb960fc3c99a))
* **react:** add study session hooks and card controller ([a7a5d8f](https://github.com/vulpeculaconst/momiji/commit/a7a5d8f87dac9ee4dd07e0531483f4d43d459cea))
* **study:** add answer mode and grading settings to launch dialog ([3c613c3](https://github.com/vulpeculaconst/momiji/commit/3c613c3b0809db1e565e6b50bf0178dc2206da23))
* **study:** add HTTP API, discriminated unions, and OpenAPI codegen ([952adfe](https://github.com/vulpeculaconst/momiji/commit/952adfe45d00a5f0702a04aae2c61fcccc336745))
* **study:** add inline personal synonyms and mnemonics on card backs ([04705ae](https://github.com/vulpeculaconst/momiji/commit/04705aea8649079a79173d4824556f5bac98112a))
* **study:** add radical_naming and kanji_writing backend, core, and hooks ([587ed47](https://github.com/vulpeculaconst/momiji/commit/587ed47dae938c4aa6665efe11c5e948cf17f22c))
* **study:** add study domain, collection card source, and session service ([6bdd6cd](https://github.com/vulpeculaconst/momiji/commit/6bdd6cd8a95679d8ad534828009323d2cedf7a4a))
* **study:** support draft vocab recall cards and parent-first deck order ([0c92511](https://github.com/vulpeculaconst/momiji/commit/0c92511455deb2e947ee84f993bbbd2bd20d2994))
* **ui:** add EntitySpecimen, EntityStamp, entity tokens, and Hanko SVGs ([622a895](https://github.com/vulpeculaconst/momiji/commit/622a8950ee82d97051b3b62c0f58ec70ba4680ce))
* **vocab:** add /api/v1/vocab slice and unified lexicon search ([508ca9b](https://github.com/vulpeculaconst/momiji/commit/508ca9b2952eb7c77e8ea766f0bfb1f3e13424f0))
* **web:** add bilingual MDX guides with live interactive demos ([6e05b43](https://github.com/vulpeculaconst/momiji/commit/6e05b4311ca7fa661e373b6f44fbe206741f0d9d))
* **web:** add study launch dialog, active resume bar, and collections wiring ([3b36345](https://github.com/vulpeculaconst/momiji/commit/3b363457125890d7003b6aaf4b6adce12801ad86))
* **web:** add toggleable component preview chips in Quick Add ([40e3c2a](https://github.com/vulpeculaconst/momiji/commit/40e3c2af031c963fe1db6abdef17ab1ee7eb25c2))
* **web:** add unified kanji-vocab deck workbench and smart picker ([e9c1b0d](https://github.com/vulpeculaconst/momiji/commit/e9c1b0dcd5d53d78b40d352ab543464dd6411ee3))
* **web:** add vocabulary lexicon tab, detail monograph, and kanji cross-links ([4fa0e96](https://github.com/vulpeculaconst/momiji/commit/4fa0e963f99e67a613218edfb4e900ef1f80f5c1))
* **web:** adopt EntitySpecimen and EntityStamp and remove legacy badges ([e60ac97](https://github.com/vulpeculaconst/momiji/commit/e60ac97db777474770b820c363ded435bce08dd7))
* **web:** implement distraction-free study runner with Variant D cards ([b7481f7](https://github.com/vulpeculaconst/momiji/commit/b7481f7bc84772340db9f8ed1cb4e0aad11c83a0))
* **web:** implement radical_naming and kanji_writing study cards with focus canvas ([3ece9f1](https://github.com/vulpeculaconst/momiji/commit/3ece9f13ba3e0e73356f783d64b1946e92a8971e))
* **web:** integrate vocabulary into decks, overlay editor, and bookmarks ([fab0f5a](https://github.com/vulpeculaconst/momiji/commit/fab0f5a32317fadbdf34e323cbe1087af7c9639b))
* **web:** render nested Built-from component sub-bands and update deck guides ([53eb5a9](https://github.com/vulpeculaconst/momiji/commit/53eb5a9c32a1efb09cc5fc6cd4a1e7592fd2acdb))


### Bug Fixes

* address milestone review gate findings ([e499497](https://github.com/vulpeculaconst/momiji/commit/e499497b52b2199668276ce027baedad9368ac7d))
* **backend:** address Slice 3 review findings for KanjiVG, migration, and i18n ([d1aec84](https://github.com/vulpeculaconst/momiji/commit/d1aec84ba52cbfb466ffdab48593f18f5630ade5))
* **collections:** unify deck hub row hover wash and align visibility badge ([632e43d](https://github.com/vulpeculaconst/momiji/commit/632e43d8737f43fb0a24275d1c57feff544f7966))
* **collections:** use Kangxi radical only as fallback when visual components are absent ([aa22f9d](https://github.com/vulpeculaconst/momiji/commit/aa22f9d05b9d531f042d7ed8215553b164f66c7f))
* **config:** use www.edrdg.org host for default JMdict HTTPS URL ([efb2029](https://github.com/vulpeculaconst/momiji/commit/efb2029b72f4e9491b2ce74354cc8b4ca3118317))
* **core:** break circular ESM import between lexicon index and vocab ([ab5eab1](https://github.com/vulpeculaconst/momiji/commit/ab5eab12fe02eb6ab4e846dafc782037b7e210be))
* **entity:** address review gate forced-colors, SVG id, and prop findings ([9a21666](https://github.com/vulpeculaconst/momiji/commit/9a21666f1457448ed31c58814ccf205363ea21f7))
* **icons:** redesign flip-card as card-plane curved flip arrows ([7840c3a](https://github.com/vulpeculaconst/momiji/commit/7840c3a579b017122a96c66b11e568e5ea035b5b))
* **icons:** widen flip-card gap for crisp 16px legibility ([4e58bb5](https://github.com/vulpeculaconst/momiji/commit/4e58bb5bd95739f6992fbecf93cc7e863e6e051e))
* **lexiconsync:** detect V7 tar headers in JmdictFurigana archives ([f1fc27b](https://github.com/vulpeculaconst/momiji/commit/f1fc27b32a69cb5aed196643b0ee76299b379d45))
* **study:** accept meaning glosses with parenthetical qualifiers omitted ([bdc03f3](https://github.com/vulpeculaconst/momiji/commit/bdc03f3299c0faae29610725d2a4bc8732a7c095))
* **study:** address architect-review migration, focus canvas, and a11y findings ([877f317](https://github.com/vulpeculaconst/momiji/commit/877f317699314d20ac7b6c4d9e6ae0190cb3b4aa))
* **study:** avoid repeating answers in verdict bar and all-hit diff chips ([f4e17c3](https://github.com/vulpeculaconst/momiji/commit/f4e17c3f008e014680b794f7f0c7bb8dabc6d4c7))
* **study:** harden concurrency, bounds, ReBAC, codec purity, and tests ([4c3c867](https://github.com/vulpeculaconst/momiji/commit/4c3c86781a1032ae4e5e1e4eb4de72299dfa26c6))
* **study:** harden evaluator, synonym overlay, double-Enter, and partial diff ([09b6a5b](https://github.com/vulpeculaconst/momiji/commit/09b6a5ba31c3e7e1bdc43a687dd8671e2fff817d))
* **study:** scope vocab senses by locale, anchor default reading, and dedupe meanings ([4e070c2](https://github.com/vulpeculaconst/momiji/commit/4e070c2a96196b36be9a36eae552e115ddc4654d))
* **ui:** fix closed popover hit-testing, suggest borders, mobile clearances, and guide copy ([c6f78b4](https://github.com/vulpeculaconst/momiji/commit/c6f78b4903f384e28fe52d6ace27a3d47c1bd8b2))
* **ui:** keep DE nav single-row, tighten launch modal, preserve mnemonic reference, align DE Stapel ([d92e06e](https://github.com/vulpeculaconst/momiji/commit/d92e06e147c09c042615dccd9c9af110ffc3413a))
* **vocab,lexicon:** harden pagination, cursors, FTS5, DTD caps, and API validation ([759aa69](https://github.com/vulpeculaconst/momiji/commit/759aa698acdfaa5cdcf1273caab63e96587f94ec))
* **vocab,lexicon:** resolve separate per-locale JMdict senses cleanly ([a2f23f2](https://github.com/vulpeculaconst/momiji/commit/a2f23f23194dd40f6ad6c102b80f7411366b01b7))
* **web,i18n:** fix vocab specimen overflow, add grid view, and polish UX ([627a4dc](https://github.com/vulpeculaconst/momiji/commit/627a4dc7eaccd6608f3508671b80497bb38cd383))
* **web:** address Slice 3 review findings for Combobox, Guides, and a11y ([8cd2c3f](https://github.com/vulpeculaconst/momiji/commit/8cd2c3f164ba53a312b7f35654f7c92499691ede))
* **web:** polish practice runner UX, IME guards, i18n, and accessibility ([d67f541](https://github.com/vulpeculaconst/momiji/commit/d67f541a5de2aded6aeca5ec771be059434fdc8d))
* **web:** preserve fit-content width on compact vocab specimens ([be8b5c3](https://github.com/vulpeculaconst/momiji/commit/be8b5c30e851f81e5fd8d22a187550553fd3f589))
* **web:** preview components in All scope and refine Quick Add layout ([7e9d403](https://github.com/vulpeculaconst/momiji/commit/7e9d403f62e49be5feec3ba66439078386e55014))


### Refactoring

* **vocab:** use switch in query validation ([e9e8253](https://github.com/vulpeculaconst/momiji/commit/e9e8253b3e63a613854fafc7c52a8a1220607030))
* **web:** move vocab readings panel into hero column ([47da06e](https://github.com/vulpeculaconst/momiji/commit/47da06e8cf91e46ca027d1e3fc603cb502da0556))

## [0.1.0-alpha.3](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.2...v0.1.0-alpha.3) (2026-12-19)


### Features

* **collections:** add deck-card edit sheet on deck pages and clarify Lexicon personal scope ([baa6c70](https://github.com/vulpeculaconst/momiji/commit/baa6c70c9d6769d2f829c315d0238db7553da0b8))
* **collections:** separate deck overlays from personal overlays and add multi-language decks ([08551f2](https://github.com/vulpeculaconst/momiji/commit/08551f2b913cd276c91c36e2d16e2fc42e92b276))
* **lexicon:** add expandable Write practice well on Kanji detail page ([ca6c2fb](https://github.com/vulpeculaconst/momiji/commit/ca6c2fb5ff32c80ff56500147ad1629a64832981))
* **lexicon:** add tooltip clarifying one-shot Hint in Write studio ([bf119d8](https://github.com/vulpeculaconst/momiji/commit/bf119d87a591caccca8c79bc3c13ca391071a8bb))
* **overlays:** make nanori readings opt-in by default and expose active readings ([2c1218e](https://github.com/vulpeculaconst/momiji/commit/2c1218e5b9d9a84e0c0080ee4f921b3c84ba51f0))
* **overlays:** redesign deck card editor around reading and meaning selection ([2126d63](https://github.com/vulpeculaconst/momiji/commit/2126d63eb92dddc471f4c269d8f1ca9174c9245f))
* **study:** add Try, Guided, and Trace writing practice presets ([9c254bb](https://github.com/vulpeculaconst/momiji/commit/9c254bb1fcc2f532e782569c7ddcfdd9bf875b5c))
* **ui:** add headless StrokeCanvas drawing surface ([0ccf2f8](https://github.com/vulpeculaconst/momiji/commit/0ccf2f80b90ea8a243c6edfaa2f09f03d85c62cf))
* **ui:** add KanaInput primitive and wire into custom readings ([d271afe](https://github.com/vulpeculaconst/momiji/commit/d271afe59e956edf59e6a2fb038cc081087a10e5))
* **ui:** add mobile bottom sheet to ModalDialog and action button to Toast ([7844bbb](https://github.com/vulpeculaconst/momiji/commit/7844bbb1231ab27c54a8361ed6a24615ff47398b))
* **web:** add anchored Combobox primitive ([f42e70e](https://github.com/vulpeculaconst/momiji/commit/f42e70eccce04083df20ed9e34c91903f66a3578))
* **web:** focus Spotlight search on open ([d0d3b6d](https://github.com/vulpeculaconst/momiji/commit/d0d3b6dc4f240bb68e19c094777172c1144c752a))
* **writing:** add session reducer, preferences, and React practice hooks ([cd1a8a3](https://github.com/vulpeculaconst/momiji/commit/cd1a8a3c1666db6ce29e5a6f897e2b693cfdf370))
* **writing:** add SVG path parser and geometric stroke evaluator ([6800349](https://github.com/vulpeculaconst/momiji/commit/6800349f51de9ec849f5c292d11a379610fcf29e))


### Bug Fixes

* **ci:** restore check-latest on setup-go for Go 1.27.5+ ([4926337](https://github.com/vulpeculaconst/momiji/commit/49263377a0a6d42b6c0d8bd41ab8b58faf183ba8))
* **web:** address final combobox review findings ([d74e26d](https://github.com/vulpeculaconst/momiji/commit/d74e26d330979cbb86e096b64523e7b871c668f9))


### Refactoring

* **auth,settings:** extract ApiClientProvider and auth/settings hooks ([d924587](https://github.com/vulpeculaconst/momiji/commit/d9245874807ea4af8167cfd825c11ee777f8162c))
* **collections:** extract collections logic and hooks to core and react ([1422f0a](https://github.com/vulpeculaconst/momiji/commit/1422f0ac43324e9f0147947a2e7213920ed80913))
* **collections:** migrate quick add search to Combobox ([2629798](https://github.com/vulpeculaconst/momiji/commit/26297989ebe47c8d0dd6fee55ebcb66c621105a3))
* **i18n:** split bookmarks namespace out of overlays ([97decba](https://github.com/vulpeculaconst/momiji/commit/97decba6c93927fd85e98f59178597aea97625f6))
* **icons:** extract @momiji/icons asset package ([0e3e896](https://github.com/vulpeculaconst/momiji/commit/0e3e896d3f2611ed3b2c6b4108958a7cb094e5ad))
* **lexicon:** extract lexicon, home, spotlight, and attribution logic to core and react ([d8b1069](https://github.com/vulpeculaconst/momiji/commit/d8b10692b897a4fb27c9718b15385f105eace03d))
* **overlays:** extract overlay mappers and hooks to core and react ([121864f](https://github.com/vulpeculaconst/momiji/commit/121864f9ccdc1a369fbba7b8296094096ac5a92d))
* **ui:** consolidate Button and ButtonLink with as union ([eacea6a](https://github.com/vulpeculaconst/momiji/commit/eacea6a9f7616b267c6e683e9947a2d57a7a0ec7))
* **web:** decompose EntryOverlayEditor, AdminUsersPage, and KanjiDetailPage ([573a7f1](https://github.com/vulpeculaconst/momiji/commit/573a7f1bb47ec625bf9bee0eb230da9700ea5017))
* **web:** replace feature grab-bag and plural modal files ([814c4c1](https://github.com/vulpeculaconst/momiji/commit/814c4c12b09f507bcf9225ca66683ec96d71eb74))
* **web:** share search option styling with Spotlight ([8f13fd4](https://github.com/vulpeculaconst/momiji/commit/8f13fd4a67d5ee8dc76712051b3c7e296306e2c1))
* **web:** slim web/src/lib to app infrastructure only ([b0c49e5](https://github.com/vulpeculaconst/momiji/commit/b0c49e588a57997a3d11a0d1587e1bf75eed21e2))
* **web:** support manual anchored popovers ([8df00a8](https://github.com/vulpeculaconst/momiji/commit/8df00a8ed00859936d2c68839c9fb8379a089688))

## [0.1.0-alpha.2](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.1...v0.1.0-alpha.2) (2026-12-17)


### Features

* **web:** center mobile nav search keycap and align bottom bar safe areas ([07269fe](https://github.com/vulpeculaconst/momiji/commit/07269fed7aa7e892ea1dbc08b6ebc9640fd057bf))

## [0.1.0-alpha.1](https://github.com/vulpeculaconst/momiji/compare/v0.1.0-alpha.0...v0.1.0-alpha.1) (2026-12-16)


### Features

* **api:** unify deck tree, inherited settings, overlays, and lexicon kind filter ([b4b49b9](https://github.com/vulpeculaconst/momiji/commit/b4b49b9031e11971536239ba5f70f47ac0359f1e))
* **api:** wire overlays and collections into server and openapi ([558b748](https://github.com/vulpeculaconst/momiji/commit/558b74846be9370a95047b5b1f9986eb1b9e9540))
* **attributions:** migrate AttributionsPage to shared UI primitives ([a4efe9e](https://github.com/vulpeculaconst/momiji/commit/a4efe9e7f28f4ffe7579150e704d73e441d7cb86))
* **auth:** add multi-user authentication, RBAC, and tenant isolation ([70c6b0f](https://github.com/vulpeculaconst/momiji/commit/70c6b0f313120705f662b158a939d55a703c756b))
* **auth:** migrate auth pages to shared UI primitives ([f545f9c](https://github.com/vulpeculaconst/momiji/commit/f545f9c80f0a97f6e834a0dc9aa9062136ad878b))
* **collections:** implement unified decks, 2-level courses, ReBAC sharing, and component expansion ([e0db50a](https://github.com/vulpeculaconst/momiji/commit/e0db50a037839437eb364545fd645c0657fb2847))
* **collections:** skip auto-added identical-glyph radicals covered by kanji ([52ab61a](https://github.com/vulpeculaconst/momiji/commit/52ab61a76f74759e00d2e8ec13c21c74b6bde50c))
* **config,users,docs:** add pkg/duration, admin config endpoint, and UI rules ([4bfae08](https://github.com/vulpeculaconst/momiji/commit/4bfae080d251006d4ade8754ee8a3211bf7e6446))
* **core:** add admin config client, TTL formatter, and EN/DE UI polish keys ([6fd29d7](https://github.com/vulpeculaconst/momiji/commit/6fd29d7719feeaccd58067da32cad2707e2adb23))
* **core:** add lexicon API client, helpers, shortcuts, and i18n catalogs ([8cb8991](https://github.com/vulpeculaconst/momiji/commit/8cb8991f14e8dca4a89d2581cd3df3848465a1a7))
* **core:** add M2 overlays, collections, avatar helpers, and i18n ([e3f69a1](https://github.com/vulpeculaconst/momiji/commit/e3f69a1964a0e9edc204c295b75b147dbbc4f4f3))
* **db,authz,auth:** add M2 overlays/collections schema, sqlc, ReBAC, and rate limiters ([7545755](https://github.com/vulpeculaconst/momiji/commit/7545755a8d573c0d0c2b5eb0a09179861f29ad6c))
* **db,entryoverlay:** unify collections tree and layered entry overlays ([dd23a03](https://github.com/vulpeculaconst/momiji/commit/dd23a03c7640c21e699a24b0bfcf15566143ad4f))
* **db:** add FTS5 lexicon schema, search queries, and radical sorting ([77e7d15](https://github.com/vulpeculaconst/momiji/commit/77e7d153e1c60e2b84ea9da7a18babee6ede98aa))
* **decks:** overhaul decks, unified overlays, and study context UI ([cf6c3bb](https://github.com/vulpeculaconst/momiji/commit/cf6c3bb1a6fc60800a1d7101b1e0bef9a5df0a1a))
* **design:** promote A2 brand mark, hanko icons, and avatar tokens ([77bcb6d](https://github.com/vulpeculaconst/momiji/commit/77bcb6d719ff4b75b73f75cbcef1332b85953172))
* **fts5:** add stdlib-only FTS5 MATCH expression builder and sanitizer ([1f9170c](https://github.com/vulpeculaconst/momiji/commit/1f9170c25289b249136368c14fdfa6c4d9895194))
* **home:** migrate HomePage to shared UI primitives ([e69774d](https://github.com/vulpeculaconst/momiji/commit/e69774de972f2c6b63d18991a440b706b346a1c6))
* **kanji:** support multi-select JLPT filtering in API and search ([4387e3d](https://github.com/vulpeculaconst/momiji/commit/4387e3d828b087bed6be88f15ab2bc4ae4005ff3))
* **lexicon,overlays:** polish monograph readings, inline synonyms, bookmarks empty state, and colocate tests ([c5e8979](https://github.com/vulpeculaconst/momiji/commit/c5e8979fcc5febedfaf326aa2ac3b0dc127b0805))
* **lexicon:** add asc/desc sort direction toggle on frontend ([91a40e1](https://github.com/vulpeculaconst/momiji/commit/91a40e1fbdf0735792c502b0dd0f617d91687856))
* **lexicon:** add core lexicon schema and radicals/kanji API ([b194801](https://github.com/vulpeculaconst/momiji/commit/b194801eac601bfe3fc769c1b74e6d27eec4ee7a))
* **lexicon:** add KanjiVG step-by-step stroke-order diagram ([3227d70](https://github.com/vulpeculaconst/momiji/commit/3227d7014055dd54fa676fee1e323688e5212c9b))
* **lexicon:** polish tile grid, themed selects, and stroke range slider ([ba4137f](https://github.com/vulpeculaconst/momiji/commit/ba4137f0d4eec0c61511a231bf469194cd5180c0))
* **lexiconsync:** add opt-in JMdict and verified German kanji overlay ([17f9bf9](https://github.com/vulpeculaconst/momiji/commit/17f9bf974fe5bfce49641a3d174097a019ead542))
* **lexicon:** unify All view via combined lexicon entries endpoint ([6ddf4aa](https://github.com/vulpeculaconst/momiji/commit/6ddf4aa52c69779071b65685c3f8c88019a29b03))
* **overlays:** implement private per-user overlays slice ([2a6b130](https://github.com/vulpeculaconst/momiji/commit/2a6b130f8e04e6212fd04747653b0f22c1f6b599))
* **overlays:** migrate BookmarksPage and overlay editors to shared UI primitives ([bdeb9d6](https://github.com/vulpeculaconst/momiji/commit/bdeb9d6f5b4a3cbf609ca867ca3ddfa837dfb123))
* **search:** add Japanese script classifier and kana/romaji engine ([8ac7e37](https://github.com/vulpeculaconst/momiji/commit/8ac7e37d75b9ba27486bfe720854f711f302d611))
* **search:** add typed query parser, lexicon schemas, and FTS5 sync ([5409d11](https://github.com/vulpeculaconst/momiji/commit/5409d11c48a9b5db0953467589ce79860e1e33cd))
* **search:** wire FTS5 search, relevance sorting, and index sync into kanji, radicals, lexiconsync, and startup ([ca3cddc](https://github.com/vulpeculaconst/momiji/commit/ca3cddc71cd786eeb3c67e3b6e6ec67b742f7bdc))
* **spotlight:** consolidate SpotlightDialog onto ModalDialog and shared UI primitives ([cd77f9b](https://github.com/vulpeculaconst/momiji/commit/cd77f9bd060ab7bf200df0e488889a9b9b080a20))
* **sync:** add generic jobs engine and self-hostable lexicon sync ([75a7aaf](https://github.com/vulpeculaconst/momiji/commit/75a7aaf22d303e44d7556592ecc7e15d3447da24))
* **ui,collections:** extract accessible Tabs primitive and refactor CollectionsHubPage ([20b97e1](https://github.com/vulpeculaconst/momiji/commit/20b97e18051e972c8468c450744d9d69552dfe1a))
* **ui:** add compound FormField primitive and zero-reflow clear controls ([6f6b58d](https://github.com/vulpeculaconst/momiji/commit/6f6b58d73061e7a8d7fed32577c8bc66141f3dd6))
* **ui:** add M2 primitives, refactor AppShell nav, and add Settings sidebar ([706867c](https://github.com/vulpeculaconst/momiji/commit/706867ce5c22e135b15e02da8590ac5dee8e902e))
* **ui:** add Popover primitive and anchor AppShell account menu ([287a6ae](https://github.com/vulpeculaconst/momiji/commit/287a6aecd4cf9e6dac54f6800916c5fd4f5f3eaf))
* **ui:** add shared ApiErrorBanner and lg UserIdentity size ([bdc9a20](https://github.com/vulpeculaconst/momiji/commit/bdc9a20299a4e7d01ff2cdbfa9419679ea3734b2))
* **ui:** add ThemedSelect, StrokeRangeSlider, Rikusho icons, and active-only attributions ([024fb5a](https://github.com/vulpeculaconst/momiji/commit/024fb5a0e0eb50ec06e5b3c51a1500857d6bb935))
* **ui:** promote Vermilion Direction A theme and duotone lexicon icons ([e74a614](https://github.com/vulpeculaconst/momiji/commit/e74a6145ab809b1e4a65257dac7a03661acb8391))
* **version:** add unified SemVer buildinfo, --version CLI, and SPA footer version ([eb09e38](https://github.com/vulpeculaconst/momiji/commit/eb09e381f27f819046bce99e7523e0e8c7a80dea))
* **web:** add Collections tab icons and stationery empty-state illustrations ([6bebae6](https://github.com/vulpeculaconst/momiji/commit/6bebae610222439e6a232551948e89c8177b1687))
* **web:** add EntryRow, SortableList, EntryOverlayEditor, and unify Spotlight/Lexicon rows ([170e65c](https://github.com/vulpeculaconst/momiji/commit/170e65cc61a1594ef03b95fb05e9a3fcd3953ab8))
* **web:** add help-circle icon, momiji leaf tokens, and fallen leaves empty state ([e1b6777](https://github.com/vulpeculaconst/momiji/commit/e1b67774d0fe0f47d6b28e3b604baf3678bf0e06))
* **web:** add shell nav, shortcut registry, spotlight, home, and attributions ([c4029ca](https://github.com/vulpeculaconst/momiji/commit/c4029cafbb0ca05e643229447c03c203893c6d68))
* **web:** craft inked hanko empty emblem and centered empty state ([138ead9](https://github.com/vulpeculaconst/momiji/commit/138ead98cbfe06d8bd041de1e253ffd2e9e178a0))
* **web:** elevate lexicon command header and add FormField input affixes ([54b7583](https://github.com/vulpeculaconst/momiji/commit/54b75833ba278e4b9e84c72bcecee22c3da4cd8b))
* **web:** implement lexicon browser, monographs, and app tests ([d78d3db](https://github.com/vulpeculaconst/momiji/commit/d78d3db19cd8062e3d00b8dc94ba7bd6341a8e17))
* **web:** implement M2 overlays, collections, lexicon integration, and routes ([9f9e634](https://github.com/vulpeculaconst/momiji/commit/9f9e63469e7460e34c3fc05892d26dd96969ee18))
* **web:** polish settings, admin config TTLs, and collections validation UX ([c79d95e](https://github.com/vulpeculaconst/momiji/commit/c79d95e616055a69754d753c8446f55320732aa5))
* **web:** replace SearchSyntaxHelp examples with scoped filter reference ([d3ad2b2](https://github.com/vulpeculaconst/momiji/commit/d3ad2b271eb350f3f93d22e9de2544d280dd5ebd))
* **web:** support multi-select JLPT and unify lexicon top filter bar ([aeffcf7](https://github.com/vulpeculaconst/momiji/commit/aeffcf7aebe9b35218e174090181690aef1673fa))
* **web:** tuck veined Momiji leaf into shared collection empty-state SVG ([8ad15bf](https://github.com/vulpeculaconst/momiji/commit/8ad15bf0a542785094def0a2a37ecea5eef22b76))
* **web:** unify lexicon scope routing via /lexicon?kind= query params ([0b59515](https://github.com/vulpeculaconst/momiji/commit/0b59515ad4bd7b4fd46cddbd90c966700bd2ddc2))
* **web:** unify lexicon workspace, upgrade Spotlight pagination, and add syntax help ([4ffd635](https://github.com/vulpeculaconst/momiji/commit/4ffd635e72772c3ba700224e581107866011a222))
* **web:** use wahon and shiori icons for Collections tabs ([02e567b](https://github.com/vulpeculaconst/momiji/commit/02e567b50db3d06806bf06e10c55c62811e1bb24))


### Bug Fixes

* **api:** tighten overlay merge, bidi validation, root demotion, and OpenAPI DX ([ce32788](https://github.com/vulpeculaconst/momiji/commit/ce32788b9266a3c4ad3791f1bc857fb46a8c3459))
* **backend:** apply Wave 4 architecture and security fixes ([fc7f40a](https://github.com/vulpeculaconst/momiji/commit/fc7f40ab8ddbbec4604a43ace245164ec2d2e4c8))
* **collections:** exclude self-radicals from component expansion ([5083637](https://github.com/vulpeculaconst/momiji/commit/5083637348828b3ce766a8d8040fc07f3b514b17))
* **web,core:** resolve Wave 4 frontend and security review findings ([4a8b4c6](https://github.com/vulpeculaconst/momiji/commit/4a8b4c6c10211c0309bf246cbcff7b72879a4453))
* **web:** address milestone architect review findings ([650196b](https://github.com/vulpeculaconst/momiji/commit/650196b07020b39cc8eb69e278bb67a9b3c56b31))
* **web:** align StrokeRangeSlider dual thumbs with active fill track ([c661f5d](https://github.com/vulpeculaconst/momiji/commit/c661f5dbff8bf3707d44dcfe6feae6950a078e98))
* **web:** carve monochrome hanko veins, polish bookmarks layout, and resolve P1/P2 audit findings ([b04230b](https://github.com/vulpeculaconst/momiji/commit/b04230b3742055fcc5d0a7795145bb92de123f05))
* **web:** default BookmarksPage to bookmarked tab and preserve view=all ([099542f](https://github.com/vulpeculaconst/momiji/commit/099542f5bfd4244716e5edb15b5b9d3d6817771d))
* **web:** eliminate dialog reset render loop, harden momiji burst, and suppress redundant validation banners ([bb1ff8f](https://github.com/vulpeculaconst/momiji/commit/bb1ff8f5edb2e21f7b236feac1061c1addb195f6))
* **web:** polish CSP font bundling, select placement, spotlight UX, and copy ([6927983](https://github.com/vulpeculaconst/momiji/commit/692798322550cea416cdf8c84259b0dc6c457fce))
* **web:** prevent top header wrapping across tablet and mobile viewports ([e399a21](https://github.com/vulpeculaconst/momiji/commit/e399a2128066cd36be388404e6ecf1f157d7c6ab))
* **web:** resolve mobile row wrap, sticky overlay footer, a11y, i18n, and test gaps ([b94d20b](https://github.com/vulpeculaconst/momiji/commit/b94d20baa296bbac71b5b9fab2dd0da4bc21da99))


### Refactoring

* **settings:** migrate settings slice and clean auth feedback ([83957e2](https://github.com/vulpeculaconst/momiji/commit/83957e2c01bbf6cd6b7e07bc05d41090518d6269))
* **web:** retire legacy CSS tokens, status-card, and OverlayErrorBanner ([94691de](https://github.com/vulpeculaconst/momiji/commit/94691de2dab54200687c1d4b699cca3baf1388c8))
* **web:** split lexicon components and unify LexiconPage shell ([1bf3537](https://github.com/vulpeculaconst/momiji/commit/1bf3537fc73b6ab0b9b0ba22d53bb834a46997aa))
