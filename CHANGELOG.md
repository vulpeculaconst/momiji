# Changelog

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
