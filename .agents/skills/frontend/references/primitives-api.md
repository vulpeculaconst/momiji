# Primitives API
> Contract rules for domain-agnostic UI primitives under `web/src/ui/`.

**Read when:** Creating or refactoring reusable primitives in `web/src/ui/<Primitive>/`, designing polymorphic `as` props, or defining shared component prop contracts.

## Rules
| Do | Don't |
|---|---|
| Keep primitives domain-agnostic in `web/src/ui/<Primitive>/` with no imports from `features/` or `lib/api`. | Import feature state, route queries, or API clients inside a primitive. |
| Pick polymorphism tier by role: interactive primitives use a constrained `as` allowlist; structural primitives use open intrinsic tags. | Use open generic polymorphism on interactive primitives (`Button`, `Link`, `Tab`). |
| Type interactive `as` as a discriminated union so invalid element props fail at compile time. | Use `asChild` or `cloneElement` to swap underlying elements. |
| Treat `as` as web-only and share pure prop contracts for future Expo/React Native clients. | Expect `as` (DOM tags/CSS) to be a cross-platform sharing mechanism. |
| Expose semantic variants/tokens (`variant`, `size`, `tone`) with consistent vocabulary across primitives. | Expose raw style props (`color`, `px`, `marginTop`) instead of semantic variants or tokens. |
| Set sensible defaults (`type="button"` on buttons, `variant="secondary"`), merge `className`, and spread rest props onto the root. | Overwrite consumer `className` or omit `type="button"` on `<button>` elements. |
| Accept `ref` as a normal React 19 prop and pass it to the root element. | Wrap primitives in `React.forwardRef`. |
| Support both controlled and uncontrolled usage (`value`/`defaultValue`) on stateful controls. | Force only controlled or only uncontrolled state without a clear reason. |
| Enforce required a11y props in TypeScript (e.g. icon-only buttons require `aria-label`). | Leave required labels optional and rely on runtime warnings alone. |
| Compose multi-part widgets with compound subcomponents (`ModalDialog.Header`, `ModalDialog.Title`, `ModalDialog.Body`, `ModalDialog.Footer`), using a discriminated union when a default prop (`title`) is mutually exclusive with a header subcomponent. | Flatten sub-parts into `*Slot` `ReactNode` props (`headerSlot`) that force hidden duplicate headings for `aria-labelledby`, or leak internal state/CSS classes. |
| Extract specialized ARIA primitives (`Menu` over `Popover`) into their own `web/src/ui/<Primitive>/` component rather than multiplexing unrelated roles into one base primitive. | Stuff `role="menu"`, roving keyboard logic, and `MenuItem` into a generic `Popover` disclosure primitive. |
| Use Momiji primitives for selects, radio groups, dialogs, and buttons consistently. | Ship raw OS `<select>` or native radio groups when a Momiji primitive applies. |

### Polymorphism Tiers

Choose the tier from the primitive's role:

- **Interactive primitives** (`Button`, `Link`, `Tab`): constrained `as` allowlist typed as a discriminated union so wrong-element props (e.g. `href` on `<button>` or `type` on `<a>`) fail at compile time.
- **Structural primitives** (`Surface`, `Stack`, `Text`, `Heading`): open intrinsic tags (`as?: keyof JSX.IntrinsicElements`), defaulting to the semantic element (`div`, `p`, `h2`, etc.).

> Note: `as` is **not** a cross-platform sharing mechanism for Expo—React Native has no DOM tags or CSS. Share prop contracts instead.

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

## Checklist
- [ ] Lives in `web/src/ui/<Primitive>/` with zero imports from `features/` or `lib/api`.
- [ ] Correct polymorphism tier chosen (discriminated union for interactive; `keyof JSX.IntrinsicElements` for structural); no `asChild`/`cloneElement`.
- [ ] Sensible defaults applied (e.g. `type="button"` on button elements, `variant="secondary"`).
- [ ] Rest props spread onto the root element.
- [ ] React 19 `ref` prop passed directly (no `forwardRef`) and `className` merged, never overwritten.
- [ ] Controlled + uncontrolled support (`value`/`defaultValue`) implemented where stateful.
- [ ] Consistent prop vocabulary used (`variant`, `size`, `tone`) — no raw style props.
- [ ] Compound subcomponents used for multi-part primitives (e.g. `ModalDialog.Header`, `ModalDialog.Title`, `ModalDialog.Body`, `ModalDialog.Footer`), with discriminated unions where default props and subcomponents are mutually exclusive.
- [ ] Specialized ARIA primitives (`Menu` over `Popover`) live in their own `web/src/ui/<Primitive>/` component instead of multiplexing roles in one base primitive.
- [ ] Required a11y props enforced by TypeScript (e.g. icon-only button requires `aria-label`).
- [ ] No leaked internal state or CSS class details in the public API.
- [ ] Brief JSDoc usage example on exported primitives.
- [ ] Replaces raw OS `<select>` or native radio groups when a Momiji primitive applies.

**See also:** [component-design.md](./component-design.md) · [accessibility-i18n.md](./accessibility-i18n.md) · [shared-logic.md](./shared-logic.md)
