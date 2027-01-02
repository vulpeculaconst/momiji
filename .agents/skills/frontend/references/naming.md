# Naming Conventions
> Consistent casing, role suffixes, and domain language across `packages/core`, `packages/react`, and `web`.

**Read when:** Creating or renaming files, folders, components, hooks, CSS classes, custom properties, or i18n keys.

## Casing & Files

| Artifact | Convention | Example | Not |
|---|---|---|---|
| Components & colocated CSS/tests | PascalCase | `KanjiResultList.tsx`, `KanjiResultList.css`, `KanjiResultList.test.tsx` | `kanji-result-list.tsx`, `kanjiResultList.css` |
| `ui/` primitive folders | PascalCase | `Button/`, `ModalDialog/` | `button/`, `modal-dialog/` |
| Feature, `core/`, & `react/` domain folders | Lowercase domain nouns | `lexicon`, `collections`, `auth` | `Lexicon/`, `collection_management/` |
| Non-component modules | camelCase | `deckTree.ts`, `buildInfo.ts` | `DeckTree.ts`, `deck-tree.ts` |
| Hooks & providers | `useX.ts` / `useX.tsx`; `XProvider.tsx` with `XContext` in the same file | `useX.ts`, `AuthProvider.tsx` | `use-x.ts`, split-out `XContext.tsx` |
| CSS classes & custom properties | kebab-case | `.btn-primary`, `--surface-paper` | `.btnPrimary`, `--surfacePaper` |
| i18n keys | `namespace:area.key` | `common:err.generic` | Flat keys or camelCase namespaces with mixed separators |
| Existing kebab-case test setup/stub files | Leave existing files alone | — | New kebab-case `.ts`/`.tsx` files |
| Generic UI icons (`packages/icons/src/`) | Visual glyph/shape; reserve `entity-*`, `position-*`, `rikusho-*`, `bookmark-*` for domain emblems | `ellipsis-vertical`, `ellipsis-horizontal`, `unlink`, `pencil` | Intent names (`more-vertical`, `more-horizontal`, `row-menu-icon`) |

## Role Suffixes

| Role | Suffix | Example | Avoid |
|---|---|---|---|
| Routed screens | `…Page` | `LexiconPage.tsx` | `LexiconScreen.tsx`, `LexiconRoute.tsx` |
| Major region inside a page | `…View` | `CollectionDetailView.tsx` | `CollectionDetailSection.tsx`, `CollectionDetailPane.tsx` |
| Overlays | `…Dialog`, `…Popover` | `DeleteCollectionDialog.tsx`, `DeckFilterPopover.tsx` | `DeleteCollectionModal.tsx`, `CollectionEditModals.tsx` |
| Collections & items | `…List`, `…Grid`, `…Row`, `…Tile` | `KanjiResultList.tsx`, `KanjiTile.tsx` | `KanjiItems.tsx` |
| Inputs | `…Field`, `…Picker`, `…Control`, `…Toggle` | `RadicalPicker.tsx`, `ReviewToggle.tsx` | `RadicalInputBox.tsx` |
| Structural roles | `…EmptyState`, `…Provider`, `…Layout` | `DeckEmptyState.tsx`, `AuthProvider.tsx`, `AppLayout.tsx` | `NoDecks.tsx`, `AuthWrapper.tsx`, `Shell.tsx` |

## Picking a Good Name

- **Name the *what* & match export:** Name what a module models rather than where or how it runs (`deckTree.ts`, not `CollectionHelpers.ts` or `sidebarLogic.ts`), and match the filename to its primary export (`KanjiResultList.tsx` exports `KanjiResultList`, not `List.tsx`).
- **Canonical noun + role suffix:** Combine the canonical domain noun (`Kanji`, `Radical`, `Collection`, `Deck`, `Overlay`) with a role suffix (`RadicalEmblem`, `CollectionPolicyFields`); avoid synonyms ("Group", "Tag", "Card", "Set") and vague suffixes (`RadicalBox`, `CollectionMisc`).
- **Handler prefixes:** Use `onX` for callback props and `handleX` for local handlers rather than `clickProp` or inconsistent prefixes.
- **Split grab-bag names:** Split any file whose honest name needs "and", "utils", or "shared" (e.g., `DeleteCollectionDialog.tsx` + `RenameCollectionDialog.tsx`); avoid `utils.ts`, `helpers.ts`, `common.ts`, `SettingsShared.tsx`, and `CollectionEditModals.tsx`.

**See also:** [file-structure.md](./file-structure.md) · [component-design.md](./component-design.md) · [DESIGN.md](../../../../docs/design/DESIGN.md)
