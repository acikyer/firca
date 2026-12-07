import { t } from "../i18n";
import { MIN_AREA, type AreaRect } from "./area";
import { el, setPixels } from "./dom";
import type { Hud } from "./hud";
import { describeElement } from "./path";
import type { Stage } from "./stage";

const DRAG_THRESHOLD = 6;
const CLICK_SWALLOW_MS = 250;
const TIP_GAP = 28;
const AREA_TOAST_MS = 1800;

interface Drag {
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  active: boolean;
}

export interface PickerHooks {
  pick(element: Element, x: number, y: number, shiftKey: boolean): void;
  area(rect: AreaRect): void;
  stateChanged(): void;
  notify(text: string, durationMs: number): void;
  boxOpen(): boolean;
  closeBox(): void;
  cancelReference(): void;
  shiftReleased(): void;
  exit(): void;
}

export class Picker {
  private readonly highlight = el("div", "frc-highlight");
  private readonly tip = el("div", "frc-tooltip");
  private readonly box = el("div", "frc-area-box");
  private open = false;
  private area = false;
  private reference = false;
  private drag: Drag | null = null;
  private swallowUntil = 0;

  constructor(
    private readonly stage: Stage,
    private readonly hud: Hud,
    private readonly hooks: PickerHooks,
  ) {
    for (const node of [this.highlight, this.tip, this.box]) {
      node.hidden = true;
      stage.scene.append(node);
    }
    document.addEventListener("pointerdown", this.onDown, true);
    document.addEventListener("mousedown", this.onMouse, true);
    document.addEventListener("pointermove", this.onMove, true);
    document.addEventListener("pointerup", this.onUp, true);
    document.addEventListener("mouseup", this.onMouse, true);
    document.addEventListener("click", this.onClick, true);
    document.addEventListener("keydown", this.onKey, true);
    document.addEventListener("keyup", this.onKeyUp, true);
  }

  isOpen(): boolean {
    return this.open;
  }

  isArea(): boolean {
    return this.area;
  }

  isReference(): boolean {
    return this.reference;
  }

  setReference(on: boolean): void {
    this.reference = on;
    this.highlight.classList.toggle("is-reference", on);
    if (on) {
      this.area = false;
      this.hud.setPath(t("hud.reference_hint"));
    } else if (this.open) {
      this.hud.setPath(t("hud.hover_empty"));
    }
    this.hideHover();
    this.syncCursor();
    this.hooks.stateChanged();
  }

  toggleArea(): void {
    this.setArea(!this.area);
    if (this.area) this.hooks.notify(t("hud.area_hint"), AREA_TOAST_MS);
  }

  setOpen(next: boolean): void {
    this.open = next;
    if (next) {
      this.hud.setPath(t("hud.hover_empty"));
      return;
    }
    this.area = false;
    this.reference = false;
    this.highlight.classList.remove("is-reference");
    this.drag = null;
    this.box.hidden = true;
    this.hideHover();
    this.syncCursor();
  }

  destroy(): void {
    document.removeEventListener("pointerdown", this.onDown, true);
    document.removeEventListener("mousedown", this.onMouse, true);
    document.removeEventListener("pointermove", this.onMove, true);
    document.removeEventListener("pointerup", this.onUp, true);
    document.removeEventListener("mouseup", this.onMouse, true);
    document.removeEventListener("click", this.onClick, true);
    document.removeEventListener("keydown", this.onKey, true);
    document.removeEventListener("keyup", this.onKeyUp, true);
  }

  private setArea(on: boolean): void {
    this.area = on;
    if (on) {
      this.hideHover();
      this.hud.setPath(t("hud.area_hint"));
    } else this.hud.setPath(t("hud.hover_empty"));
    this.syncCursor();
    this.hooks.stateChanged();
  }

  private syncCursor(): void {
    document.documentElement.style.cursor = this.open && this.area ? "crosshair" : "";
  }

  private hideHover(): void {
    this.highlight.hidden = true;
    this.tip.hidden = true;
  }

