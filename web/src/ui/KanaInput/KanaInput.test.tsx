import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createRef, type ReactElement, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { FormField } from "../FormField/FormField";
import { KanaInput } from "./KanaInput";
import { useKanaInputProps } from "./useKanaInputProps";

async function renderWithI18n(ui: ReactElement) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

function ControlledKanaHarness({ mode = "auto" }: { mode?: "auto" | "hiragana" | "katakana" }) {
  const [value, setValue] = useState("");
  const [cleared, setCleared] = useState(0);
  return (
    <FormField hint="Type romaji">
      <FormField.Label>Reading</FormField.Label>
      <KanaInput
        mode={mode}
        value={value}
        onValueChange={setValue}
        onClear={() => setCleared((count) => count + 1)}
        clearLabel="Clear reading"
      />
      <FormField.Hint />
      <span data-testid="cleared-count">{cleared}</span>
    </FormField>
  );
}

function NonSelectableTypeHarness() {
  const { inputProps } = useKanaInputProps();
  return <input type="email" aria-label="Email input" {...inputProps} />;
}

describe("KanaInput", () => {
  afterEach(() => {
    cleanup();
  });

  it("integrates with FormField context, attributes, clear button, and passes axe", async () => {
    const { container } = await renderWithI18n(<ControlledKanaHarness />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    expect(input).toHaveClass("field-control", "kana-input");
    expect(input).toHaveAttribute("lang", "ja");
    expect(input).toHaveAttribute("autocapitalize", "none");
    expect(input).toHaveAttribute("autocorrect", "off");
    expect(input).toHaveAttribute("autocomplete", "off");
    expect(input).toHaveAttribute("spellcheck", "false");
    expect(input).toHaveAccessibleDescription("Type romaji");

    fireEvent.change(input, { target: { value: "ta.beru", selectionStart: 7 } });
    expect(input.value).toBe("た.べる");

    const clearBtn = screen.getByRole("button", { name: "Clear reading" });
    fireEvent.click(clearBtn);
    expect(input.value).toBe("");
    expect(screen.getByTestId("cleared-count")).toHaveTextContent("1");

    const results = await axe(container);
    expect(results.violations).toHaveLength(0);
  });

  it("renders standalone outside FormField and forwards ref and className", async () => {
    const ref = createRef<HTMLInputElement>();
    await renderWithI18n(
      <KanaInput ref={ref} aria-label="Standalone reading" className="custom-class" />,
    );
    const input = screen.getByLabelText("Standalone reading") as HTMLInputElement;

    expect(ref.current).toBe(input);
    expect(input).toHaveClass("field-control", "kana-input", "custom-class");

    fireEvent.change(input, { target: { value: "SHOKU", selectionStart: 5 } });
    expect(input.value).toBe("ショク");

    fireEvent.change(input, { target: { value: "KO-HI-", selectionStart: 6 } });
    expect(input.value).toBe("コーヒー");
  });

  it("handles uncontrolled clear and forces script via mode prop", async () => {
    const onClear = vi.fn();
    await renderWithI18n(
      <KanaInput
        aria-label="Reading"
        defaultValue=""
        mode="hiragana"
        onClear={onClear}
        clearLabel="Clear"
      />,
    );
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    fireEvent.change(input, { target: { value: "SHOKU", selectionStart: 5 } });
    expect(input.value).toBe("しょく");

    fireEvent.click(screen.getByRole("button", { name: "Clear" }));
    expect(input.value).toBe("");
    expect(onClear).toHaveBeenCalledTimes(1);
  });

  it("preserves mid-string caret position after conversion", async () => {
    await renderWithI18n(<KanaInput aria-label="Reading" defaultValue="たべる" />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;
    input.focus();

    fireEvent.change(input, { target: { value: "たkaべる", selectionStart: 3 } });
    expect(input.value).toBe("たかべる");
    expect(input.selectionStart).toBe(2);
    expect(input.selectionEnd).toBe(2);
  });

  it("leaves composing text intact during native IME composition and converts on compositionEnd", async () => {
    const onCompositionStart = vi.fn();
    const onCompositionEnd = vi.fn();
    await renderWithI18n(
      <KanaInput
        aria-label="Reading"
        onCompositionStart={onCompositionStart}
        onCompositionEnd={onCompositionEnd}
      />,
    );
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    fireEvent.compositionStart(input);
    expect(onCompositionStart).toHaveBeenCalledTimes(1);

    fireEvent.change(input, { target: { value: "shoku", selectionStart: 5 } });
    expect(input.value).toBe("shoku");

    fireEvent.compositionEnd(input);
    expect(onCompositionEnd).toHaveBeenCalledTimes(1);
    expect(input.value).toBe("しょく");
  });

  it("does not jump caret during consecutive OS IME compositions", async () => {
    await renderWithI18n(<KanaInput aria-label="Reading" />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;
    input.focus();

    // First composition commits Japanese text unchanged before compositionEnd.
    fireEvent.compositionStart(input);
    fireEvent.change(input, { target: { value: "た", selectionStart: 1 } });
    fireEvent.compositionEnd(input);
    expect(input.value).toBe("た");

    // Second composition extends the text; stale caret=1 must not fire.
    fireEvent.compositionStart(input);
    fireEvent.change(input, { target: { value: "たべ", selectionStart: 2 } });
    expect(input.value).toBe("たべ");
    expect(input.selectionStart).toBe(2);
  });

  it("preserves pre-existing Latin text on cancelled IME composition", async () => {
    await renderWithI18n(<KanaInput aria-label="Reading" defaultValue="a" />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    fireEvent.compositionStart(input);
    fireEvent.compositionEnd(input);
    expect(input.value).toBe("a");
  });

  it("recovers from blur during active IME composition", async () => {
    await renderWithI18n(<KanaInput aria-label="Reading" />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    fireEvent.compositionStart(input);
    fireEvent.change(input, { target: { value: "nihon", selectionStart: 5 } });
    fireEvent.blur(input);
    expect(input.value).toBe("nihon");

    fireEvent.change(input, { target: { value: "ta", selectionStart: 2 } });
    expect(input.value).toBe("た");
  });

  it("guards setSelectionRange on non-selectable input types", async () => {
    await renderWithI18n(<NonSelectableTypeHarness />);
    const input = screen.getByLabelText("Email input") as HTMLInputElement;
    input.focus();

    expect(() => {
      fireEvent.change(input, { target: { value: "ta" } });
    }).not.toThrow();
    expect(input.value).toBe("た");
  });

  it("finalizes trailing n and N on blur", async () => {
    const onBlur = vi.fn();
    await renderWithI18n(<KanaInput aria-label="Reading" onBlur={onBlur} />);
    const input = screen.getByLabelText("Reading") as HTMLInputElement;

    fireEvent.change(input, { target: { value: "nihon", selectionStart: 5 } });
    expect(input.value).toBe("にほn");
    fireEvent.blur(input);
    expect(input.value).toBe("にほん");
    expect(onBlur).toHaveBeenCalledTimes(1);

    fireEvent.change(input, { target: { value: "NIHON", selectionStart: 5 } });
    expect(input.value).toBe("ニホN");
    fireEvent.blur(input);
    expect(input.value).toBe("ニホン");
  });
});
