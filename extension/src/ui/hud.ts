import { t } from "../i18n";
import { button, el, iconNode } from "./dom";
import { ICONS } from "./icons";
import { fillViewportSelect, RESET_VALUE } from "./viewportSelect";

export interface HudState {
  open: boolean;
  area: boolean;
  count: number;
  sending: boolean;
}

export interface HudHandlers {
  toggleArea(): void;
  resizeViewport?(presetId: string): void;
  resetViewport?(): void;
  clear(): void;
  exit(): void;
  sendAll(): void;
}

export interface Hud {
  root: HTMLElement;
  setPath(text: string): void;
  update(state: HudState): void;
  setHidden(hidden: boolean): void;
}

function exitContent(): Node[] {
  const label = t("hud.exit").replace(/\s*\(Esc\)/i, "").trim();
  return [document.createTextNode(label), el("kbd", "frc-kbd", "Esc")];
}

export function createHud(scene: HTMLElement, handlers: HudHandlers): Hud {
  const root = el("div", "frc-hud");
  root.hidden = true;
  const path = el("span", "frc-hud-path", t("hud.hover_empty"));
  const areaBtn = button("frc-btn secondary frc-hud-area-btn");
  const sizeSelect = el("select", "frc-hud-size");
  sizeSelect.setAttribute("aria-label", t("viewport.label"));
  fillViewportSelect(sizeSelect, true);
  sizeSelect.addEventListener("change", () => {
    const value = sizeSelect.value;
    sizeSelect.value = "";
    if (!value) return;
    if (value === RESET_VALUE) handlers.resetViewport?.();
    else handlers.resizeViewport?.(value);
  });
  const divider = el("span", "frc-hud-divider");
  const sendAll = button("frc-btn primary");
  const clear = button("frc-btn ghost");
  const exit = button("frc-btn secondary");
  root.append(el("span", "frc-hud-dot"), el("span", "frc-hud-title"), path, areaBtn, sizeSelect, divider, sendAll, clear, exit);
  areaBtn.addEventListener("click", handlers.toggleArea);
  sendAll.addEventListener("click", handlers.sendAll);
  clear.addEventListener("click", handlers.clear);
  exit.addEventListener("click", handlers.exit);
  scene.append(root);

  return {
    root,
    setPath: (text) => {
      path.textContent = text;
    },
    setHidden: (hidden) => {
      root.style.visibility = hidden ? "hidden" : "";
    },
    update(state) {
      root.hidden = !state.open;
      const title = root.querySelector(".frc-hud-title");
      if (title) title.textContent = t("hud.mode_label");
      areaBtn.title = t("hud.area_hint");
      areaBtn.replaceChildren(iconNode(ICONS.area), document.createTextNode(t("hud.select_area")));
      areaBtn.classList.toggle("is-active", state.area);
      areaBtn.setAttribute("aria-pressed", String(state.area));
      clear.textContent = t("hud.clear_queue");
      exit.replaceChildren(...exitContent());
      const queued = state.count > 0;
      divider.hidden = !queued;
      sendAll.hidden = !queued;
      clear.hidden = !queued;
      sendAll.disabled = state.sending || !queued;
      sendAll.textContent = state.sending ? t("button.sending") : t("hud.send_all", { n: state.count });
    },
  };
}
