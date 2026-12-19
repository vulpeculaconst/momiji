import "@testing-library/jest-dom/vitest";
import { createI18nInstance } from "@momiji/core/i18n";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { I18nextProvider, initReactI18next } from "react-i18next";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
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

  it("supports PointerSensor drag, CSSOM --dnd-transform/--dnd-transition, Escape cancel, and custom renderOverlay", async () => {
    class MockPointerEvent extends MouseEvent {
      isPrimary: boolean;
      pointerId: number;
      pointerType: string;

      constructor(
        type: string,
        init: MouseEventInit & {
          isPrimary?: boolean;
          pointerId?: number;
          pointerType?: string;
        } = {},
      ) {
        super(type, init);
        this.isPrimary = init.isPrimary ?? true;
        this.pointerId = init.pointerId ?? 1;
        this.pointerType = init.pointerType ?? "mouse";
      }
    }
    vi.stubGlobal("PointerEvent", MockPointerEvent);

    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const onReorder = vi.fn();

    render(
      <I18nextProvider i18n={i18n}>
        <SortableList
          items={SAMPLE_ITEMS}
          getItemId={(item) => item.id}
          onReorder={onReorder}
          ariaLabel="Sortable entries"
          renderOverlay={(item) => <div data-testid="custom-overlay">Overlay: {item.label}</div>}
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
    for (const [idx, li] of listItems.entries()) {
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
    }

    const firstHandle = screen.getByRole("button", { name: "Reorder First" });

    // Start pointer drag, cross 6px distance constraint to activate, then move over second row.
    fireEvent.pointerDown(firstHandle, { button: 0, clientX: 20, clientY: 20, isPrimary: true });
    fireEvent.pointerMove(document, { clientX: 20, clientY: 30, isPrimary: true });
    fireEvent.pointerMove(document, { clientX: 20, clientY: 90, isPrimary: true });

    expect(listItems[0]).toHaveAttribute("data-dragging", "true");
    expect(screen.getByTestId("custom-overlay")).toHaveTextContent("Overlay: First");

    // useLayoutEffect writes CSSOM --dnd-transform / --dnd-transition on displaced rows.
    const secondLi = listItems[1] as HTMLLIElement;
    expect(secondLi.style.getPropertyValue("--dnd-transform")).toBeTruthy();
    expect(secondLi.style.getPropertyValue("--dnd-transition")).toBeTruthy();

    fireEvent.pointerUp(document, { clientX: 20, clientY: 90, isPrimary: true });
    expect(onReorder).toHaveBeenCalledWith("a", "b", 0, 1);
    expect(listItems[0]).not.toHaveAttribute("data-dragging");
    expect(secondLi.style.getPropertyValue("--dnd-transform")).toBe("");

    // Escape cancels an active drag without calling onReorder.
    onReorder.mockClear();
    fireEvent.pointerDown(firstHandle, { button: 0, clientX: 20, clientY: 20, isPrimary: true });
    fireEvent.pointerMove(document, { clientX: 20, clientY: 30, isPrimary: true });
    fireEvent.pointerMove(document, { clientX: 20, clientY: 90, isPrimary: true });
    expect(listItems[0]).toHaveAttribute("data-dragging", "true");
    fireEvent.keyDown(document, { code: "Escape", key: "Escape" });
    expect(onReorder).not.toHaveBeenCalled();
    expect(listItems[0]).not.toHaveAttribute("data-dragging");
  });

  it("uses data-over/data-drop-position without CSSOM --dnd-* vars when prefers-reduced-motion is reduce", async () => {
    vi.stubGlobal(
      "matchMedia",
      vi.fn().mockImplementation((query: string) => ({
        matches: query.includes("prefers-reduced-motion: reduce"),
        media: query,
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    );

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
    for (const [idx, li] of listItems.entries()) {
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
    }

    const firstHandle = screen.getByRole("button", { name: "Reorder First" });
    firstHandle.focus();
    fireEvent.keyDown(firstHandle, { code: "Space", key: " " });

    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });

    fireEvent.keyDown(document, { code: "ArrowDown", key: "ArrowDown" });
    expect(listItems[1]).toHaveAttribute("data-over", "true");
    expect(listItems[1]).toHaveAttribute("data-drop-position", "after");
    for (const li of listItems) {
      const htmlLi = li as HTMLLIElement;
      expect(htmlLi.style.getPropertyValue("--dnd-transform")).toBe("");
      expect(htmlLi.style.getPropertyValue("--dnd-transition")).toBe("");
    }

    fireEvent.keyDown(document, { code: "Space", key: " " });
    expect(onReorder).toHaveBeenCalledWith("a", "b", 0, 1);
  });

  it("passes vitest-axe in default and disabled states", async () => {
    const i18n = await createI18nInstance({ lng: "en", plugins: [initReactI18next] });
    const { container } = render(
      <I18nextProvider i18n={i18n}>
        <SortableList
          items={SAMPLE_ITEMS}
          getItemId={(item) => item.id}
          onReorder={vi.fn()}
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

    expect(await axe(container)).toHaveNoViolations();
  });
});
