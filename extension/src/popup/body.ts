import { el } from "../ui/dom";
import type { PopupData } from "./model";
import { agentCard, counters, hostCard, notices, type PopupActions, togglesCard } from "./sections";

export function popupBody(data: PopupData, actions: PopupActions): HTMLElement {
  const body = el("div", "frc-popup-body");
  body.append(...hostCard(data), togglesCard(data, actions), agentCard(data, actions), ...notices(data), counters(data.counts));
  return body;
}
