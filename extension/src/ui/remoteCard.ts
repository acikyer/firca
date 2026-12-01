import { agentIconSvg, uniqueSvgIds } from "../agentIcons";
import { t } from "../i18n";
import type { Pin } from "../contract";
import { MAX_NOTE, sendFollowUp } from "./sendActions";
import { button, el, iconNode, labeledButton } from "./dom";
import { ICONS } from "./icons";
import { errorText } from "./sendFlow";
import type { Shell } from "./boxShell";
import type { RemotePin, UiContext } from "./types";

interface ChipLook {
  tone: string;
  label: string;
  spinning: boolean;
}

const CHIPS: Record<string, ChipLook> = {
  pending: { tone: "blue", label: "status.queued", spinning: false },
  started: { tone: "amber", label: "status.working", spinning: true },
  queued: { tone: "gray", label: "status.queued", spinning: false },
  blocked: { tone: "amber", label: "status.blocked", spinning: false },
  done: { tone: "green", label: "status.done", spinning: false },
  undelivered: { tone: "red", label: "status.failed", spinning: false },
};

function chipKey(pin: Pin): string {
  return pin.status === "started" && (pin.activity === "queued" || pin.activity === "blocked") ? pin.activity : pin.status;
}

let iconCounter = 0;

function statusChip(pin: Pin): HTMLElement {
  const look = CHIPS[chipKey(pin)]!;
  const chip = el("span", `frc-chip ${look.tone}`);
  chip.append(el("span", look.spinning ? "frc-spinner" : "dot"), document.createTextNode(t(look.label as "status.queued")));
  return chip;
}

function agentBadge(remote: RemotePin): HTMLElement | null {
  const { agent, agent_app: app } = remote.pin;
  if (!agent) return null;
  const badge = el("span", "frc-agent-badge");
  const icon = el("span");
  icon.style.display = "inline-flex";
  iconCounter += 1;
  icon.innerHTML = uniqueSvgIds(agentIconSvg(app ?? "", agent), `-card${iconCounter}`);
  badge.append(icon, document.createTextNode(app ? `${agent} · ${app}` : agent));
  return badge;
}

function stopButton(ctx: UiContext, remote: RemotePin): HTMLButtonElement {
  const stop = labeledButton("frc-btn danger small frc-stop-btn", ICONS.stop, t("button.stop"));
  stop.setAttribute("aria-label", t("button.stop_aria"));
  stop.addEventListener("click", async () => {
    stop.disabled = true;
    stop.replaceChildren(iconNode(ICONS.stop, 12), document.createTextNode(t("button.stopping")));
    const reply = await ctx.services.send({ type: "stop_request", id: remote.pin.id });
    if (!reply.ok) {
      restoreStop(stop);
      ctx.toast.show(errorText(reply.error), 3200);
      return;
    }
    if (!reply.stopped) {
      restoreStop(stop);
      ctx.toast.show(t("toast.stop_pending"), 3200);
      ctx.services.refresh();
      return;
    }
    ctx.boxes.close(false);
    ctx.toast.show(t("toast.stopped"), 2400);
    ctx.services.refresh();
  });
  return stop;
}

function restoreStop(stop: HTMLButtonElement): void {
  stop.disabled = false;
  stop.replaceChildren(iconNode(ICONS.stop, 12), document.createTextNode(t("button.stop")));
}

function statusRow(ctx: UiContext, remote: RemotePin): HTMLElement {
  const row = el("div", "frc-row");
  row.append(statusChip(remote.pin));
  const badge = agentBadge(remote);
  if (badge) row.append(badge);
  if (remote.pin.status === "started" && remote.pin.agent && remote.pin.activity !== "queued") row.append(stopButton(ctx, remote));
  return row;
}

function quote(remote: RemotePin): HTMLElement {
  const box = el("div", "frc-quote");
  const label = remote.total > 1 ? `${t("note.your_note")} (${remote.index}/${remote.total})` : t("note.your_note");
  box.append(el("span", "label", label), el("p", "", remote.note));
  return box;
}

