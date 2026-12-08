import type { Counts } from "../contract";
import { t } from "../i18n";
import { button, el, iconNode, labeledButton } from "../ui/dom";
import { ICONS } from "../ui/icons";
import { fillAgentOptions } from "../ui/agentPicker";
import { fillViewportSelect } from "../ui/viewportSelect";
import { createSwitch, shortcutBar } from "../pages/widgets";
import { hostMissingCard } from "../pages/hostMissing";
import { type Connection, effectiveTarget, pinnableAgent, type PopupData } from "./model";

export interface PopupActions {
  setPicker(open: boolean): Promise<void>;
  setPinsVisible(visible: boolean): Promise<void>;
  setShowDone(show: boolean): Promise<void>;
  setAttachErrors(enabled: boolean): Promise<void>;
  setTarget(agent: string): Promise<void>;
  pinSite(): Promise<boolean>;
  openInHerdr(agent: string): Promise<boolean>;
  resizeViewport?(presetId: string): Promise<boolean>;
  resetViewport?(): Promise<boolean>;
  clearDone(): Promise<void>;
  openSettings(): void;
}

const CHIP: Record<Connection, { tone: string; label: Parameters<typeof t>[0] }> = {
  picking: { tone: "blue", label: "popup.state_picking" },
  connected: { tone: "green", label: "popup.connected" },
  host_missing: { tone: "red", label: "popup.host_missing_title" },
  herdr_offline: { tone: "amber", label: "popup.herdr_offline" },
};

export function header(connection: Connection): HTMLElement {
  const top = el("div", "frc-popup-top");
  const logo = el("img");
  logo.src = chrome.runtime.getURL("icons/firca-isaret.svg");
  logo.width = 26;
  logo.height = 26;
  logo.alt = "";
  const chip = el("span", `frc-chip ${CHIP[connection].tone}`);
  chip.append(el("span", "dot"), document.createTextNode(t(CHIP[connection].label)));
  top.append(logo, el("span", "name", t("app.name")), chip);
  return top;
}

function switchRow(label: string, control: HTMLElement): HTMLElement {
  const row = el("div", "frc-line");
  row.append(el("div", "frc-line-text", label), control);
  return row;
}

export function togglesCard(data: PopupData, actions: PopupActions): HTMLElement {
  const card = el("div", data.picking ? "frc-group is-active" : "frc-group");
  const hero = el("div", "frc-hero-line");
  const icon = el("span", "frc-hero-icon");
  icon.append(iconNode(ICONS.cursor, 15));
  const text = el("div", "frc-line-text", t("popup.pick_row"));
  if (data.shortcut) text.append(shortcutBar(data.shortcut));
  hero.append(icon, text, createSwitch(t("popup.pick_row"), data.picking, actions.setPicker, !data.supported));
  card.append(
    hero,
    el("div", "frc-divider"),
    switchRow(t("popup.show_pins_row"), createSwitch(t("popup.show_pins_row"), data.pinsVisible, actions.setPinsVisible)),
    el("div", "frc-divider"),
    switchRow(t("popup.show_done_row"), createSwitch(t("popup.show_done_row"), data.showDone, actions.setShowDone)),
    el("div", "frc-divider"),
    switchRow(t("popup.attach_errors_row"), createSwitch(t("popup.attach_errors_row"), data.attachErrors, actions.setAttachErrors)),
  );
  return card;
}

function flashLabel(node: HTMLButtonElement, icon: string, flash: string, normal: string): void {
  node.replaceChildren(iconNode(icon, 16), document.createTextNode(flash));
  window.setTimeout(() => node.replaceChildren(iconNode(icon, 16), document.createTextNode(normal)), 1600);
}

