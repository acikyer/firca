import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ExtMessage } from "../contract";
import type { Services } from "./index";
import { click, destroyUi, flush, mount, pin, selector, services, setupDom, shadow, teardownDom } from "./testKit";

let root: ShadowRoot;
// requestAnimationFrame stays the synchronous stub from setupDom.
const FAKED: ("setTimeout" | "clearTimeout" | "Date")[] = ["setTimeout", "clearTimeout", "Date"];

describe("page UI", () => {
  beforeEach(() => {
    setupDom();
  });

  afterEach(teardownDom);

  it("keeps the HUD hidden until picker mode opens, then shows the hover path", () => {
    const store = mount(services());
    root = shadow();
    const hud = root.querySelector<HTMLElement>(".frc-hud");
    expect(hud?.hidden).toBe(true);
    store.setPicker(true);
    expect(hud?.hidden).toBe(false);
    document.dispatchEvent(new PointerEvent("pointermove", { bubbles: true, clientX: 30, clientY: 30 }));
    expect(root.querySelector(".frc-hud-path")?.textContent).toBe("button#one");
  });

  it("queues two notes, sends them in one request with the primary-note rule and clears every local pin", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
    root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!.value = "";
    const queue = [...root.querySelectorAll<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-box-bottom button")].find((b) => b.textContent === "Listeye ekle")!;
    queue.click();
    expect(root.querySelector(".frc-hud .primary")?.textContent).toBe("Hepsini gönder (1)");
    await click(document.getElementById("two") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "ikinci not";
    field.dispatchEvent(new Event("input"));
    root.querySelector<HTMLButtonElement>(".frc-hud .primary")!.click();
    await flush();
    const send = svc.sent.find((m) => m.type === "send");
    expect(send).toMatchObject({ type: "send", meta: { note: "ikinci not", extra_items: [{ note: "ikinci not" }], errors: ["3 sn önce [error] boom"] } });
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(0);
    expect(root.querySelector(".frc-toast")?.textContent).toBe("Gönderildi → t5");
  });

  it("sends only the opened pin with its own note and keeps the other drafts", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!.value = "birinci";
    [...root.querySelectorAll<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-box-bottom button")].find((b) => b.textContent === "Listeye ekle")!.click();
    await click(document.getElementById("two") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "yalnız bu";
    field.dispatchEvent(new Event("input"));
    field.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    await flush();
    const send = svc.sent.find((m) => m.type === "send") as Extract<ExtMessage, { type: "send" }>;
    expect(send.meta.note).toBe("yalnız bu");
    expect(send.meta.extra_items).toBeUndefined();
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
  });

  it("does not send on Shift+Enter or during IME composition", async () => {
    const svc = services();
    const store = mount(svc);
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "x";
    field.dispatchEvent(new Event("input"));
    field.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", shiftKey: true, bubbles: true }));
    field.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", isComposing: true, bubbles: true }));
    await flush();
    expect(svc.sent.some((m) => m.type === "send")).toBe(false);
  });

  it("removes an empty draft when the box closes and keeps a filled one", async () => {
    const store = mount(services());
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    root.querySelector<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-box-top button:last-child")!.click();
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(0);
    await click(document.getElementById("one") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "kalsın";
    field.dispatchEvent(new Event("input"));
    root.querySelector<HTMLButtonElement>(".frc-box:not(.is-closing) .frc-box-top button:last-child")!.click();
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
  });

  it("numbers server pins by creation time before local drafts and shows state colours and agent icons", async () => {
    const store = mount(services(), [pin("b", "done", 2), pin("a", "started", 1), pin("c", "undelivered", 3)]);
    root = shadow();
    const pins = [...root.querySelectorAll<HTMLElement>(".frc-pin")];
    expect(pins.map((p) => p.querySelector(".frc-pin-number")?.textContent)).toEqual(["2", "1", "3"]);
    expect(pins.map((p) => p.dataset.state)).toEqual(["done", "working", "failed"]);
    expect(pins[1]?.querySelector(".frc-agent-icon svg")).not.toBeNull();
    expect(pins[0]?.querySelector(".frc-unread")).not.toBeNull();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    expect(root.querySelectorAll(".frc-pin-number")[3]?.textContent).toBe("4");
  });

  it("draws extra items as pins keyed id:1 and shows the primary note when the extra note is empty", () => {
    mount(services(), [pin("a", "started", 1, { extra_items: [{ selector: selector("b"), note: " " }] })]);
    root = shadow();
    const pins = root.querySelectorAll<HTMLElement>(".frc-pin");
    expect(pins).toHaveLength(2);
    pins[1]!.click();
    expect(root.querySelector(".frc-quote .label")?.textContent).toBe("Notun (2/2)");
    expect(root.querySelector(".frc-quote p")?.textContent).toBe("note a");
  });

  it("opens a remote card with chip, stop button only while started, and marks it read", () => {
    mount(services(), [pin("a", "started", 1, { answer: "bitti özet" })]);
    root = shadow();
    root.querySelector<HTMLElement>(".frc-pin")!.click();
    expect(root.querySelector(".frc-chip")?.textContent).toBe("Çalışıyor");
    expect(root.querySelector(".frc-stop-btn")).not.toBeNull();
    expect(root.querySelector(".frc-summary")?.textContent).toContain("bitti özet");
  });

  it("K12: started pins show queued, blocked or working from the host activity", () => {
    mount(services(), [
      pin("a", "started", 1, { activity: "queued" }),
      pin("b", "started", 2, { activity: "blocked" }),
      pin("c", "started", 3, { activity: "working" }),
      pin("d", "started", 4),
    ]);
    root = shadow();
    const pins = [...root.querySelectorAll<HTMLElement>(".frc-pin")];
    expect(pins.map((p) => p.dataset.state)).toEqual(["queued", "blocked", "working", "working"]);
    pins[0]!.click();
    expect(root.querySelector(".frc-chip")?.textContent).toBe("Sırada");
    expect(root.querySelector(".frc-chip.gray")).not.toBeNull();
    expect(root.querySelector(".frc-stop-btn")).toBeNull();
  });

  it("K12: a blocked card says approval is needed in the terminal and highlights Open in Herdr", () => {
    mount(services(), [pin("a", "started", 1, { activity: "blocked" })]);
    root = shadow();
    root.querySelector<HTMLElement>(".frc-pin")!.click();
    expect(root.querySelector(".frc-chip.amber")?.textContent).toBe("Onay bekliyor");
    expect(root.querySelector(".frc-blocked-hint")?.textContent).toBe("Ajan terminalinde onayını bekliyor.");
    expect(root.querySelector(".frc-progress")).toBeNull();
    const open = [...root.querySelectorAll<HTMLElement>(".frc-box-bottom .frc-btn")].find((b) => b.textContent === "Herdr'da Aç");
    expect(open?.classList.contains("primary")).toBe(true);
  });

  it("clears the unread dot once the done card was opened", () => {
    mount(services(), [pin("a", "done", 1)]);
    root = shadow();
    const button = root.querySelector<HTMLElement>(".frc-pin")!;
    expect(button.querySelector(".frc-unread")).not.toBeNull();
    button.click();
    expect(button.querySelector(".frc-unread")).toBeNull();
  });

  it("K7: an undelivered reply with copied=true toasts the copied text and an uncopied one offers a retry", async () => {
    const reply = (copied: boolean): Services["send"] =>
      (async (m: ExtMessage) => (m.type === "list_agents" ? { ok: true, agents: [], focused: null } : { ok: true, id: "u1", status: "undelivered", agent: null, agent_app: null, copied, prompt: copied ? undefined : "PROMPT" })) as Services["send"];
    const copy = vi.fn(async () => true);
    const store = mount(services({ send: reply(true), copy }));
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "n";
    field.dispatchEvent(new Event("input"));
    field.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    await flush();
    expect(root.querySelector(".frc-toast")?.textContent).toBe("Panoya kopyalandı: ajanına yapıştır");
    destroyUi();
    document.querySelectorAll("firca-root").forEach((n) => n.remove());

    vi.spyOn(Element.prototype, "attachShadow");
    const store2 = mount(services({ send: reply(false), copy }));
    root = vi.mocked(Element.prototype.attachShadow).mock.results.at(-1)!.value as ShadowRoot;
    store2.setPicker(true);
    await click(document.getElementById("one") as Element);
    const field2 = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field2.value = "n";
    field2.dispatchEvent(new Event("input"));
    field2.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    await flush();
    const retry = root.querySelector<HTMLButtonElement>(".frc-toast button")!;
    expect(retry.textContent).toBe("Panoya kopyala");
    retry.click();
    await flush();
    expect(copy).toHaveBeenCalledWith("PROMPT");
  });

  it("hides the box and HUD while the screenshot is taken but leaves pins visible", async () => {
    let seen: { hud: string; box: string; pin: boolean } | null = null;
    const svc = services();
    const store = mount(svc);
    root = shadow();
    const original = svc.send;
    svc.send = (async (m: ExtMessage) => {
      if (m.type === "send") {
        seen = {
          hud: root.querySelector<HTMLElement>(".frc-hud")!.style.visibility,
          box: root.querySelector<HTMLElement>(".frc-box")!.style.visibility,
          pin: Boolean(root.querySelector<HTMLElement>(".frc-pin")!.hidden),
        };
      }
      return original(m as never);
    }) as Services["send"];
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    field.value = "n";
    field.dispatchEvent(new Event("input"));
    field.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    await flush();
    expect(seen).toEqual({ hud: "hidden", box: "hidden", pin: false });
  });

  it("area mode: a drag over 6px shows the size, 12x12 or less adds no pin and the next click is swallowed", async () => {
    const store = mount(services());
    root = shadow();
    store.setPicker(true);
    root.querySelector<HTMLButtonElement>(".frc-hud-area-btn")!.click();
    const down = new PointerEvent("pointerdown", { bubbles: true, cancelable: true, button: 0, clientX: 100, clientY: 100 });
    document.dispatchEvent(down);
    document.dispatchEvent(new PointerEvent("pointermove", { bubbles: true, clientX: 150, clientY: 140 }));
    expect(root.querySelector(".frc-hud-path")?.textContent).toBe("50×40 px");
    document.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, cancelable: true, clientX: 150, clientY: 140 }));
    const boxPath = (): string => root.querySelector(".frc-box:not(.is-closing) .frc-path")?.textContent ?? "";
    expect(boxPath()).toContain("50×40");
    document.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 }));
    expect(boxPath()).toContain("50×40");
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
    await new Promise((resolve) => setTimeout(resolve, 280));

    root.querySelector<HTMLButtonElement>(".frc-hud-area-btn")!.click();
    document.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, cancelable: true, button: 0, clientX: 300, clientY: 300 }));
    document.dispatchEvent(new PointerEvent("pointermove", { bubbles: true, clientX: 309, clientY: 308 }));
    document.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, cancelable: true, clientX: 309, clientY: 308 }));
    expect(boxPath()).toContain("50×40");
    expect(root.querySelectorAll(".frc-pin")).toHaveLength(1);
  });

  it("area button shows the hint as a toast and in the HUD path, and toggling off shows no toast", () => {
    const store = mount(services());
    root = shadow();
    store.setPicker(true);
    const areaButton = root.querySelector<HTMLButtonElement>(".frc-hud-area-btn")!;
    areaButton.click();
    expect(root.querySelector(".frc-toast")?.textContent).toBe("Sürükleyerek dikdörtgen alan çiz");
    expect(root.querySelector(".frc-hud-path")?.textContent).toBe("Sürükleyerek dikdörtgen alan çiz");
    root.querySelector(".frc-toast")?.remove();
    areaButton.click();
    expect(root.querySelector(".frc-toast")).toBeNull();
    expect(root.querySelector(".frc-hud-path")?.textContent).toBe("Bir öğenin üzerine gelip tıkla");
  });

  it("shows the counter and turns it amber from 1800 characters", async () => {
    const store = mount(services());
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    const field = root.querySelector<HTMLTextAreaElement>(".frc-box:not(.is-closing) textarea")!;
    const counter = root.querySelector(".frc-box:not(.is-closing) .frc-counter")!;
    field.value = "x".repeat(1799);
    field.dispatchEvent(new Event("input"));
    expect([counter.textContent, counter.classList.contains("is-limit")]).toEqual(["1799 / 2000", false]);
    field.value = "x".repeat(1800);
    field.dispatchEvent(new Event("input"));
    expect(counter.classList.contains("is-limit")).toBe(true);
  });

  it("Esc closes the box first and picker mode second", async () => {
    const store = mount(services());
    root = shadow();
    store.setPicker(true);
    await click(document.getElementById("one") as Element);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    expect(root.querySelector(".frc-box:not(.is-closing)")).toBeNull();
    expect(store.get().pickerOpen).toBe(true);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    expect(store.get().pickerOpen).toBe(false);
  });

  it("hides server pins when the setting is off outside picker mode", () => {
    const store = mount(services(), [pin("a", "started", 1)], false);
    root = shadow();
    expect(root.querySelector<HTMLElement>(".frc-pin")?.hidden).toBe(true);
    store.setPicker(true);
    expect(root.querySelector<HTMLElement>(".frc-pin")?.hidden).toBe(false);
  });

  it("announces a finished pin when a started one turns done", () => {
    const store = mount(services(), [pin("a", "started", 1)]);
    root = shadow();
    store.setPins([pin("a", "done", 1)]);
    expect(root.querySelector(".frc-toast")?.textContent).toBe("İşaret 1 tamamlandı");
  });

  it("hides a finished pin 10 seconds after it turns green unless finished pins are shown", () => {
    vi.useFakeTimers({ toFake: FAKED });
    const store = mount(services(), [pin("a", "started", 1), pin("b", "started", 2)]);
    root = shadow();
    const [a, b] = [...root.querySelectorAll<HTMLElement>(".frc-pin")];
    store.setPins([pin("a", "done", 1), pin("b", "started", 2)]);
    vi.advanceTimersByTime(9_999);
    expect(a?.hidden).toBe(false);
    vi.advanceTimersByTime(1);
    expect(a?.hidden).toBe(true);
    expect(b?.hidden).toBe(false);
    store.setShowDone(true);
    expect(a?.hidden).toBe(false);
    store.setShowDone(false);
    expect(a?.hidden).toBe(true);
    vi.useRealTimers();
  });

  it("gives a pin already finished on load its 10 seconds, shows it with the setting and keeps an open card's pin", () => {
    vi.useFakeTimers({ toFake: FAKED });
    const store = mount(services(), [pin("a", "done", 1)]);
    root = shadow();
    const a = root.querySelector<HTMLElement>(".frc-pin")!;
    expect(a.hidden).toBe(false);
    vi.advanceTimersByTime(10_000);
    expect(a.hidden).toBe(true);
    store.setShowDone(true);
    expect(a.hidden).toBe(false);
    a.click();
    store.setShowDone(false);
    expect(a.hidden).toBe(false);
    vi.useRealTimers();
  });

  it("starts a finished pin's 10 seconds again when it reruns", () => {
    vi.useFakeTimers({ toFake: FAKED });
    const store = mount(services(), [pin("a", "started", 1)]);
    root = shadow();
    const a = root.querySelector<HTMLElement>(".frc-pin")!;
    store.setPins([pin("a", "done", 1)]);
    vi.advanceTimersByTime(6_000);
    store.setPins([pin("a", "started", 1)]);
    store.setPins([pin("a", "done", 1)]);
    vi.advanceTimersByTime(6_000);
    expect(a.hidden).toBe(false);
    vi.advanceTimersByTime(4_000);
    expect(a.hidden).toBe(true);
    vi.useRealTimers();
  });
});
