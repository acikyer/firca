// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ExtMessage } from "../contract";
import { click, flush, mount, services, setupDom, shadow, teardownDom } from "./testKit";

let one: HTMLElement;
let two: HTMLElement;

beforeEach(() => {
  ({ one, two } = setupDom());
});

afterEach(teardownDom);

function shiftClick(target: Element): void {
  const x = target.id === "two" ? 160 : 30;
  target.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, composed: true, clientX: x, clientY: 30, button: 0, shiftKey: true }));
}

describe("reference picking, Shift+Click multi-select, drag and modal shield", () => {
  it("picks a reference point from inside the note box and sends it with role=reference", async () => {
    const svc = services();
    const store = mount(svc);
    store.setPicker(true);
    await click(one);

    const box = shadow().querySelector(".frc-box") as HTMLElement;
    const refBtn = box.querySelector(".frc-ref-btn") as HTMLButtonElement;
    expect(refBtn).not.toBeNull();
    refBtn.click();
    expect(box.style.visibility).toBe("hidden");

    await click(two);
    expect(box.style.visibility).toBe("");
    expect(shadow().querySelector('.frc-pin[data-role="reference"]')).not.toBeNull();
    expect(box.querySelector('.frc-related-chip[data-role="reference"]')).not.toBeNull();

    const field = box.querySelector("textarea") as HTMLTextAreaElement;
    field.value = "Bunu referans gibi stillendir";
    field.dispatchEvent(new Event("input"));
    (box.querySelector(".frc-btn.primary") as HTMLButtonElement).click();
    await flush();

    const sent = svc.sent.find((m): m is Extract<ExtMessage, { type: "send" }> => m.type === "send");
    expect(sent?.meta.note).toBe("Bunu referans gibi stillendir");
    expect(sent?.meta.extra_items).toHaveLength(1);
    expect(sent?.meta.extra_items?.[0]?.role).toBe("reference");
    expect(sent?.meta.extra_items?.[0]?.selector.css).toBe("#two");
    expect(shadow().querySelectorAll(".frc-pin")).toHaveLength(0);
  });

  it("cancels reference picking on Escape and restores the note box", async () => {
    const store = mount(services());
    store.setPicker(true);
    await click(one);
    const box = shadow().querySelector(".frc-box") as HTMLElement;
    (box.querySelector(".frc-ref-btn") as HTMLButtonElement).click();
    expect(box.style.visibility).toBe("hidden");

    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    expect(box.style.visibility).toBe("");
    expect(shadow().querySelector(".frc-box")).not.toBeNull();
  });

  it("collects multiple items with Shift+Click and opens one note box when Shift is released", async () => {
    const svc = services();
    const store = mount(svc);
    store.setPicker(true);

    shiftClick(one);
    expect(shadow().querySelector(".frc-box")).toBeNull();
    shiftClick(two);
    expect(shadow().querySelector(".frc-box")).toBeNull();
    expect(shadow().querySelectorAll(".frc-pin")).toHaveLength(2);

    document.dispatchEvent(new KeyboardEvent("keyup", { key: "Shift", bubbles: true }));
    const box = shadow().querySelector(".frc-box") as HTMLElement;
    expect(box).not.toBeNull();
    expect(box.querySelectorAll(".frc-related-chip")).toHaveLength(1);

    const field = box.querySelector("textarea") as HTMLTextAreaElement;
    field.value = "İkisini hizala";
    field.dispatchEvent(new Event("input"));
    (box.querySelector(".frc-btn.primary") as HTMLButtonElement).click();
    await flush();

    const sent = svc.sent.find((m): m is Extract<ExtMessage, { type: "send" }> => m.type === "send");
    expect(sent?.meta.selector.css).toBe("#one");
    expect(sent?.meta.extra_items).toHaveLength(1);
    expect(sent?.meta.extra_items?.[0]?.selector.css).toBe("#two");
    expect(sent?.meta.extra_items?.[0]?.role).toBeUndefined();
  });

  it("drags the note box by its top bar and keeps the dragged position on resize", async () => {
    const store = mount(services());
    store.setPicker(true);
    await click(one);
    const box = shadow().querySelector(".frc-box") as HTMLElement;
    const top = box.querySelector(".frc-box-top") as HTMLElement;
    box.style.left = "40px";
    box.style.top = "50px";

    top.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, button: 0, clientX: 60, clientY: 60 }));
    window.dispatchEvent(new PointerEvent("pointermove", { bubbles: true, clientX: 260, clientY: 160 }));
    expect(box.classList.contains("is-dragging")).toBe(true);
    window.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, clientX: 260, clientY: 160 }));
    expect(box.classList.contains("is-dragging")).toBe(false);
    expect(box.style.left).toBe("240px");
    expect(box.style.top).toBe("150px");

    window.dispatchEvent(new Event("resize"));
    expect(box.style.left).toBe("240px");
    expect(box.style.top).toBe("150px");
  });

  it("shields page modal listeners from clicks, mousedown and Escape on Firca UI", async () => {
    const docClick = vi.fn();
    const docMouseDown = vi.fn();
    const docKeyDown = vi.fn();
    document.addEventListener("click", docClick);
    document.addEventListener("mousedown", docMouseDown);
    document.addEventListener("keydown", docKeyDown);

    try {
      const store = mount(services());
      store.setPicker(true);

      one.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, cancelable: true, button: 0, clientX: 30, clientY: 30 }));
      expect(docMouseDown).not.toHaveBeenCalled();

      await click(one);
      const field = shadow().querySelector("textarea") as HTMLTextAreaElement;
      field.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, composed: true, button: 0 }));
      field.dispatchEvent(new MouseEvent("click", { bubbles: true, composed: true, button: 0 }));
      expect(docMouseDown).not.toHaveBeenCalled();
      expect(docClick).not.toHaveBeenCalled();

      document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
      expect(docKeyDown).not.toHaveBeenCalled();
      expect(shadow().querySelector(".frc-box.is-closing")).not.toBeNull();
    } finally {
      document.removeEventListener("click", docClick);
      document.removeEventListener("mousedown", docMouseDown);
      document.removeEventListener("keydown", docKeyDown);
    }
  });

  it("attaches pasted clipboard images into the note box file list", async () => {
    const store = mount(services());
    store.setPicker(true);
    await click(one);
    const box = shadow().querySelector(".frc-box") as HTMLElement;
    const png = new File([new Uint8Array([1, 2, 3])], "image.png", { type: "image/png" });
    const paste = new Event("paste", { bubbles: true, cancelable: true }) as ClipboardEvent;
    Object.defineProperty(paste, "clipboardData", {
      value: { items: [{ kind: "file", type: "image/png", getAsFile: () => png }] },
    });
    box.dispatchEvent(paste);
    expect(box.querySelector(".frc-file")?.textContent).toContain("pano-1.png");
  });
});