function summary(remote: RemotePin): HTMLElement | null {
  if (remote.pin.answer) {
    const box = el("div", "frc-summary");
    box.append(el("div", "frc-summary-title", t("note.summary_label")), el("div", "", remote.pin.answer));
    return box;
  }
  return remote.pin.status === "undelivered" ? el("p", "frc-error", t("error.send_failed")) : null;
}

function followUp(ctx: UiContext, remote: RemotePin): HTMLElement {
  const row = el("div", "frc-follow-up");
  const field = el("textarea", "frc-field");
  field.maxLength = MAX_NOTE;
  field.placeholder = t("note.follow_up_placeholder");
  field.setAttribute("aria-label", t("note.follow_up_placeholder"));
  const send = button("frc-btn primary");
  send.disabled = true;
  send.append(iconNode(ICONS.send, 16));
  send.setAttribute("aria-label", t("button.send"));
  field.addEventListener("input", () => {
    send.disabled = field.value.trim().length === 0;
  });
  const submit = async (): Promise<void> => {
    const text = field.value.trim();
    if (!text) return;
    send.disabled = true;
    const problem = await sendFollowUp(ctx, remote, text);
    if (problem !== null) {
      send.disabled = false;
      ctx.toast.show(problem, 3200);
      return;
    }
    ctx.boxes.close(false);
  };
  field.addEventListener("keydown", (event) => {
    if (event.isComposing || event.keyCode === 229) return;
    if (event.key !== "Enter" || event.shiftKey) return;
    event.preventDefault();
    void submit();
  });
  send.addEventListener("click", () => void submit());
  row.append(field, send);
  return row;
}

function footer(ctx: UiContext, remote: RemotePin): { row: HTMLElement; close: HTMLButtonElement } {
  const row = el("div", "frc-box-bottom");
  row.append(el("div", "frc-hint"));
  const agent = remote.pin.agent;
  if (agent) {
    const emphasis = remote.pin.status === "started" && remote.pin.activity === "blocked" ? "primary" : "secondary";
    const open = labeledButton(`frc-btn ${emphasis}`, ICONS.external, t("note.open_in_herdr"));
    open.addEventListener("click", async () => {
      open.disabled = true;
      const reply = await ctx.services.send({ type: "open_in_herdr", agent });
      if (reply.ok) ctx.toast.show(t("toast.herdr_focused"));
      open.disabled = false;
    });
    row.append(open);
  }
  const dismiss = button("frc-btn ghost", t("button.dismiss_pin"));
  dismiss.addEventListener("click", async () => {
    dismiss.disabled = true;
    const reply = await ctx.services.send({ type: "remove_pin", id: remote.pin.id });
    if (!reply.ok) {
      dismiss.disabled = false;
      return;
    }
    ctx.removeRemote(remote.pin.id);
    ctx.boxes.close(false);
    ctx.toast.show(t("toast.pin_dismissed"), 2200);
    ctx.services.refresh();
  });
  const close = button("frc-btn ghost", t("button.close"));
  close.addEventListener("click", () => ctx.boxes.close(false));
  row.append(dismiss, close);
  return { row, close };
}

export function buildRemoteCard(ctx: UiContext, remote: RemotePin, shell: Shell): HTMLButtonElement {
  shell.root.append(statusRow(ctx, remote), quote(remote));
  const blocked = remote.pin.status === "started" && remote.pin.activity === "blocked";
  if (blocked) shell.root.append(el("p", "frc-blocked-hint", t("note.blocked_hint")));
  else if (remote.pin.status === "started") shell.root.append(el("div", "frc-progress"));
  const answer = summary(remote);
  if (answer) shell.root.append(answer);
  shell.root.append(followUp(ctx, remote));
  const bottom = footer(ctx, remote);
  shell.root.append(bottom.row);
  return bottom.close;
}
