import { beforeEach, describe, expect, it, vi } from "vitest";
import { CodedError, type RequestMeta, type Selector } from "./contract";
import { createHostCaller } from "./host";
import { TransportError, type HostClient, type HostResponse } from "./native";
import { type RouterDeps, route } from "./router";
import type { CapturedImage } from "./imaging";

const selector = (x: number, y: number): Selector => ({
  xpath: "/html/body",
  tag: "div",
  name: "div",
  path: ["div"],
  position: {
    x, y, width: 10, height: 10, visible_x: x, visible_y: y, ratio_x: 0.5, ratio_y: 0.5,
    page_width: 100, page_height: 100, viewport_width: 100, viewport_height: 100, device_pixel_ratio: 1,
  },
});

const meta = (extra: number[] = []): RequestMeta => ({
  url: "https://a.test/p",
  title: "t",
  note: "n",
  selector: selector(10, 10),
  viewport: { width: 100, height: 100, device_pixel_ratio: 1, scroll_x: 0, scroll_y: 0 },
  extra_items: extra.map((y) => ({ selector: selector(10, y) })),
});

function fakeImage(): CapturedImage & { crops: unknown[] } {
  const crops: unknown[] = [];
  return {
    crops,
    width: 100,
    height: 100,
    png: new Blob([new Uint8Array([1, 2, 3])], { type: "image/png" }),
    crop: async (input) => {
      crops.push(input);
      return new Blob([new Uint8Array([9])], { type: "image/png" });
    },
    close: vi.fn(),
  };
}

interface Harness {
  deps: RouterDeps;
  request: ReturnType<typeof vi.fn>;
  copy: ReturnType<typeof vi.fn>;
  image: ReturnType<typeof fakeImage>;
}

function harness(replies: (type: string, payload: unknown) => HostResponse | Error): Harness {
  const request = vi.fn(async (type: string, payload?: unknown) => {
    const reply = replies(type, payload);
    if (reply instanceof Error) throw reply;
    return reply;
  });
  const client: HostClient = { request };
  const image = fakeImage();
  const copy = vi.fn().mockResolvedValue(true);
  const deps: RouterDeps = {
    call: createHostCaller(client),
    send: { capture: async () => "data:image/png;base64,AAAA", open: async () => image },
    copy,
  };
  return { deps, request, copy, image };
}

const ok = (type: string, payload: unknown): HostResponse => ({ type, id: "1", payload });
const sender = { tabId: 5, windowId: 3 };

beforeEach(() => {
  vi.stubGlobal("chrome", {
    storage: { local: { get: async () => ({}) } },
    action: { setBadgeText: vi.fn().mockResolvedValue(undefined), setBadgeBackgroundColor: vi.fn().mockResolvedValue(undefined) },
  });
  vi.spyOn(console, "error").mockImplementation(() => undefined);
});

