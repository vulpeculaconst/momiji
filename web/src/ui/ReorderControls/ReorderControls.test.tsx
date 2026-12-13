import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ReorderControls } from "./ReorderControls";

describe("ReorderControls", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("handles up/down boundary disabled states and optional drag handle props", async () => {
    const onMoveUp = vi.fn();
    const onMoveDown = vi.fn();
    const onPointerDown = vi.fn();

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
          dragHandleProps={{ onPointerDown }}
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
    fireEvent.pointerDown(dragHandle);
    expect(onPointerDown).toHaveBeenCalledTimes(1);

    expect(screen.getByRole("button", { name: "Move down: Unit 3" })).toBeDisabled();
    const upLast = screen.getByRole("button", { name: "Move up: Unit 3" });
    fireEvent.click(upLast);
    expect(onMoveUp).toHaveBeenCalledTimes(1);
  });
});
