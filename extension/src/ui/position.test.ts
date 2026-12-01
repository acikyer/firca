import { describe, expect, it } from "vitest";
import { placeBox } from "./position";

const base = { boxWidth: 320, boxHeight: 180, viewWidth: 800, viewHeight: 600 };

describe("placeBox", () => {
  it("puts the box right of the pin by default", () => {
    expect(placeBox({ ...base, pinX: 100, pinY: 100 })).toEqual({ x: 124, y: 80, edge: "right" });
  });

  it("falls back to the left when the right side does not fit", () => {
    const placed = placeBox({ pinX: 470, pinY: 300, boxWidth: 320, boxHeight: 180, viewWidth: 560, viewHeight: 360 });
    expect(placed).toEqual({ x: 126, y: 172, edge: "left" });
  });

  it("uses below, then above, when neither side fits", () => {
    const narrow = { ...base, viewWidth: 300, pinX: 150, pinY: 80 };
    expect(placeBox(narrow).edge).toBe("below");
    expect(placeBox({ ...narrow, pinY: 500 }).edge).toBe("above");
  });

  it("keeps an 8 px margin from the screen edge", () => {
    const placed = placeBox({ ...base, pinX: 10, pinY: 10 });
    expect(placed.y).toBeGreaterThanOrEqual(8);
    expect(placed.x + base.boxWidth).toBeLessThanOrEqual(base.viewWidth - 8);
  });
});
