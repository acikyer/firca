import { en, type MessageKey } from "./i18n/en";
import { tr } from "./i18n/tr";

export type Language = "tr" | "en";
export type LanguagePreference = "auto" | Language;
export type { MessageKey };

export const LANGUAGE_STORAGE_KEY = "language";

let active: Language | null = null;

function browserLanguage(): Language {
  const ui = chrome.i18n.getUILanguage();
  return ui.toLowerCase().startsWith("tr") ? "tr" : "en";
}

export function isLanguagePreference(value: unknown): value is LanguagePreference {
  return value === "auto" || value === "tr" || value === "en";
}

export function setLanguage(preference: LanguagePreference): Language {
  active = preference === "auto" ? browserLanguage() : preference;
  return active;
}

export function currentLanguage(): Language {
  active ??= browserLanguage();
  return active;
}

export async function loadLanguage(): Promise<Language> {
  const stored = (await chrome.storage.local.get(LANGUAGE_STORAGE_KEY))[LANGUAGE_STORAGE_KEY];
  return setLanguage(isLanguagePreference(stored) ? stored : "auto");
}

export function t(key: MessageKey, vars: Record<string, string | number> = {}): string {
  const text = currentLanguage() === "tr" ? tr[key] : en[key];
  return text.replace(/\{(\w+)\}/g, (_all, name: string) => String(vars[name] ?? ""));
}
