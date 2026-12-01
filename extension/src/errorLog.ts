export interface ErrorEntry {
  time: number;
  line: string;
}

const MAX_ENTRIES = 20;
const MAX_LINE = 360;
const WINDOW_MS = 30_000;
export const MAX_SENT = 15;

export function clip(text: string, limit = MAX_LINE): string {
  const oneLine = text.replace(/\s+/g, " ").trim();
  return oneLine.length > limit ? `${oneLine.slice(0, limit - 1)}…` : oneLine;
}

export function addEntry(entries: ErrorEntry[], line: string, time: number): void {
  const clean = clip(line);
  if (!clean) return;
  const last = entries[entries.length - 1];
  if (last?.line === clean) {
    last.time = time;
    return;
  }
  entries.push({ time, line: clean });
  if (entries.length > MAX_ENTRIES) entries.shift();
}

// Older entries describe a past page state; the agent only needs what happened near the marking.
export function recentErrors(entries: readonly ErrorEntry[], now: number, windowMs = WINDOW_MS): string[] {
  return entries
    .filter((entry) => now - entry.time <= windowMs)
    .map((entry) => `${Math.max(0, Math.round((now - entry.time) / 1000))} sn önce ${entry.line}`);
}