  private showHover(target: Element): void {
    const rect = target.getBoundingClientRect();
    const view = this.stage.view();
    this.highlight.hidden = false;
    setPixels(this.highlight, { left: rect.left - view.offsetX, top: rect.top - view.offsetY, width: rect.width, height: rect.height });
    this.tip.hidden = false;
    this.tip.textContent = t(this.reference ? "picker.reference_hint" : "picker.hover_hint");
    setPixels(this.tip, { left: rect.left - view.offsetX, top: Math.max(8, rect.top - view.offsetY - TIP_GAP) });
    this.hud.setPath(describeElement(target));
  }

  private pointTarget(event: MouseEvent): Element | null {
    const target = document.elementFromPoint(event.clientX, event.clientY);
    return !target || target === this.stage.host || target === document.documentElement ? null : target;
  }

  private readonly onMouse = (event: MouseEvent): void => {
    if (!this.open || event.button !== 0 || this.stage.owns(event)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
  };

  private readonly onDown = (event: PointerEvent): void => {
    if (!this.open || event.button !== 0 || this.stage.owns(event)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    if (!this.area && !event.shiftKey) return;
    this.drag = { x0: event.clientX, y0: event.clientY, x1: event.clientX, y1: event.clientY, active: false };
  };

  private dragMove(event: PointerEvent, drag: Drag): void {
    drag.x1 = event.clientX;
    drag.y1 = event.clientY;
    const width = Math.abs(drag.x1 - drag.x0);
    const height = Math.abs(drag.y1 - drag.y0);
    if (width <= DRAG_THRESHOLD && height <= DRAG_THRESHOLD) return;
    drag.active = true;
    const view = this.stage.view();
    this.hideHover();
    this.box.hidden = false;
    setPixels(this.box, {
      left: Math.min(drag.x0, drag.x1) - view.offsetX,
      top: Math.min(drag.y0, drag.y1) - view.offsetY,
      width,
      height,
    });
    this.hud.setPath(`${Math.round(width)}×${Math.round(height)} px`);
  }

  private readonly onMove = (event: PointerEvent): void => {
    if (this.drag && this.open) return this.dragMove(event, this.drag);
    if (!this.open || this.stage.owns(event)) return this.hideHover();
    if (this.area) {
      this.hideHover();
      this.hud.setPath(t("hud.area_hint"));
      return;
    }
    const target = this.pointTarget(event);
    if (!target) {
      this.hideHover();
      this.hud.setPath(t("hud.hover_empty"));
      return;
    }
    this.showHover(target);
  };

  private readonly onUp = (event: PointerEvent): void => {
    const finished = this.drag;
    if (!finished) return;
    this.drag = null;
    this.box.hidden = true;
    if (!finished.active) return;
    event.preventDefault();
    event.stopPropagation();
    this.swallowUntil = Date.now() + CLICK_SWALLOW_MS;
    const rect: AreaRect = {
      left: Math.min(finished.x0, finished.x1),
      top: Math.min(finished.y0, finished.y1),
      width: Math.abs(finished.x1 - finished.x0),
      height: Math.abs(finished.y1 - finished.y0),
    };
    this.setArea(false);
    if (rect.width >= MIN_AREA && rect.height >= MIN_AREA) this.hooks.area(rect);
  };

  private readonly onClick = (event: MouseEvent): void => {
    if (Date.now() < this.swallowUntil) {
      event.preventDefault();
      event.stopImmediatePropagation();
      return;
    }
    if (!this.open || event.button !== 0 || this.stage.owns(event)) return;
    if (this.area) {
      event.preventDefault();
      event.stopImmediatePropagation();
      return;
    }
    const target = this.pointTarget(event);
    if (!target) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    this.hideHover();
    this.hooks.pick(target, event.clientX, event.clientY, event.shiftKey);
  };

  private readonly onKey = (event: KeyboardEvent): void => {
    if (event.key !== "Escape" || event.isComposing) return;
    if (!this.reference && !this.hooks.boxOpen() && !this.open) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    if (this.reference) this.hooks.cancelReference();
    else if (this.hooks.boxOpen()) this.hooks.closeBox();
    else this.hooks.exit();
  };

  private readonly onKeyUp = (event: KeyboardEvent): void => {
    if (event.key === "Shift" && this.open) this.hooks.shiftReleased();
  };
}
