import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ExtMessage } from "../contract";
import { click, destroyUi, flush, mount, pin, rect, selector, services, setupDom, shadow, teardownDom } from "./testKit";

type SendMessage = Extract<ExtMessage, { type: "send" }>;

let root: ShadowRoot;
let one: HTMLElement;
let two: HTMLElement;

const sends = (svc: { sent: ExtMessage[] }): SendMessage[] => svc.sent.filter((m): m is SendMessage => m.type === "send");
const liveBox = (): Element | null => root.querySelector(".frc-box:not(.is-closing)");
const field = (): HTMLTextAreaElement => root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
const enter = (target: HTMLElement): void => {
  target.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
};

function type(text: string): void {
  field().value = text;
  field().dispatchEvent(new Event("input"));
}

function attach(...names: string[]): void {
  const input = liveBox()!.querySelector<HTMLInputElement>("input[type=file]")!;
  const files = names.map((name) => new File(["x"], name, { type: "image/png" }));
  Object.defineProperty(input, "files", { value: files, configurable: true });
  input.dispatchEvent(new Event("change"));
}

function queueNote(): void {
  [...liveBox()!.querySelectorAll<HTMLButtonElement>(".frc-box-bottom button")].find((b) => b.textContent === "Listeye ekle")!.click();
}

async function openNote(picker: ReturnType<typeof mount>, target: HTMLElement = one): Promise<void> {
  picker.setPicker(true);
  await click(target);
}

describe("send behaviour", () => {
  beforeEach(() => {
    ({ one, two } = setupDom());
  });
  afterEach(teardownDom);

  it("waits two animation frames before the request, so the UI is not in the screenshot", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    type("n");
    const queue: FrameRequestCallback[] = [];
    vi.stubGlobal("requestAnimationFrame", (cb: FrameRequestCallback) => queue.push(cb));
    enter(field());
    await flush();
    expect(sends(svc)).toHaveLength(0);
    queue.splice(0).forEach((cb) => cb(0));
    await flush();
    expect(sends(svc)).toHaveLength(0);
    queue.splice(0).forEach((cb) => cb(0));
    await flush();
    expect(sends(svc)).toHaveLength(1);
  });

  it("single send carries the attached files", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    type("n");
    attach("a.png", "b.png");
    enter(field());
    await flush();
    expect(sends(svc)[0]?.files.map((f) => f.name)).toEqual(["a.png", "b.png"]);
  });

  it("batch send merges files of all pins and keeps at most five", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    type("bir");
    attach("a1.png", "a2.png", "a3.png");
    queueNote();
    await click(two);
    type("iki");
    attach("b1.png", "b2.png", "b3.png");
    queueNote();
    root.querySelector<HTMLButtonElement>(".frc-hud .primary")!.click();
    await flush();
    expect(sends(svc)[0]?.files.map((f) => f.name)).toEqual(["a1.png", "a2.png", "a3.png", "b1.png", "b2.png"]);
  });

  it("batch send re-reads the element position of every draft", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    type("bir");
    queueNote();
    one.getBoundingClientRect = () => rect(10, 77, 100, 40);
    root.querySelector<HTMLButtonElement>(".frc-hud .primary")!.click();
    await flush();
    expect(sends(svc)[0]?.meta.selector.position.visible_y).toBe(77);
  });

  it("batch send refuses a note over 2000 characters and sends nothing", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    type("x".repeat(2001));
    queueNote();
    root.querySelector<HTMLButtonElement>(".frc-hud .primary")!.click();
    await flush();
    expect(sends(svc)).toHaveLength(0);
    expect(root.querySelector(".frc-toast")?.textContent).toBe("Not çok uzun (en fazla 2000 karakter).");
  });

  it("the errors chip decides whether page errors travel with a single send", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    await openNote(store);
    await flush();
    type("n");
    enter(field());
    await flush();
    expect(sends(svc)[0]?.meta.errors).toEqual(["3 sn önce [error] boom"]);

    destroyUi();
    const second = services();
    const store2 = mount(second);
    root = shadow();
    await openNote(store2);
    await flush();
    root.querySelector<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-errors-chip")!.click();
    type("n");
    enter(field());
    await flush();
    expect(sends(second)[0]?.meta.errors).toBeUndefined();
  });

  it("follow-up send rewrites the element position for the screenshot crop", async () => {
    const svc = services();
    const record = pin("a", "started", 1, { selector: selector("one") });
    mount(svc, [record]);
    root = shadow();
    one.getBoundingClientRect = () => rect(10, 55, 100, 40);
    root.querySelector<HTMLElement>(".frc-pin")!.click();
    const follow = root.querySelector<HTMLTextAreaElement>(".frc-follow-up textarea")!;
    follow.value = "devam";
    follow.dispatchEvent(new Event("input"));
    enter(follow);
    await flush();
    expect(sends(svc)[0]?.meta.selector.position.visible_y).toBe(55);
    expect(sends(svc)[0]?.meta.note).toBe("devam");
  });
});

