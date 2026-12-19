import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { createRef } from "react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { ReorderControls } from "./ReorderControls";

describe("ReorderControls", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("handles up/down boundary disabled states and drag handle attributes, listeners, and ref", async () => {
    const onMoveUp = vi.fn();
    const onMoveDown = vi.fn();
    const onPointerDown = vi.fn();
    const onListenerPointerDown = vi.fn();
    const handleRef = createRef<HTMLButtonElement>();

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });

    render(
      <I18nextProvider i18n={i18n}>
        <ReorderControls
          index={0}
          total={3}
          itemLabel="Unit 1"
          onMoveUp={onMoveUp}
          onMoveDown={onMoveDown}
          showDragHandle
          dragHandleRef={handleRef}
          dragHandleAttributes={{
            role: "button",
            tabIndex: 0,
            "aria-roledescription": "sortable",
          }}
          dragHandleListeners={{ onPointerDown: onListenerPointerDown }}
          dragHandleProps={{ onClick: onPointerDown }}
        />
        <ReorderControls
          index={2}
          total={3}
          itemLabel="Unit 3"
          onMoveUp={onMoveUp}
          onMoveDown={onMoveDown}
        />
      </I18nextProvider>,
    );

    expect(screen.getByRole("button", { name: "Move up: Unit 1" })).toBeDisabled();
    const downFirst = screen.getByRole("button", { name: "Move down: Unit 1" });
    expect(downFirst).toBeEnabled();
    fireEvent.click(downFirst);
    expect(onMoveDown).toHaveBeenCalledTimes(1);

    const dragHandle = screen.getByRole("button", { name: "Reorder Unit 1" });
    expect(handleRef.current).toBe(dragHandle);
    expect(dragHandle).toHaveAttribute("aria-roledescription", "sortable");
    fireEvent.pointerDown(dragHandle);
    expect(onListenerPointerDown).toHaveBeenCalledTimes(1);
    fireEvent.click(dragHandle);
    expect(onPointerDown).toHaveBeenCalledTimes(1);

    expect(screen.getByRole("button", { name: "Move down: Unit 3" })).toBeDisabled();
    const upLast = screen.getByRole("button", { name: "Move up: Unit 3" });
    fireEvent.click(upLast);
    expect(onMoveUp).toHaveBeenCalledTimes(1);
  });

  it("passes vitest-axe with boundary disabled buttons and drag handle", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <ReorderControls
          index={0}
          total={3}
          itemLabel="Unit 1"
          onMoveUp={vi.fn()}
          onMoveDown={vi.fn()}
          showDragHandle
          dragHandleAttributes={{
            role: "button",
            tabIndex: 0,
            "aria-roledescription": "sortable",
          }}
        />
      </I18nextProvider>,
    );

    expect(await axe(container)).toHaveNoViolations();
  });
});
