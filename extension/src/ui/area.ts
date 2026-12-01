import type { Selector } from "../contract";
import { t } from "../i18n";
import { buildSelector } from "../selector";

export interface AreaRect {
  left: number;
  top: number;
  width: number;
  height: number;
}

export const MIN_AREA = 12;

export function areaKey(selector: Selector): string {
  const size = `${Math.round(selector.position.width)}×${Math.round(selector.position.height)}`;
  return `area:${Math.round(selector.position.x)}:${Math.round(selector.position.y)}:${size}`;
}

export function buildAreaSelector(rect: AreaRect, host: Element): Selector {
  const centerX = rect.left + rect.width / 2;
  const centerY = rect.top + rect.height / 2;
  const center = document.elementFromPoint(centerX, centerY);
  const context =
    center && center !== host && center !== document.documentElement ? buildSelector(center, centerX, centerY) : null;
  const viewW = window.innerWidth || 1;
  const viewH = window.innerHeight || 1;
  const size = `${Math.round(rect.width)}×${Math.round(rect.height)}`;
  return {
    xpath: context?.xpath ?? "/html/body",
    tag: "area",
    name: size,
    path: [t("note.area_label"), size],
    position: {
      x: rect.left + window.scrollX,
      y: rect.top + window.scrollY,
      width: rect.width,
      height: rect.height,
      visible_x: rect.left,
      visible_y: rect.top,
      ratio_x: 0.5,
      ratio_y: 0.5,
      page_width: document.documentElement.scrollWidth || viewW,
      page_height: document.documentElement.scrollHeight || viewH,
      viewport_width: viewW,
      viewport_height: viewH,
      device_pixel_ratio: window.devicePixelRatio || 1,
    },
  };
}
