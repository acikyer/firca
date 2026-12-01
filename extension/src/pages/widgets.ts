import { button, el } from "../ui/dom";

export function createSwitch(label: string, checked: boolean, onToggle: (next: boolean) => Promise<void>, disabled = false): HTMLButtonElement {
  const node = button("frc-switch");
  node.setAttribute("role", "switch");
  node.setAttribute("aria-checked", String(checked));
  node.setAttribute("aria-label", label);
  node.disabled = disabled;
  node.addEventListener("click", () => void onToggle(node.getAttribute("aria-checked") !== "true"));
  return node;
}

export function shortcutKeys(shortcut: string): string[] {
  return shortcut
    .split("+")
    .map((part) => part.trim())
    .filter(Boolean)
    .map((part) => (part.toLowerCase().includes("üst") ? "Shift" : part));
}

export function shortcutBar(shortcut: string): HTMLElement {
  const bar = el("div", "frc-shortcut-bar");
  for (const key of shortcutKeys(shortcut)) bar.append(el("kbd", "frc-kbd", key));
  return bar;
}

export function pageRoot(): HTMLElement {
  const root = document.querySelector("#root");
  if (!(root instanceof HTMLElement)) throw new Error("the page has no #root element");
  return root;
}
