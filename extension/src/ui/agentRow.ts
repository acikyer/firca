import { pageUrl } from "../address";
import { t } from "../i18n";
import { AUTO_AGENT } from "../settings";
import { fillAgentOptions } from "./agentPicker";
import { button, el } from "./dom";
import { ICONS } from "./icons";
import type { UiContext } from "./types";

export interface AgentRow {
  row: HTMLElement;
  value(): string;
}

async function loadAgents(ctx: UiContext): Promise<void> {
  const reply = await ctx.services.send({ type: "list_agents" });
  if (reply.ok) ctx.agents.list = reply.agents;
}

async function pinSite(ctx: UiContext, agentAddress: string): Promise<boolean> {
  const url = pageUrl(location.href);
  if (!url) return false;
  const agent = ctx.agents.list.find((candidate) => candidate.address === agentAddress);
  const reply = await ctx.services.send({
    type: "pin_site",
    url,
    agent: agentAddress,
    space: agent?.space,
    folder: agent?.folder,
  });
  return reply.ok;
}

// The select starts with the cached agent list and refreshes once the host answers.
export function createAgentRow(ctx: UiContext, isAlive: () => boolean): AgentRow {
  const row = el("div", "frc-row");
  const select = el("select", "frc-select");
  select.setAttribute("aria-label", t("note.agent_label"));
  const pinBtn = button("frc-pin-site-btn");
  pinBtn.title = t("note.remember_site");
  pinBtn.setAttribute("aria-label", t("note.remember_site"));
  pinBtn.innerHTML = ICONS.pin;
  const syncPin = (): void => {
    pinBtn.disabled = select.value === AUTO_AGENT;
    pinBtn.classList.remove("is-active");
  };
  fillAgentOptions(select, ctx.agents.list, AUTO_AGENT);
  syncPin();
  select.addEventListener("change", () => {
    void ctx.services.writeTarget(select.value);
    syncPin();
  });
  pinBtn.addEventListener("click", async () => {
    if (select.value === AUTO_AGENT) return;
    pinBtn.disabled = true;
    if (await pinSite(ctx, select.value)) {
      pinBtn.classList.add("is-active");
      ctx.toast.show(t("note.site_remembered"));
    }
    pinBtn.disabled = select.value === AUTO_AGENT;
  });
  row.append(el("span", "frc-meta", t("note.agent_label")), select, pinBtn);

  void (async () => {
    await loadAgents(ctx);
    const saved = (await ctx.services.readTarget()) ?? AUTO_AGENT;
    if (!isAlive()) return;
    fillAgentOptions(select, ctx.agents.list, saved);
    syncPin();
  })();
  return { row, value: () => select.value };
}
