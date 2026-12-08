import { addEntry, type ErrorEntry, recentErrors } from "./errorLog";
import { ERRORS_REQUEST_EVENT, ERRORS_RESPONSE_EVENT } from "./errorBridge";
import { installReactInspector } from "./reactInspect";

function shortUrl(raw: string): string {
  try {
    const url = new URL(raw, location.href);
    return `${url.origin}${url.pathname}`;
  } catch {
    return raw.split("?")[0] ?? raw;
  }
}

function describe(value: unknown): string {
  if (value instanceof Error) return `${value.name}: ${value.message}`;
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

function describeResource(target: EventTarget | null): string | null {
  if (!(target instanceof HTMLElement)) return null;
  const src = target.getAttribute("src") ?? target.getAttribute("href") ?? "";
  return src ? `[resource] <${target.tagName.toLowerCase()}> ${shortUrl(src)}` : null;
}

function requestMethod(input: RequestInfo | URL, init?: RequestInit): string {
  return (init?.method ?? (input instanceof Request ? input.method : "GET")).toUpperCase();
}

function requestUrl(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  return input instanceof URL ? input.href : input.url;
}

function patchFetch(record: (line: string) => void): void {
  if (typeof window.fetch !== "function") return;
  const original = window.fetch;
  window.fetch = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const label = `${requestMethod(input, init)} ${shortUrl(requestUrl(input))}`;
    try {
      const response = (await Reflect.apply(original, window, [input, init])) as Response;
      if (!response.ok && response.status >= 400) record(`[http ${response.status}] ${label}`);
      return response;
    } catch (error) {
      record(`[fetch] ${label}: ${describe(error)}`);
      throw error;
    }
  };
}

interface XhrCall {
  method: string;
  url: string;
}

// One listener per object reading the latest open(): a reused XHR must not report an earlier call.
function patchXhr(record: (line: string) => void): void {
  if (typeof XMLHttpRequest === "undefined") return;
  const calls = new WeakMap<XMLHttpRequest, XhrCall>();
  const open = XMLHttpRequest.prototype.open;
  XMLHttpRequest.prototype.open = function (this: XMLHttpRequest, method: string, url: string | URL, ...rest: unknown[]) {
    if (!calls.has(this)) {
      this.addEventListener("loadend", () => {
        const call = calls.get(this);
        if (call && this.status >= 400) record(`[http ${this.status}] ${call.method} ${shortUrl(call.url)}`);
      });
    }
    calls.set(this, { method: method.toUpperCase(), url: String(url) });
    return Reflect.apply(open, this, [method, url, ...rest]);
  } as typeof XMLHttpRequest.prototype.open;
}

function install(): void {
  const entries: ErrorEntry[] = [];
  const record = (line: string): void => addEntry(entries, line, Date.now());

  window.addEventListener(
    "error",
    (event) => {
      if (event instanceof ErrorEvent && event.message) {
        const where = event.filename ? ` (${shortUrl(event.filename)}:${event.lineno})` : "";
        record(`[error] ${event.message}${where}`);
        return;
      }
      const resource = describeResource(event.target);
      if (resource) record(resource);
    },
    true,
  );
  window.addEventListener("unhandledrejection", (event) => record(`[rejection] ${describe(event.reason)}`));
  patchFetch(record);
  patchXhr(record);
  window.addEventListener(ERRORS_REQUEST_EVENT, () => {
    window.dispatchEvent(new CustomEvent(ERRORS_RESPONSE_EVENT, { detail: recentErrors(entries, Date.now()) }));
  });
  installReactInspector();
}

const GUARD = Symbol.for("firca.errorCapture");
const host = window as unknown as Record<symbol, boolean>;
if (!host[GUARD]) {
  host[GUARD] = true;
  install();
}
