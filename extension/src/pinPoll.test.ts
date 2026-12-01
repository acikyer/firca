import { describe, expect, it, vi } from "vitest";
import type { Pin } from "./contract";
import { fetchPagePins } from "./pinPoll";

const pin = { id: "a", status: "started" } as Pin;
const counts = { pending: 0, started: 1, done: 0 };

describe("fetchPagePins", () => {
  it("publishes and returns the pins of a successful poll", async () => {
    const publish = vi.fn();
    const send = vi.fn().mockResolvedValue({ ok: true, pins: [pin], counts });
    expect(await fetchPagePins("https://a.test/p?x=1#h", send, publish)).toEqual([pin]);
    expect(send).toHaveBeenCalledWith({ type: "list_pins", url: "https://a.test/p" });
    expect(publish).toHaveBeenCalledWith([pin]);
  });

  it("skips silently on a connection timeout: nothing published, nothing thrown", async () => {
    const publish = vi.fn();
    const send = vi.fn().mockResolvedValue({ ok: false, error: "connection" });
    const error = vi.spyOn(console, "error").mockImplementation(() => undefined);
    expect(await fetchPagePins("https://a.test/p", send, publish)).toBeNull();
    expect(publish).not.toHaveBeenCalled();
    expect(error).not.toHaveBeenCalled();
  });

  it("does not poll pages without an http(s) address", async () => {
    const send = vi.fn();
    expect(await fetchPagePins("about:blank", send, vi.fn())).toBeNull();
    expect(send).not.toHaveBeenCalled();
  });
});
