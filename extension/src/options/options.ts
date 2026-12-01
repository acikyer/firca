import { type LanguagePreference, loadLanguage, readLanguagePreference, t, writeLanguagePreference } from "../i18n";
import { loadHost, loadRules, removeRule } from "./host";
import { pageRoot } from "../pages/widgets";
import { el } from "../ui/dom";
import { loadFonts } from "../ui/fonts";
import { hostSection, languageSection, pageHeader, rulesSection } from "./sections";

const root = pageRoot();

async function render(): Promise<void> {
  const [preference, rules, host] = await Promise.all([readLanguagePreference(), loadRules(), loadHost()]);
  const changeLanguage = async (next: LanguagePreference): Promise<void> => {
    await writeLanguagePreference(next);
    await render();
  };
  const card = el("div", "frc-popup frc-options");
  card.append(
    pageHeader(),
    languageSection(preference, (next) => void changeLanguage(next)),
    rulesSection(rules, (rule) => removeRule(rule, render)),
    hostSection(host),
  );
  root.replaceChildren(card);
  document.title = t("settings.title");
}

async function start(): Promise<void> {
  await Promise.all([loadLanguage(), loadFonts()]);
  await render();
}

void start();
