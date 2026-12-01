export const TARGET_AGENT_KEY = "targetAgent";
export const PINS_VISIBLE_KEY = "pinsVisible";
const AUTO_AGENT = "auto";

export async function readTargetAgent(): Promise<string | undefined> {
  const stored = (await chrome.storage.local.get(TARGET_AGENT_KEY))[TARGET_AGENT_KEY];
  if (typeof stored !== "string") return undefined;
  const agent = stored.trim();
  return agent === "" || agent === AUTO_AGENT ? undefined : agent;
}

export async function readPinsVisible(): Promise<boolean> {
  return (await chrome.storage.local.get(PINS_VISIBLE_KEY))[PINS_VISIBLE_KEY] !== false;
}
