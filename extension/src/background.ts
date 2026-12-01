import { copyViaTab } from "./clipboard";
import type { ExtMessage, PickerState, TabMessage } from "./contract";
import { createHostCaller } from "./host";
import { captureVisibleTab, openCapture } from "./imaging";
import { NativeClient } from "./native";
import { type RouterDeps, route } from "./router";
import { saveStatus } from "./status";

const client = new NativeClient();
const deps: RouterDeps = {
  call: createHostCaller(client),
  send: { capture: captureVisibleTab, open: openCapture },
  copy: copyViaTab,
};

async function checkHost(): Promise<void> {
  try {
    const { version } = await client.ping();
    await saveStatus({ state: "connected", version, checkedAt: Date.now() });
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    await saveStatus({ state: "unavailable", error: message, checkedAt: Date.now() });
  }
}

async function togglePicker(tabId: number): Promise<void> {
  const getMessage: TabMessage = { type: "picker_get" };
  try {
    const state = (await chrome.tabs.sendMessage(tabId, getMessage)) as PickerState | undefined;
    const setMessage: TabMessage = { type: "picker_set", open: !state?.open };
    await chrome.tabs.sendMessage(tabId, setMessage);
  } catch (error) {
    console.warn("firca: the content script is not running on this tab", error);
  }
}

async function toggleActiveTab(): Promise<void> {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  if (tab?.id !== undefined) await togglePicker(tab.id);
}

const ROUTED = new Set<string>([
  "send",
  "list_pins",
  "list_agents",
  "remove_pin",
  "clear_done",
  "pin_site",
  "open_in_herdr",
  "stop_request",
  "list_rules",
  "delete_rule",
  "ping",
]);

chrome.runtime.onStartup.addListener(() => void checkHost());
chrome.runtime.onInstalled.addListener(() => void checkHost());

chrome.commands.onCommand.addListener((command) => {
  if (command === "toggle-picker") void toggleActiveTab();
});

chrome.runtime.onMessage.addListener((message: ExtMessage, sender, reply) => {
  if (!ROUTED.has(message?.type)) return false;
  void route(deps, message, { tabId: sender.tab?.id, windowId: sender.tab?.windowId }).then(reply);
  return true;
});

