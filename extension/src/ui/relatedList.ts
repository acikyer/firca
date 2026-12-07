import { t } from "../i18n";
import { button, el } from "./dom";
import type { LocalPin, RelatedItem, UiContext } from "./types";

export interface RelatedList {
  root: HTMLElement;
  render(): void;
}

function shortPath(item: RelatedItem): string {
  const tail = item.selector.path.slice(-2);
  const path = tail.length > 0 ? tail.join(" › ") : item.selector.name;
  if (!item.url) return path;
  try {
    return `${new URL(item.url).hostname} · ${path}`;
  } catch {
    return path;
  }
}

export function createRelatedList(ctx: UiContext, pin: LocalPin, onChanged: () => void): RelatedList {
  const root = el("div", "frc-related");
  root.hidden = true;

  const render = (): void => {
    root.replaceChildren();
    root.hidden = pin.related.length === 0;
    let targetIndex = 2;
    for (const item of pin.related) {
      const chip = el("span", "frc-related-chip");
      chip.dataset.role = item.role;
      const label = item.role === "reference" ? t("note.role_reference") : t("note.role_target", { n: targetIndex++ });
      const tag = el("span", "frc-related-tag", label);
      const path = el("span", "frc-related-path", shortPath(item));
      path.title = item.selector.path.join(" › ");
      const remove = button("", "×");
      remove.setAttribute("aria-label", t("button.remove_related"));
      remove.addEventListener("click", () => {
        ctx.removeRelated(pin, item.key);
        render();
        onChanged();
      });
      chip.append(tag, path, remove);
      root.append(chip);
    }
  };

  return { root, render };
}
