import { button, el } from "./dom";
import type { Stage } from "./stage";

export interface ToastAction {
  label: string;
  run(): void;
}

export interface Toast {
  show(text: string, durationMs?: number, action?: ToastAction): void;
}

const DEFAULT_MS = 2500;
const ACTION_MS = 6000;

export function createToast(stage: Stage): Toast {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let current: HTMLElement | null = null;
  return {
    show(text, durationMs, action) {
      clearTimeout(timer);
      current?.remove();
      stage.announce(text);
      const node = el("div", "frc-toast is-entering");
      node.append(el("span", "", text));
      if (action) {
        const run = button("frc-btn small secondary", action.label);
        run.addEventListener("click", () => {
          node.remove();
          action.run();
        });
        node.append(run);
      }
      stage.scene.append(node);
      current = node;
      timer = setTimeout(() => node.remove(), durationMs ?? (action ? ACTION_MS : DEFAULT_MS));
    },
  };
}
