import { agentIconSvg } from "../agentIcons";
import type { Pin, Selector } from "../contract";
import { t } from "../i18n";
import { ICONS } from "./icons";
import { type PinLook, applyLook, createPinButton, pinState } from "./pinView";
import { elementPoint, findElement, recordedPoint } from "./position";
import type { Stage } from "./stage";
import type { LocalPin, RemotePin } from "./types";

type OpenRemote = (pin: RemotePin) => void;
type OpenLocal = (pin: LocalPin) => void;

interface PinItem {
  key: string;
  selector: Selector;
  note: string;
}

const LABELS = {
  pending: "pin.aria_draft",
  queued: "pin.aria_queued",
  blocked: "pin.aria_blocked",
  working: "pin.aria_working",
  failed: "pin.aria_draft",
  done: "pin.aria_done",
} as const;

function remoteLook(remote: RemotePin, number: number, unread: boolean): PinLook {
  const { pin } = remote;
  const state = pinState(pin.status, pin.activity);
  let label = t(unread ? "pin.aria_done_unread" : LABELS[state], { n: number });
  if (state === "failed") label = `${label}. ${t("status.failed")}`;
  const app = pin.agent_app ? ` (${pin.agent_app})` : "";
  return {
    number,
    iconSvg: agentIconSvg(pin.agent_app ?? "", pin.agent ?? ""),
    label,
    title: pin.agent ? `#${number} · ${pin.agent}${app}` : `#${number}`,
    state,
    cli: true,
    unread,
  };
}

function itemsOf(pin: Pin): PinItem[] {
  const extra = (pin.extra_items ?? []).map((item, index) => ({
    key: `${pin.id}:${index + 1}`,
    selector: item.selector,
    note: item.note?.trim() ? item.note : pin.note,
  }));
  return [{ key: pin.id, selector: pin.selector, note: pin.note }, ...extra];
}

export class PinLayer {
  readonly locals = new Map<string, LocalPin>();
  readonly remotes = new Map<string, RemotePin>();
  readonly read = new Set<string>();
  private readonly known = new Map<string, string>();

  constructor(
    private readonly stage: Stage,
    private readonly onLaidOut: () => void,
    private readonly onRemoved: (button: HTMLButtonElement) => void,
  ) {}

  addLocal(key: string, element: Element | null, selector: Selector, open: OpenLocal): LocalPin {
    const pin: LocalPin = { key, element, selector, note: "", files: [], button: createPinButton(() => open(pin)) };
    this.stage.scene.append(pin.button);
    this.locals.set(key, pin);
    this.renumber();
    return pin;
  }

  removeLocal(pin: LocalPin): void {
    this.locals.delete(pin.key);
    pin.button.remove();
    this.renumber();
  }

  removeRemote(id: string): void {
    for (const [key, remote] of this.remotes) {
      if (remote.pin.id !== id) continue;
      remote.button.remove();
      this.remotes.delete(key);
    }
    this.renumber();
  }

  renumber(): void {
    let number = 1;
    const ordered = [...this.remotes.values()].sort(
      (a, b) => a.pin.created_at - b.pin.created_at || a.pin.id.localeCompare(b.pin.id) || a.index - b.index,
    );
    for (const remote of ordered) {
      const unread = remote.pin.status === "done" && !this.read.has(remote.pin.id);
      applyLook(remote.button, remoteLook(remote, number, unread));
      number += 1;
    }
    for (const local of this.locals.values()) {
      applyLook(local.button, {
        number,
        iconSvg: ICONS.draft,
        label: t("pin.aria_draft", { n: number }),
        title: `#${number}`,
        state: "pending",
        cli: false,
        unread: false,
      });
      number += 1;
    }
  }

  // Returns the number of the first pin that just finished, so the caller can announce it.
  syncRemote(pins: readonly Pin[], open: OpenRemote): number | null {
    const finished = this.trackStatuses(pins);
    const seen = new Set<string>();
    for (const pin of pins) {
      const items = itemsOf(pin);
      items.forEach((item, index) => {
        seen.add(item.key);
        this.upsert(pin, item, index, items.length, open);
      });
    }
    for (const [key, remote] of this.remotes) {
      if (seen.has(key)) continue;
      this.onRemoved(remote.button);
      remote.button.remove();
      this.remotes.delete(key);
    }
    this.renumber();
    const first = finished[0] === undefined ? undefined : this.remotes.get(finished[0]);
    return first ? Number(first.button.querySelector(".frc-pin-number")?.textContent ?? "1") : null;
  }

  layout(visible: boolean, modeOpen: boolean): void {
    const view = this.stage.view();
    const place = (button: HTMLButtonElement, selector: Selector, element: Element | null): void => {
      const live = element?.isConnected ? elementPoint(element, selector, view) : null;
      const point = live ?? recordedPoint(selector, view);
      button.hidden = point === null;
      if (!point) return;
      button.style.left = `${point.x}px`;
      button.style.top = `${point.y}px`;
    };
    for (const remote of this.remotes.values()) {
      if (!visible && !modeOpen) remote.button.hidden = true;
      else place(remote.button, remote.selector, findElement(remote.selector));
    }
    for (const local of this.locals.values()) {
      if (!local.element?.isConnected) local.element = findElement(local.selector);
      place(local.button, local.selector, local.element);
    }
    this.onLaidOut();
  }

  private trackStatuses(pins: readonly Pin[]): string[] {
    const ids = new Set(pins.map((pin) => pin.id));
    for (const id of this.known.keys()) if (!ids.has(id)) this.known.delete(id);
    const finished: string[] = [];
    for (const pin of pins) {
      const before = this.known.get(pin.id);
      this.known.set(pin.id, pin.status);
      const wasActive = before === "pending" || before === "started";
      if (wasActive && pin.status === "done" && !this.read.has(pin.id)) finished.push(pin.id);
    }
    return finished;
  }

  private upsert(pin: Pin, item: PinItem, index: number, total: number, open: OpenRemote): void {
    const existing = this.remotes.get(item.key);
    if (existing) {
      Object.assign(existing, { pin, selector: item.selector, note: item.note, index: index + 1, total });
      return;
    }
    const remote: RemotePin = {
      key: item.key,
      pin,
      selector: item.selector,
      note: item.note,
      index: index + 1,
      total,
      button: createPinButton(() => open(remote)),
    };
    this.stage.scene.append(remote.button);
    this.remotes.set(item.key, remote);
  }
}
