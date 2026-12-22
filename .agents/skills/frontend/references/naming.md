# Naming Conventions
> Consistent casing, role suffixes, and domain language across `packages/core`, `packages/react`, and `web`.

**Read when:** Creating or renaming files, folders, components, hooks, CSS classes, custom properties, or i18n keys.

## Rules

### Casing & Files
| Do | Don't |
|---|---|
| PascalCase for components and colocated CSS/tests: `KanjiResultList.tsx`, `KanjiResultList.css`, `KanjiResultList.test.tsx` | `kanji-result-list.tsx` or `kanjiResultList.css` |
| PascalCase for `ui/` primitive folders: `Button/`, `ModalDialog/` | `button/`, `modal-dialog/` |
| Lowercase domain nouns for feature folders and `core`/`react` domain folders: `lexicon`, `collections`, `auth` | `Lexicon/`, `collection_management/` |
| camelCase for non-component modules: `deckTree.ts`, `buildInfo.ts` | `DeckTree.ts`, `deck-tree.ts` |
| Hooks as `useX.ts` or `useX.tsx`; providers as `XProvider.tsx` with `XContext` inside the same file | `XContext.tsx` split out, or `use-x.ts` |
| kebab-case for CSS classes (`.btn-primary`) and custom properties (`--surface-paper`) | `.btnPrimary`, `--surfacePaper` |
| `namespace:area.key` for i18n keys | Flat keys or camelCase namespaces with mixed separators |
| Leave existing kebab-case test setup/stub files alone (`pwa-register-stub.ts`) | Add new kebab-case `.ts`/`.tsx` files |
| Name generic UI icons in `packages/icons/src/` by visual glyph/shape (`ellipsis-vertical`, `ellipsis-horizontal`, `unlink`, `pencil`); reserve prefixes (`entity-*`, `position-*`, `rikusho-*`, `bookmark-*`) for domain emblems | Name generic icons after UI intent (`more-vertical`, `more-horizontal`, `row-menu-icon`) |

### Role Suffixes
| Do | Don't |
|---|---|
| `…Page` for routed screens (`LexiconPage.tsx`) | `LexiconScreen.tsx`, `LexiconRoute.tsx` |
| `…View` for a major region inside a page (`CollectionDetailView.tsx`) | `CollectionDetailSection.tsx`, `CollectionDetailPane.tsx` |
| `…Dialog` / `…Popover` for overlays (`DeleteCollectionDialog.tsx`, `DeckFilterPopover.tsx`) | `DeleteCollectionModal.tsx`, `CollectionEditModals.tsx` |
| `…List` / `…Grid` / `…Row` / `…Tile` for collections and items (`KanjiResultList.tsx`, `KanjiTile.tsx`) | `KanjiItems.tsx`, `KanjiCardRowThing.tsx` |
| `…Field` / `…Picker` / `…Control` / `…Toggle` for inputs (`RadicalPicker.tsx`, `ReviewToggle.tsx`) | `RadicalInputBox.tsx`, `ReviewSwitchThing.tsx` |
| `…EmptyState`, `…Provider`, `…Layout` for structural roles (`DeckEmptyState.tsx`, `AuthProvider.tsx`, `AppLayout.tsx`) | `NoDecks.tsx`, `AuthWrapper.tsx`, `Shell.tsx` |

### Picking a Good Name
| Do | Don't |
|---|---|
| 1. Name the *what*, not the *where/how*: `deckTree.ts` | `CollectionHelpers.ts`, `sidebarLogic.ts` |
| 2. Combine domain noun + role suffix: `RadicalEmblem`, `CollectionPolicyFields` | `RadicalBox`, `CollectionMisc` |
| 3. Reuse ubiquitous language from the API and `DESIGN.md` everywhere: Kanji, Radical, Collection, Deck, Overlay | Synonyms like "Group", "Tag", "Card", "Set" for the same concept |
| 4. Split any file whose honest name needs "and", "utils", or "shared" | `utils.ts`, `helpers.ts`, `common.ts`, `SettingsShared.tsx` |
| 5. Use `is`/`has`/`can`/`should` for booleans, `onX` props / `handleX` locals for handlers, and verbs (`resolveX`, `computeX`, `parseX`, `formatX`) for functions | `loading`, `clickProp`, `deckFromTree` |
| 6. Spell words out; allow only established abbreviations (`id`, `url`, `api`, `i18n`, `srs`) | `col`, `rad`, `cfg`, `btnData`, `mgr` |
| 7. Match the filename to its primary export (`KanjiResultList.tsx` exports `KanjiResultList`) | `index.tsx` holding implementation, or `List.tsx` exporting `KanjiResultList` |

### Concrete Splits
| Do | Don't |
|---|---|
| `deckTree.ts` + `collectionPolicy.ts` | `shared.ts` |
| Focused concept files (e.g., `AccountIdentityFields.tsx`, `ReviewQuotaFields.tsx`) | `SettingsShared.tsx` |
| One file per dialog (`DeleteCollectionDialog.tsx`, `RenameCollectionDialog.tsx`) | `CollectionEditModals.tsx` |

```ts
// Example: cohesive verbs, booleans, and handlers
const hasUnsavedChanges = isDirty && canSubmit;
const resolvedTitle = formatDeckTitle(parseDeckPath(path));

function handleSave() {
  onSave(resolveCollectionPolicy(draft));
}
```

## Checklist
- [ ] Filename matches its primary export and follows the casing rule for its role.
- [ ] New TS/TSX modules use PascalCase (components) or camelCase (non-components) — never kebab-case.
- [ ] Generic UI icons in `packages/icons/src/` are named by visual glyph/shape (not UI intent); domain emblems keep semantic prefixes.
- [ ] Component names use canonical domain nouns (`Kanji`, `Radical`, `Collection`, `Deck`, `Overlay`) plus a standard role suffix.
- [ ] No new `shared`, `utils`, `helpers`, or multi-dialog grab-bag files.
- [ ] Booleans start with `is`/`has`/`can`/`should`; handlers use `onX` (props) and `handleX` (locals); functions start with clear verbs.
- [ ] CSS classes and custom properties are kebab-case; i18n keys follow `namespace:area.key`.
- [ ] Providers keep `XContext` inside `XProvider.tsx`.

**See also:** [file-structure.md](./file-structure.md) · [component-design.md](./component-design.md) · [DESIGN.md](../../../../docs/design/DESIGN.md)
