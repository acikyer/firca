import type { TabMessage } from "./contract";

// A service worker has no clipboard; the tab writes it, relying on clipboardWrite and the page having document focus.
export async function copyViaTab(tabId: number | undefined, text: string): Promise<boolean> {
  if (tabId === undefined) return false;
  const message: TabMessage = { type: "copy_text", text };
  try {
    const reply = (await chrome.tabs.sendMessage(tabId, message)) as { copied?: boolean } | undefined;
    return reply?.copied === true;
  } catch (error) {
    console.error("firca: could not reach the tab to copy the prompt", error);
    return false;
  }
}
