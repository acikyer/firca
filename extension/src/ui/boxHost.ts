import { clampBoxPosition, type DragBounds, enableBoxDrag } from "./boxDrag";
import { el, setPixels } from "./dom";
import { pinPoint } from "./pinView";
import { type Edge, placeBox } from "./position";
import { currentView } from "./stage";

export interface TargetRect {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface OpenSpec {
  shell: HTMLElement;
  handle?: HTMLElement;
  anchor: HTMLButtonElement;
  target(): TargetRect | null;
  offscreen?(): boolean;
  // Returns the pin to give focus back to, or undefined when that pin is gone.
  onClose(save: boolean, deleteIfEmpty: boolean): HTMLButtonElement | undefined;
  focus(): void;
}

const CLOSE_MS = 150;
const SHIFT: Record<Edge, [string, string, string]> = {
  right: ["-4px", "0px", "left center"],
  left: ["4px", "0px", "right center"],
  below: ["0px", "-4px", "center top"],
  above: ["0px", "4px", "center bottom"],
};

export class BoxHost {
  private readonly target = el("div", "frc-target");
  private spec: OpenSpec | null = null;
  private manualPos: DragBounds | null = null;
  private stopDrag: (() => void) | null = null;
  private resizeObserver: ResizeObserver | null = null;

  constructor(private readonly scene: HTMLElement) {
    this.target.hidden = true;
    scene.append(this.target);
  }

  isOpen(): boolean {
    return this.spec !== null;
  }

  anchor(): HTMLButtonElement | null {
    return this.spec?.anchor ?? null;
  }

  hide(hidden: boolean): void {
    if (this.spec) this.spec.shell.style.visibility = hidden ? "hidden" : "";
  }

  open(next: OpenSpec): void {
    this.close(true);
    this.spec = next;
    this.manualPos = null;
    this.scene.append(next.shell);
    next.anchor.classList.add("is-selected");
    next.anchor.setAttribute("aria-expanded", "true");
    this.attachControls(next);
    this.drawTarget();
    requestAnimationFrame(() => {
      this.place();
      next.focus();
    });
  }

  close(save = true, deleteIfEmpty = true): void {
    const closing = this.spec;
    if (!closing) return;
    this.spec = null;
    this.manualPos = null;
    this.detachControls();
    const focusTarget = closing.onClose(save, deleteIfEmpty);
    closing.anchor.classList.remove("is-selected");
    closing.anchor.setAttribute("aria-expanded", "false");
    this.target.hidden = true;
    closing.shell.classList.add("is-closing");
    setTimeout(() => closing.shell.remove(), CLOSE_MS);
    focusTarget?.focus();
  }

  reposition(): void {
    if (!this.spec) return;
    if (!this.manualPos && this.spec.offscreen?.()) {
      this.close(true);
      return;
    }
    this.place();
    this.drawTarget();
  }

  private attachControls(spec: OpenSpec): void {
    const handle = spec.handle ?? spec.shell.querySelector<HTMLElement>(".frc-box-top");
    if (handle) {
      this.stopDrag = enableBoxDrag(spec.shell, handle, (pos) => {
        this.manualPos = pos;
        setPixels(spec.shell, { left: pos.x, top: pos.y });
      });
    }
    if (typeof ResizeObserver !== "undefined") {
      this.resizeObserver = new ResizeObserver(() => this.place());
      this.resizeObserver.observe(spec.shell);
    }
  }

  private detachControls(): void {
    this.stopDrag?.();
    this.stopDrag = null;
    this.resizeObserver?.disconnect();
    this.resizeObserver = null;
  }

  private place(): void {
    const spec = this.spec;
    if (!spec) return;
    if (this.manualPos) {
      const clamped = clampBoxPosition(this.manualPos.x, this.manualPos.y, spec.shell.offsetWidth, spec.shell.offsetHeight);
      this.manualPos = clamped;
      setPixels(spec.shell, { left: clamped.x, top: clamped.y });
      return;
    }
    const view = currentView();
    const pin = pinPoint(spec.anchor);
    const placed = placeBox({
      pinX: pin.x,
      pinY: pin.y,
      boxWidth: spec.shell.offsetWidth,
      boxHeight: spec.shell.offsetHeight,
      viewWidth: view.width,
      viewHeight: view.height,
    });
    setPixels(spec.shell, { left: placed.x, top: placed.y });
    const [shiftX, shiftY, origin] = SHIFT[placed.edge];
    spec.shell.style.setProperty("--frc-shift-x", shiftX);
    spec.shell.style.setProperty("--frc-shift-y", shiftY);
    spec.shell.style.transformOrigin = origin;
  }

  private drawTarget(): void {
    const rect = this.spec?.target() ?? null;
    this.target.hidden = rect === null;
    if (rect) setPixels(this.target, rect);
  }
}
