import { bytesToBase64 } from "../base64";
import { pageUrl } from "../address";
import type { ErrorCode, ExtraItem, Reply, ReplyBodies, RequestMeta, Selector, WireFile } from "../contract";
import { t } from "../i18n";
import type { MessageKey } from "../i18n";
import { MAX_SENT } from "../errorLog";
import { nextFrames } from "./dom";
import type { Send } from "./types";

export interface SendInput {
  note: string;
  selector: Selector;
  extraItems?: ExtraItem[];
  extraImages?: Record<number, WireFile>;
  files: File[];
  agent: string | undefined;
  errors: string[];
}

const ERROR_TEXT: Record<ErrorCode, MessageKey> = {
  invalid: "error.send_failed",
  too_large: "error.file_too_large",
  not_found: "error.send_failed",
  server: "error.server",
  connection: "error.connection",
  no_agent: "error.no_agent",
  agent_not_found: "error.agent_not_found",
  remote_agent: "error.remote_agent",
  agent_blocked: "error.agent_blocked",
  agent_not_started: "error.agent_not_started",
  capture_failed: "error.send_failed",
  attachment: "error.attachment_failed",
  host_missing: "popup.host_missing_title",
};

export function errorText(code: ErrorCode): string {
  return t(ERROR_TEXT[code]);
}

async function toWire(files: File[]): Promise<WireFile[]> {
  const wire: WireFile[] = [];
  for (const file of files) {
    wire.push({ name: file.name, mime: file.type, data: bytesToBase64(new Uint8Array(await file.arrayBuffer())) });
  }
  return wire;
}

function buildMeta(input: SendInput): RequestMeta {
  const extra = input.extraItems ?? [];
  return {
    url: pageUrl(location.href) ?? location.origin,
    title: document.title.slice(0, 300) || t("app.name"),
    note: input.note,
    target_agent: input.agent,
    extra_items: extra.length > 0 ? extra : undefined,
    errors: input.errors.length > 0 ? input.errors.slice(-MAX_SENT) : undefined,
    selector: input.selector,
    viewport: {
      width: window.innerWidth,
      height: window.innerHeight,
      device_pixel_ratio: window.devicePixelRatio || 1,
      scroll_x: window.scrollX,
      scroll_y: window.scrollY,
    },
  };
}

export async function submitRequest(send: Send, input: SendInput): Promise<Reply<"send">> {
  const files = await toWire(input.files);
  const hasExtraImages = input.extraImages && Object.keys(input.extraImages).length > 0;
  return send({ type: "send", meta: buildMeta(input), files, extraImages: hasExtraImages ? input.extraImages : undefined });
}

// The screenshot must not contain the Firca UI itself; pins stay visible on purpose.
export async function withHiddenUi<T>(hide: (hidden: boolean) => void, run: () => Promise<T>): Promise<T> {
  hide(true);
  try {
    await nextFrames(2);
    return await run();
  } finally {
    hide(false);
  }
}

export type SendResult = { ok: true; reply: ReplyBodies["send"] } | { ok: false; message: string };

export function toResult(reply: Reply<"send">): SendResult {
  if (!reply.ok) return { ok: false, message: errorText(reply.error) };
  return { ok: true, reply };
}
