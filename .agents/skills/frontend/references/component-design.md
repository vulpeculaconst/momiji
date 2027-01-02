# Component Design
> Decompose screens into cohesive, composable React 19 components that stay small, typed, and reusable.

**Read when:** Building a new screen or component, splitting an overgrown file, reviewing prop APIs, or adding UI primitives.

## Pre-Code Plan
1. **Inventory first:** List every visual block in the mock/screen before writing JSX.
2. **Spot reuse:** Flag repeated or likely-reusable blocks (cards, rows, badges, empty states).
3. **Check `web/src/ui/`:** Reuse existing primitives before creating new ones.
4. **Classify layers:** Label each piece a **primitive**, **composite**, or **feature view**, keeping generic visual primitives separate from domain fetching or route state.
5. **Sketch APIs:** Draft minimal prop types (variants, slots, callbacks) before coding.
6. **Build bottom-up:** Write code only after steps 1–5 are clear.

## React 19 & API Rules
- **Cohesion & size:** Give each component one job, following the split heuristic in [ENGINEERING.md](../../../../docs/architecture/ENGINEERING.md) (≈200 lines / >3 concerns); split out god components that mix fetching, filtering, formatting, animating, and layout.
- **Explicit variants & composition:** Model modes with a `variant`/`status` union or compound subcomponents (`children`, slots) rather than stacking boolean props (`isCompact`, `withIcon`, `hideFooter`, `isPrimary`), which multiply impossible states.
- **Native contract & narrow props:** Forward `ref`, spread rest props onto the root so `className`/`aria-*`/`disabled`/handlers stay intact, and accept only the fields actually read instead of whole domain objects for two fields.
- **Inject dependencies:** Pass hooks, callbacks, or adapters into reusable UI rather than calling `fetch`, `localStorage`, or browser globals inside it.
- **Async & context (`use`):** Read promises and contexts with `use(promise)` or `use(Context)` where Suspense or conditional reads fit, rather than hand-rolling `useEffect` + `loading` + `data` state.
- **Forms:** Use `action`/`useActionState`/`useOptimistic` for async mutations and plain `FormData` reads for simple forms (see [platform-first.md](./platform-first.md)), rather than manual `onSubmit` + `preventDefault` + parallel pending/error flags.
- **Derived state:** Compute derived values during render (memoize only if measurably heavy) rather than syncing props or state into another `useState` via `useEffect`; for dialog/editor draft resets, use an explicit `resetKey` (see [gotchas.md](./gotchas.md)).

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

**See also:** [primitives-api.md](./primitives-api.md) · [shared-logic.md](./shared-logic.md) · [platform-first.md](./platform-first.md)
