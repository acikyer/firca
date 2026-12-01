import type { PageStateStore } from "../pageState";
import { buildSelector } from "../selector";
import { t } from "../i18n";
import { areaKey, buildAreaSelector, type AreaRect } from "./area";
import { BoxHost } from "./boxHost";
import { createHud, type Hud } from "./hud";
import { openLocal, openRemote } from "./openBox";
import { Picker } from "./picker";
import { PinLayer } from "./pins";
import { MAX_NOTE, primaryNote, sendBatch } from "./sendActions";
import { createStage, type Stage } from "./stage";
import { createToast } from "./toast";
import type { Selector } from "../contract";
import type { LocalPin, RemotePin, Services, UiContext } from "./types";

export type { Services } from "./types";

export interface Ui {
  destroy(): void;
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

  constructor(
    private readonly store: PageStateStore,
    services: Services,
  ) {
    this.stage = createStage();
    const toast = createToast(this.stage);
    this.boxes = new BoxHost(this.stage.scene);
    this.layer = new PinLayer(
      this.stage,
      () => this.boxes.reposition(),
      (button) => {
        if (this.boxes.anchor() === button) this.boxes.close(false);
      },
    );
    this.ctx = this.buildContext(toast, services);
    this.hud = createHud(this.stage.scene, {
      toggleArea: () => this.picker.toggleArea(),
      clear: () => this.clearLocals(),
      exit: () => store.setPicker(false),
      sendAll: () => void this.sendAll(),
    });
    this.picker = new Picker(this.stage, this.hud, {
      pick: (element, x, y) => {
        const selector = buildSelector(element, x, y);
        this.addLocal(selector.css ?? selector.xpath, element, selector);
      },
      area: (rect) => this.addArea(rect),
      stateChanged: () => this.renderHud(),
      notify: (text, durationMs) => this.ctx.toast.show(text, durationMs),
      boxOpen: () => this.boxes.isOpen(),
      closeBox: () => this.boxes.close(true),
      exit: () => store.setPicker(false),
    });
    this.pickerWas = store.get().pickerOpen;
    this.pinsWere = store.get().pins;
    this.unsubscribe = store.subscribe(() => this.onState());
    this.bindViewport();
    this.layer.syncRemote(store.get().pins, (remote) => this.openRemote(remote));
    this.schedule();
  }

  destroy(): void {
    this.unsubscribe();
    clearTimeout(this.doneTimer);
    this.picker.destroy();
    window.removeEventListener("scroll", this.redraw, true);
    window.removeEventListener("resize", this.redraw);
    window.visualViewport?.removeEventListener("resize", this.redraw);
    window.visualViewport?.removeEventListener("scroll", this.redraw);
    this.stage.destroy();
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
        if (this.boxes.anchor() === pin.button) this.boxes.close(false);
        this.layer.removeLocal(pin);
        this.renderHud();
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

  private bindViewport(): void {
    window.addEventListener("scroll", this.redraw, true);
    window.addEventListener("resize", this.redraw);
    window.visualViewport?.addEventListener("resize", this.redraw);
    window.visualViewport?.addEventListener("scroll", this.redraw);
  }

  private renderHud(): void {
    this.hud.update({
      open: this.picker.isOpen(),
      area: this.picker.isArea(),
      count: this.layer.locals.size,
      sending: this.sending,
    });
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
    this.picker.setOpen(open);
    if (!open) this.boxes.close(true);
    this.renderHud();
    this.schedule();
    this.stage.announce(open ? t("picker.on_notice") : t("picker.off_notice"));
  }

  private openLocal(pin: LocalPin): void {
    openLocal(this.ctx, pin);
  }

  private openRemote(remote: RemotePin): void {
    openRemote(this.ctx, remote);
  }

  private addLocal(key: string, element: Element | null, selector: Selector): void {
    const existing = this.layer.locals.get(key);
    if (existing) return this.openLocal(existing);
    const pin = this.layer.addLocal(key, element, selector, (opened) => this.openLocal(opened));
    this.renderHud();
    this.openLocal(pin);
    this.schedule();
  }

  private addArea(rect: AreaRect): void {
    const selector = buildAreaSelector(rect, this.stage.host);
    this.addLocal(areaKey(selector), null, selector);
  }

  private clearLocals(): void {
    this.boxes.close(false);
    for (const pin of this.ctx.localPins()) this.layer.removeLocal(pin);
    this.renderHud();
  }

  private async sendAll(): Promise<void> {
    if (this.sending || this.layer.locals.size === 0) return;
    const pins = this.ctx.localPins();
    const chosen = primaryNote(pins);
    if (!chosen) {
      this.ctx.toast.show(t("error.empty_note"));
      const first = pins[0];
      if (first && !this.boxes.isOpen()) this.openLocal(first);
      return;
    }
    if (pins.some((pin) => pin.note.length > MAX_NOTE)) {
      this.ctx.toast.show(t("error.note_too_long"));
      return;
    }
    this.sending = true;
    this.renderHud();
    const problem = await sendBatch(this.ctx, pins, chosen.note);
    this.sending = false;
    if (problem === null) this.boxes.close(false);
    else this.ctx.toast.show(problem, 3200);
    this.renderHud();
  }
}

export function mountUi(store: PageStateStore, services: Services): Ui {
  return new UiController(store, services);
}
