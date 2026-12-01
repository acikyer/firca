import type { ExtMessage, Reply } from "./contract";

export async function sendToBackground<K extends ExtMessage["type"]>(
  message: Extract<ExtMessage, { type: K }>,
): Promise<Reply<K>> {
  try {
    const reply = (await chrome.runtime.sendMessage(message)) as Reply<K> | undefined;
    return reply ?? ({ ok: false, error: "connection" } as Reply<K>);
  } catch (error) {
    console.error("firca: the background worker did not answer", error);
    return { ok: false, error: "connection" } as Reply<K>;
  }
}
