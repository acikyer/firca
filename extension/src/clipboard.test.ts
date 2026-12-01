import { beforeEach, describe, expect, it, vi } from "vitest";
import { copyViaTab } from "./clipboard";

describe("copyViaTab", () => {
  const sendMessage = vi.fn();
  beforeEach(() => {
    sendMessage.mockReset();
    vi.stubGlobal("chrome", { tabs: { sendMessage } });
    vi.spyOn(console, "error").mockImplementation(() => undefined);
  });

  it("asks the tab to copy and returns its answer", async () => {
    sendMessage.mockResolvedValue({ copied: true });
    expect(await copyViaTab(4, "PROMPT")).toBe(true);
    expect(sendMessage).toHaveBeenCalledWith(4, { type: "copy_text", text: "PROMPT" });
  });

  it("returns false when the tab refuses, is unreachable or absent", async () => {
    sendMessage.mockResolvedValueOnce({ copied: false });
    expect(await copyViaTab(4, "x")).toBe(false);
    sendMessage.mockRejectedValueOnce(new Error("no receiver"));
    expect(await copyViaTab(4, "x")).toBe(false);
    expect(await copyViaTab(undefined, "x")).toBe(false);
  });
});
