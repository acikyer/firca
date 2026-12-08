import type { PageStateStore } from "../pageState";
import { buildSelector } from "../selector";
import { t } from "../i18n";
import { areaKey, buildAreaSelector, type AreaRect } from "./area";
import { BoxHost } from "./boxHost";
import { createCrossTabController, type CrossTabController } from "./crossTabRef";
import { createHud, type Hud } from "./hud";
import { openLocal, openRemote, type OpenLocalHandle } from "./openBox";
import { Picker } from "./picker";
import { PinLayer } from "./pins";
import { MAX_EXTRA_ITEMS, sendAllLocals } from "./sendActions";
import { installPageShield } from "./shield";
import { bindViewportEvents, createStage, type Stage } from "./stage";
import { createToast } from "./toast";
import type { CrossRefResult, ItemRole, Selector } from "../contract";
import type { LocalPin, RemotePin, Services, UiContext } from "./types";

export type { Services } from "./types";

export interface Ui {
  destroy(): void;
  startCrossRefTarget(): void;
  stopCrossRefTarget(): void;
  receiveCrossRef(result: CrossRefResult): void;
  cancelCrossRefWait(): void;
}

class UiController {
  private readonly stage: Stage;
  private readonly boxes: BoxHost;
  private readonly layer: PinLayer;
  private readonly hud: Hud;
  private readonly picker: Picker;
  private readonly ctx: UiContext;
  private sending = false;
  private frame = 0;
  private doneTimer: ReturnType<typeof setTimeout> | undefined;
  private pickerWas: boolean;
  private pinsWere: unknown;
  private readonly unsubscribe: () => void;
  private readonly removeShield: () => void;
  private readonly unbindViewport: () => void;
  private openLocalHandle: OpenLocalHandle | null = null;
  private shiftPin: LocalPin | null = null;
  private referenceTarget: { pin: LocalPin; onAdded: () => void } | null = null;
  private readonly crossTab: CrossTabController;

  constructor(
    private readonly store: PageStateStore,
    services: Services,
  ) {
    this.stage = createStage();
    const toast = createToast(this.stage);
    this.boxes = new BoxHost(this.stage.scene);
    this.removeShield = installPageShield(this.stage, () => this.boxes.isOpen());
    this.layer = new PinLayer(
      this.stage,
      () => this.boxes.reposition(),
      (button) => {
        if (this.boxes.anchor() === button) this.boxes.close(false);
      },
    );
    this.ctx = this.buildContext(toast, services);
    this.crossTab = createCrossTabController(this.ctx);
    this.hud = createHud(this.stage.scene, {
      toggleArea: () => this.picker.toggleArea(),
      resizeViewport: (presetId) => void services.send({ type: "resize_viewport", presetId, url: location.href, innerWidth: window.innerWidth, innerHeight: window.innerHeight }),
      resetViewport: () => void services.send({ type: "reset_viewport" }),
      clear: () => this.clearLocals(),
      exit: () => store.setPicker(false),
      sendAll: () => void this.sendAll(),
    });
    this.picker = new Picker(this.stage, this.hud, {
      pick: (element, x, y, shiftKey) => this.handlePick(element, x, y, shiftKey),
      area: (rect) => this.addArea(rect),
      stateChanged: () => this.renderHud(),
      notify: (text, durationMs) => this.ctx.toast.show(text, durationMs),
      boxOpen: () => this.boxes.isOpen(),
      closeBox: () => this.boxes.close(true),
      cancelReference: () => this.cancelReference(),
      shiftReleased: () => this.finishShiftPick(),
      exit: () => store.setPicker(false),
    });
    this.pickerWas = store.get().pickerOpen;
    this.pinsWere = store.get().pins;
    this.unsubscribe = store.subscribe(() => this.onState());
    this.unbindViewport = bindViewportEvents(this.redraw);
    this.layer.syncRemote(store.get().pins, (remote) => this.openRemote(remote));
    this.schedule();
  }

  destroy(): void {
    this.crossTab.cancelWait();
    this.unsubscribe();
    this.removeShield();
    this.unbindViewport();
    clearTimeout(this.doneTimer);
    this.picker.destroy();
    this.stage.destroy();
  }

  startCrossRefTarget(): void {
    const wasOpen = this.picker.isOpen();
    this.crossTab.startTarget(wasOpen);
    if (!wasOpen) this.picker.setOpen(true);
    this.picker.setReference(true);
    this.renderHud();
  }

