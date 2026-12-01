import { pageUrl } from "./address";
import type { ExtMessage, Pin, Reply } from "./contract";

type ListPins = (message: Extract<ExtMessage, { type: "list_pins" }>) => Promise<Reply<"list_pins">>;

// A failed poll (host busy with a long delivery, timeout, host gone) is skipped silently and retried on the next tick.
export async function fetchPagePins(href: string, send: ListPins, publish: (pins: readonly Pin[]) => void): Promise<readonly Pin[] | null> {
  const url = pageUrl(href);
  if (!url) return null;
  const reply = await send({ type: "list_pins", url });
  if (!reply.ok) return null;
  publish(reply.pins);
  return reply.pins;
}