describe("route: send", () => {
  it("sends screenshot, crop and ordered attachments with a 60 s timeout", async () => {
    const h = harness(() => ok("request_created", { id: "r1", status: "pending", agent: null, agent_app: null }));
    const file = { name: "n.txt", mime: "text/plain", data: "QUJD" };
    const reply = await route(h.deps, { type: "send", meta: meta([10, 500, 20]), files: [file] }, sender);
    expect(reply).toEqual({ ok: true, id: "r1", status: "pending", agent: null, agent_app: null });
    const [type, body, timeout] = h.request.mock.calls[0] ?? [];
    expect(type).toBe("create_request");
    expect(timeout).toBe(130_000);
    const sent = body as { screenshot: { name: string }; crop: { name: string }; attachments: { name: string }[] };
    expect(sent.screenshot.name).toBe("screenshot.png");
    expect(sent.crop.name).toBe("crop.png");
    expect(sent.attachments.map((f) => f.name)).toEqual(["oge-2.png", "oge-4.png", "n.txt"]);
    expect(h.image.close).toHaveBeenCalled();
  });

  it("limits extra crops to 5 minus the user files", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    const files = Array.from({ length: 3 }, (_, i) => ({ name: `f${i}`, mime: "text/plain", data: "QUJD" }));
    await route(h.deps, { type: "send", meta: meta([10, 20, 30, 40]), files }, sender);
    const body = h.request.mock.calls[0]?.[1] as { attachments: { name: string }[] };
    expect(body.attachments.map((f) => f.name)).toEqual(["oge-2.png", "oge-3.png", "f0", "f1", "f2"]);
  });

  it("names reference extra crops clearly alongside target extra crops", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    const reqMeta = {
      ...meta(),
      extra_items: [
        { role: "reference" as const, selector: selector(10, 10) },
        { selector: selector(10, 20) },
      ],
    };
    await route(h.deps, { type: "send", meta: reqMeta, files: [] }, sender);
    const body = h.request.mock.calls[0]?.[1] as { attachments: { name: string }[] };
    expect(body.attachments.map((f) => f.name)).toEqual(["referans.png", "oge-3.png"]);
  });

  it("uses pre-captured extraImages for cross-tab references without recropping them", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    const reqMeta = {
      ...meta(),
      extra_items: [{ role: "reference" as const, url: "https://other.test/page", selector: selector(10, 10) }],
    };
    const pre = { name: "referans.png", mime: "image/png", data: "QUJD" };
    await route(h.deps, { type: "send", meta: reqMeta, files: [], extraImages: { 0: pre } }, sender);
    const body = h.request.mock.calls[0]?.[1] as { attachments: { name: string; data: string }[] };
    expect(body.attachments).toEqual([{ name: "referans.png", mime: "image/png", data: "QUJD" }]);
    expect(h.image.crops).toHaveLength(1);
  });

  it("sends no extra crop when five user files fill the quota", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    const files = Array.from({ length: 5 }, (_, i) => ({ name: `f${i}`, mime: "text/plain", data: "QUJD" }));
    await route(h.deps, { type: "send", meta: meta([10]), files }, sender);
    const body = h.request.mock.calls[0]?.[1] as { attachments: unknown[] };
    expect(body.attachments).toHaveLength(5);
    expect(h.image.crops).toHaveLength(1);
  });

  it("reports capture_failed without calling the host when there is no tab", async () => {
    const h = harness(() => ok("request_created", {}));
    const reply = await route(h.deps, { type: "send", meta: meta(), files: [] }, { tabId: 5 });
    expect(reply).toEqual({ ok: false, error: "capture_failed" });
    expect(h.request).not.toHaveBeenCalled();
  });

  it("reports capture_failed when the screenshot cannot be taken", async () => {
    const h = harness(() => ok("request_created", {}));
    h.deps.send.capture = async () => {
      throw new Error("tab gone");
    };
    expect(await route(h.deps, { type: "send", meta: meta(), files: [] }, sender)).toEqual({ ok: false, error: "capture_failed" });
    expect(h.request).not.toHaveBeenCalled();
  });

  it("rejects bad attachments locally with the attachment code", async () => {
    const h = harness(() => ok("request_created", {}));
    const files = [{ name: "x", mime: "application/zip", data: "QUJD" }];
    expect(await route(h.deps, { type: "send", meta: meta(), files }, sender)).toEqual({ ok: false, error: "attachment" });
    expect(h.request).not.toHaveBeenCalled();
  });

  it("copies the prompt for an undelivered request (K7)", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "undelivered", agent: null, agent_app: null, prompt: "PROMPT" }));
    const reply = await route(h.deps, { type: "send", meta: meta(), files: [] }, sender);
    expect(h.copy).toHaveBeenCalledWith(5, "PROMPT");
    expect(reply).toMatchObject({ ok: true, status: "undelivered", copied: true });
    expect(reply).not.toHaveProperty("prompt");
  });

  it("reports copied: false when the clipboard write fails", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "undelivered", agent: null, agent_app: null, prompt: "P" }));
    h.copy.mockResolvedValue(false);
    expect(await route(h.deps, { type: "send", meta: meta(), files: [] }, sender)).toEqual({
      ok: true, id: "r", status: "undelivered", agent: null, agent_app: null, copied: false, prompt: "P",
    });
  });

  it("does not touch the clipboard for a delivered request or an empty prompt", async () => {
    const h = harness(() => ok("request_created", { id: "r", status: "started", agent: "a", agent_app: "claude", prompt: "P" }));
    const reply = await route(h.deps, { type: "send", meta: meta(), files: [] }, sender);
    expect(h.copy).not.toHaveBeenCalled();
    expect(reply).not.toHaveProperty("copied");
    const h2 = harness(() => ok("request_created", { id: "r", status: "undelivered", agent: null, agent_app: null }));
    await route(h2.deps, { type: "send", meta: meta(), files: [] }, sender);
    expect(h2.copy).not.toHaveBeenCalled();
  });

  it("fills target_agent from storage unless the message names one", async () => {
    vi.stubGlobal("chrome", { storage: { local: { get: async () => ({ targetAgent: "w:1/2" }) } } });
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    await route(h.deps, { type: "send", meta: meta(), files: [] }, sender);
    expect((h.request.mock.calls[0]?.[1] as { meta: RequestMeta }).meta.target_agent).toBe("w:1/2");
    await route(h.deps, { type: "send", meta: { ...meta(), target_agent: "x" }, files: [] }, sender);
    expect((h.request.mock.calls[1]?.[1] as { meta: RequestMeta }).meta.target_agent).toBe("x");
  });

  it("leaves target_agent unset for the auto choice", async () => {
    vi.stubGlobal("chrome", { storage: { local: { get: async () => ({ targetAgent: "auto" }) } } });
    const h = harness(() => ok("request_created", { id: "r", status: "pending", agent: null, agent_app: null }));
    await route(h.deps, { type: "send", meta: meta(), files: [] }, sender);
    expect((h.request.mock.calls[0]?.[1] as { meta: RequestMeta }).meta).not.toHaveProperty("target_agent");
  });
});

