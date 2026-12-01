export const TARGET_AGENT_KEY = "targetAgent";
export const PINS_VISIBLE_KEY = "pinsVisible";
export const ATTACH_ERRORS_KEY = "attachErrors";
export const AUTO_AGENT = "auto";

export async function readTargetAgent(): Promise<string | undefined> {
  const stored = (await chrome.storage.local.get(TARGET_AGENT_KEY))[TARGET_AGENT_KEY];
  if (typeof stored !== "string") return undefined;
  const agent = stored.trim();
  return agent === "" || agent === AUTO_AGENT ? undefined : agent;
}

export async function readPinsVisible(): Promise<boolean> {
  return (await chrome.storage.local.get(PINS_VISIBLE_KEY))[PINS_VISIBLE_KEY] !== false;
}

export async function writePinsVisible(visible: boolean): Promise<void> {
  await chrome.storage.local.set({ [PINS_VISIBLE_KEY]: visible });
}

export async function writeTargetAgent(agent: string): Promise<void> {
  await chrome.storage.local.set({ [TARGET_AGENT_KEY]: agent });
}

export async function readAttachErrors(): Promise<boolean> {
  return (await chrome.storage.local.get(ATTACH_ERRORS_KEY))[ATTACH_ERRORS_KEY] !== false;
}

export async function writeAttachErrors(enabled: boolean): Promise<void> {
  await chrome.storage.local.set({ [ATTACH_ERRORS_KEY]: enabled });
}
