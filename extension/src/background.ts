import { NativeClient } from "./native";
import { saveStatus } from "./status";

async function checkHost(): Promise<void> {
  try {
    const { version } = await new NativeClient().ping();
    await saveStatus({ state: "connected", version, checkedAt: Date.now() });
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    await saveStatus({ state: "unavailable", error: message, checkedAt: Date.now() });
  }
}

chrome.runtime.onStartup.addListener(() => void checkHost());
chrome.runtime.onInstalled.addListener(() => void checkHost());
