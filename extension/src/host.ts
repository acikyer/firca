import { CodedError, type ErrorCode, HOST_ERROR_CODES } from "./contract";
import { DEFAULT_TIMEOUT_MS, type HostClient, TransportError } from "./native";

// Host worst case for a remote agent: listing (8 s), UploadTimeout (60 s) and DeliveryTimeout (50 s), plus a margin; keep in step with host/internal/service.
export const SEND_TIMEOUT_MS = 130_000;

export type HostCaller = <T>(type: string, expected: string, payload?: unknown, timeoutMs?: number) => Promise<T>;

function hostErrorCode(payload: unknown): ErrorCode {
  const code = (payload as { code?: unknown } | undefined)?.code;
  return HOST_ERROR_CODES.find((known) => known === code) ?? "server";
}

function hostErrorMessage(payload: unknown): string {
  const message = (payload as { message?: unknown } | undefined)?.message;
  return typeof message === "string" ? message : "host reported an error";
}

export function createHostCaller(client: HostClient): HostCaller {
  return async <T>(type: string, expected: string, payload?: unknown, timeoutMs = DEFAULT_TIMEOUT_MS): Promise<T> => {
    const response = await client.request(type, payload, timeoutMs);
    if (response.type === "error") throw new CodedError(hostErrorCode(response.payload), hostErrorMessage(response.payload));
    if (response.type !== expected) throw new CodedError("server", `unexpected ${response.type} reply to ${type}`);
    return response.payload as T;
  };
}

export function toErrorCode(error: unknown): ErrorCode {
  if (error instanceof CodedError) return error.code;
  if (error instanceof TransportError) return error.hostMissing ? "host_missing" : "connection";
  console.error("firca: unexpected failure", error);
  return "server";
}
