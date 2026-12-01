import { afterEach, describe, expect, it, vi } from "vitest";
import type { Agent } from "../contract";
import { createActions } from "./actions";
import type { PopupData } from "./model";

const agent: Agent = { address: "t5", app: "omp", status: "idle", name: null, space: "sp1", space_name: "Y", folder: "D:\\p", machine: null, focused: true, local: true };
const data = (over: Partial<PopupData> = {}): PopupData => ({
  tabId: 3, url: "https://a.test/p", supported: true, picking: false, shortcut: "", counts: { pending: 0, started: 0, done: 1 },
  agents: [agent], focused: "t5", agentError: null, target: "t5", pinsVisible: true, showDone: false, attachErrors: true, ...over,
});

function stub(reply: unknown = { ok: true }) {
  const set = vi.fn(async () => undefined);
  const tabMessage = vi.fn(async () => ({ ok: true }));
  const send = vi.fn(async () => reply);
  vi.stubGlobal("chrome", { storage: { local: { set } }, tabs: { sendMessage: tabMessage }, runtime: { sendMessage: send, openOptionsPage: vi.fn() } });
  return { set, tabMessage, send };
}

describe("popup actions", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("stores the pin visibility, tells the tab and re-renders", async () => {
    const { set, tabMessage } = stub();
    const rerender = vi.fn(async () => undefined);
    await createActions(data(), rerender).setPinsVisible(false);
    expect(set).toHaveBeenCalledWith({ pinsVisible: false });
    expect(tabMessage).toHaveBeenCalledWith(3, { type: "set_visible", visible: false });
    expect(rerender).toHaveBeenCalledTimes(1);
  });

  it("stores the finished-pin choice and re-renders", async () => {
    const { set, tabMessage } = stub();
    const rerender = vi.fn(async () => undefined);
    await createActions(data(), rerender).setShowDone(true);
    expect(set).toHaveBeenCalledWith({ showDone: true });
    expect(tabMessage).not.toHaveBeenCalled();
    expect(rerender).toHaveBeenCalledTimes(1);
  });

  it("stores the error attachment choice", async () => {
    const { set } = stub();
    const rerender = vi.fn(async () => undefined);
    await createActions(data(), rerender).setAttachErrors(false);
    expect(set).toHaveBeenCalledWith({ attachErrors: false });
    expect(rerender).toHaveBeenCalledTimes(1);
  });

  it("toggles the picker on the tab", async () => {
    const { tabMessage } = stub();
    await createActions(data(), async () => undefined).setPicker(true);
    expect(tabMessage).toHaveBeenCalledWith(3, { type: "picker_set", open: true });
  });

  it("clears done pins, refreshes the tab and re-renders", async () => {
    const { send, tabMessage } = stub();
    const rerender = vi.fn(async () => undefined);
    await createActions(data(), rerender).clearDone();
    expect(send).toHaveBeenCalledWith({ type: "clear_done", url: "https://a.test/p" });
    expect(tabMessage).toHaveBeenCalledWith(3, { type: "refresh" });
    expect(rerender).toHaveBeenCalledTimes(1);
  });

  it("does not refresh the tab when clearing failed", async () => {
    const { tabMessage } = stub({ ok: false, error: "connection" });
    await createActions(data(), async () => undefined).clearDone();
    expect(tabMessage).not.toHaveBeenCalled();
  });

  it("pins the site with the agent space and folder", async () => {
    const { send } = stub();
    expect(await createActions(data(), async () => undefined).pinSite()).toBe(true);
    expect(send).toHaveBeenCalledWith({ type: "pin_site", url: "https://a.test/p", agent: "t5", space: "sp1", folder: "D:\\p" });
  });

  it("refuses to pin on auto or an internal page", async () => {
    const { send } = stub();
    expect(await createActions(data({ target: "auto" }), async () => undefined).pinSite()).toBe(false);
    expect(await createActions(data({ url: null }), async () => undefined).pinSite()).toBe(false);
    expect(send).not.toHaveBeenCalled();
  });

  it("reports whether opening in Herdr worked", async () => {
    stub({ ok: false, error: "agent_not_found" });
    expect(await createActions(data(), async () => undefined).openInHerdr("t5")).toBe(false);
  });
});