describe("route: errors", () => {
  it.each(["invalid", "too_large", "not_found", "server", "connection", "no_agent", "agent_not_found", "remote_files", "agent_blocked", "agent_not_started"])(
    "passes the host code %s through",
    async (code) => {
      const h = harness(() => ok("error", { code, message: "m" }));
      expect(await route(h.deps, { type: "list_rules" }, sender)).toEqual({ ok: false, error: code });
    },
  );

  it("maps an unknown host code to server", async () => {
    const h = harness(() => ok("error", { code: "weird", message: "m" }));
    expect(await route(h.deps, { type: "list_rules" }, sender)).toEqual({ ok: false, error: "server" });
  });

  it("maps a transport failure to connection", async () => {
    const h = harness(() => new TransportError("native host has exited"));
    expect(await route(h.deps, { type: "list_agents" }, sender)).toEqual({ ok: false, error: "connection" });
  });

  it("maps a missing native host to host_missing", async () => {
    const h = harness(() => new TransportError("Specified native messaging host not found.", true));
    expect(await route(h.deps, { type: "ping" }, sender)).toEqual({ ok: false, error: "host_missing" });
  });

  it("returns the host version for ping", async () => {
    const h = harness(() => ok("pong", { version: "1.4.0" }));
    expect(await route(h.deps, { type: "ping" }, sender)).toEqual({ ok: true, version: "1.4.0" });
  });

  it("treats a wrong reply type as a server error", async () => {
    const h = harness(() => ok("pong", {}));
    expect(await route(h.deps, { type: "list_rules" }, sender)).toEqual({ ok: false, error: "server" });
  });

  it("does not leak CodedError messages into replies", async () => {
    const h = harness(() => ok("error", { code: "invalid", message: "secret detail" }));
    expect(JSON.stringify(await route(h.deps, { type: "list_rules" }, sender))).not.toContain("secret");
    expect(new CodedError("invalid", "x").code).toBe("invalid");
  });
});

