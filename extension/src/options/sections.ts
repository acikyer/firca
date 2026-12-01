import type { LanguagePreference } from "../i18n";
import { t } from "../i18n";
import type { SiteRule } from "../contract";
import { hostMissingCard } from "../pages/hostMissing";
import { button, el } from "../ui/dom";

export type HostState = { state: "running"; version: string } | { state: "missing" } | { state: "unreachable" };

export function pageHeader(): HTMLElement {
  const top = el("div", "frc-popup-top frc-options-top");
  const logo = el("img");
  logo.src = chrome.runtime.getURL("icons/firca-isaret.svg");
  logo.width = 28;
  logo.height = 28;
  logo.alt = "";
  const text = el("div", "frc-grow");
  text.append(el("div", "name", t("settings.title")), el("p", "frc-note", t("settings.subtitle")));
  top.append(logo, text);
  return top;
}

export function section(): HTMLElement {
  return el("div", "frc-section");
}

export function languageSection(current: LanguagePreference, onChange: (next: LanguagePreference) => void): HTMLElement {
  const box = section();
  const label = el("label", "frc-section-title", t("settings.language_label"));
  label.htmlFor = "language";
  const select = el("select", "frc-select");
  select.id = "language";
  const options: readonly (readonly [LanguagePreference, string])[] = [
    ["auto", t("settings.language_auto")],
    ["tr", "Türkçe"],
    ["en", "English"],
  ];
  for (const [value, text] of options) {
    const option = el("option", "", text);
    option.value = value;
    option.selected = value === current;
    select.append(option);
  }
  select.addEventListener("change", () => onChange(select.value as LanguagePreference));
  box.append(label, select);
  return box;
}

function ruleCard(rule: SiteRule, onRemove: (rule: SiteRule) => Promise<boolean>): HTMLElement {
  const card = el("div", "frc-rule");
  const info = el("div", "frc-rule-info");
  info.append(el("div", "frc-rule-pattern", rule.pattern), el("div", "frc-rule-target", rule.agent ?? rule.folder ?? rule.space ?? ""));
  const remove = button("frc-btn ghost", t("settings.rule_remove"));
  remove.addEventListener("click", () => {
    remove.disabled = true;
    void onRemove(rule).then((removed) => {
      if (removed) return;
      remove.disabled = false;
      remove.title = t("settings.rule_remove_failed");
      info.append(el("div", "frc-rule-error", t("settings.rule_remove_failed")));
    });
  });
  card.append(info, remove);
  return card;
}

export function rulesSection(rules: readonly SiteRule[] | null, onRemove: (rule: SiteRule) => Promise<boolean>): HTMLElement {
  const box = section();
  const list = el("div", "frc-rule-list");
  if (rules === null) list.append(el("p", "frc-note", t("settings.rules_failed")));
  else if (rules.length === 0) list.append(el("p", "frc-note", t("settings.rules_empty")));
  else list.append(...rules.map((rule) => ruleCard(rule, onRemove)));
  box.append(el("h2", "frc-section-title", t("settings.rules_title")), list);
  return box;
}

export function hostSection(host: HostState): HTMLElement {
  const box = section();
  box.append(el("h2", "frc-section-title", t("settings.host_title")));
  if (host.state === "missing") box.append(hostMissingCard());
  else if (host.state === "unreachable") box.append(el("p", "frc-warning", t("settings.host_unreachable")));
  else box.append(el("p", "frc-note", t("settings.host_running", { version: host.version })));
  return box;
}