  stopCrossRefTarget(): void {
    const restore = this.crossTab.stopTarget();
    if (restore === null) return;
    this.picker.setReference(false);
    if (!restore) this.picker.setOpen(false);
    this.renderHud();
  }

  receiveCrossRef(result: CrossRefResult): void {
    this.crossTab.receive(result, (pin, data) => {
      if (pin.related.length >= MAX_EXTRA_ITEMS) {
        this.ctx.toast.show(t("toast.extra_limit"), 2400);
        return false;
      }
      const key = `tab:${data.url}:${data.selector.css ?? data.selector.xpath}:${Date.now()}`;
      this.layer.addRelated(pin, key, "reference", null, data.selector, (opened) => this.openLocal(opened), {
        url: data.url,
        image: data.image,
      });
      return true;
    });
  }

  cancelCrossRefWait(): void {
    this.crossTab.cancelWait();
  }

  private buildContext(toast: ReturnType<typeof createToast>, services: Services): UiContext {
    return {
      stage: this.stage,
      boxes: this.boxes,
      toast,
      services,
      agents: { list: [] },
      prompts: new Map(),
      hideUi: (hidden) => {
        this.hud.setHidden(hidden);
        this.boxes.hide(hidden);
      },
      localPins: () => [...this.layer.locals.values()],
      removeLocal: (pin) => {
        if (this.shiftPin === pin) this.shiftPin = null;
        if (this.referenceTarget?.pin === pin) this.cancelReference();
        if (this.boxes.anchor() === pin.button) this.boxes.close(false);
        this.layer.removeLocal(pin);
        this.renderHud();
      },
      startReferencePick: (pin, onAdded) => this.startReferencePick(pin, onAdded),
      startCrossTabReferencePick: (pin, onAdded) => this.crossTab.startWait(pin, onAdded),
      removeRelated: (pin, key) => {
        this.layer.removeRelated(pin, key);
        this.schedule();
      },
      onQueued: () => {
        this.renderHud();
        toast.show(t("toast.queued", { n: this.layer.locals.size }));
      },
      removeRemote: (id) => this.layer.removeRemote(id),
      markRead: (id) => {
        this.layer.read.add(id);
        this.layer.renumber();
      },
    };
  }

  private readonly redraw = (): void => this.schedule();
  private renderHud(): void {
    this.hud.update({ open: this.picker.isOpen(), area: this.picker.isArea(), count: this.layer.locals.size, sending: this.sending });
  }
  private schedule(): void {
    cancelAnimationFrame(this.frame);
    this.frame = requestAnimationFrame(() => this.draw());
  }

  private draw(): void {
    this.stage.syncHost();
    const state = this.store.get();
    const anchor = this.boxes.anchor();
    this.layer.layout({ visible: state.pinsVisible, modeOpen: state.pickerOpen, showDone: state.showDone, keep: anchor });
    const remoteOpen = [...this.layer.remotes.values()].some((remote) => remote.button === anchor);
    if (!state.pinsVisible && !state.pickerOpen && remoteOpen) this.boxes.close(false);
    clearTimeout(this.doneTimer);
    const expiry = state.showDone ? null : this.layer.nextDoneExpiry();
    if (expiry !== null) this.doneTimer = setTimeout(() => this.schedule(), expiry);
  }

  private onState(): void {
    const state = this.store.get();
    if (state.pickerOpen !== this.pickerWas) {
      this.pickerWas = state.pickerOpen;
      this.applyPicker(state.pickerOpen);
      return;
    }
    if (state.pins !== this.pinsWere) {
      this.pinsWere = state.pins;
      const finished = this.layer.syncRemote(state.pins, (remote) => this.openRemote(remote));
      if (finished !== null) this.ctx.toast.show(t("toast.pin_done", { n: finished }));
    }
    this.schedule();
  }

  private applyPicker(open: boolean): void {
    if (!open) {
      this.cancelReference();
      this.shiftPin = null;
      this.boxes.close(true);
    }
    this.picker.setOpen(open);
    this.renderHud();
    this.schedule();
    this.stage.announce(open ? t("picker.on_notice") : t("picker.off_notice"));
  }

  private openLocal(pin: LocalPin): void {
    this.openLocalHandle = openLocal(this.ctx, pin, () => {
      if (this.openLocalHandle?.pin === pin) this.openLocalHandle = null;
    });
  }

