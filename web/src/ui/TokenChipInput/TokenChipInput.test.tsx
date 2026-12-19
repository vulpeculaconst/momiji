import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import { TokenChipInput } from "./TokenChipInput";

const XSS_PAYLOAD = "<img src=x onerror=alert(1)>";

function TokenChipInputHarness({
  labelAction,
  clearAllLabel,
  clearAllAriaLabel,
  disabled = false,
}: {
  labelAction?: ReactElement;
  clearAllLabel?: string;
  clearAllAriaLabel?: string;
  disabled?: boolean;
}) {
  const [tokens, setTokens] = useState<string[]>(["sakura"]);
  return (
    <TokenChipInput
      label="Tags"
      labelAction={labelAction}
      clearAllLabel={clearAllLabel}
      clearAllAriaLabel={clearAllAriaLabel}
      disabled={disabled}
      tokens={tokens}
      onChange={setTokens}
      commitOnComma
      maxTokens={3}
      maxLength={12}
      suggestions={["sakura", "spring", "week-4"]}
      suggestionsLabel="Existing tags"
    />
  );
}

describe("TokenChipInput", () => {
  afterEach(() => {
    cleanup();
  });

  it("commits via Enter/comma, guards IME, removes via Backspace/close, enforces caps, and supports unified chip box + labelAction", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <TokenChipInputHarness labelAction={<button type="button">Clear all</button>} />
      </I18nextProvider>,
    );
    const input = screen.getByLabelText("Tags");
    expect(screen.getByRole("button", { name: "Clear all" })).toBeInTheDocument();

    const chipBox = container.querySelector(".token-chip-box") as HTMLElement;
    expect(chipBox).not.toBeNull();
    expect(chipBox.querySelector("ul.token-chip-list")).not.toBeNull();
    expect(chipBox.querySelector("input.token-chip-input")).toBe(input);

    // Clicking chip box focuses the embedded input.
    fireEvent.click(chipBox);
    expect(document.activeElement).toBe(input);

    // IME composition Enter is ignored.
    fireEvent.change(input, { target: { value: "さくら" } });
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    expect(screen.queryByRole("button", { name: "Remove tag さくら" })).not.toBeInTheDocument();

    // Normal Enter commits token.
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getByRole("button", { name: "Remove tag さくら" })).toBeInTheDocument();
    expect(input).toHaveValue("");

    // Duplicate validation feedback sets data-invalid on the unified box.
    fireEvent.change(input, { target: { value: "SAKURA" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getByRole("alert")).toHaveTextContent("Already added.");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(chipBox).toHaveAttribute("data-invalid", "true");

    // Max length validation feedback.
    fireEvent.change(input, { target: { value: "too-long-tag-value" } });
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getByRole("alert")).toHaveTextContent("Must be 12 characters or fewer.");

    // Comma commit adds 3rd token and hides used suggestion.
    fireEvent.change(input, { target: { value: "spring," } });
    expect(screen.getByRole("button", { name: "Remove tag spring" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "spring" })).not.toBeInTheDocument();

    // Max tokens enforced on suggestion click when at limit (3).
    const week4Btn = screen.getByRole("button", { name: "week-4" });
    expect(week4Btn).toBeDisabled();

    // Backspace on empty input removes last token ("spring").
    fireEvent.keyDown(input, { key: "Backspace" });
    expect(screen.queryByRole("button", { name: "Remove tag spring" })).not.toBeInTheDocument();

    // Clicking chip remove button removes "sakura".
    fireEvent.click(screen.getByRole("button", { name: "Remove tag sakura" }));
    expect(screen.queryByRole("button", { name: "Remove tag sakura" })).not.toBeInTheDocument();

    // Clicking remaining suggestion adds it.
    fireEvent.click(screen.getByRole("button", { name: "week-4" }));
    expect(screen.getByRole("button", { name: "Remove tag week-4" })).toBeInTheDocument();
  });

  it("renders trailing Clear button inside token-chip-box, clears all tokens, restores focus, and respects disabled", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container, rerender } = render(
      <I18nextProvider i18n={i18n}>
        <TokenChipInputHarness clearAllLabel="Clear" clearAllAriaLabel="Clear tags" />
      </I18nextProvider>,
    );

    const chipBox = container.querySelector(".token-chip-box") as HTMLElement;
    const input = screen.getByLabelText("Tags");
    const clearBtn = screen.getByRole("button", { name: "Clear tags" });

    expect(clearBtn).toHaveClass("token-chip-clear-btn");
    expect(clearBtn).toHaveTextContent("Clear");
    expect(chipBox.contains(clearBtn)).toBe(true);

    // Clicking Clear removes all tokens, hides the button, and focuses the input.
    fireEvent.click(clearBtn);
    expect(screen.queryByRole("button", { name: "Remove tag sakura" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Clear tags" })).not.toBeInTheDocument();
    expect(input).toHaveFocus();

    // Adding a suggestion brings back the Clear button; disabled disables it and clearAllLabel acts as fallback aria-label.
    fireEvent.click(screen.getByRole("button", { name: "spring" }));
    expect(screen.getByRole("button", { name: "Clear tags" })).toBeInTheDocument();

    rerender(
      <I18nextProvider i18n={i18n}>
        <TokenChipInputHarness clearAllLabel="Clear" disabled />
      </I18nextProvider>,
    );
    expect(screen.getByRole("button", { name: "Clear" })).toBeDisabled();
  });

  it("inherits inputId, invalid, describedBy, and disabled from enclosing FormField when omitted", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <FormField
          id="deck-tags"
          hint="Up to 5 tags."
          error="At least one tag is required."
          disabled
        >
          <FormField.Label>Deck tags</FormField.Label>
          <TokenChipInput tokens={["jlpt-n5"]} onChange={() => {}} />
          <FormField.Hint />
          <FormField.Error />
        </FormField>
      </I18nextProvider>,
    );

    const input = screen.getByLabelText("Deck tags");
    const chipBox = container.querySelector(".token-chip-box") as HTMLElement;
    expect(input).toHaveAttribute("id", "deck-tags");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAttribute("aria-describedby", "deck-tags-hint deck-tags-error");
    expect(input).toBeDisabled();
    expect(chipBox).toHaveAttribute("data-invalid", "true");
    expect(chipBox).toHaveAttribute("data-disabled", "true");
  });

  it("renders HTML payloads in label, tokens, and suggestions strictly as text without inline styles", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <TokenChipInput
          label={`Tags ${XSS_PAYLOAD}`}
          tokens={[XSS_PAYLOAD]}
          onChange={() => {}}
          suggestions={[XSS_PAYLOAD, `Sug ${XSS_PAYLOAD}`]}
          suggestionsLabel={`Suggestions ${XSS_PAYLOAD}`}
        />
      </I18nextProvider>,
    );

    expect(screen.getByLabelText(`Tags ${XSS_PAYLOAD}`)).toBeInTheDocument();
    expect(screen.getByText(XSS_PAYLOAD)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: `Sug ${XSS_PAYLOAD}` })).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("[style]")).toBeNull();
  });

  it("passes vitest-axe in default, FormField error, and disabled states", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <TokenChipInputHarness clearAllLabel="Clear" clearAllAriaLabel="Clear tags" />
        <FormField
          id="deck-tags-a11y"
          hint="Up to 5 tags."
          error="At least one tag is required."
          disabled
        >
          <FormField.Label>Deck tags</FormField.Label>
          <TokenChipInput tokens={["jlpt-n5"]} onChange={() => {}} />
          <FormField.Hint />
          <FormField.Error />
        </FormField>
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
