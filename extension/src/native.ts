export const HOST_NAME = "dev.acikyer.firca";
// Texts from Chromium native_message_host.cc (kNotFoundError, kForbiddenError, kFailedToStartError); each needs a reinstall.
const HOST_MISSING_PATTERN = /native messaging host (?:not found|is forbidden)|failed to start native messaging host/i;
export const DEFAULT_TIMEOUT_MS = 10_000;

export interface HostResponse {
  type: string;
  id: string;
  payload?: unknown;
}

export interface PongPayload {
  version: string;
}

export interface HostClient {
  request(type: string, payload?: unknown, timeoutMs?: number): Promise<HostResponse>;
}

// The host is missing, crashed or did not answer in time: the extension, not the host, produced it.
export class TransportError extends Error {
  constructor(
    message: string,
    readonly hostMissing = false,
  ) {
    super(message);
    this.name = "TransportError";
  }
}

interface Pending {
  resolve: (response: HostResponse) => void;
  reject: (error: Error) => void;
  timer: ReturnType<typeof setTimeout>;
}

function isHostResponse(value: unknown): value is HostResponse {
  if (typeof value !== "object" || value === null) return false;
  const candidate = value as Record<string, unknown>;
  return typeof candidate.type === "string" && typeof candidate.id === "string";
}

export class NativeClient implements HostClient {
  private port: chrome.runtime.Port | null = null;
  private readonly pending = new Map<string, Pending>();
  private nextId = 1;

  constructor(private readonly connect: (name: string) => chrome.runtime.Port = (name) => chrome.runtime.connectNative(name)) {}

  request(type: string, payload?: unknown, timeoutMs = DEFAULT_TIMEOUT_MS): Promise<HostResponse> {
    const id = String(this.nextId++);
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new TransportError(`host did not answer ${type} within ${timeoutMs} ms`));
      }, timeoutMs);
      this.pending.set(id, { resolve, reject, timer });
      try {
        this.ensurePort().postMessage({ type, id, payload });
      } catch (error) {
        this.port = null;
        this.settle(id)?.reject(new TransportError(error instanceof Error ? error.message : String(error)));
      }
    });
  }

  async ping(): Promise<PongPayload> {
    const response = await this.request("ping");
    if (response.type === "error") {
      throw new Error(`host rejected ping: ${JSON.stringify(response.payload)}`);
    }
    const payload = response.payload as Partial<PongPayload> | undefined;
    if (response.type !== "pong" || typeof payload?.version !== "string") {
      throw new Error(`unexpected ping response: ${response.type}`);
    }
    return { version: payload.version };
  }

  private ensurePort(): chrome.runtime.Port {
    if (this.port) return this.port;
    const port = this.connect(HOST_NAME);
    port.onMessage.addListener((message: unknown) => this.handleMessage(message));
    port.onDisconnect.addListener(() => this.handleDisconnect(port));
    this.port = port;
    return port;
  }

  private settle(id: string): Pending | undefined {
    const entry = this.pending.get(id);
    if (!entry) return undefined;
    clearTimeout(entry.timer);
    this.pending.delete(id);
    return entry;
  }

  private handleMessage(message: unknown): void {
    if (!isHostResponse(message)) return;
    this.settle(message.id)?.resolve(message);
  }

  private handleDisconnect(port: chrome.runtime.Port): void {
    if (this.port !== port) return;
    const reason = chrome.runtime.lastError?.message ?? "native host disconnected";
    this.port = null;
    const missing = HOST_MISSING_PATTERN.test(reason);
    for (const id of [...this.pending.keys()]) this.settle(id)?.reject(new TransportError(reason, missing));
  }
}
