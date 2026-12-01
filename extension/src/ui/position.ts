import type { Selector } from "../contract";
import type { ViewBox } from "./stage";

export type Edge = "right" | "left" | "below" | "above";

export interface PlaceInput {
  pinX: number;
  pinY: number;
  boxWidth: number;
  boxHeight: number;
  viewWidth: number;
  viewHeight: number;
  radius?: number;
  gap?: number;
  margin?: number;
}

export interface Placement {
  x: number;
  y: number;
  edge: Edge;
}

function clamp(value: number, low: number, high: number): number {
  if (high < low) return low;
  return Math.min(Math.max(value, low), high);
}

// Right of the pin first, then left, then below or above; the box keeps an 8 px margin from the screen edge.
export function placeBox(input: PlaceInput): Placement {
  const radius = input.radius ?? 12;
  const gap = input.gap ?? 12;
  const margin = input.margin ?? 8;
  const { pinX, pinY, boxWidth: w, boxHeight: h, viewWidth: vw, viewHeight: vh } = input;
  const fitsRight = pinX + radius + gap + w <= vw - margin;
  const fitsLeft = pinX - radius - gap - w >= margin;
  if (fitsRight || fitsLeft) {
    const x = fitsRight ? pinX + radius + gap : pinX - radius - gap - w;
    return { x, y: clamp(pinY - 20, margin, vh - margin - h), edge: fitsRight ? "right" : "left" };
  }
  const x = clamp(pinX - w / 2, margin, vw - margin - w);
  const fitsBelow = pinY + radius + gap + h <= vh - margin;
  const rawY = fitsBelow ? pinY + radius + gap : pinY - radius - gap - h;
  return { x, y: clamp(rawY, margin, Math.max(margin, vh - margin - h)), edge: fitsBelow ? "below" : "above" };
}

export function isOutside(rect: DOMRect, view: ViewBox): boolean {
  return (
    rect.bottom <= view.offsetY ||
    rect.top >= view.offsetY + view.height ||
    rect.right <= view.offsetX ||
    rect.left >= view.offsetX + view.width
  );
}

export interface Point {
  x: number;
  y: number;
}

export function elementPoint(element: Element, selector: Selector, view: ViewBox): Point | null {
  if (!element.isConnected) return null;
  const rect = element.getBoundingClientRect();
  if (isOutside(rect, view)) return null;
  return {
    x: rect.left - view.offsetX + rect.width * selector.position.ratio_x,
    y: rect.top - view.offsetY + rect.height * selector.position.ratio_y,
  };
}

// Used when the element is gone: the recorded page coordinates still say where the pin belongs.
export function recordedPoint(selector: Selector, view: ViewBox): Point | null {
  const p = selector.position;
  const x = p.x + p.width * p.ratio_x - window.scrollX - view.offsetX;
  const y = p.y + p.height * p.ratio_y - window.scrollY - view.offsetY;
  if (x < 0 || y < 0 || x > view.width || y > view.height) return null;
  return { x, y };
}

export function findElement(selector: Selector): Element | null {
  if (selector.tag === "area") return null;
  if (selector.css) {
    try {
      const matches = document.querySelectorAll(selector.css);
      if (matches.length === 1 && matches[0]) return matches[0];
    } catch (error) {
      console.warn("firca: the saved css selector is not valid on this page", error);
    }
  }
  try {
    const found = document.evaluate(selector.xpath, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null);
    if (found.singleNodeValue instanceof Element) return found.singleNodeValue;
  } catch (error) {
    console.warn("firca: the saved xpath is not valid on this page", error);
  }
  return null;
}

export function writePosition(element: Element, selector: Selector): void {
  const rect = element.getBoundingClientRect();
  const p = selector.position;
  p.visible_x = rect.left;
  p.visible_y = rect.top;
  p.width = rect.width;
  p.height = rect.height;
  p.x = rect.left + window.scrollX;
  p.y = rect.top + window.scrollY;
  p.viewport_width = window.innerWidth;
  p.viewport_height = window.innerHeight;
  p.device_pixel_ratio = window.devicePixelRatio || 1;
}
