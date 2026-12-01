import { describe, expect, it } from "vitest";
import { cropRect, intersectsView } from "./crop";

const base = { viewportW: 400, viewportH: 200, imageW: 800, imageH: 400 };

describe("cropRect", () => {
  it("adds the margin and scales to device pixels", () => {
    const rect = cropRect({ ...base, visibleX: 100, visibleY: 80, width: 40, height: 20, margin: 10 });
    expect(rect).toEqual({ sx: 180, sy: 140, sw: 120, sh: 80 });
  });

  it("uses a 32px margin by default and clamps to the image", () => {
    const rect = cropRect({ viewportW: 100, viewportH: 100, imageW: 100, imageH: 100, visibleX: 0, visibleY: 0, width: 10, height: 10 });
    expect(rect).toEqual({ sx: 0, sy: 0, sw: 42, sh: 42 });
  });

  it("never returns less than 1x1 for an element fully outside the image", () => {
    const rect = cropRect({ ...base, visibleX: 5000, visibleY: 5000, width: 0, height: 0 });
    expect(rect.sw).toBe(1);
    expect(rect.sh).toBe(1);
  });

  it("treats a zero viewport as scale 1", () => {
    const rect = cropRect({ viewportW: 0, viewportH: 0, imageW: 500, imageH: 500, visibleX: 100, visibleY: 100, width: 10, height: 10, margin: 0 });
    expect(rect).toEqual({ sx: 100, sy: 100, sw: 10, sh: 10 });
  });
});

describe("intersectsView", () => {
  const view = { viewportW: 1200, viewportH: 800 };
  it("accepts a box inside and rejects one below the fold", () => {
    expect(intersectsView({ ...view, visibleX: 100, visibleY: 200, width: 80, height: 40 })).toBe(true);
    expect(intersectsView({ ...view, visibleX: 100, visibleY: 900, width: 80, height: 40 })).toBe(false);
  });

  it("rejects a zero dimension", () => {
    expect(intersectsView({ ...view, visibleX: 1, visibleY: 1, width: 0, height: 40 })).toBe(false);
    expect(intersectsView({ ...view, visibleX: 1, visibleY: 1, width: 40, height: 0 })).toBe(false);
  });

  it("uses strict edges: touching the viewport border is outside", () => {
    expect(intersectsView({ ...view, visibleX: -80, visibleY: 10, width: 80, height: 10 })).toBe(false);
    expect(intersectsView({ ...view, visibleX: 1200, visibleY: 10, width: 80, height: 10 })).toBe(false);
    expect(intersectsView({ ...view, visibleX: -79, visibleY: 10, width: 80, height: 10 })).toBe(true);
  });
});
