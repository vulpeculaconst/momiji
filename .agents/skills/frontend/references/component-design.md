# Component Design
> Decompose screens into cohesive, composable React 19 components that stay small, typed, and reusable.

**Read when:** Building a new screen or component, splitting an overgrown file, reviewing prop APIs, or adding UI primitives.

## Rules
| Do | Don't |
|---|---|
| **1. Inventory first:** List every visual block in the mock/screen before writing JSX. | Coding top-down into one file and promising to "extract later." |
| **2. Spot reuse:** Flag repeated or likely-reusable blocks (cards, rows, badges, empty states). | Duplicating similar markup across screens with tiny copy tweaks. |
| **3. Check `web/src/ui/`:** Reuse existing primitives before creating new ones. | Re-implementing buttons, dialogs, fields, or layout wrappers inside features. |
| **4. Classify layers:** Label each piece a **primitive**, **composite**, or **feature view**. | Mixing generic visual primitives with domain fetching or route state. |
| **5. Sketch APIs:** Draft minimal prop types (variants, slots, callbacks) before coding. | Discovering prop shape ad hoc while piling flags into JSX. |
| **6. Build bottom-up:** Write code only after steps 1–5 are clear. | Writing a whole screen first and refactoring around accidental coupling. |
| **Cohesion:** Give each component one job and name it after that job. | Building god components that fetch, filter, format, animate, and lay out. |
| **Explicit variants:** Use a `variant`/`status` union or composition for modes. | Stacking boolean props (`isCompact`, `withIcon`, `hideFooter`, `isPrimary`). |
| **Size smell:** Split once a file exceeds ≈200 lines or >3 distinct concerns. | Letting 400-line components accumulate because they "still work." |
| **S — Single Responsibility:** One reason to change; separate data, state, and presentation. | Entangling validation math, API orchestration, and layout in one component. |
| **O — Open/Closed:** Extend via `children`, slots, and compound subcomponents. | Adding another boolean flag to a primitive for each new caller tweak. |
| **L — Liskov Substitution:** Honour the native element: spread props and pass `ref`. | Swallowing `className`, `aria-*`, `disabled`, or event handlers on wrappers. |
| **I — Interface Segregation:** Accept only the fields actually read (e.g. `glyph`, `label`). | Passing a whole domain object when the component reads two fields. |
| **D — Dependency Inversion:** Depend on hooks, callbacks, or adapters passed in. | Calling `fetch`, `localStorage`, or browser globals inside reusable UI. |
| **React 19 `ref`:** Accept `ref` as a regular prop on function components. | Wrapping new components in `React.forwardRef`. |
| **Compound components:** Share implicit state with Context + subcomponents (`Card.Header`). | Inspecting or injecting props into children with `React.cloneElement`. |
| **Async & context (`use`):** Use `use(promise)` or `use(Context)` where Suspense/conditional reads fit. | Hand-rolling `useEffect` + `loading` + `data` state for promises. |
| **Forms:** Use form `action`, `useActionState`, and `useOptimistic` where they fit. | Manual `onSubmit` + `preventDefault` + parallel pending/error flags. |
| **Derived state:** Compute derived values during render (memoize only if heavy). | Syncing props or state into another `useState` via `useEffect`. |

```tsx
// Avoid: boolean-prop soup
<Card isCompact hasBorder withFooter hideSubtitle={false} actionLabel="Save" onAction={save} />

// Prefer: explicit variant + composition
<Card variant="compact">
  <Card.Header title="Kanji" />
  <Card.Footer>
    <Button onClick={save}>Save</Button>
  </Card.Footer>
</Card>
```

```tsx
const CardCtx = createContext<{ compact: boolean } | null>(null);

export function Card({ variant = 'default', ref, children, ...props }: CardProps) {
  return (
    <CardCtx value={{ compact: variant === 'compact' }}>
      <article ref={ref} data-variant={variant} {...props}>{children}</article>
    </CardCtx>
  );
}
Card.Header = function CardHeader({ title }: { title: string }) {
  const ctx = use(CardCtx);
  return <header data-compact={ctx?.compact}>{title}</header>;
};
```

```tsx
// Avoid: useEffect for data flow / mirrored state
const [filtered, setFiltered] = useState(items);
useEffect(() => setFiltered(items.filter(matches)), [items, matches]);

// Prefer: derive directly during render
const filtered = items.filter(matches);
```

## Checklist
- [ ] Pre-build steps done: inventory → mark reuse → check `web/src/ui/` → classify → sketch APIs → code.
- [ ] Each component has one clear responsibility (≈ ≤200 lines, ≤3 concerns).
- [ ] Modes use explicit `variant` unions or composition—no boolean-prop pile-ups.
- [ ] SOLID holds: focused props (ISP), native element contract + `ref` (LSP), hooks/adapters over globals (DIP).
- [ ] React 19 idioms used: regular `ref` prop, Context + subcomponents (no `cloneElement`), `use()`, form actions/`useActionState`/`useOptimistic` where appropriate.
- [ ] Derived values are computed during render; no `useEffect` syncing or data flow.
- [ ] Reuses `web/src/ui/` primitives instead of duplicating markup inside feature views.

**See also:** [primitives-api.md](./primitives-api.md) · [shared-logic.md](./shared-logic.md) · [file-structure.md](./file-structure.md) · [platform-first.md](./platform-first.md)
