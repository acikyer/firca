import { pageUrl } from "../address";
import type { CrossRefResult, Selector, Viewport } from "../contract";
import { t } from "../i18n";
import { withHiddenUi } from "./sendFlow";
import type { LocalPin, UiContext } from "./types";

export interface CrossTabController {
  isPickingTarget(): boolean;
  startWait(pin: LocalPin, onAdded: () => void): void;
  cancelWait(): void;
  startTarget(wasPickerOpen: boolean): void;
  stopTarget(): boolean | null;
  submitTarget(selector: Selector): Promise<void>;
  receive(result: CrossRefResult, attach: (pin: LocalPin, result: CrossRefResult) => boolean): void;
}

function currentViewport(): Viewport {
  return {
    width: window.innerWidth,
    height: window.innerHeight,
    device_pixel_ratio: window.devicePixelRatio || 1,
    scroll_x: window.scrollX,
    scroll_y: window.scrollY,
  };
}

export function createCrossTabController(ctx: UiContext): CrossTabController {
  let waiting: { pin: LocalPin; onAdded: () => void } | null = null;
  let targetRestoreOpen: boolean | null = null;

  return {
    isPickingTarget: () => targetRestoreOpen !== null,

    startWait(pin, onAdded) {
      waiting = { pin, onAdded };
      void ctx.services.send({ type: "cross_ref_request" });
      ctx.toast.show(t("toast.reference_tab_wait"), 3500);
    },

    cancelWait() {
      if (!waiting) return;
      waiting = null;
      void ctx.services.send({ type: "cross_ref_cancel" });
    },

    startTarget(wasPickerOpen) {
      targetRestoreOpen = wasPickerOpen;
      ctx.toast.show(t("hud.reference_hint"), 3000);
    },

    stopTarget() {
      const restore = targetRestoreOpen;
      targetRestoreOpen = null;
      return restore;
    },

    async submitTarget(selector) {
      const url = pageUrl(location.href) ?? location.origin;
      await withHiddenUi(ctx.hideUi, () =>
        ctx.services.send({ type: "cross_ref_complete", selector, viewport: currentViewport(), url }),
      );
    },

    receive(result, attach) {
      const current = waiting;
      waiting = null;
      if (!current) return;
      const added = attach(current.pin, result);
      current.onAdded();
      if (added) ctx.toast.show(t("toast.reference_tab_added"), 2200);
    },
  };
}
