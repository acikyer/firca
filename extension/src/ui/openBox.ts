import { buildNoteBox } from "./noteBox";
import { createShell } from "./boxShell";
import { buildRemoteCard } from "./remoteCard";
import { copyPrompt } from "./sendActions";
import type { TargetRect } from "./boxHost";
import { currentView } from "./stage";
import { isOutside } from "./position";
import type { Selector } from "../contract";
import type { LocalPin, RemotePin, UiContext } from "./types";

function targetRect(element: Element | null, selector: Selector): TargetRect | null {
  const view = currentView();
  if (element) {
    const rect = element.getBoundingClientRect();
    return { left: rect.left - view.offsetX - 3, top: rect.top - view.offsetY - 3, width: rect.width + 6, height: rect.height + 6 };
  }
  if (selector.tag !== "area") return null;
  const p = selector.position;
  return { left: p.x - window.scrollX - view.offsetX, top: p.y - window.scrollY - view.offsetY, width: p.width, height: p.height };
}

export interface OpenLocalHandle {
  pin: LocalPin;
  refreshRelated(): void;
}

export function openLocal(ctx: UiContext, pin: LocalPin, onClosed?: () => void): OpenLocalHandle {
  let alive = true;
  const shell = createShell(pin.selector, ctx.stage.announce, ctx.stage.focused);
  const { field, refreshRelated } = buildNoteBox(ctx, pin, shell, () => alive);
  shell.closeButton.addEventListener("click", () => ctx.boxes.close(true));
  ctx.boxes.open({
    shell: shell.root,
    handle: shell.top,
    anchor: pin.button,
    target: () => targetRect(pin.element, pin.selector),
    offscreen: () => Boolean(pin.element && isOutside(pin.element.getBoundingClientRect(), currentView())),
    focus: () => field.focus(),
    onClose(save, deleteIfEmpty) {
      alive = false;
      onClosed?.();
      if (!save) return pin.button;
      pin.note = field.value;
      if (deleteIfEmpty && pin.note.trim().length === 0 && pin.files.length === 0 && pin.related.length === 0) {
        ctx.removeLocal(pin);
        return undefined;
      }
      return pin.button;
    },
  });
  return { pin, refreshRelated };
}

export function openRemote(ctx: UiContext, remote: RemotePin): void {
  ctx.markRead(remote.pin.id);
  if (ctx.prompts.has(remote.pin.id)) void copyPrompt(ctx, remote.pin.id);
  const shell = createShell(remote.selector, ctx.stage.announce, ctx.stage.focused);
  const close = buildRemoteCard(ctx, remote, shell);
  shell.closeButton.addEventListener("click", () => ctx.boxes.close(false));
  ctx.boxes.open({
    shell: shell.root,
    handle: shell.top,
    anchor: remote.button,
    target: () => null,
    focus: () => close.focus(),
    onClose: () => remote.button,
  });
}
