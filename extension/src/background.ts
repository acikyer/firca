import { copyViaTab } from "./clipboard";
import type { ExtMessage, PickerState, TabMessage } from "./contract";
import { createCrossRefCoordinator } from "./crossRef";
import { createHostCaller } from "./host";
import { captureVisibleTab, openCapture } from "./imaging";
import { NativeClient } from "./native";
import { type RouterDeps, route } from "./router";
import { saveStatus } from "./status";
import { createWindowResizer } from "./windowResize";

const client = new NativeClient();
const deps: RouterDeps = {
  call: createHostCaller(client),
  send: { capture: captureVisibleTab, open: openCapture },
  copy: copyViaTab,
};

const crossRef = createCrossRefCoordinator({
  send: deps.send,
  sendToTab: async (tabId, message) => {
    await chrome.tabs.sendMessage(tabId, message);
  },
  activateTab: async (tabId, windowId) => {
    await chrome.tabs.update(tabId, { active: true });
    if (windowId !== undefined) await chrome.windows.update(windowId, { focused: true });
  },
});

const resizer = createWindowResizer({
  getWindow: async (windowId) => chrome.windows.get(windowId),
  updateWindow: async (windowId, info) => {
    await chrome.windows.update(windowId, info);
  },
  createPopup: async (url, width, height) => {
    await chrome.windows.create({ url, type: "popup", width, height });
  },
  activeTabUrl: async (windowId) => {
    const [tab] = await chrome.tabs.query({ active: true, windowId });
    return tab?.url;
  },
});

async function resolveWindowId(senderWindowId: number | undefined): Promise<number | undefined> {
  if (senderWindowId !== undefined) return senderWindowId;
  const current = await chrome.windows.getLastFocused();
  return current?.id;
}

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

chrome.tabs.onActivated.addListener(({ tabId }) => {
  void crossRef.onTabActivated(tabId);
});

chrome.tabs.onRemoved.addListener((tabId) => {
  void crossRef.onTabRemoved(tabId);
});

chrome.windows.onRemoved.addListener((windowId) => {
  resizer.forget(windowId);
});

chrome.runtime.onMessage.addListener((message: ExtMessage, sender, reply) => {
  if (message?.type === "cross_ref_request") {
    reply({ ok: true, waiting: crossRef.request(sender.tab?.id, sender.tab?.windowId) });
    return false;
  }
  if (message?.type === "cross_ref_cancel") {
    void crossRef.cancel(sender.tab?.id).then((cancelled) => reply({ ok: true, cancelled }));
    return true;
  }
  if (message?.type === "cross_ref_complete") {
    void crossRef.complete(sender.tab?.id, sender.tab?.windowId, message).then((delivered) => reply({ ok: true, delivered }));
    return true;
  }
  if (message?.type === "resize_viewport") {
    void resolveWindowId(sender.tab?.windowId)
      .then((windowId) => resizer.apply({ ...message, windowId }))
      .then((resized) => reply({ ok: true, resized }));
    return true;
  }
  if (message?.type === "reset_viewport") {
    void resolveWindowId(sender.tab?.windowId)
      .then((windowId) => resizer.reset(windowId))
      .then((reset) => reply({ ok: true, reset }));
    return true;
  }
  if (!ROUTED.has(message?.type)) return false;
  void route(deps, message, { tabId: sender.tab?.id, windowId: sender.tab?.windowId }).then(reply);
  return true;
});

