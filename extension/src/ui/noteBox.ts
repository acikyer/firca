import { t } from "../i18n";
import { MAX_EXTRA_ITEMS, MAX_NOTE, sendOne } from "./sendActions";
import { createAgentRow } from "./agentRow";
import { el, iconButton, labeledButton } from "./dom";
import { createErrorsChip } from "./errorsChip";
import { createFileList } from "./fileList";
import { fillHint } from "./hint";
import { ICONS } from "./icons";
import { createRelatedList } from "./relatedList";
import type { Shell } from "./boxShell";
import type { LocalPin, UiContext } from "./types";

const LIMIT_WARNING = 1800;

export interface NoteBox {
  field: HTMLTextAreaElement;
  root: HTMLElement;
  refreshRelated(): void;
}

interface Fields {
  field: HTMLTextAreaElement;
  counter: HTMLElement;
  hint: HTMLElement;
  send: HTMLButtonElement;
  error: HTMLElement;
}

function buildField(pin: LocalPin): { wrap: HTMLElement; field: HTMLTextAreaElement; counter: HTMLElement } {
  const wrap = el("div", "frc-field-wrap");
  const field = el("textarea", "frc-field");
  field.maxLength = MAX_NOTE;
  field.placeholder = t("note.placeholder");
  field.setAttribute("aria-label", t("note.aria_label"));
  field.value = pin.note;
  const counter = el("span", "frc-counter");
  wrap.append(field, counter);
  return { wrap, field, counter };
}

function refreshFields(fields: Fields): void {
  const length = fields.field.value.length;
  fields.counter.textContent = `${length} / ${MAX_NOTE}`;
  fields.counter.classList.toggle("is-limit", length >= LIMIT_WARNING);
  const empty = fields.field.value.trim().length === 0;
  fields.send.disabled = empty;
  fields.send.classList.toggle("is-inactive", empty);
  fillHint(fields.hint, empty ? t("note.hint_empty") : t("note.hint_typing"));
}

function bindDrop(shell: HTMLElement, add: (files: FileList | null | undefined) => void): void {
  shell.addEventListener("dragover", (event) => {
    event.preventDefault();
    shell.classList.add("is-dragover");
  });
  shell.addEventListener("dragleave", () => shell.classList.remove("is-dragover"));
  shell.addEventListener("drop", (event) => {
    event.preventDefault();
    shell.classList.remove("is-dragover");
    add(event.dataTransfer?.files);
  });
}

function bindPaste(root: HTMLElement, add: (files: File[]) => void): void {
  let count = 0;
  root.addEventListener("paste", (event) => {
    const items = event.clipboardData?.items;
    if (!items) return;
    const pasted: File[] = [];
    for (const item of items) {
      if (item.kind !== "file" || !item.type.startsWith("image/")) continue;
      const raw = item.getAsFile();
      if (!raw) continue;
      count += 1;
      const ext = raw.type.split("/")[1]?.replace("jpeg", "jpg") || "png";
      const named = !raw.name || raw.name === "image.png" ? new File([raw], `pano-${count}.${ext}`, { type: raw.type }) : raw;
      pasted.push(named);
    }
    if (pasted.length === 0) return;
    event.preventDefault();
    add(pasted);
  });
}

function bindSubmit(field: HTMLTextAreaElement, submit: () => void): void {
  field.addEventListener("keydown", (event) => {
    if (event.isComposing || event.keyCode === 229) return;
    if (event.key !== "Enter" || event.shiftKey) return;
    event.preventDefault();
    submit();
  });
}

interface BoxParts {
  ctx: UiContext;
  pin: LocalPin;
  shell: Shell;
  fields: Fields;
  files: ReturnType<typeof createFileList>;
  agent: ReturnType<typeof createAgentRow>;
  errorsChip: ReturnType<typeof createErrorsChip>;
  picker: HTMLInputElement;
  attach: HTMLButtonElement;
  queue: HTMLButtonElement;
  showError(text: string | null): void;
}

