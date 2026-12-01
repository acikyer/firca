import type { Agent } from "../contract";
import { AUTO_AGENT } from "../settings";
import { t } from "../i18n";

export function agentLabel(agent: Agent): string {
  const name = agent.name ? `${agent.address} (${agent.name})` : agent.address;
  const parts = [name];
  const place = agent.space_name || agent.folder;
  if (place) parts.push(place);
  if (agent.app) parts.push(agent.app);
  const base = parts.join(" · ");
  if (!agent.local) return `${base} ${t("note.agent_remote")}`;
  return agent.focused ? `${base} ★` : base;
}

export function fillAgentOptions(select: HTMLSelectElement, agents: readonly Agent[], selected: string): void {
  select.replaceChildren();
  const auto = document.createElement("option");
  auto.value = AUTO_AGENT;
  auto.textContent = t("note.agent_auto");
  select.append(auto);
  for (const agent of agents) {
    const option = document.createElement("option");
    option.value = agent.address;
    option.textContent = agentLabel(agent);
    option.disabled = !agent.local;
    select.append(option);
  }
  const matches = selected !== AUTO_AGENT && agents.some((agent) => agent.address === selected && agent.local);
  select.value = matches ? selected : AUTO_AGENT;
}
