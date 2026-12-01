import type { SiteRule } from "../contract";
import { sendToBackground } from "../messaging";
import type { HostState } from "./sections";

export async function removeRule(rule: SiteRule, rerender: () => Promise<void>): Promise<boolean> {
  const reply = await sendToBackground({ type: "delete_rule", id: rule.id });
  if (reply.ok) await rerender();
  return reply.ok;
}

export async function loadRules(): Promise<SiteRule[] | null> {
  const reply = await sendToBackground({ type: "list_rules" });
  return reply.ok ? reply.rules : null;
}

export async function loadHost(): Promise<HostState> {
  const reply = await sendToBackground({ type: "ping" });
  if (reply.ok) return { state: "running", version: reply.version };
  return reply.error === "host_missing" ? { state: "missing" } : { state: "unreachable" };
}
