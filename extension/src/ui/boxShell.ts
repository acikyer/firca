import type { Selector } from "../contract";
import { t } from "../i18n";
import { button, el, iconButton } from "./dom";
import { ICONS } from "./icons";

const TRAPPED = "button:not(:disabled), select:not(:disabled), textarea, a[href]";

function pathButton(selector: Selector, announce: (text: string) => void): HTMLButtonElement {
  const full = selector.path.join(" › ");
  const node = button("frc-path-btn");
  node.title = full;
  node.setAttribute("aria-label", t("note.path_aria", { path: full }));
  const row = el("span", "frc-path");
  selector.path.forEach((part, index) => {
    if (index > 0) row.append(el("i", "", "›"));
    row.append(el("span", "", part));
  });
  node.append(row);
  node.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(full);
    } catch (error) {
      console.error("firca: could not copy the selector path", error);
      return;
    }
    announce(t("note.path_copied"));
  });
  return node;
}

function trapTab(event: KeyboardEvent, root: HTMLElement, focused: () => Element | null): void {
  if (event.key !== "Tab") return;
  const items = [...root.querySelectorAll<HTMLElement>(TRAPPED)];
  const first = items[0];
  const last = items[items.length - 1];
  if (!first || !last) return;
  const active = focused();
  if (event.shiftKey && active === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && active === last) {
    event.preventDefault();
    first.focus();
  }
}

export interface Shell {
  root: HTMLElement;
  top: HTMLElement;
  closeButton: HTMLButtonElement;
}

export function createShell(selector: Selector, announce: (text: string) => void, focused: () => Element | null): Shell {
  const root = el("div", "frc-box is-open");
  root.setAttribute("role", "dialog");
  root.setAttribute("aria-modal", "false");
  root.setAttribute("aria-label", t("note.aria_title"));
  const top = el("div", "frc-box-top");
  const grip = el("span", "frc-drag-handle");
  grip.setAttribute("aria-hidden", "true");
  grip.innerHTML = ICONS.grip;
  const closeButton = iconButton(ICONS.close, t("button.close_aria"), true);
  top.append(grip, pathButton(selector, announce), closeButton);
  root.append(top);
  root.addEventListener("keydown", (event) => trapTab(event, root, focused));
  return { root, top, closeButton };
}
