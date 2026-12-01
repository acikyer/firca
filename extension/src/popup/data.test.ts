import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { loadPopupData } from "./data";

interface Stub {
  send: ReturnType<typeof vi.fn>;
  tabMessage: ReturnType<typeof vi.fn>;
}

function stub(over: { tabMessage?: () => Promise<unknown>; reply?: (m: { type: string }) => unknown; commands?: { name: string; shortcut: string }[]; store?: Record<string, unknown> } = {}): Stub {
  const send = vi.fn(async (m: { type: string }) => (over.reply ?? defaultReply)(m));
  const tabMessage = vi.fn(over.tabMessage ?? (async () => ({ open: true })));
  vi.stubGlobal("chrome", {
    tabs: { query: async () => [{ id: 7, url: "https://a.test/p?q=1#h" }], sendMessage: tabMessage },
    commands: { getAll: async () => over.commands ?? [{ name: "toggle-picker", shortcut: "Alt+Shift+F" }] },
    runtime: { sendMessage: send },
    storage: { local: { get: async (key: string) => (over.store && key in over.store ? { [key]: over.store[key] } : {}) } },
  });
  return { send, tabMessage };
}

function defaultReply(m: { type: string }): unknown {
  if (m.type === "list_pins") return { ok: true, pins: [], counts: { pending: 2, started: 1, done: 0 } };
  return { ok: true, agents: [{ address: "t1" }], focused: "t1" };
}

describe("loadPopupData", () => {
  beforeEach(() => undefined);
  afterEach(() => vi.unstubAllGlobals());

  it("reads the toggle-picker shortcut by its command name", async () => {
    stub();
    expect((await loadPopupData()).shortcut).toBe("Alt+Shift+F");
    stub({ commands: [{ name: "other", shortcut: "Ctrl+Q" }] });
    expect((await loadPopupData()).shortcut).toBe("");
  });

  it("strips the query and hash from the page address and reads picker state", async () => {
    const { send } = stub();
    const data = await loadPopupData();
    expect(data).toMatchObject({ tabId: 7, url: "https://a.test/p", supported: true, picking: true, counts: { pending: 2, started: 1, done: 0 } });
    expect(send).toHaveBeenCalledWith({ type: "list_pins", url: "https://a.test/p" });
  });

  it("treats a failed picker_get as an unsupported page", async () => {
    stub({ tabMessage: async () => { throw new Error("no receiver"); } });
    expect(await loadPopupData()).toMatchObject({ supported: false, picking: false });
  });

  it("keeps the agent error and falls back to zero counters when the host fails", async () => {
    stub({ reply: () => ({ ok: false, error: "host_missing" }) });
    expect(await loadPopupData()).toMatchObject({ agentError: "host_missing", agents: [], counts: { pending: 0, started: 0, done: 0 } });
  });

  it("defaults the toggles, finished pins hidden and the target to auto, and reads stored values", async () => {
    stub();
    expect(await loadPopupData()).toMatchObject({ pinsVisible: true, showDone: false, attachErrors: true, target: "auto" });
    stub({ store: { pinsVisible: false, showDone: true, attachErrors: false, targetAgent: "t9" } });
    expect(await loadPopupData()).toMatchObject({ pinsVisible: false, showDone: true, attachErrors: false, target: "t9" });
  });
});
