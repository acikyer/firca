import { cropRect, type CropInput } from "./crop";

export interface CapturedImage {
  width: number;
  height: number;
  png: Blob;
  crop(input: Omit<CropInput, "imageW" | "imageH">): Promise<Blob>;
  close(): void;
}

export async function captureVisibleTab(windowId: number): Promise<string> {
  return chrome.tabs.captureVisibleTab(windowId, { format: "png" });
}

export async function openCapture(dataUrl: string): Promise<CapturedImage> {
  const png = await (await fetch(dataUrl)).blob();
  const bitmap = await createImageBitmap(png);
  return {
    width: bitmap.width,
    height: bitmap.height,
    png,
    close: () => bitmap.close(),
    crop: async (input) => {
      const rect = cropRect({ ...input, imageW: bitmap.width, imageH: bitmap.height });
      const canvas = new OffscreenCanvas(Math.max(1, Math.round(rect.sw)), Math.max(1, Math.round(rect.sh)));
      const context = canvas.getContext("2d");
      if (!context) throw new Error("2d canvas context is unavailable");
      context.drawImage(bitmap, rect.sx, rect.sy, rect.sw, rect.sh, 0, 0, canvas.width, canvas.height);
      return canvas.convertToBlob({ type: "image/png" });
    },
  };
}
