import { parseAttachments, MAX_ATTACHMENTS } from "./attachments";
import { bytesToBase64 } from "./base64";
import { CodedError, type ExtraItem, type RequestMeta, type Selector, type Viewport, type WireFile } from "./contract";
import { intersectsView, type CropInput } from "./crop";
import type { CapturedImage } from "./imaging";

export interface SendDeps {
  capture: (windowId: number) => Promise<string>;
  open: (dataUrl: string) => Promise<CapturedImage>;
}

type CropArea = Omit<CropInput, "imageW" | "imageH">;

function cropArea(selector: Selector, viewport: Viewport): CropArea {
  const position = selector.position;
  return {
    visibleX: position.visible_x,
    visibleY: position.visible_y,
    width: position.width,
    height: position.height,
    viewportW: position.viewport_width || viewport.width,
    viewportH: position.viewport_height || viewport.height,
  };
}

async function toFile(name: string, blob: Blob): Promise<WireFile> {
  return { name, mime: "image/png", data: bytesToBase64(new Uint8Array(await blob.arrayBuffer())) };
}

async function extraCrops(image: CapturedImage, meta: RequestMeta, quota: number): Promise<WireFile[]> {
  const files: WireFile[] = [];
  const items: ExtraItem[] = meta.extra_items ?? [];
  for (const [index, item] of items.entries()) {
    if (files.length >= quota) break;
    const area = cropArea(item.selector, meta.viewport);
    if (!intersectsView(area)) continue;
    files.push(await toFile(`oge-${index + 2}.png`, await image.crop(area)));
  }
  return files;
}

async function captureImage(windowId: number | undefined, deps: SendDeps): Promise<CapturedImage> {
  if (windowId === undefined) throw new CodedError("capture_failed", "no tab to capture");
  try {
    return await deps.open(await deps.capture(windowId));
  } catch (error) {
    throw new CodedError("capture_failed", error instanceof Error ? error.message : String(error));
  }
}

export interface CreateRequestBody {
  meta: RequestMeta;
  screenshot: WireFile;
  crop: WireFile;
  attachments: WireFile[];
}

async function assemble(meta: RequestMeta, files: WireFile[], image: CapturedImage): Promise<CreateRequestBody> {
  const quota = Math.max(0, MAX_ATTACHMENTS - files.length);
  const crop = await toFile("crop.png", await image.crop(cropArea(meta.selector, meta.viewport)));
  const extras = quota > 0 ? await extraCrops(image, meta, quota) : [];
  return {
    meta,
    screenshot: await toFile("screenshot.png", image.png),
    crop,
    attachments: [...extras, ...files],
  };
}

export async function buildCreateRequest(
  meta: RequestMeta,
  userFiles: WireFile[],
  windowId: number | undefined,
  deps: SendDeps,
): Promise<CreateRequestBody> {
  const files = parseAttachments(userFiles);
  if (!files) throw new CodedError("attachment", "attachments are invalid");
  const image = await captureImage(windowId, deps);
  try {
    return await assemble(meta, files, image);
  } finally {
    image.close();
  }
}
