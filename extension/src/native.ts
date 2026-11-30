export const HOST_NAME = "dev.acikyer.firca";

export interface HostResponse {
  type: string;
  id: string;
  payload?: unknown;
}

export interface PongPayload {
  version: string;
}

interface Pending {
  resolve: (response: HostResponse) => void;
  reject: (error: Error) => void;
}

function isHostResponse(value: unknown): value is HostResponse {
  if (typeof value !== "object" || value === null) return false;
  const candidate = value as Record<string, unknown>;
  return typeof candidate.type === "string" && typeof candidate.id === "string";
}

export class NativeClient {
  private readonly port: chrome.runtime.Port;
  private readonly pending = new Map<string, Pending>();
  private nextId = 1;

  constructor(connect: (name: string) => chrome.runtime.Port = chrome.runtime.connectNative) {
    this.port = connect(HOST_NAME);
    this.port.onMessage.addListener((message: unknown) => this.handleMessage(message));
    this.port.onDisconnect.addListener(() => this.handleDisconnect());
  }

  request(type: string, payload?: unknown): Promise<HostResponse> {
    const id = String(this.nextId++);
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      try {
        this.port.postMessage({ type, id, payload });
      } catch (error) {
        this.pending.delete(id);
        reject(error instanceof Error ? error : new Error(String(error)));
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

  private handleMessage(message: unknown): void {
    if (!isHostResponse(message)) return;
    const entry = this.pending.get(message.id);
    if (!entry) return;
    this.pending.delete(message.id);
    entry.resolve(message);
  }

  private handleDisconnect(): void {
    const reason = chrome.runtime.lastError?.message ?? "native host disconnected";
    for (const entry of this.pending.values()) entry.reject(new Error(reason));
    this.pending.clear();
  }
}
