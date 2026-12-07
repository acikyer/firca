import { describe, expect, it, vi } from "vitest";
import type { Selector, TabMessage, Viewport } from "./contract";
import { createCrossRefCoordinator } from "./crossRef";

const selector: Selector = {
  css: "#hero",
  xpath: '//*[@id="hero"]',
  tag: "div",
  name: "hero",
  path: ["main", "hero"],
  position: {
    x: 10, y: 20, width: 100, height: 50, visible_x: 10, visible_y: 20,
    ratio_x: 0.5, ratio_y: 0.5, page_width: 1000, page_height: 800,
    viewport_width: 1000, viewport_height: 800, device_pixel_ratio: 1,
  },
};

const viewport: Viewport = { width: 1000, height: 800, device_pixel_ratio: 1, scroll_x: 0, scroll_y: 0 };

function makeCoordinator() {
  const sent: Array<{ tabId: number; message: TabMessage }> = [];
  const activated: Array<{ tabId: number; windowId?: number }> = [];
  const close = vi.fn();
  const coordinator = createCrossRefCoordinator({
    send: {
      capture: vi.fn(async () => "data:image/png;base64,AA=="),
      open: vi.fn(async () => ({
        width: 1000,
        height: 800,
        png: new Blob([new Uint8Array([1, 2])], { type: "image/png" }),
        crop: vi.fn(async () => new Blob([new Uint8Array([9, 8, 7])], { type: "image/png" })),
        close,
      })),
    },
    sendToTab: async (tabId, message) => {
      sent.push({ tabId, message });
    },
    activateTab: async (tabId, windowId) => {
      activated.push({ tabId, windowId });
    },
  });
  return { coordinator, sent, activated, close };
}

describe("createCrossRefCoordinator", () => {
  it("activates reference mode on another tab, crops its selection and returns to the source tab", async () => {
    const { coordinator, sent, activated, close } = makeCoordinator();
    expect(coordinator.request(10, 1)).toBe(true);

    await coordinator.onTabActivated(20);
    expect(sent).toEqual([{ tabId: 20, message: { type: "cross_ref_start" } }]);

    const delivered = await coordinator.complete(20, 1, { selector, viewport, url: "https://ref.example/page" });
    expect(delivered).toBe(true);
    expect(close).toHaveBeenCalled();
    expect(sent[1]?.tabId).toBe(10);
    expect(sent[1]?.message).toMatchObject({
      type: "cross_ref_picked",
      url: "https://ref.example/page",
      image: { name: "referans.png", mime: "image/png" },
    });
    expect(activated).toEqual([{ tabId: 10, windowId: 1 }]);
  });

  it("cancels and returns to source tab when cancelled from target tab", async () => {
    const { coordinator, sent, activated } = makeCoordinator();
    coordinator.request(10, 1);
    await coordinator.onTabActivated(20);
    await coordinator.cancel(20);
    expect(sent.at(-1)).toEqual({ tabId: 10, message: { type: "cross_ref_cancelled" } });
    expect(activated).toEqual([{ tabId: 10, windowId: 1 }]);
  });

  it("stops target tab when user switches back to source tab manually", async () => {
    const { coordinator, sent } = makeCoordinator();
    coordinator.request(10, 1);
    await coordinator.onTabActivated(20);
    await coordinator.onTabActivated(10);
    expect(sent.slice(1)).toEqual([
      { tabId: 20, message: { type: "cross_ref_stop" } },
      { tabId: 10, message: { type: "cross_ref_cancelled" } },
    ]);
  });
});
