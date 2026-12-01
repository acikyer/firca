import { pageUrl } from "../address";
import type { PickerState, TabMessage } from "../contract";
import { sendToBackground } from "../messaging";
import { AUTO_AGENT, readAttachErrors, readPinsVisible, readShowDone, readTargetAgent } from "../settings";
import { agentsOutcome, NO_COUNTS, type PopupData } from "./model";

const COMMAND_NAME = "toggle-picker";

export async function tellTab(tabId: number | undefined, message: TabMessage): Promise<unknown> {
  if (tabId === undefined) return undefined;
  return chrome.tabs.sendMessage(tabId, message);
}

async function pickerState(tabId: number | undefined): Promise<{ supported: boolean; picking: boolean }> {
  try {
    const state = (await tellTab(tabId, { type: "picker_get" })) as PickerState | undefined;
    return { supported: state !== undefined, picking: state?.open === true };
  } catch {
    // Internal pages run no content script, so a failed message is the normal "unsupported page" signal.
    return { supported: false, picking: false };
  }
}

async function shortcutOf(): Promise<string> {
  const commands = await chrome.commands.getAll();
  return commands.find((command) => command.name === COMMAND_NAME)?.shortcut ?? "";
}

async function countsOf(url: string | null): Promise<PopupData["counts"]> {
  if (url === null) return NO_COUNTS;
  const reply = await sendToBackground({ type: "list_pins", url });
  return reply.ok ? reply.counts : NO_COUNTS;
}

export async function loadPopupData(): Promise<PopupData> {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  const url = tab?.url ? pageUrl(tab.url) : null;
  const [picker, shortcut, counts, agents, target, pinsVisible, showDone, attachErrors] = await Promise.all([
    pickerState(tab?.id),
    shortcutOf(),
    countsOf(url),
    sendToBackground({ type: "list_agents" }),
    readTargetAgent(),
    readPinsVisible(),
    readShowDone(),
    readAttachErrors(),
  ]);
  return {
    tabId: tab?.id,
    url,
    ...picker,
    shortcut,
    counts,
    ...agentsOutcome(agents),
    target: target ?? AUTO_AGENT,
    pinsVisible,
    showDone,
    attachErrors,
  };
}
