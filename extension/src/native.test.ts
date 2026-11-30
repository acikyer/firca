import { beforeEach, describe, expect, it, vi } from "vitest";
import { HOST_NAME, NativeClient } from "./native";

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

  it("rejects when posting throws", async () => {
    const fake = fakePort();
    fake.postMessage.mockImplementation(() => {
      throw new Error("port closed");
    });
    await expect(new NativeClient(() => fake.port).request("a")).rejects.toThrow("port closed");
  });
});
