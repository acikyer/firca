import type { Counts } from "./contract";

const STARTED_COLOR = "#F5B300";
const DONE_COLOR = "#22C55E";

export function badgeFor(counts: Counts): { text: string; color?: string } {
  if (counts.started > 0) return { text: String(counts.started), color: STARTED_COLOR };
  if (counts.done > 0) return { text: "✓", color: DONE_COLOR };
  return { text: "" };
}

export async function updateBadge(tabId: number | undefined, counts: Counts): Promise<void> {
  if (tabId === undefined) return;
  const badge = badgeFor(counts);
  try {
    if (badge.color) await chrome.action.setBadgeBackgroundColor({ tabId, color: badge.color });
    await chrome.action.setBadgeText({ tabId, text: badge.text });
  } catch (error) {
    console.warn("firca: badge update failed, the tab may be closed", error);
  }
}
