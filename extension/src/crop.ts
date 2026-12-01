export interface CropInput {
  visibleX: number;
  visibleY: number;
  width: number;
  height: number;
  viewportW: number;
  viewportH: number;
  imageW: number;
  imageH: number;
  margin?: number;
}

export interface CropRect {
  sx: number;
  sy: number;
  sw: number;
  sh: number;
}

export type ViewInput = Pick<CropInput, "visibleX" | "visibleY" | "width" | "height" | "viewportW" | "viewportH">;

const DEFAULT_MARGIN = 32;

export function cropRect(input: CropInput): CropRect {
  const margin = input.margin ?? DEFAULT_MARGIN;
  const scaleX = input.viewportW > 0 ? input.imageW / input.viewportW : 1;
  const scaleY = input.viewportH > 0 ? input.imageH / input.viewportH : 1;
  const left = Math.max(0, (input.visibleX - margin) * scaleX);
  const top = Math.max(0, (input.visibleY - margin) * scaleY);
  const right = Math.min(input.imageW, (input.visibleX + input.width + margin) * scaleX);
  const bottom = Math.min(input.imageH, (input.visibleY + input.height + margin) * scaleY);
  return { sx: left, sy: top, sw: Math.max(1, right - left), sh: Math.max(1, bottom - top) };
}

export function intersectsView(input: ViewInput): boolean {
  return (
    input.width > 0 &&
    input.height > 0 &&
    input.visibleX + input.width > 0 &&
    input.visibleY + input.height > 0 &&
    input.visibleX < input.viewportW &&
    input.visibleY < input.viewportH
  );
}
