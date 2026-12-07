import type { Stage } from "./stage";

const BUBBLED_EVENTS = [
  "pointerdown",
  "mousedown",
  "pointerup",
  "mouseup",
  "click",
  "dblclick",
  "contextmenu",
  "touchstart",
  "keydown",
  "keyup",
  "keypress",
] as const;

// Stops page modals and dropdowns from closing when the user interacts with or focuses Firca UI.
export function installPageShield(stage: Stage, isBoxOpen: () => boolean): () => void {
  const stopBubble = (event: Event): void => {
    event.stopImmediatePropagation();
  };
  for (const name of BUBBLED_EVENTS) {
    stage.host.addEventListener(name, stopBubble);
  }
  const stopFocus = (event: FocusEvent): void => {
    if (!isBoxOpen()) return;
    if (event.target === stage.host || event.relatedTarget === stage.host || stage.owns(event)) {
      event.stopImmediatePropagation();
    }
  };
  window.addEventListener("focusin", stopFocus, true);
  window.addEventListener("focusout", stopFocus, true);
  return () => {
    for (const name of BUBBLED_EVENTS) {
      stage.host.removeEventListener(name, stopBubble);
    }
    window.removeEventListener("focusin", stopFocus, true);
    window.removeEventListener("focusout", stopFocus, true);
  };
}
