import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createRef, type ReactElement, useCallback, useState } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { SegmentedControl } from "../SegmentedControl/SegmentedControl";
import { FieldInputFrame, FormField, useFormField } from "./FormField";

async function renderWithI18n(ui: ReactElement) {
  const i18n = await createI18nInstance({
    lng: "en",
    plugins: [initReactI18next],
  });
  return {
    i18n,
    ...render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>),
  };
}

function FrameRefSwitchHarness() {
  const [affix, setAffix] = useState(false);
  const [frameTag, setFrameTag] = useState("none");
  const handleFrameRef = useCallback((node: HTMLElement | null) => {
    setFrameTag(node?.tagName ?? "none");
  }, []);

  return (
    <div>
      <button type="button" onClick={() => setAffix((current) => !current)}>
        Toggle frame affix
      </button>
      <FieldInputFrame
        aria-label="Frame target"
        frameRef={handleFrameRef}
        startIcon={affix ? "search" : undefined}
        onClear={affix ? () => {} : undefined}
        clearLabel="Clear frame target"
      />
      <span data-testid="frame-tag">{frameTag}</span>
    </div>
  );
}

function CustomContextControl() {
  const ctx = useFormField();
  return (
    <button
      type="button"
      id={ctx.inputId}
      aria-labelledby={ctx.labelId}
      aria-invalid={ctx.isInvalid || undefined}
      aria-describedby={ctx.getDescribedBy("extra-a extra-b")}
      disabled={ctx.disabled}
    >
      Custom
    </button>
  );
}

function ClearableInputHarness({
  disabled = false,
  showClear,
}: {
  disabled?: boolean;
  showClear?: boolean;
}) {
  const [value, setValue] = useState("");
  return (
    <FormField disabled={disabled}>
      <FormField.Label>Query</FormField.Label>
      <FormField.Input
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onClear={() => setValue("")}
        clearLabel="Clear query"
        showClear={showClear}
      />
    </FormField>
  );
}

function ClearableTextareaHarness() {
  const [value, setValue] = useState("Tree beside a river");
  return (
    <FormField>
      <FormField.Label>Mnemonic</FormField.Label>
      <FormField.Textarea
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onClear={() => setValue("")}
        clearLabel="Clear mnemonic"
      />
    </FormField>
  );
}

function AffixClearHarness() {
  const [value, setValue] = useState("");
  return (
    <FormField>
      <FormField.Label>Lookup</FormField.Label>
      <FormField.Input
        type="search"
        startIcon="search"
        endIcon="help-circle"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        onClear={() => setValue("")}
        clearLabel="Clear lookup"
      />
    </FormField>
  );
}

