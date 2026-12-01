import { t } from "../i18n";
import { button, el, iconNode } from "./dom";
import { ICONS } from "./icons";
import type { UiContext } from "./types";

export interface ErrorsChip {
  chip: HTMLButtonElement;
  enabled(): boolean;
}

export function createErrorsChip(ctx: UiContext): ErrorsChip {
  const chip = button("frc-errors-chip");
  const errors = ctx.services.pageErrors();
  chip.hidden = errors.length === 0;
  if (errors.length > 0) {
    chip.append(iconNode(ICONS.warning), el("span", "", t("note.include_errors", { n: errors.length })));
    void ctx.services.readAttachErrors().then((on) => chip.classList.toggle("is-active", on));
    chip.addEventListener("click", () => {
      const next = !chip.classList.contains("is-active");
      chip.classList.toggle("is-active", next);
      void ctx.services.writeAttachErrors(next);
    });
  }
  return { chip, enabled: () => !chip.hidden && chip.classList.contains("is-active") };
}
