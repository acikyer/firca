import { beforeEach, describe, expect, it, vi } from "vitest";
import { HOST_NAME, NativeClient, TransportError } from "./native";

type Listener = (arg: unknown) => void;

function fakePort() {
  const messageListeners: Listener[] = [];
  const disconnectListeners: Listener[] = [];
  const port = {
    postMessage: vi.fn(),
    onMessage: { addListener: (l: Listener) => messageListeners.push(l) },
    onDisconnect: { addListener: (l: Listener) => disconnectListeners.push(l) },
  };
  return {
    port: port as unknown as chrome.runtime.Port,
    postMessage: port.postMessage,
    emit: (message: unknown) => messageListeners.forEach((l) => l(message)),
    disconnect: () => disconnectListeners.forEach((l) => l(undefined)),
  };
}

describe("NativeClient", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { runtime: { lastError: undefined } });
  });

  it("connects to the host and resolves ping with the version", async () => {
    const fake = fakePort();
    const connect = vi.fn(() => fake.port);
    const pong = new NativeClient(connect).ping();
    expect(connect).toHaveBeenCalledWith(HOST_NAME);
    const sent = fake.postMessage.mock.calls[0]?.[0] as { type: string; id: string };
    expect(sent.type).toBe("ping");
    fake.emit({ type: "pong", id: sent.id, payload: { version: "1.0.0" } });
    await expect(pong).resolves.toEqual({ version: "1.0.0" });
  });

  it("matches responses to requests by id", async () => {
    const fake = fakePort();
    const client = new NativeClient(() => fake.port);
    const first = client.request("a");
    const second = client.request("b");
    fake.emit({ type: "r", id: "2" });
    fake.emit({ type: "r", id: "1" });
    expect((await first).id).toBe("1");
    expect((await second).id).toBe("2");
  });

  it("ignores malformed and unmatched messages", async () => {
    const fake = fakePort();
    const client = new NativeClient(() => fake.port);
    const pending = client.request("a");
    fake.emit("junk");
    fake.emit(null);
    fake.emit({ type: "r", id: "99" });
    fake.emit({ type: "r", id: "1" });
    expect((await pending).type).toBe("r");
  });

  it("rejects ping on an error response", async () => {
    const fake = fakePort();
    const pong = new NativeClient(() => fake.port).ping();
    fake.emit({ type: "error", id: "1", payload: { message: "boom" } });
    await expect(pong).rejects.toThrow("boom");
  });

  it("rejects ping on a malformed pong", async () => {
    const fake = fakePort();
    const pong = new NativeClient(() => fake.port).ping();
    fake.emit({ type: "pong", id: "1", payload: {} });
    await expect(pong).rejects.toThrow("unexpected ping response");
  });

  it("rejects pending requests when the host disconnects", async () => {
    vi.stubGlobal("chrome", { runtime: { lastError: { message: "host not found" } } });
    const fake = fakePort();
    const pending = new NativeClient(() => fake.port).request("a");
    fake.disconnect();
    await expect(pending).rejects.toThrow("host not found");
  });

  it("rejects when posting throws and reconnects on the next request", async () => {
    const first = fakePort();
    const second = fakePort();
    first.postMessage.mockImplementation(() => {
      throw new Error("port closed");
    });
    const connect = vi.fn().mockReturnValueOnce(first.port).mockReturnValueOnce(second.port);
    const client = new NativeClient(connect);
    await expect(client.request("a")).rejects.toThrow("port closed");
    const retry = client.request("b");
    expect(connect).toHaveBeenCalledTimes(2);
    second.emit({ type: "r", id: "2" });
    expect((await retry).type).toBe("r");
  });

  it("connects lazily and reconnects on the next request after a disconnect", async () => {
    vi.stubGlobal("chrome", { runtime: { lastError: { message: "native host has exited" } } });
    const first = fakePort();
    const second = fakePort();
    const connect = vi.fn().mockReturnValueOnce(first.port).mockReturnValueOnce(second.port);
    const client = new NativeClient(connect);
    expect(connect).not.toHaveBeenCalled();
    const lost = client.request("a");
    first.disconnect();
    await expect(lost).rejects.toBeInstanceOf(TransportError);
    const retry = client.request("b");
    expect(connect).toHaveBeenCalledTimes(2);
    second.emit({ type: "r", id: "2" });
    expect((await retry).type).toBe("r");
  });

  it("flags an unregistered native host as missing", async () => {
    vi.stubGlobal("chrome", { runtime: { lastError: { message: "Specified native messaging host not found." } } });
    const fake = fakePort();
    const lost = new NativeClient(() => fake.port).request("ping");
    fake.disconnect();
    await expect(lost).rejects.toMatchObject({ hostMissing: true });
  });

  // Texts from Chromium native_message_host.cc (kNotFoundError, kForbiddenError, kFailedToStartError); each needs a reinstall.
  it.each(["Access to the specified native messaging host is forbidden.", "Failed to start native messaging host."])(
    "flags \"%s\" as a host that needs reinstalling",
    async (message) => {
      vi.stubGlobal("chrome", { runtime: { lastError: { message } } });
      const fake = fakePort();
      const lost = new NativeClient(() => fake.port).request("ping");
      fake.disconnect();
      await expect(lost).rejects.toMatchObject({ hostMissing: true });
    },
  );

  it("does not flag an ordinary disconnect as a missing host", async () => {
    vi.stubGlobal("chrome", { runtime: { lastError: { message: "native host has exited" } } });
    const fake = fakePort();
    const lost = new NativeClient(() => fake.port).request("ping");
    fake.disconnect();
    await expect(lost).rejects.toMatchObject({ hostMissing: false });
  });

  it("ignores a late disconnect of a replaced port", async () => {
    vi.stubGlobal("chrome", { runtime: { lastError: undefined } });
    const first = fakePort();
    const second = fakePort();
    const client = new NativeClient(vi.fn().mockReturnValueOnce(first.port).mockReturnValueOnce(second.port));
    const a = client.request("a");
    first.disconnect();
    await expect(a).rejects.toThrow("native host disconnected");
    const b = client.request("b");
    first.disconnect();
    second.emit({ type: "r", id: "2" });
    expect((await b).id).toBe("2");
  });

  it("rejects with a transport error when the host never answers", async () => {
    vi.useFakeTimers();
    const fake = fakePort();
    const pending = new NativeClient(() => fake.port).request("slow", undefined, 30_000);
    const assertion = expect(pending).rejects.toThrow("within 30000 ms");
    await vi.advanceTimersByTimeAsync(30_000);
    await assertion;
    vi.useRealTimers();
  });

  it("uses a 10 s default timeout", async () => {
    vi.useFakeTimers();
    const fake = fakePort();
    const pending = new NativeClient(() => fake.port).request("slow");
    const assertion = expect(pending).rejects.toBeInstanceOf(TransportError);
    await vi.advanceTimersByTimeAsync(9_999);
    await vi.advanceTimersByTimeAsync(1);
    await assertion;
    vi.useRealTimers();
  });

  it("does not time out once answered", async () => {
    vi.useFakeTimers();
    const fake = fakePort();
    const pending = new NativeClient(() => fake.port).request("a", undefined, 1000);
    fake.emit({ type: "r", id: "1" });
    await expect(pending).resolves.toMatchObject({ type: "r" });
    await vi.advanceTimersByTimeAsync(2000);
    vi.useRealTimers();
  });
});
