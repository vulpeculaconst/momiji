# Primitives API
> Contract rules for domain-agnostic UI primitives under `web/src/ui/`.

**Read when:** Creating or refactoring reusable primitives in `web/src/ui/<Primitive>/`, designing polymorphic `as` props, or defining shared component prop contracts.

## Rules

- **Domain isolation:** Keep primitives domain-agnostic in `web/src/ui/<Primitive>/` with zero imports from `features/`, route queries, or `lib/api`.
- **Polymorphism tier by role:** Use a constrained `as` discriminated union on interactive primitives (`Button`, `Link`, `Tab`) and open intrinsic tags (`keyof JSX.IntrinsicElements`) on structural primitives (`Surface`, `Stack`, `Text`, `Heading`) — not open generics on interactive controls or `asChild`/`cloneElement`.
- **Cross-platform boundary:** Treat `as` (DOM tags/CSS) as web-only; share pure prop contracts for future Expo/React Native clients.
- **Semantic props:** Expose consistent semantic tokens (`variant`, `size`, `tone`) rather than raw style props (`color`, `px`, `marginTop`).
- **Defaults & forwarding:** Default `type="button"` on `<button>` elements and `variant="secondary"` where appropriate; merge consumer `className` (never overwrite it) and spread rest props onto the root.
- **Direct `ref` prop:** Accept `ref` as a normal React 19 prop and forward it to the root element (not `React.forwardRef`).
- **State modes:** Support both controlled and uncontrolled usage (`value`/`defaultValue`) on stateful controls unless there is a clear reason to restrict to one.
- **Typed a11y contracts:** Enforce required accessibility props in TypeScript (e.g., icon-only buttons require `aria-label`) rather than relying on runtime warnings.
- **Compound subcomponents:** Compose multi-part widgets as subcomponents (`ModalDialog.Header`, `ModalDialog.Title`, `ModalDialog.Body`, `ModalDialog.Footer`), using a discriminated union when a default prop (`title`) is mutually exclusive with a header subcomponent — not `*Slot` `ReactNode` props (`headerSlot`) that force hidden duplicate headings for `aria-labelledby` or leak internal state/CSS classes.
- **Dedicated ARIA primitives:** Extract specialized roles (such as `Menu` over `Popover`) into their own `web/src/ui/<Primitive>/` component rather than stuffing `role="menu"`, roving keyboard logic, and `MenuItem` into a generic `Popover`.
- **JSDoc examples:** Add a brief JSDoc usage example on exported primitives.
- **Primitive consistency:** Use Momiji primitives for selects, radio groups, dialogs, and buttons instead of raw OS `<select>` or native radio groups.

### Discriminated-Union Interactive `as`

```tsx
import type { ComponentPropsWithRef } from "react";
import { Link, type LinkProps, type To } from "react-router-dom";

type BaseProps = { variant?: "primary" | "secondary"; size?: "sm" | "md" };

type ButtonProps = BaseProps &
  (
    | ({ as?: "button" } & ComponentPropsWithRef<"button">)
    | ({ as: "a"; href: string } & ComponentPropsWithRef<"a">)
    | ({ as: typeof Link; to: To } & LinkProps)
  );
```

### Icon-Only A11y Contract

```tsx
type LabelProps =
  | { iconOnly: true; "aria-label": string }
  | { iconOnly?: false; "aria-label"?: string };
```

**See also:** [component-design.md](./component-design.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [shared-logic.md](./shared-logic.md)
