import { Fragment, type ReactNode } from "react";

/** Sentinel passed to `t()` interpolation so Japanese terms can be wrapped in `<span lang="ja">`. */
export const JA_SPAN_TOKEN = "\uE000";

/**
 * Splits a translated template on `JA_SPAN_TOKEN` and injects `jaText` strictly inside
 * `<span lang="ja">`, keeping surrounding prose in the document locale.
 */
export function renderWithJaSpan(template: string, jaText: string): ReactNode {
  const parts = template.split(JA_SPAN_TOKEN);
  if (parts.length < 2) {
    return template;
  }
  return parts.map((part, idx) => (
    // biome-ignore lint/suspicious/noArrayIndexKey: static template segments from a single split
    <Fragment key={idx}>
      {part}
      {idx < parts.length - 1 && <span lang="ja">{jaText}</span>}
    </Fragment>
  ));
}
