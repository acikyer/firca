import { MAX_ATTACHMENTS } from "../attachments";
import type { ExtraItem, ReplyBodies, WireFile } from "../contract";
import { t } from "../i18n";
import { AUTO_AGENT } from "../settings";
import { submitRequest, toResult, withHiddenUi } from "./sendFlow";
import { findElement, writePosition } from "./position";
import type { LocalPin, RemotePin, UiContext } from "./types";

export const MAX_NOTE = 2000;
export const MAX_EXTRA_ITEMS = 10;

function toTarget(value: string | undefined): string | undefined {
  return value === undefined || value === AUTO_AGENT || value === "" ? undefined : value;
}

function collectExtras(pins: readonly LocalPin[], includeSiblingPins: boolean): { extras: ExtraItem[]; extraImages: Record<number, WireFile> } {
  const extras: ExtraItem[] = [];
  const extraImages: Record<number, WireFile> = {};
  const pushRelated = (pin: LocalPin): void => {
    for (const item of pin.related) {
      if (extras.length >= MAX_EXTRA_ITEMS) return;
      const idx = extras.length;
      extras.push({
        role: item.role === "reference" ? "reference" : undefined,
        url: item.url,
        selector: item.selector,
      });
      if (item.image) extraImages[idx] = item.image;
    }
  };
  const first = pins[0];
  if (first) pushRelated(first);
  if (includeSiblingPins) {
    for (const pin of pins.slice(1)) {
      if (extras.length >= MAX_EXTRA_ITEMS) break;
      extras.push({ note: pin.note.trim() || undefined, selector: pin.selector });
      pushRelated(pin);
    }
  }
  return { extras, extraImages };
}

async function collectErrors(ctx: UiContext): Promise<string[]> {
  return (await ctx.services.readAttachErrors()) ? ctx.services.pageErrors() : [];
}

export function successToast(ctx: UiContext, reply: ReplyBodies["send"]): void {
  if (reply.status === "undelivered") {
    if (reply.copied) {
      ctx.toast.show(t("toast.copied"), 3200);
      return;
    }
    if (reply.prompt) ctx.prompts.set(reply.id, reply.prompt);
    ctx.toast.show(t("status.failed"), 6000, { label: t("button.copy_prompt"), run: () => void copyPrompt(ctx, reply.id) });
    return;
  }
  ctx.toast.show(reply.agent ? t("toast.sent_to", { agent: reply.agent }) : t("toast.sent"));
}

// The retry runs inside a click, the only moment the page may write to the clipboard.
export async function copyPrompt(ctx: UiContext, id: string): Promise<boolean> {
  const prompt = ctx.prompts.get(id);
  if (prompt === undefined) return false;
  if (await ctx.services.copy(prompt)) {
    ctx.prompts.delete(id);
    ctx.toast.show(t("toast.copied"), 3200);
    return true;
  }
  ctx.toast.show(t("toast.copy_failed"), 3200);
  return false;
}

function refreshPositions(pins: readonly LocalPin[]): void {
  for (const pin of pins) {
    if (pin.element?.isConnected) writePosition(pin.element, pin.selector);
    for (const item of pin.related) if (item.element?.isConnected) writePosition(item.element, item.selector);
  }
}

export async function sendOne(ctx: UiContext, pin: LocalPin, agent: string, withErrors: boolean): Promise<string | null> {
  refreshPositions([pin]);
  const { extras, extraImages } = collectExtras([pin], false);
  const result = await withHiddenUi(ctx.hideUi, async () =>
    toResult(
      await submitRequest(ctx.services.send, {
        note: pin.note,
        selector: pin.selector,
        extraItems: extras.length > 0 ? extras : undefined,
        extraImages,
        files: pin.files,
        agent: toTarget(agent),
        errors: withErrors ? ctx.services.pageErrors() : [],
      }),
    ),
  );
  if (!result.ok) return result.message;
  ctx.removeLocal(pin);
  successToast(ctx, result.reply);
  ctx.services.refresh();
  return null;
}

export function primaryNote(pins: readonly LocalPin[]): { primary: LocalPin; note: string } | null {
  const primary = pins[0];
  const firstFilled = pins.find((pin) => pin.note.trim().length > 0);
  if (!primary || !firstFilled) return null;
  return { primary, note: primary.note.trim() ? primary.note : firstFilled.note };
}

export async function sendBatch(ctx: UiContext, pins: readonly LocalPin[], note: string): Promise<string | null> {
  refreshPositions(pins);
  const primary = pins[0];
  if (!primary) return null;
  const { extras, extraImages } = collectExtras(pins, true);
  const errors = await collectErrors(ctx);
  const agent = toTarget(await ctx.services.readTarget());
  const result = await withHiddenUi(ctx.hideUi, async () =>
    toResult(
      await submitRequest(ctx.services.send, {
        note,
        selector: primary.selector,
        extraItems: extras,
        extraImages,
        files: pins.flatMap((pin) => pin.files).slice(0, MAX_ATTACHMENTS),
        agent,
        errors,
      }),
    ),
  );
  if (!result.ok) return result.message;
  for (const pin of pins) ctx.removeLocal(pin);
  successToast(ctx, result.reply);
  ctx.services.refresh();
  return null;
}

export async function sendAllLocals(ctx: UiContext, openFirst: (pin: LocalPin) => void): Promise<boolean> {
  const pins = ctx.localPins();
  const chosen = primaryNote(pins);
  if (!chosen) {
    ctx.toast.show(t("error.empty_note"));
    const first = pins[0];
    if (first && !ctx.boxes.isOpen()) openFirst(first);
    return false;
  }
  if (pins.some((pin) => pin.note.length > MAX_NOTE)) {
    ctx.toast.show(t("error.note_too_long"));
    return false;
  }
  const problem = await sendBatch(ctx, pins, chosen.note);
  if (problem === null) ctx.boxes.close(false);
  else ctx.toast.show(problem, 3200);
  return true;
}

export async function sendFollowUp(ctx: UiContext, remote: RemotePin, text: string): Promise<string | null> {
  const element = findElement(remote.selector);
  if (element?.isConnected) writePosition(element, remote.selector);
  const result = await withHiddenUi(ctx.hideUi, async () =>
    toResult(
      await submitRequest(ctx.services.send, {
        note: text,
        selector: remote.selector,
        files: [],
        agent: remote.pin.agent ?? undefined,
        errors: await collectErrors(ctx),
      }),
    ),
  );
  if (!result.ok) return result.message;
  successToast(ctx, result.reply);
  ctx.services.refresh();
  return null;
}
