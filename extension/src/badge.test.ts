import { beforeEach, describe, expect, it, vi } from "vitest";
import { badgeFor, updateBadge } from "./badge";

describe("badgeFor", () => {
  it("shows the started count in amber, ahead of done", () => {
    expect(badgeFor({ pending: 1, started: 3, done: 2 })).toEqual({ text: "3", color: "#F5B300" });
  });
  it("shows a green check when only done remains", () => {
    expect(badgeFor({ pending: 4, started: 0, done: 1 })).toEqual({ text: "✓", color: "#22C55E" });
  });
  it("is empty otherwise", () => {
    expect(badgeFor({ pending: 2, started: 0, done: 0 })).toEqual({ text: "" });
  });
});

describe("updateBadge", () => {
  const action = { setBadgeText: vi.fn(), setBadgeBackgroundColor: vi.fn() };
  beforeEach(() => {
    action.setBadgeText.mockReset().mockResolvedValue(undefined);
    action.setBadgeBackgroundColor.mockReset().mockResolvedValue(undefined);
    vi.stubGlobal("chrome", { action });
  });

  it("sets per-tab text and color", async () => {
    await updateBadge(7, { pending: 0, started: 2, done: 0 });
    expect(action.setBadgeBackgroundColor).toHaveBeenCalledWith({ tabId: 7, color: "#F5B300" });
    expect(action.setBadgeText).toHaveBeenCalledWith({ tabId: 7, text: "2" });
  });

  it("clears the text without touching the color", async () => {
    await updateBadge(7, { pending: 0, started: 0, done: 0 });
    expect(action.setBadgeBackgroundColor).not.toHaveBeenCalled();
    expect(action.setBadgeText).toHaveBeenCalledWith({ tabId: 7, text: "" });
  });

  it("does nothing without a tab and survives a closed tab", async () => {
    await updateBadge(undefined, { pending: 0, started: 1, done: 0 });
    expect(action.setBadgeText).not.toHaveBeenCalled();
    action.setBadgeText.mockRejectedValue(new Error("No tab"));
    vi.spyOn(console, "warn").mockImplementation(() => undefined);
    await expect(updateBadge(9, { pending: 0, started: 1, done: 0 })).resolves.toBeUndefined();
  });
});
