import { beforeEach, describe, expect, it, vi } from "vitest";
import { setLanguage } from "../i18n";
import { buildAreaSelector, areaKey } from "./area";
import { describeElement } from "./path";

describe("describeElement", () => {
  it("shows tag, id and at most two classes", () => {
    const node = document.createElement("button");
    node.id = "save";
    node.className = "a b c";
    expect(describeElement(node)).toBe("button#save.a.b");
  });

  it("ignores svg class objects", () => {
    const node = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    expect(describeElement(node)).toBe("svg");
  });
});

describe("area selector", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "en" }, storage: { local: { get: async () => ({}) } } });
    setLanguage("en");
  });

  it("records a pageless area at ratio 0.5 with the size as path", () => {
    document.body.innerHTML = '<p id="x">hi</p>';
    const host = document.createElement("div");
    const selector = buildAreaSelector({ left: 10, top: 20, width: 120, height: 40 }, host);
    expect(selector.tag).toBe("area");
    expect(selector.css).toBeUndefined();
    expect(selector.path[1]).toBe("120×40");
    expect(selector.position).toMatchObject({ ratio_x: 0.5, ratio_y: 0.5, width: 120, height: 40 });
    expect(selector.xpath.length).toBeGreaterThan(0);
    expect(areaKey(selector)).toBe("area:10:20:120×40");
  });
});
