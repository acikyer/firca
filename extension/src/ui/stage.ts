import css from "./css";
import { el } from "./dom";

export interface ViewBox {
  width: number;
  height: number;
  offsetX: number;
  offsetY: number;
}

export interface Stage {
  host: HTMLElement;
  scene: HTMLElement;
  view(): ViewBox;
  syncHost(): void;
  owns(event: Event): boolean;
  focused(): Element | null;
  announce(text: string): void;
  destroy(): void;
}

export function currentView(): ViewBox {
  const visual = window.visualViewport;
  return {
    width: visual?.width ?? window.innerWidth,
    height: visual?.height ?? window.innerHeight,
    offsetX: visual?.offsetLeft ?? 0,
    offsetY: visual?.offsetTop ?? 0,
  };
}

export function bindViewportEvents(cb: () => void): () => void {
  window.addEventListener("scroll", cb, true);
  window.addEventListener("resize", cb);
  window.visualViewport?.addEventListener("resize", cb);
  window.visualViewport?.addEventListener("scroll", cb);
  return () => {
    window.removeEventListener("scroll", cb, true);
    window.removeEventListener("resize", cb);
    window.visualViewport?.removeEventListener("resize", cb);
    window.visualViewport?.removeEventListener("scroll", cb);
  };
}

// A closed shadow root keeps page styles out and page scripts from reaching the UI.
export function createStage(): Stage {
  const host = document.createElement("firca-root");
  host.style.cssText = "all:initial;position:fixed;pointer-events:none;z-index:2147483647;";
  const shadow = host.attachShadow({ mode: "closed" });
  const style = el("style");
  style.textContent = css;
  const scene = el("div", "frc-root frc-scene");
  const live = el("div", "frc-sr");
  live.setAttribute("aria-live", "polite");
  scene.append(live);
  shadow.append(style, scene);
  document.documentElement.append(host);

  const syncHost = (): void => {
    const view = currentView();
    host.style.left = `${view.offsetX}px`;
    host.style.top = `${view.offsetY}px`;
    host.style.width = `${view.width}px`;
    host.style.height = `${view.height}px`;
  };
  syncHost();
  return {
    host,
    scene,
    view: currentView,
    syncHost,
    owns: (event) => event.target === host || event.composedPath().includes(host),
    focused: () => shadow.activeElement,
    announce: (text) => {
      live.textContent = text;
    },
    destroy: () => host.remove(),
  };
}
