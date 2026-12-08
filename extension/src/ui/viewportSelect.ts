import { t } from "../i18n";
import { VIEWPORT_PRESETS, type ViewportGroup } from "../viewportPresets";

export const RESET_VALUE = "__reset__";

const GROUPS: ReadonlyArray<{ id: ViewportGroup; labelKey: "viewport.group_mobile" | "viewport.group_tablet" | "viewport.group_desktop" }> = [
  { id: "mobile", labelKey: "viewport.group_mobile" },
  { id: "tablet", labelKey: "viewport.group_tablet" },
  { id: "desktop", labelKey: "viewport.group_desktop" },
];

export function fillViewportSelect(select: HTMLSelectElement, includeReset: boolean): void {
  select.replaceChildren();
  const placeholder = document.createElement("option");
  placeholder.value = "";
  placeholder.textContent = t("viewport.label");
  select.append(placeholder);
  for (const group of GROUPS) {
    const optgroup = document.createElement("optgroup");
    optgroup.label = t(group.labelKey);
    for (const preset of VIEWPORT_PRESETS) {
      if (preset.group !== group.id) continue;
      const option = document.createElement("option");
      option.value = preset.id;
      option.textContent = t(preset.labelKey);
      optgroup.append(option);
    }
    select.append(optgroup);
  }
  if (includeReset) {
    const reset = document.createElement("option");
    reset.value = RESET_VALUE;
    reset.textContent = t("viewport.reset");
    select.append(reset);
  }
  select.value = "";
}
