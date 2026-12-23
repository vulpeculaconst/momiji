import type { KeyboardEvent as ReactKeyboardEvent } from "react";

/**
 * Returns true for Enter / NumpadEnter key events (including IME confirmation events).
 */
export function isEnterKeyEvent(event: { key: string; code?: string }): boolean {
  return event.key === "Enter" || event.code === "Enter" || event.code === "NumpadEnter";
}

const NON_TEXT_INPUT_TYPES = new Set(["submit", "reset", "button", "image"]);

/**
 * Prevents implicit HTML `<form>` submission when pressing Enter inside a text-like `<input>`
 * within overlay editor dialogs. Leaves `<textarea>` newlines, `<button type="submit">`, and
 * button-typed `<input>` activation untouched.
 */
export function preventImplicitOverlayFormSubmit(event: ReactKeyboardEvent<HTMLFormElement>): void {
  if (
    event.target instanceof HTMLInputElement &&
    !NON_TEXT_INPUT_TYPES.has(event.target.type) &&
    isEnterKeyEvent(event)
  ) {
    event.preventDefault();
  }
}
