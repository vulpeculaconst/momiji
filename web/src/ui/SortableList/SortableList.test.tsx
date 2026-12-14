import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ReorderControls } from "../ReorderControls/ReorderControls";
import { SortableList } from "./SortableList";

interface TestItem {
  id: string;
  label: string;
}

const SAMPLE_ITEMS: readonly TestItem[] = [
  { id: "a", label: "First" },
  { id: "b", label: "Second" },
  { id: "c", label: "Third" },
];

describe("SortableList", () => {
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
  });

  it("renders items with wired ReorderControls drag handles and zero inline style attributes", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onReorder = vi.fn();

    render(
      <I18nextProvider i18n={i18n}>
        <SortableList
          items={SAMPLE_ITEMS}
          getItemId={(item) => item.id}
          onReorder={onReorder}
          ariaLabel="Sortable entries"
          renderItem={(item, ctx) => (
            <div>
              <ReorderControls
                index={ctx.index}
                total={SAMPLE_ITEMS.length}
                itemLabel={item.label}
                onMoveUp={vi.fn()}
                onMoveDown={vi.fn()}
                showDragHandle
                dragHandleRef={ctx.dragHandleRef}
                dragHandleAttributes={ctx.dragHandleAttributes}
                dragHandleListeners={ctx.dragHandleListeners}
              />
              <span>{item.label}</span>
            </div>
          )}
        />
      </I18nextProvider>,
    );

    const list = screen.getByRole("list", { name: "Sortable entries" });
    expect(list).toHaveClass("sortable-list");

    const listItems = list.querySelectorAll("li.sortable-list-item");
    expect(listItems).toHaveLength(3);
    for (const li of listItems) {
      expect(li).not.toHaveAttribute("style");
    }

    const firstHandle = screen.getByRole("button", { name: "Reorder First" });
    expect(firstHandle).toHaveAttribute("aria-roledescription", "sortable");
    expect(firstHandle).toBeEnabled();
  });

  it("supports keyboard Space/ArrowDown/Space reorder via KeyboardSensor with DragOverlay and origin socket", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onReorder = vi.fn();

    render(
      <I18nextProvider i18n={i18n}>
        <SortableList
          items={SAMPLE_ITEMS}
          getItemId={(item) => item.id}
          onReorder={onReorder}
          ariaLabel="Sortable entries"
          renderItem={(item, ctx) => (
            <div>
              <ReorderControls
                index={ctx.index}
                total={SAMPLE_ITEMS.length}
                itemLabel={item.label}
                onMoveUp={vi.fn()}
                onMoveDown={vi.fn()}
                showDragHandle
                dragHandleRef={ctx.dragHandleRef}
                dragHandleAttributes={ctx.dragHandleAttributes}
                dragHandleListeners={ctx.dragHandleListeners}
              />
              <span>{item.label}</span>
            </div>
          )}
        />
      </I18nextProvider>,
    );

    const listItems = Array.from(document.querySelectorAll("li.sortable-list-item"));
    listItems.forEach((li, idx) => {
      vi.spyOn(li, "getBoundingClientRect").mockReturnValue({
        x: 0,
        y: idx * 60,
        top: idx * 60,
        bottom: idx * 60 + 56,
        left: 0,
        right: 400,
        width: 400,
        height: 56,
        toJSON: () => ({}),
      });
    });

    const firstHandle = screen.getByRole("button", { name: "Reorder First" });
    firstHandle.focus();
    fireEvent.keyDown(firstHandle, { code: "Space", key: " " });

    expect(listItems[0]).toHaveAttribute("data-dragging", "true");
    expect(document.querySelector(".sortable-list-overlay")).toBeInTheDocument();

    // KeyboardSensor attaches its document keydown listener in a setTimeout(..., 0)
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });

    fireEvent.keyDown(document, { code: "ArrowDown", key: "ArrowDown" });
    fireEvent.keyDown(document, { code: "Space", key: " " });

    expect(onReorder).toHaveBeenCalledTimes(1);
    expect(onReorder).toHaveBeenCalledWith("a", "b", 0, 1);
    expect(listItems[0]).not.toHaveAttribute("data-dragging");
  });

  it("disables drag handle listeners when disabled is true", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onReorder = vi.fn();

    render(
      <I18nextProvider i18n={i18n}>
        <SortableList
          items={SAMPLE_ITEMS}
          getItemId={(item) => item.id}
          onReorder={onReorder}
          disabled
          ariaLabel="Sortable entries"
          renderItem={(item, ctx) => (
            <div>
              <ReorderControls
                index={ctx.index}
                total={SAMPLE_ITEMS.length}
                itemLabel={item.label}
                onMoveUp={vi.fn()}
                onMoveDown={vi.fn()}
                disabled
                showDragHandle
                dragHandleRef={ctx.dragHandleRef}
                dragHandleAttributes={ctx.dragHandleAttributes}
                dragHandleListeners={ctx.dragHandleListeners}
              />
              <span>{item.label}</span>
            </div>
          )}
        />
      </I18nextProvider>,
    );

    const firstHandle = screen.getByRole("button", { name: "Reorder First" });
    expect(firstHandle).toBeDisabled();
    fireEvent.keyDown(firstHandle, { code: "Space", key: " " });
    fireEvent.keyDown(firstHandle, { code: "ArrowDown", key: "ArrowDown" });
    fireEvent.keyDown(firstHandle, { code: "Space", key: " " });
    expect(onReorder).not.toHaveBeenCalled();
  });
});
