export type HostStatus =
  | { state: "connected"; version: string; checkedAt: number }
  | { state: "unavailable"; error: string; checkedAt: number };

export const STATUS_KEY = "hostStatus";

export async function saveStatus(status: HostStatus): Promise<void> {
  await chrome.storage.local.set({ [STATUS_KEY]: status });
}
