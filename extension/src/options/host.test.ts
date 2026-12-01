import { afterEach, describe, expect, it, vi } from "vitest";
import type { SiteRule } from "../contract";
import { loadHost, loadRules, removeRule } from "./host";

const rule: SiteRule = { id: "r1", pattern: "https://a.test/*", agent: "t5", space: null, folder: null, created_at: 1 };

function reply(value: unknown): void {
  vi.stubGlobal("chrome", { runtime: { sendMessage: async () => value } });
}

describe("options host loaders", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("reports the version when ping succeeds", async () => {
    reply({ ok: true, version: "1.2.3" });
    expect(await loadHost()).toEqual({ state: "running", version: "1.2.3" });
  });

  it("maps host_missing to the install card state and other failures to unreachable", async () => {
    reply({ ok: false, error: "host_missing" });
    expect(await loadHost()).toEqual({ state: "missing" });
    reply({ ok: false, error: "connection" });
    expect(await loadHost()).toEqual({ state: "unreachable" });
    reply({ ok: false, error: "server" });
    expect(await loadHost()).toEqual({ state: "unreachable" });
  });

  it("re-renders after a successful delete and reports it", async () => {
    const send = vi.fn(async () => ({ ok: true }));
    vi.stubGlobal("chrome", { runtime: { sendMessage: send } });
    const rerender = vi.fn(async () => undefined);
    expect(await removeRule(rule, rerender)).toBe(true);
    expect(send).toHaveBeenCalledWith({ type: "delete_rule", id: "r1" });
    expect(rerender).toHaveBeenCalledTimes(1);
  });

  it("does not re-render when the delete failed", async () => {
    reply({ ok: false, error: "connection" });
    const rerender = vi.fn(async () => undefined);
    expect(await removeRule(rule, rerender)).toBe(false);
    expect(rerender).not.toHaveBeenCalled();
  });

  it("returns null rules on failure so the page can say so", async () => {
    reply({ ok: false, error: "connection" });
    expect(await loadRules()).toBeNull();
    reply({ ok: true, rules: [] });
    expect(await loadRules()).toEqual([]);
  });
});