describe("FormField", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("wires label, hint, error, aria-invalid, and aria-describedby automatically via useId", async () => {
    const { container } = await renderWithI18n(
      <FormField hint="Must be at least 12 characters." error="Password is too short.">
        <FormField.Label>Password</FormField.Label>
        <FormField.Input aria-describedby="external-policy" />
        <FormField.Hint />
        <FormField.Error />
      </FormField>,
    );

    const root = container.firstElementChild as HTMLElement;
    expect(root.tagName).toBe("DIV");
    expect(root).toHaveClass("momiji-field");

    const input = screen.getByLabelText("Password");
    const label = screen.getByText("Password");
    const hint = screen.getByText("Must be at least 12 characters.");
    const alert = screen.getByRole("alert");

    expect(input.id).toBeTruthy();
    expect(label).toHaveAttribute("for", input.id);
    expect(label).toHaveAttribute("id", `${input.id}-label`);
    expect(label).toHaveClass("field-label");

    expect(hint).toHaveAttribute("id", `${input.id}-hint`);
    expect(hint).toHaveClass("field-hint");

    expect(alert).toHaveAttribute("id", `${input.id}-error`);
    expect(alert).toHaveClass("field-error");
    expect(alert).toHaveTextContent("Password is too short.");
    expect(alert.querySelector("svg.icon-sm")).toBeInTheDocument();

    expect(input).toHaveClass("field-control");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAttribute(
      "aria-describedby",
      `${input.id}-hint ${input.id}-error external-policy`,
    );
  });

  it("supports custom id, as='search', inline Hint/Error children, and omits empty slots", async () => {
    const { container } = await renderWithI18n(
      <FormField id="bookmarks-q" as="search" className="custom-search">
        <FormField.Label>Search</FormField.Label>
        <FormField.Input type="search" />
        <FormField.Hint>Search by reading or meaning.</FormField.Hint>
        <FormField.Error />
      </FormField>,
    );

    const searchLandmark = container.querySelector("search.momiji-field.custom-search");
    expect(searchLandmark).toBeInTheDocument();

    const input = screen.getByRole("searchbox", { name: "Search" });
    expect(input).toHaveAttribute("id", "bookmarks-q");
    expect(input).not.toHaveAttribute("aria-invalid");
    expect(input).toHaveAttribute("aria-describedby", "bookmarks-q-hint");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("exposes useFormField context for custom controls and throws outside FormField", async () => {
    await renderWithI18n(
      <FormField id="role-select" invalid disabled hint="Pick one." error="Required.">
        <FormField.Label>Role</FormField.Label>
        <CustomContextControl />
      </FormField>,
    );

    const customBtn = screen.getByRole("button", { name: "Role" });
    expect(customBtn).toBeDisabled();
    expect(customBtn).toHaveAttribute("aria-invalid", "true");
    expect(customBtn).toHaveAttribute("aria-labelledby", "role-select-label");
    expect(customBtn).toHaveAttribute(
      "aria-describedby",
      "role-select-hint role-select-error extra-a extra-b",
    );

    expect(() => render(<CustomContextControl />)).toThrow(
      "useFormField must be used within FormField",
    );
  });

  it("propagates disabled from FormField while allowing per-control override", async () => {
    await renderWithI18n(
      <FormField disabled>
        <FormField.Label>Override</FormField.Label>
        <FormField.Input disabled={false} />
      </FormField>,
    );

    expect(screen.getByLabelText("Override")).not.toBeDisabled();
  });

  it("renders zero-reflow inset clear button for Input, preserves DOM node & focus while typing, and supports showClear override", async () => {
    const { container, rerender } = await renderWithI18n(<ClearableInputHarness />);

    const input = screen.getByLabelText("Query");
    expect(container.querySelector(".field-clear-wrap")).toBeInTheDocument();
    expect(input).not.toHaveClass("field-clear-input");
    expect(screen.queryByRole("button", { name: "Clear query" })).not.toBeInTheDocument();

    // Typing from empty -> non-empty keeps the exact input DOM element and its focus.
    input.focus();
    fireEvent.change(input, { target: { value: "sakura" } });
    expect(screen.getByLabelText("Query")).toBe(input);
    expect(input).toHaveFocus();
    expect(input).toHaveClass("field-clear-input");

    const clearBtn = screen.getByRole("button", { name: "Clear query" });
    expect(clearBtn).toHaveClass("field-clear-btn");
    expect(clearBtn).toHaveAttribute("title", "Clear query");
    expect(clearBtn.querySelector("svg.icon-sm")).toBeInTheDocument();

    // Clicking clear empties value and restores focus to input.
    fireEvent.click(clearBtn);
    expect(input).toHaveValue("");
    expect(input).toHaveFocus();
    expect(screen.queryByRole("button", { name: "Clear query" })).not.toBeInTheDocument();

    // showClear={true} forces clear button even when empty; disabled disables clear button.
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    rerender(
      <I18nextProvider i18n={i18n}>
        <ClearableInputHarness disabled showClear />
      </I18nextProvider>,
    );
    expect(screen.getByLabelText("Query")).toBeDisabled();
    expect(screen.getByRole("button", { name: "Clear query" })).toBeDisabled();
  });

  it("renders multiline inset clear button for Textarea, forwards React 19 refs, and falls back to common Clear label", async () => {
    const inputObjRef = createRef<HTMLInputElement>();
    const textareaObjRef = createRef<HTMLTextAreaElement>();
    let callbackTextarea: HTMLTextAreaElement | null = null;
    const onClearDefault = vi.fn();

    const { container } = await renderWithI18n(
      <>
        <FormField>
          <FormField.Label>Default Clear</FormField.Label>
          <FormField.Input
            ref={inputObjRef}
            value="abc"
            onChange={vi.fn()}
            onClear={onClearDefault}
          />
        </FormField>
        <ClearableTextareaHarness />
        <FormField>
          <FormField.Label>Ref Textarea</FormField.Label>
          <FormField.Textarea
            ref={(node) => {
              callbackTextarea = node;
              textareaObjRef.current = node;
            }}
          />
        </FormField>
      </>,
    );

    // Default clearLabel uses common:actions.clear ("Clear").
    const defaultClear = screen.getByRole("button", { name: "Clear" });
    expect(defaultClear).toHaveAttribute("title", "Clear");
    fireEvent.click(defaultClear);
    expect(onClearDefault).toHaveBeenCalledTimes(1);
    expect(inputObjRef.current).toBeInstanceOf(HTMLInputElement);
    expect(inputObjRef.current).toHaveFocus();

    // Textarea clear button sits inside .field-clear-wrap--multiline and restores focus.
    const multilineWrap = container.querySelector(".field-clear-wrap--multiline") as HTMLElement;
    expect(multilineWrap).toBeInTheDocument();
    const mnemonicTextarea = screen.getByLabelText("Mnemonic");
    expect(mnemonicTextarea).toHaveClass("field-clear-textarea");
    const clearMnemonicBtn = screen.getByRole("button", { name: "Clear mnemonic" });
    expect(multilineWrap.contains(clearMnemonicBtn)).toBe(true);
    fireEvent.click(clearMnemonicBtn);
    expect(mnemonicTextarea).toHaveValue("");
    expect(mnemonicTextarea).toHaveFocus();

    // Callback + object ref forwarding on Textarea.
    expect(textareaObjRef.current).toBeInstanceOf(HTMLTextAreaElement);
    expect(callbackTextarea).toBe(textareaObjRef.current);
  });

  it("renders startIcon and endIcon affixes inside .field-clear-wrap without colliding with onClear", async () => {
    const { container } = await renderWithI18n(
      <>
        <FormField>
          <FormField.Label>Start Only</FormField.Label>
          <FormField.Input startIcon="search" />
        </FormField>
        <FormField>
          <FormField.Label>End Only</FormField.Label>
          <FormField.Input type="search" endIcon="key" />
        </FormField>
        <AffixClearHarness />
      </>,
    );

    const startOnlyInput = screen.getByLabelText("Start Only");
    const startOnlyWrap = startOnlyInput.closest(".field-clear-wrap") as HTMLElement;
    expect(startOnlyWrap).toBeInTheDocument();
    expect(startOnlyInput).toHaveClass("field-has-start-icon");
    expect(startOnlyInput).not.toHaveClass("field-has-end-icon");
    expect(startOnlyWrap.querySelector("svg.field-affix-icon--start")).toBeInTheDocument();

    const endOnlyInput = screen.getByLabelText("End Only");
    const endOnlyWrap = endOnlyInput.closest(".field-clear-wrap") as HTMLElement;
    expect(endOnlyWrap).toBeInTheDocument();
    expect(endOnlyInput).toHaveClass("field-has-end-icon");
    expect(endOnlyInput).not.toHaveClass("field-has-start-icon");
    expect(endOnlyWrap.querySelector("svg.field-affix-icon--end")).toBeInTheDocument();

    const lookupInput = screen.getByLabelText("Lookup");
    const lookupWrap = lookupInput.closest(".field-clear-wrap") as HTMLElement;
    expect(lookupWrap.querySelector("svg.field-affix-icon--start")).toBeInTheDocument();
    expect(lookupWrap.querySelector("svg.field-affix-icon--end")).toBeInTheDocument();
    expect(lookupInput).toHaveClass("field-has-start-icon", "field-has-end-icon");
    expect(lookupInput).not.toHaveClass("field-clear-input");
    expect(screen.queryByRole("button", { name: "Clear lookup" })).not.toBeInTheDocument();

    // Non-empty value replaces endIcon with clear button while keeping startIcon.
    fireEvent.change(lookupInput, { target: { value: "mizu" } });
    expect(lookupWrap.querySelector("svg.field-affix-icon--start")).toBeInTheDocument();
    expect(lookupWrap.querySelector("svg.field-affix-icon--end")).not.toBeInTheDocument();
    expect(lookupInput).toHaveClass("field-has-start-icon", "field-clear-input");
    expect(lookupInput).not.toHaveClass("field-has-end-icon");

    const clearBtn = screen.getByRole("button", { name: "Clear lookup" });
    fireEvent.click(clearBtn);
    expect(lookupInput).toHaveValue("");
    expect(lookupInput).toHaveFocus();
    expect(lookupWrap.querySelector("svg.field-affix-icon--end")).toBeInTheDocument();
    expect(container.querySelectorAll(".field-clear-wrap")).toHaveLength(3);
  });

  it("renders FormField.Group with span label, aria-labelledby, aria-describedby, aria-invalid, and div/fieldset modes", async () => {
    const onChange = vi.fn();
    await renderWithI18n(
      <>
        <FormField id="vis-field" hint="Choose who can see this deck." error="Visibility required.">
          <FormField.Group as="div" label="Visibility">
            <SegmentedControl
              ariaLabel="Visibility options"
              value="private"
              onChange={onChange}
              options={[
                { value: "private", label: "Private" },
                { value: "published", label: "Published" },
              ]}
            />
          </FormField.Group>
          <FormField.Hint />
          <FormField.Error />
        </FormField>

        <FormField id="fieldset-field" disabled>
          <FormField.Group label="Role actions">
            <button type="button">Invite</button>
          </FormField.Group>
        </FormField>
      </>,
    );

    const groupLabel = screen.getByText("Visibility");
    expect(groupLabel.tagName).toBe("SPAN");
    expect(groupLabel).toHaveClass("field-label");
    expect(groupLabel).toHaveAttribute("id", "vis-field-label");

    const group = screen.getByRole("group", { name: "Visibility" });
    expect(group.tagName).toBe("DIV");
    expect(group).toHaveClass("field-group");
    expect(group).toHaveAttribute("aria-labelledby", "vis-field-label");
    expect(group).toHaveAttribute("aria-describedby", "vis-field-hint vis-field-error");
    expect(group).toHaveAttribute("aria-invalid", "true");
    expect(group).toHaveAttribute("data-invalid", "true");

    const fieldsetGroup = screen.getByRole("group", { name: "Role actions" });
    expect(fieldsetGroup.tagName).toBe("FIELDSET");
    expect(fieldsetGroup).toBeDisabled();
    expect(fieldsetGroup).toHaveAttribute("data-disabled", "true");
    expect(screen.getByRole("button", { name: "Invite" })).toBeDisabled();
  });

  it("switches FieldInputFrame frameRef between input and affix wrapper when affixes toggle", async () => {
    const { container } = await renderWithI18n(<FrameRefSwitchHarness />);
    expect(screen.getByTestId("frame-tag")).toHaveTextContent("INPUT");
    expect(container.querySelector(".field-clear-wrap")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Toggle frame affix" }));
    expect(container.querySelector(".field-clear-wrap")).not.toBeNull();
    expect(screen.getByTestId("frame-tag")).toHaveTextContent("DIV");

    fireEvent.click(screen.getByRole("button", { name: "Toggle frame affix" }));
    expect(container.querySelector(".field-clear-wrap")).toBeNull();
    expect(screen.getByTestId("frame-tag")).toHaveTextContent("INPUT");
  });

  it("passes vitest-axe for Input, Textarea, error/hint, disabled, and Group states", async () => {
    const { container } = await renderWithI18n(
      <>
        <FormField hint="Must be at least 12 characters." error="Password is too short.">
          <FormField.Label>Password</FormField.Label>
          <FormField.Input />
          <FormField.Hint />
          <FormField.Error />
        </FormField>
        <FormField as="search">
          <FormField.Label>Search</FormField.Label>
          <FormField.Input type="search" startIcon="search" />
        </FormField>
        <ClearableTextareaHarness />
        <FormField id="vis-a11y" hint="Choose visibility." error="Required.">
          <FormField.Group as="div" label="Visibility">
            <SegmentedControl
              ariaLabel="Visibility options"
              value="private"
              onChange={vi.fn()}
              options={[
                { value: "private", label: "Private" },
                { value: "published", label: "Published" },
              ]}
            />
          </FormField.Group>
          <FormField.Hint />
          <FormField.Error />
        </FormField>
      </>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
