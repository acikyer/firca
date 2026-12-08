import { describe, expect, it, vi } from "vitest";
import { createWindowResizer, type WindowBounds } from "./windowResize";

describe("createWindowResizer", () => {
  it("opens a popup window for mobile presets with exact viewport + frame size", async () => {
    const createPopup = vi.fn(async () => undefined);
    const resizer = createWindowResizer({
      getWindow: vi.fn(async () => ({})),
      updateWindow: vi.fn(async () => undefined),
      createPopup,
      activeTabUrl: vi.fn(async () => "https://app.test/dashboard"),
    });

    const ok = await resizer.apply({ presetId: "mobile-md", windowId: 7 });
    expect(ok).toBe(true);
    expect(createPopup).toHaveBeenCalledWith("https://app.test/dashboard", 406, 884);
  });

  it("resizes the current window for tablet/desktop and restores the original state on reset", async () => {
    const updates: WindowBounds[] = [];
    const resizer = createWindowResizer({
      getWindow: vi.fn(async () => ({ state: "maximized" as const, width: 1920, height: 1080, left: 0, top: 0 })),
      updateWindow: vi.fn(async (_id, info) => {
        updates.push(info);
      }),
      createPopup: vi.fn(async () => undefined),
      activeTabUrl: vi.fn(async () => undefined),
    });

    const ok = await resizer.apply({ presetId: "tablet-portrait", windowId: 5, innerWidth: 1904, innerHeight: 980 });
    expect(ok).toBe(true);
    expect(updates).toEqual([{ state: "normal" }, { width: 784, height: 1124 }]);

    const restored = await resizer.reset(5);
    expect(restored).toBe(true);
    expect(updates.at(-1)).toEqual({ state: "maximized" });
    expect(await resizer.reset(5)).toBe(false);
  });
});