describe("card and box behaviour", () => {
  beforeEach(() => {
    ({ one, two } = setupDom());
  });
  afterEach(teardownDom);

  it("an open remote card closes when its pin leaves the server list", () => {
    const store = mount(services(), [pin("a", "started", 1)]);
    root = shadow();
    root.querySelector<HTMLElement>(".frc-pin")!.click();
    expect(liveBox()).not.toBeNull();
    store.setPins([]);
    expect(liveBox()).toBeNull();
  });

  it("an undelivered pin shows a red chip and an aria hint; a started one shows the progress bar", () => {
    mount(services(), [pin("f", "undelivered", 1), pin("s", "started", 2), pin("d", "done", 3)]);
    root = shadow();
    const pins = [...root.querySelectorAll<HTMLElement>(".frc-pin")];
    expect(pins[0]?.getAttribute("aria-label")).toContain("Gönderilemedi");
    pins[0]!.click();
    expect(liveBox()?.querySelector(".frc-chip.red")).not.toBeNull();
    expect(liveBox()?.querySelector(".frc-progress")).toBeNull();
    pins[1]!.click();
    expect(liveBox()?.querySelector(".frc-progress")).not.toBeNull();
    pins[2]!.click();
    expect(liveBox()?.querySelector(".frc-progress")).toBeNull();
  });

  it("closing a box with an attached file keeps the draft even when the note is empty", async () => {
    const store = mount(services());
    root = shadow();
    await openNote(store);
    attach("a.png");
    root.querySelector<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-box-top button:last-child")!.click();
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
  });

  it("Tab wraps from the last control to the first and Shift+Tab the other way round", async () => {
    const store = mount(services());
    root = shadow();
    await openNote(store);
    await flush();
    const box = liveBox() as HTMLElement;
    const items = [...box.querySelectorAll<HTMLElement>("button:not(:disabled), select:not(:disabled), textarea, a[href]")];
    const first = items[0]!;
    const last = items[items.length - 1]!;
    last.focus();
    const forward = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true });
    box.dispatchEvent(forward);
    expect(forward.defaultPrevented).toBe(true);
    expect(root.activeElement).toBe(first);
    const backward = new KeyboardEvent("keydown", { key: "Tab", shiftKey: true, bubbles: true, cancelable: true });
    box.dispatchEvent(backward);
    expect(backward.defaultPrevented).toBe(true);
    expect(root.activeElement).toBe(last);
  });

  it("a plain toast disappears after 2500 ms", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    try {
      const store = mount(services());
      root = shadow();
      await openNote(store);
      queueNote();
      expect(root.querySelector(".frc-toast")).not.toBeNull();
      vi.advanceTimersByTime(2499);
      expect(root.querySelector(".frc-toast")).not.toBeNull();
      vi.advanceTimersByTime(1);
      expect(root.querySelector(".frc-toast")).toBeNull();
    } finally {
      vi.useRealTimers();
    }
  });
});