function bindBox(parts: BoxParts): void {
  const { ctx, pin, shell, fields, files, agent, errorsChip, picker, attach, queue, showError } = parts;
  const { field, send, error } = fields;
  const submit = async (): Promise<void> => {
    const text = field.value;
    if (text.trim().length === 0) return;
    pin.note = text;
    send.disabled = true;
    send.textContent = t("button.sending");
    const problem = await sendOne(ctx, pin, agent.value(), errorsChip.enabled());
    if (problem === null) return;
    showError(problem);
    send.replaceChildren();
    send.append(...labeledButton("", ICONS.send, t("button.send")).childNodes);
    refreshFields(fields);
  };

  attach.addEventListener("click", () => picker.click());
  picker.addEventListener("change", () => {
    files.add(picker.files ? [...picker.files] : []);
    picker.value = "";
  });
  bindDrop(shell.root, (list) => files.add(list ? [...list] : []));
  bindPaste(shell.root, (pasted) => files.add(pasted));
  field.addEventListener("input", () => {
    pin.note = field.value;
    if (error.textContent) showError(null);
    refreshFields(fields);
  });
  bindSubmit(field, () => void submit());
  send.addEventListener("click", () => void submit());
  queue.addEventListener("click", () => {
    pin.note = field.value;
    ctx.boxes.close(true, false);
    ctx.onQueued();
  });

}

function buildReferenceTools(
  ctx: UiContext,
  pin: LocalPin,
  field: HTMLTextAreaElement,
  errorsChip: ReturnType<typeof createErrorsChip>,
): { related: ReturnType<typeof createRelatedList>; tools: HTMLElement; refreshRef(): void } {
  const refBtn = labeledButton("frc-ref-btn", ICONS.reference, t("button.add_reference"));
  const tabRefBtn = labeledButton("frc-ref-btn", ICONS.otherTab, t("button.add_reference_tab"));
  const refreshRef = (): void => {
    const full = pin.related.length >= MAX_EXTRA_ITEMS;
    refBtn.disabled = full;
    tabRefBtn.disabled = full;
  };
  const related = createRelatedList(ctx, pin, refreshRef);
  const onRefAdded = (): void => {
    related.render();
    refreshRef();
    field.focus();
  };
  refBtn.addEventListener("click", () => ctx.startReferencePick(pin, onRefAdded));
  tabRefBtn.addEventListener("click", () => ctx.startCrossTabReferencePick(pin, onRefAdded));
  const tools = el("div", "frc-box-tools");
  tools.append(refBtn, tabRefBtn, errorsChip.chip);
  return { related, tools, refreshRef };
}

export function buildNoteBox(ctx: UiContext, pin: LocalPin, shell: Shell, isAlive: () => boolean): NoteBox {
  const trash = iconButton(ICONS.trash, t("button.dismiss_pin"), true);
  trash.addEventListener("click", () => {
    ctx.removeLocal(pin);
    ctx.toast.show(t("toast.pin_dismissed"), 1800);
  });
  shell.top.insertBefore(trash, shell.closeButton);

  const { wrap, field, counter } = buildField(pin);
  const error = el("p", "frc-error");
  error.hidden = true;
  const showError = (text: string | null): void => {
    error.hidden = text === null;
    error.textContent = text ?? "";
  };
  const files = createFileList(pin, showError);
  const agent = createAgentRow(ctx, isAlive);
  const errorsChip = createErrorsChip(ctx);
  const { related, tools, refreshRef } = buildReferenceTools(ctx, pin, field, errorsChip);
  const picker = el("input");
  picker.type = "file";
  picker.multiple = true;
  picker.accept = "image/png,image/jpeg,image/webp,image/gif,.pdf,.txt,.json";
  picker.hidden = true;
  picker.tabIndex = -1;
  const bottom = el("div", "frc-box-bottom");
  const hint = el("div", "frc-hint");
  const attach = iconButton(ICONS.file, t("button.attach_file"));
  const queue = labeledButton("frc-btn secondary", ICONS.plus, t("button.queue"));
  const send = labeledButton("frc-btn primary", ICONS.send, t("button.send"));
  bottom.append(hint, attach, queue, send);
  const fields: Fields = { field, counter, hint, send, error };
  bindBox({ ctx, pin, shell, fields, files, agent, errorsChip, picker, attach, queue, showError });

  shell.root.append(related.root, wrap, error, files.root, agent.row, tools, picker, bottom);
  related.render();
  refreshRef();
  files.render();
  refreshFields(fields);
  return {
    field,
    root: shell.root,
    refreshRelated: () => {
      related.render();
      refreshRef();
    },
  };
}

