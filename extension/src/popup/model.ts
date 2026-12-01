import type { Agent, Counts, ErrorCode, Reply } from "../contract";
import { AUTO_AGENT } from "../settings";

export type Connection = "picking" | "connected" | "host_missing" | "herdr_offline";

export interface PopupData {
  tabId: number | undefined;
  url: string | null;
  supported: boolean;
  picking: boolean;
  shortcut: string;
  counts: Counts;
  agents: readonly Agent[];
  focused: string | null;
  agentError: ErrorCode | null;
  target: string;
  pinsVisible: boolean;
  showDone: boolean;
  attachErrors: boolean;
}

export const NO_COUNTS: Counts = { pending: 0, started: 0, done: 0 };

export function agentsOutcome(reply: Reply<"list_agents">): Pick<PopupData, "agents" | "focused" | "agentError"> {
  if (reply.ok) return { agents: reply.agents, focused: reply.focused, agentError: null };
  return { agents: [], focused: null, agentError: reply.error };
}

export function connectionOf(data: Pick<PopupData, "picking" | "agentError">): Connection {
  if (data.picking) return "picking";
  if (data.agentError === null) return "connected";
  return data.agentError === "host_missing" ? "host_missing" : "herdr_offline";
}

export function effectiveTarget(selected: string, focused: string | null): string | null {
  if (selected !== AUTO_AGENT) return selected;
  return focused;
}

export function pinnableAgent(selected: string, agents: readonly Agent[]): Agent | null {
  if (selected === AUTO_AGENT) return null;
  return agents.find((agent) => agent.address === selected) ?? null;
}
