import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { useId, useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { axe } from "vitest-axe";
import { getPanelId, getTabId, type TabItem, Tabs } from "./Tabs";

type Scope = "mine" | "shared" | "archived" | "published";

function TabsHarness({
  initialValue = "mine",
  items,
  bordered = false,
  withSharedPanel = false,
  withEndSlot = false,
}: {
  initialValue?: Scope;
  items?: readonly TabItem<Scope>[];
  bordered?: boolean;
  withSharedPanel?: boolean;
  withEndSlot?: boolean;
}) {
  const [value, setValue] = useState<Scope>(initialValue);
  const baseId = useId();
  const sharedPanelId = useId();
  const resolvedItems: readonly TabItem<Scope>[] = items ?? [
    { id: "mine", label: "Mine", count: 4 },
    { id: "shared", label: "Shared" },
    { id: "archived", label: "Archived", disabled: true },
    { id: "published", label: "Published", count: 12 },
  ];

  return (
    <div>
      <Tabs
        idBase={baseId}
        panelId={withSharedPanel ? sharedPanelId : undefined}
        ariaLabel="Collection views"
        bordered={bordered}
        items={resolvedItems}
        value={value}
        onChange={setValue}
        endSlot={withEndSlot ? <button type="button">Filter action</button> : undefined}
      />
      {withSharedPanel ? (
        <div
          id={sharedPanelId}
          role="tabpanel"
          aria-labelledby={getTabId(baseId, value)}
          data-testid="shared-panel"
        >
          Panel: {value}
        </div>
      ) : (
        resolvedItems.map((item) => (
          <div
            key={item.id}
            id={getPanelId(baseId, item.id)}
            role="tabpanel"
            aria-labelledby={getTabId(baseId, item.id)}
            hidden={value !== item.id}
          >
            Panel: {item.id}
          </div>
        ))
      )}
    </div>
  );
}

describe("Tabs", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders active tab, squircle .mode-tab class, tabular counts, bordered hairline, and endSlot", () => {
    const { container } = render(<TabsHarness bordered withEndSlot />);

    const bar = container.querySelector(".tabs-bar");
    expect(bar).toHaveAttribute("data-bordered", "true");

    const tablist = screen.getByRole("tablist", { name: "Collection views" });
    expect(tablist).toHaveClass("mode-tabs");

    const mineTab = within(tablist).getByRole("tab", { name: /Mine/ });
    const sharedTab = within(tablist).getByRole("tab", { name: "Shared" });
    const archivedTab = within(tablist).getByRole("tab", { name: "Archived" });
    const publishedTab = within(tablist).getByRole("tab", { name: /Published/ });

    expect(mineTab).toHaveClass("mode-tab", "tabs-tab");
    expect(mineTab).toHaveAttribute("aria-selected", "true");
    expect(mineTab).toHaveAttribute("tabindex", "0");
    expect(within(mineTab).getByText("4")).toHaveClass("tabs-tab-count");

    expect(sharedTab).toHaveAttribute("aria-selected", "false");
    expect(sharedTab).toHaveAttribute("tabindex", "-1");
    expect(archivedTab).toBeDisabled();
    expect(publishedTab).toHaveTextContent("12");

    const endBtn = screen.getByRole("button", { name: "Filter action" });
    expect(tablist.contains(endBtn)).toBe(false);
    expect(bar?.contains(endBtn)).toBe(true);
  });

  it("wires deterministic aria-controls and aria-labelledby for both multi-panel and shared-panel modes", () => {
    const { unmount } = render(<TabsHarness />);
    const mineTab = screen.getByRole("tab", { name: /Mine/ });
    const sharedTab = screen.getByRole("tab", { name: "Shared" });
    const minePanel = screen.getByRole("tabpanel");

    expect(mineTab).toHaveAttribute("aria-controls", minePanel.id);
    expect(minePanel).toHaveAttribute("aria-labelledby", mineTab.id);
    expect(minePanel).toHaveTextContent("Panel: mine");

    fireEvent.click(sharedTab);
    const sharedPanel = screen.getByRole("tabpanel");
    expect(sharedTab).toHaveAttribute("aria-controls", sharedPanel.id);
    expect(sharedPanel).toHaveAttribute("aria-labelledby", sharedTab.id);
    expect(sharedPanel).toHaveTextContent("Panel: shared");

    unmount();
    render(<TabsHarness withSharedPanel />);
    const singlePanel = screen.getByTestId("shared-panel");
    const activeTab = screen.getByRole("tab", { name: /Mine/ });
    const secondTab = screen.getByRole("tab", { name: "Shared" });
    expect(activeTab).toHaveAttribute("aria-controls", singlePanel.id);
    expect(secondTab).toHaveAttribute("aria-controls", singlePanel.id);
    expect(singlePanel).toHaveAttribute("aria-labelledby", activeTab.id);
  });

  it("supports ArrowLeft, ArrowRight, Home, and End keyboard navigation with wrapping and disabled skipping", () => {
    render(<TabsHarness />);

    const mineTab = screen.getByRole("tab", { name: /Mine/ });
    const sharedTab = screen.getByRole("tab", { name: "Shared" });
    const publishedTab = screen.getByRole("tab", { name: /Published/ });

    mineTab.focus();
    fireEvent.keyDown(mineTab, { key: "ArrowRight" });
    expect(sharedTab).toHaveAttribute("aria-selected", "true");
    expect(sharedTab).toHaveAttribute("tabindex", "0");
    expect(document.activeElement).toBe(sharedTab);

    // Skips disabled Archived tab and moves to Published
    fireEvent.keyDown(sharedTab, { key: "ArrowRight" });
    expect(publishedTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(publishedTab);

    // Wraps from Published to Mine
    fireEvent.keyDown(publishedTab, { key: "ArrowRight" });
    expect(mineTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(mineTab);

    // Wraps from Mine backwards to Published
    fireEvent.keyDown(mineTab, { key: "ArrowLeft" });
    expect(publishedTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(publishedTab);

    // Home jumps to first enabled tab (Mine)
    fireEvent.keyDown(publishedTab, { key: "Home" });
    expect(mineTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(mineTab);

    // End jumps to last enabled tab (Published)
    fireEvent.keyDown(mineTab, { key: "End" });
    expect(publishedTab).toHaveAttribute("aria-selected", "true");
    expect(document.activeElement).toBe(publishedTab);
  });

  it("renders optional decorative icon before tab label without changing accessible tab name", () => {
    render(
      <Tabs
        ariaLabel="Icon tabs"
        items={[
          { id: "all", label: "All", icon: "layers" },
          { id: "plain", label: "Plain" },
        ]}
        value="all"
        onChange={() => {}}
      />,
    );

    const allTab = screen.getByRole("tab", { name: "All" });
    const plainTab = screen.getByRole("tab", { name: "Plain" });

    const svg = allTab.querySelector("svg");
    expect(svg).toBeInTheDocument();
    expect(svg).toHaveClass("icon", "icon-sm");
    expect(svg).toHaveAttribute("aria-hidden", "true");
    expect(svg).toHaveAttribute("focusable", "false");
    expect(allTab.querySelector(".tabs-tab-content")?.firstElementChild).toBe(svg);
    expect(plainTab.querySelector("svg")).toBeNull();
  });

  it("ignores keyboard navigation during IME composition", () => {
    const onChange = vi.fn();
    render(
      <Tabs
        ariaLabel="Test tabs"
        items={[
          { id: "a", label: "Alpha" },
          { id: "b", label: "Beta" },
        ]}
        value="a"
        onChange={onChange}
      />,
    );

    const alphaTab = screen.getByRole("tab", { name: "Alpha" });
    alphaTab.focus();
    fireEvent.keyDown(alphaTab, { key: "ArrowRight", isComposing: true });
    fireEvent.keyDown(alphaTab, { key: "ArrowRight", keyCode: 229 });
    expect(onChange).not.toHaveBeenCalled();
  });

  it("passes vitest-axe with bordered tabs, counts, disabled tab, endSlot, and panels", async () => {
    const { container } = render(<TabsHarness bordered withEndSlot />);
    expect(await axe(container)).toHaveNoViolations();
  });
});
