import type { Activity, ItemRole, Status } from "../contract";
import { uniqueSvgIds } from "../agentIcons";
import { el } from "./dom";

export type PinState = "pending" | "queued" | "blocked" | "working" | "done" | "failed";

export interface PinLook {
  number: number;
  badge?: string;
  role?: ItemRole;
  iconSvg: string;
  label: string;
  title: string;
  state: PinState;
  cli: boolean;
  unread: boolean;
}

const ENTER_MS = 260;
const renderedIcons = new WeakMap<HTMLElement, string>();
let svgCounter = 0;

export function pinState(status: Status, activity?: Activity): PinState {
  if (status === "started") return activity === "blocked" || activity === "queued" ? activity : "working";
  if (status === "done") return "done";
  return status === "undelivered" ? "failed" : "pending";
}

export function createPinButton(onClick: () => void): HTMLButtonElement {
  const pin = el("button", "frc-pin is-entering");
  pin.type = "button";
  pin.setAttribute("aria-haspopup", "dialog");
  pin.setAttribute("aria-expanded", "false");
  const disc = el("span", "disc");
  const icon = el("span", "frc-agent-icon");
  icon.setAttribute("aria-hidden", "true");
  disc.append(icon);
  const number = el("span", "frc-pin-number");
  number.setAttribute("aria-hidden", "true");
  pin.append(disc, number);
  pin.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    onClick();
  });
  setTimeout(() => pin.classList.remove("is-entering"), ENTER_MS);
  return pin;
}

function setIcon(pin: HTMLButtonElement, svg: string): void {
  const holder = pin.querySelector<HTMLElement>(".frc-agent-icon");
  if (!holder || renderedIcons.get(holder) === svg) return;
  renderedIcons.set(holder, svg);
  svgCounter += 1;
  holder.innerHTML = uniqueSvgIds(svg, `-${svgCounter}`);
}

function setUnread(pin: HTMLButtonElement, unread: boolean): void {
  const dot = pin.querySelector(".frc-unread");
  if (unread && !dot) {
    const mark = el("span", "frc-unread");
    mark.setAttribute("aria-hidden", "true");
    pin.append(mark);
  } else if (!unread && dot) {
    dot.remove();
  }
}

export function applyLook(pin: HTMLButtonElement, look: PinLook): void {
  pin.dataset.state = look.state;
  if (look.role) pin.dataset.role = look.role;
  else delete pin.dataset.role;
  if (look.cli) pin.dataset.cli = "1";
  else delete pin.dataset.cli;
  const number = pin.querySelector(".frc-pin-number");
  if (number) number.textContent = look.badge ?? String(look.number);
  setIcon(pin, look.iconSvg);
  setUnread(pin, look.unread);
  pin.setAttribute("aria-label", look.label);
  pin.title = look.title;
}

export function pinPoint(pin: HTMLElement): { x: number; y: number } {
  return { x: Number.parseFloat(pin.style.left) || 0, y: Number.parseFloat(pin.style.top) || 0 };
}
