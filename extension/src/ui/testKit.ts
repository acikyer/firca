import { vi } from "vitest";
import type { ExtMessage, Pin, Selector } from "../contract";
import { setLanguage } from "../i18n";
import { createPageState } from "../pageState";
import { mountUi, type Services, type Ui } from "./index";

let current: Ui | null = null;

export function mount(svc: Services, pins: Pin[] = [], pinsVisible = true): ReturnType<typeof createPageState> {
  const store = createPageState(pinsVisible);
  store.setPins(pins);
  current = mountUi(store, svc);
  return store;
}

export function shadow(): ShadowRoot {
  return vi.mocked(Element.prototype.attachShadow).mock.results.at(-1)?.value as ShadowRoot;
}

export function setupDom(): { one: HTMLElement; two: HTMLElement } {
  vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "en" }, storage: { local: { get: async () => ({}) } }, runtime: { getURL: (p: string) => p } });
  setLanguage("tr");
  vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => (cb(0), 1));
  vi.stubGlobal("cancelAnimationFrame", () => undefined);
  vi.spyOn(Element.prototype, "attachShadow");
  document.body.innerHTML = '<button id="one">Kaydet</button><button id="two">İptal</button>';
  const one = document.getElementById("one") as HTMLElement;
  const two = document.getElementById("two") as HTMLElement;
  one.getBoundingClientRect = () => rect(10, 20, 100, 40);
  two.getBoundingClientRect = () => rect(140, 20, 100, 40);
  vi.spyOn(document, "elementFromPoint").mockImplementation((x) => (x < 130 ? one : two));
  return { one, two };
}

export function teardownDom(): void {
  current?.destroy();
  current = null;
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
}

export function destroyUi(): void {
  current?.destroy();
  current = null;
}

export function rect(x: number, y: number, w: number, h: number): DOMRect {
  return { x, y, left: x, top: y, right: x + w, bottom: y + h, width: w, height: h, toJSON: () => ({}) };
}

export function services(overrides: Partial<Services> = {}): Services & { sent: ExtMessage[] } {
  const sent: ExtMessage[] = [];
  const base: Services = {
    send: (async (message: ExtMessage) => {
      sent.push(message);
      if (message.type === "list_agents") return { ok: true, agents: [], focused: null };
      if (message.type === "send") return { ok: true, id: "r1", status: "started", agent: "t5", agent_app: "omp" };
      return { ok: true };
    }) as Services["send"],
    readTarget: async () => undefined,
    writeTarget: async () => undefined,
    readAttachErrors: async () => true,
    writeAttachErrors: async () => undefined,
    pageErrors: () => ["3 sn önce [error] boom"],
    copy: async () => true,
    refresh: () => undefined,
  };
  return Object.assign({ ...base, ...overrides }, { sent });
}

export function selector(id: string): Selector {
  return {
    css: `#${id}`, xpath: `//*[@id="${id}"]`, tag: "button", name: id, path: [id],
    position: { x: 10, y: 20, width: 100, height: 40, visible_x: 10, visible_y: 20, ratio_x: 0.5, ratio_y: 0.5, page_width: 1000, page_height: 800, viewport_width: 1000, viewport_height: 800, device_pixel_ratio: 1 },
  };
}

export function pin(id: string, status: Pin["status"], created: number, extra: Partial<Pin> = {}): Pin {
  return { id, status, agent: "t5", agent_app: "omp", answer: null, selector: selector("a"), note: "note " + id, created_at: created, ...extra };
}

export async function click(target: Element): Promise<void> {
  const x = target.id === "two" ? 160 : 30;
  target.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, composed: true, clientX: x, clientY: 30, button: 0 }));
  await Promise.resolve();
}

export async function flush(): Promise<void> {
  for (let i = 0; i < 6; i += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

