import { describe, expect, it, vi } from "vitest";
import { createPageState } from "./pageState";
import { handleTabMessage } from "./tabMessages";

function setup() {
  const store = createPageState(true);
  const handlers = { refresh: vi.fn(), copy: vi.fn().mockResolvedValue(true) };
  const respond = vi.fn();
  return { store, handlers, respond };
}

describe("handleTabMessage", () => {
  it("reports and sets the picker state", () => {
    const { store, handlers, respond } = setup();
    handleTabMessage({ type: "picker_get" }, store, handlers, respond);
    expect(respond).toHaveBeenLastCalledWith({ open: false });
    handleTabMessage({ type: "picker_set", open: true }, store, handlers, respond);
    expect(respond).toHaveBeenLastCalledWith({ open: true });
    expect(store.get().pickerOpen).toBe(true);
  });

  it("sets pin visibility and refreshes", () => {
    const { store, handlers, respond } = setup();
    handleTabMessage({ type: "set_visible", visible: false }, store, handlers, respond);
    expect(store.get().pinsVisible).toBe(false);
    handleTabMessage({ type: "refresh" }, store, handlers, respond);
    expect(handlers.refresh).toHaveBeenCalledTimes(1);
    expect(respond).toHaveBeenLastCalledWith({ ok: true });
  });

  it("answers copy_text asynchronously with the clipboard result", async () => {
    const { store, handlers, respond } = setup();
    const async_ = handleTabMessage({ type: "copy_text", text: "hi" }, store, handlers, respond);
    expect(async_).toBe(true);
    await vi.waitFor(() => expect(respond).toHaveBeenCalledWith({ copied: true }));
    expect(handlers.copy).toHaveBeenCalledWith("hi");
    handlers.copy.mockResolvedValue(false);
    handleTabMessage({ type: "copy_text", text: "x" }, store, handlers, respond);
    await vi.waitFor(() => expect(respond).toHaveBeenLastCalledWith({ copied: false }));
  });

  it("ignores unknown messages", () => {
    const { store, handlers, respond } = setup();
    expect(handleTabMessage({ type: "nope" } as never, store, handlers, respond)).toBe(false);
    expect(respond).not.toHaveBeenCalled();
  });
});