describe("route: list_pins", () => {
  const pin = (id: string) => ({ id, status: "done" });

  it("follows next_cursor, merges pins and keeps first-page counts", async () => {
    const pages: Record<string, unknown> = {
      "": { pins: [pin("a")], counts: { pending: 1, started: 2, done: 3 }, next_cursor: "c1" },
      c1: { pins: [pin("b")], counts: { pending: 9, started: 9, done: 9 }, next_cursor: "c2" },
      c2: { pins: [pin("c")], counts: { pending: 9, started: 9, done: 9 }, next_cursor: "" },
    };
    const h = harness((_t, p) => ok("pins", pages[(p as { cursor?: string }).cursor ?? ""]));
    const reply = await route(h.deps, { type: "list_pins", url: "https://a.test/p?q=1#h" }, sender);
    expect(reply).toMatchObject({ ok: true, counts: { pending: 1, started: 2, done: 3 } });
    expect((reply as { pins: { id: string }[] }).pins.map((x) => x.id)).toEqual(["a", "b", "c"]);
    expect(h.request.mock.calls.map((c) => c[1])).toEqual([
      { url: "https://a.test/p" },
      { url: "https://a.test/p", cursor: "c1" },
      { url: "https://a.test/p", cursor: "c2" },
    ]);
  });

  it("updates the tab badge from the counts", async () => {
    const h = harness(() => ok("pins", { pins: [], counts: { pending: 0, started: 2, done: 0 }, next_cursor: "" }));
    await route(h.deps, { type: "list_pins", url: "https://a.test/" }, sender);
    expect(chrome.action.setBadgeText).toHaveBeenCalledWith({ tabId: 5, text: "2" });
    expect(chrome.action.setBadgeBackgroundColor).toHaveBeenCalledWith({ tabId: 5, color: "#F5B300" });
  });

  it("rejects a non-page url as invalid without calling the host", async () => {
    const h = harness(() => ok("pins", {}));
    expect(await route(h.deps, { type: "list_pins", url: "chrome://x" }, sender)).toEqual({ ok: false, error: "invalid" });
    expect(h.request).not.toHaveBeenCalled();
  });
});

describe("route: other messages", () => {
  it("maps each message to its host type and payload", async () => {
    const cases: [Parameters<typeof route>[1], string, unknown, string, unknown][] = [
      [{ type: "remove_pin", id: "x" }, "remove_pin", { id: "x" }, "pin_removed", { id: "x", removed: true }],
      [{ type: "clear_done", url: "https://a.test/p?q#h" }, "clear_done", { url: "https://a.test/p" }, "done_cleared", { cleared: 2 }],
      [{ type: "open_in_herdr", agent: "w/1" }, "focus_agent", { agent: "w/1" }, "agent_focused", { focused: true }],
      [{ type: "stop_request", id: "x" }, "stop_request", { id: "x" }, "request_stopped", { id: "x", stopped: true, status: "done" }],
      [{ type: "delete_rule", id: "r" }, "delete_rule", { id: "r" }, "rule_deleted", { id: "r", deleted: true }],
      [{ type: "list_agents" }, "list_agents", undefined, "agents", { agents: [], focused: null }],
      [{ type: "list_rules" }, "list_rules", undefined, "rules", { rules: [] }],
    ];
    for (const [message, hostType, hostPayload, replyType, replyPayload] of cases) {
      const h = harness(() => ok(replyType, replyPayload));
      const reply = await route(h.deps, message, sender);
      expect(h.request.mock.calls[0]?.[0]).toBe(hostType);
      expect(h.request.mock.calls[0]?.[1]).toEqual(hostPayload);
      expect(reply).toMatchObject({ ok: true, ...(replyPayload as object) });
    }
  });

  it("computes the origin/* pattern for pin_site in the extension", async () => {
    const h = harness(() => ok("rule_saved", { rule: { id: "r" } }));
    const reply = await route(h.deps, { type: "pin_site", url: "https://app.example.com:8080/a/b?x=1", agent: "w/1", folder: "/p" }, sender);
    expect(h.request.mock.calls[0]?.[0]).toBe("save_rule");
    expect(h.request.mock.calls[0]?.[1]).toEqual({ pattern: "https://app.example.com:8080/*", agent: "w/1", space: undefined, folder: "/p" });
    expect(reply).toMatchObject({ ok: true, rule: { id: "r" } });
  });

  it("rejects pin_site for an invalid url as invalid", async () => {
    const h = harness(() => ok("rule_saved", {}));
    expect(await route(h.deps, { type: "pin_site", url: "nope", agent: "a" }, sender)).toEqual({ ok: false, error: "invalid" });
    expect(h.request).not.toHaveBeenCalled();
  });
});
