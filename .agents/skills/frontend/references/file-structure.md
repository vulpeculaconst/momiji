# File Structure
> Place every frontend module at the right boundary and keep files small, cohesive, and easy to find.

**Read when:** Creating, moving, splitting, or deleting files under `web/src/`, `packages/core/`, `packages/react/`, or `packages/icons/`.

## Rules
| Do | Don't |
|---|---|
| Follow the placement decision tree below (first match wins). | Drop domain code into `web/src/lib/` or duplicate logic across features. |
| Start local inside the owning file or feature; promote to `ui/` or `core` only when a 2nd consumer appears. | Speculatively extract shared modules or folders for a single caller. |
| Demote a `ui/` or `core` module back to its feature when only 1 consumer remains. | Leave single-use modules stranded at a shared boundary. |
| Keep design tokens in `web/src/styles/tokens.css` for now. | Split or duplicate token files across features or packages. |
| Keep one concept per file; split on a 2nd consumer or a 2nd reason to change. | Bundle unrelated pieces into plural collection components (e.g., `XModals.tsx`). |
| Keep private subcomponents and helpers in the owning file until reused. | Pre-extract single-use helpers into sibling files. |
| Name files after their concrete concept (e.g., `furigana.ts`, `DueBadge.tsx`). | Create grab-bag files: `shared.*`, `utils.*`, `helpers.*`, `types.ts`, `constants.ts`, `misc.*`, `hooks.ts`, `context.ts`-style grab-bags. |
| Colocate types with the module that owns them. | Collect unrelated types into a central `types.ts`. |
| Place `index.ts` only at public boundaries (`ui/<Primitive>/`, `features/<feature>/`, `core`/`react` subpath exports). | Add `index.ts` inside private subfolders or re-export barrels from barrels. |
| Inside a boundary, import sibling files directly; outside it, import only through the boundary `index.ts`. | Deep-import another feature's internals or route internal imports through the feature's own barrel. |
| Sit tests beside the unit (`<Unit>.test.ts(x)`) and split tests whenever a file splits. | Maintain feature-wide mega test files. |
| Create a subfolder per sub-area once a feature exceeds ~12 files (e.g., `features/lexicon/search/`). | Nest subfolders prematurely inside small features. |

```text
Where does it go? (first match wins)
1. Pure logic, no React                      -> packages/core/src/<domain>/
2. React, no DOM (hook/provider/queryOptions)-> packages/react/src/<domain>/ (@momiji/react, planned)
                                                until then: web/src/features/<f>/useX.ts (DOM-free)
3. Generic, domain-agnostic UI (2+ features) -> web/src/ui/<Primitive>/
4. Feature-specific UI or hook               -> web/src/features/<feature>/
5. App-wide web infra (router, buildInfo,    -> web/src/lib/ (NOT a junk drawer; no domain code)
   API client wiring, document-level hooks)
6. Global CSS foundations                    -> web/src/styles/ (tokens stay in tokens.css for now)
7. Icons                                     -> packages/icons/src/*.svg (@momiji/icons, planned)
                                                until then: web/src/icons/*.svg
```

```text
Canonical layouts
web/src/ui/<Primitive>/      { <Primitive>.tsx, <Primitive>.css, <Primitive>.test.tsx, index.ts }
web/src/features/<feature>/  { <Feature>Page.tsx, <Thing>.tsx, <Thing>.css, <Thing>.test.tsx, useX.ts, index.ts }
packages/core/src/<domain>/  { <concept>.ts, <concept>.test.ts, index.ts }
packages/react/src/<domain>/ { use<Thing>.ts, use<Thing>.test.tsx, index.ts }  # planned
```

```ts
// Inside features/review/: import siblings directly
import { GradeBar } from './GradeBar';
// From outside features/review/: import only via the boundary
import { ReviewPage } from '../review';
```

## Checklist
- [ ] Module matches the first applicable slot in the decision tree (no domain code in `web/src/lib/`).
- [ ] Every module in `ui/`, `core`, or `react` has 2+ consumers; single-use code stays local (tokens remain in `web/src/styles/tokens.css`).
- [ ] One concept per file; types colocated with their owner; private helpers/subcomponents stay inline until reused.
- [ ] No grab-bag files (`shared.*`, `utils.*`, `helpers.*`, `types.ts`, `constants.ts`, `misc.*`, `hooks.ts`, `context.ts`-style) or plural collection components (`XModals.tsx`).
- [ ] `index.ts` exists only at public boundaries and never re-exports another barrel.
- [ ] Internal boundary imports target sibling files directly; external imports go through the boundary.
- [ ] Unit tests sit beside each unit (`<Unit>.test.ts(x)`) and split when the file splits.
- [ ] Features over ~12 files group sub-areas into subfolders (e.g., `features/lexicon/search/`).

**See also:** [naming.md](./naming.md) · [shared-logic.md](./shared-logic.md) · [component-design.md](./component-design.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
