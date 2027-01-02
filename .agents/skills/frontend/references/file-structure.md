# File Structure
> Place every frontend module at the right boundary and keep files small, cohesive, and easy to find.

**Read when:** Creating, moving, splitting, or deleting files under `web/src/`, `packages/core/`, `packages/react/`, or `packages/icons/`.

```text
Where does it go? (first match wins; don't duplicate logic across features)
1. Pure logic, no React                      -> packages/core/src/<domain>/
2. React, no DOM (hook/provider/queryOptions)-> packages/react/src/<domain>/ (@momiji/react)
3. Generic, domain-agnostic UI (2+ features) -> web/src/ui/<Primitive>/
4. Feature-specific UI or hook               -> web/src/features/<feature>/
5. App-wide web infra (router, buildInfo,    -> web/src/lib/ (NOT a junk drawer; no domain code)
   API client wiring, document-level hooks)
6. Global CSS foundations                    -> web/src/styles/ (all tokens live in tokens.css; don't split/duplicate)
7. Icons                                     -> packages/icons/src/*.svg (@momiji/icons)
```

```text
Canonical layouts
web/src/ui/<Primitive>/      { <Primitive>.tsx, <Primitive>.css, <Primitive>.test.tsx, index.ts }
web/src/features/<feature>/  { <Feature>Page.tsx, <Thing>.tsx, <Thing>.css, <Thing>.test.tsx, useX.ts, index.ts }
packages/core/src/<domain>/  { <concept>.ts, <concept>.test.ts, index.ts }
packages/react/src/<domain>/ { use<Thing>.ts, use<Thing>.test.tsx, index.ts }
```

## Rules

For one-concept-per-file, grab-bag bans, and file-splitting heuristics, see [ENGINEERING.md](../../../../docs/architecture/ENGINEERING.md).

- **Promote on reuse:** Start local inside the owning file or feature; promote to `ui/` or `core` only on a 2nd consumer, and demote back when only 1 remains so single-use modules do not strand at a shared boundary.
- **Colocate privates:** Keep private subcomponents, helpers, and types with their owner until reused; avoid plural collection files (e.g., `XModals.tsx`) and centralized unrelated type files.
- **Boundary barrels only:** Place `index.ts` only at public boundaries (`ui/<Primitive>/`, `features/<feature>/`, `core`/`react` subpath exports)—omit `index.ts` in private subfolders and never re-export barrels from barrels.
- **Import discipline:** Import sibling files directly inside a boundary (routing internal imports through its own barrel invites cycles); across boundaries, import only through the target's `index.ts` instead of deep-importing internals.
- **Colocated tests:** Sit tests beside the unit (`<Unit>.test.ts(x)`) and split tests whenever a file splits instead of maintaining feature-wide mega test files.
- **Subfolder threshold:** Create a subfolder per sub-area once a feature exceeds ~12 files (e.g., `features/lexicon/search/`) rather than nesting small features prematurely.

**See also:** [naming.md](./naming.md) · [shared-logic.md](./shared-logic.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