export function agentCard(data: PopupData, actions: PopupActions): HTMLElement {
  const card = el("div", "frc-group");
  const label = el("label", "frc-section-label", t("popup.target_agent"));
  label.htmlFor = "target-agent";
  const select = el("select", "frc-select");
  select.id = "target-agent";
  fillAgentOptions(select, data.agents, data.target);
  const pin = labeledButton("frc-btn secondary", ICONS.pin, t("popup.pin_site"));
  const open = labeledButton("frc-btn secondary", ICONS.external, t("popup.open_in_herdr"));
  const refresh = (): void => {
    pin.disabled = data.url === null || pinnableAgent(select.value, data.agents) === null;
    open.disabled = effectiveTarget(select.value, data.focused) === null;
  };
  refresh();
  select.addEventListener("change", () => {
    void actions.setTarget(select.value);
    refresh();
  });
  pin.addEventListener("click", () => {
    pin.disabled = true;
    void actions.pinSite().then((saved) => {
      flashLabel(pin, ICONS.pin, saved ? t("note.site_remembered") : t("popup.action_failed"), t("popup.pin_site"));
      refresh();
    });
  });
  open.addEventListener("click", () => {
    const target = effectiveTarget(select.value, data.focused);
    if (target === null) return;
    void actions.openInHerdr(target).then((ok) => {
      if (!ok) flashLabel(open, ICONS.external, t("popup.action_failed"), t("popup.open_in_herdr"));
    });
  });
  const pair = el("div", "frc-pair");
  pair.append(pin, open);
  card.append(label, select, pair);
  return card;
}

export function viewportCard(data: PopupData, actions: PopupActions): HTMLElement {
  const card = el("div", "frc-group");
  const label = el("label", "frc-section-label", t("viewport.label"));
  label.htmlFor = "viewport-size";
  const select = el("select", "frc-select");
  select.id = "viewport-size";
  select.disabled = !data.supported;
  fillViewportSelect(select, false);
  const reset = button("frc-btn secondary", t("viewport.reset"));
  reset.disabled = !data.supported;
  select.addEventListener("change", () => {
    const presetId = select.value;
    select.value = "";
    if (presetId) void actions.resizeViewport?.(presetId);
  });
  reset.addEventListener("click", () => {
    void actions.resetViewport?.();
  });
  const row = el("div", "frc-pair");
  row.append(select, reset);
  card.append(label, row);
  return card;
}

function counter(count: number, label: string, color: string): HTMLElement {
  const box = el("div");
  const dot = el("i");
  dot.style.background = color;
  const caption = el("span");
  caption.append(dot, document.createTextNode(label));
  box.append(el("b", "", String(count)), caption);
  return box;
}

export function counters(counts: Counts): HTMLElement {
  const grid = el("div", "frc-counters");
  grid.append(
    counter(counts.pending, t("popup.count_queued"), "var(--frc-blue)"),
    counter(counts.started, t("popup.count_working"), "var(--frc-amber)"),
    counter(counts.done, t("popup.count_done"), "var(--frc-green)"),
  );
  return grid;
}

export function footer(data: PopupData, actions: PopupActions): HTMLElement {
  const bar = el("div", "frc-popup-bottom");
  const clear = button("frc-btn secondary", t("popup.clear_done"));
  clear.disabled = data.url === null || data.counts.done === 0;
  clear.addEventListener("click", () => {
    clear.disabled = true;
    void actions.clearDone();
  });
  const settings = labeledButton("frc-btn secondary", ICONS.settings, t("popup.settings"));
  settings.addEventListener("click", actions.openSettings);
  bar.append(clear, settings);
  return bar;
}

export function hostCard(data: PopupData): HTMLElement[] {
  return data.agentError === "host_missing" ? [hostMissingCard()] : [];
}

export function notices(data: PopupData): HTMLElement[] {
  const list: HTMLElement[] = [];
  if (!data.shortcut) list.push(el("p", "frc-warning", t("popup.shortcut_unassigned")));
  if (!data.supported) list.push(el("p", "frc-warning", t("popup.unsupported_page")));
  if (data.agentError === "connection") list.push(el("p", "frc-warning", t("popup.herdr_unreachable")));
  return list;
}
