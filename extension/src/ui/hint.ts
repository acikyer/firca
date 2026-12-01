import { el } from "./dom";

const KEYS = /(Enter|Shift|Esc)/g;

export function fillHint(target: HTMLElement, text: string): void {
  target.replaceChildren();
  for (const part of text.split(KEYS)) {
    if (part === "Enter" || part === "Shift" || part === "Esc") target.append(el("kbd", "", part));
    else if (part) target.append(document.createTextNode(part));
  }
}
