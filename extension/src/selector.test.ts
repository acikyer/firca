import { describe, expect, it } from "vitest";
import { installReactInspector } from "./reactInspect";
import { buildSelector } from "./selector";

function place(el: Element, x: number, y: number, w: number, h: number): void {
  el.getBoundingClientRect = () =>
    ({ x, y, left: x, top: y, width: w, height: h, right: x + w, bottom: y + h, toJSON: () => ({}) }) as DOMRect;
}

function first(selector: string): Element {
  const el = document.querySelector(selector);
  if (!el) throw new Error(`missing ${selector}`);
  return el;
}

describe("buildSelector", () => {
  it("picks a stable unique id and fills text, ratios and path", () => {
    document.body.innerHTML = '<button id="save">Kaydet</button>';
    const button = first("button");
    place(button, 10, 20, 100, 40);
    const selector = buildSelector(button, 60, 40);
    expect(selector.css).toBe("#save");
    expect(selector.text).toBe("Kaydet");
    expect(selector.position.ratio_x).toBe(0.5);
    expect(selector.position.ratio_y).toBe(0.5);
    expect(selector.xpath).toBe('//*[@id="save"]');
    expect(selector.path.join(" › ")).toContain("Kaydet");
  });

  it("skips a generated id and falls back to data-testid", () => {
    document.body.innerHTML = '<div id=":r5:"><button data-testid="save-btn">Kaydet</button></div>';
    const button = first("button");
    place(button, 0, 0, 80, 30);
    const selector = buildSelector(button, 10, 10);
    expect(selector.css).toBe("[data-testid=save-btn]");
  });

  it("drops css for a duplicated data-testid and uses an indexed xpath", () => {
    document.body.innerHTML =
      '<main><button data-testid="same">Bir</button><button data-testid="same" data-reactid="abc">İki</button></main>';
    const second = document.querySelectorAll("button")[1];
    if (!second) throw new Error("missing");
    place(second, 4, 8, 50, 20);
    const selector = buildSelector(second, 5, 9);
    expect(selector.css).toBeUndefined();
    expect(selector.xpath).toBe("/html/body[1]/main[1]/button[2]");
    expect(selector.text).toBe("İki");
    expect(selector.position.visible_x).toBe(4);
  });

  it("never uses a uuid id", () => {
    document.body.innerHTML = '<span id="550e8400-e29b-41d4-a716-446655440000">Not</span>';
    const span = first("span");
    place(span, 1, 1, 10, 10);
    const selector = buildSelector(span, 2, 2);
    expect(selector.css).toBeUndefined();
    expect(selector.xpath).not.toContain("@id");
  });

  it("omits text longer than 80 characters and caps the path at 4 parts", () => {
    document.body.innerHTML =
      '<main><nav><section><form><div class="a"><p class="b">' + "x".repeat(81) + "</p></div></form></section></nav></main>";
    const p = first("p");
    place(p, 0, 0, 10, 10);
    const selector = buildSelector(p, 0, 0);
    expect(selector.text).toBeUndefined();
    expect(selector.path).toHaveLength(4);
  });

  it("clamps the click ratio to 0..1 and keeps a 1px divisor for empty boxes", () => {
    document.body.innerHTML = "<i>z</i>";
    const el = first("i");
    place(el, 10, 10, 0, 0);
    const selector = buildSelector(el, 500, -500);
    expect(selector.position.ratio_x).toBe(1);
    expect(selector.position.ratio_y).toBe(0);
  });

  it("ignores ephemeral radix/react IDs and captures React component + source metadata", () => {
    installReactInspector();
    document.body.innerHTML = '<button id="radix-_r_5i_">Kaydet</button>';
    const btn = first("button");
    place(btn, 1, 1, 80, 30);
    function AmountCell() {}
    function KasaPage() {}
    (btn as unknown as Record<string, unknown>).__reactFiber$test = {
      type: "button",
      _debugSource: { fileName: "D:\\projeler\\app\\src\\pages\\KasaPage.tsx", lineNumber: 42 },
      return: { type: AmountCell, return: { type: KasaPage, return: null } },
    };
    const selector = buildSelector(btn, 10, 10);
    expect(selector.css).toBeUndefined();
    expect(selector.xpath).not.toContain("radix-");
    expect(selector.component).toBe("KasaPage › AmountCell");
    expect(selector.source).toBe("src/pages/KasaPage.tsx:42");
    expect(btn.hasAttribute("data-firca-inspect")).toBe(false);
  });
});
