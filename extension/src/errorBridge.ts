import { MAX_SENT } from "./errorLog";

export const ERRORS_REQUEST_EVENT = "firca-errors-request";
export const ERRORS_RESPONSE_EVENT = "firca-errors-response";

// The MAIN-world script answers synchronously, so the isolated world can read the reply inline.
export function readPageErrors(): string[] {
  let result: string[] = [];
  const listener = (event: Event): void => {
    if (event instanceof CustomEvent && Array.isArray(event.detail)) {
      result = event.detail.filter((item): item is string => typeof item === "string").slice(-MAX_SENT);
    }
  };
  window.addEventListener(ERRORS_RESPONSE_EVENT, listener, { once: true });
  window.dispatchEvent(new CustomEvent(ERRORS_REQUEST_EVENT));
  window.removeEventListener(ERRORS_RESPONSE_EVENT, listener);
  return result;
}