  private openRemote(remote: RemotePin): void { openRemote(this.ctx, remote); }

  private startReferencePick(pin: LocalPin, onAdded: () => void): void {
    this.referenceTarget = { pin, onAdded };
    this.boxes.hide(true);
    this.picker.setReference(true);
  }

  private cancelReference(): void {
    if (this.crossTab.isPickingTarget()) {
      this.stopCrossRefTarget();
      void this.ctx.services.send({ type: "cross_ref_cancel" });
      return;
    }
    if (!this.referenceTarget) return;
    this.referenceTarget = null;
    this.picker.setReference(false);
    this.boxes.hide(false);
  }

  private completeCrossRefTarget(selector: Selector): void {
    this.stopCrossRefTarget();
    void this.crossTab.submitTarget(selector);
  }

  private attachRelated(pin: LocalPin, key: string, role: ItemRole, element: Element | null, selector: Selector): boolean {
    if (pin.key === key) return false;
    if (this.layer.removeRelated(pin, key)) {
      this.schedule();
      return false;
    }
    if (pin.related.length >= MAX_EXTRA_ITEMS) {
      this.ctx.toast.show(t("toast.extra_limit"), 2400);
      return false;
    }
    this.layer.addRelated(pin, key, role, element, selector, (opened) => this.openLocal(opened));
    this.schedule();
    return true;
  }

  private handlePick(element: Element, x: number, y: number, shiftKey: boolean): void {
    const selector = buildSelector(element, x, y);
    if (this.crossTab.isPickingTarget()) return this.completeCrossRefTarget(selector);
    const key = selector.css ?? selector.xpath;
    if (this.referenceTarget) return this.completeReference(key, element, selector);
    if (shiftKey) return this.handleShiftPick(key, element, selector);
    this.shiftPin = null;
    this.addLocal(key, element, selector);
  }

  private completeReference(key: string, element: Element | null, selector: Selector): void {
    const target = this.referenceTarget;
    if (!target) return;
    this.referenceTarget = null;
    this.picker.setReference(false);
    const added = this.attachRelated(target.pin, key, "reference", element, selector);
    this.boxes.hide(false);
    target.onAdded();
    if (added) this.ctx.toast.show(t("toast.reference_added"), 1800);
  }

  private handleShiftPick(key: string, element: Element, selector: Selector): void {
    if (this.openLocalHandle) {
      this.attachRelated(this.openLocalHandle.pin, key, "target", element, selector);
      this.openLocalHandle.refreshRelated();
      return;
    }
    if (!this.shiftPin) {
      this.shiftPin = this.layer.locals.get(key) ?? this.layer.addLocal(key, element, selector, (opened) => this.openLocal(opened));
      this.renderHud();
      this.schedule();
    } else this.attachRelated(this.shiftPin, key, "target", element, selector);
    this.ctx.toast.show(t("toast.multi_selected", { n: 1 + this.shiftPin.related.length }), 2200);
  }

  private finishShiftPick(): void {
    const pin = this.shiftPin;
    if (!pin) return;
    this.shiftPin = null;
    this.openLocal(pin);
  }

  private addLocal(key: string, element: Element | null, selector: Selector): void {
    const existing = this.layer.locals.get(key);
    if (existing) return this.openLocal(existing);
    this.openLocal(this.layer.addLocal(key, element, selector, (opened) => this.openLocal(opened)));
    this.renderHud();
    this.schedule();
  }

  private addArea(rect: AreaRect): void {
    const selector = buildAreaSelector(rect, this.stage.host);
    if (this.crossTab.isPickingTarget()) return this.completeCrossRefTarget(selector);
    if (this.referenceTarget) return this.completeReference(areaKey(selector), null, selector);
    this.addLocal(areaKey(selector), null, selector);
  }

  private clearLocals(): void {
    this.cancelReference();
    this.shiftPin = null;
    this.boxes.close(false);
    for (const pin of this.ctx.localPins()) this.layer.removeLocal(pin);
    this.renderHud();
  }

  private async sendAll(): Promise<void> {
    if (this.sending || this.layer.locals.size === 0) return;
    this.sending = true;
    this.renderHud();
    await sendAllLocals(this.ctx, (pin) => this.openLocal(pin));
    this.sending = false;
    this.renderHud();
  }
}

export function mountUi(store: PageStateStore, services: Services): Ui { return new UiController(store, services); }
