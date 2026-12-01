import { beforeEach, describe, expect, it, vi } from "vitest";
import { en } from "./i18n/en";
import { tr } from "./i18n/tr";
import { currentLanguage, loadLanguage, setLanguage, t } from "./i18n";

function stubBrowser(ui: string, stored?: unknown): void {
  vi.stubGlobal("chrome", {
    i18n: { getUILanguage: () => ui },
    storage: { local: { get: async () => (stored === undefined ? {} : { language: stored }) } },
  });
}

describe("i18n", () => {
  beforeEach(() => stubBrowser("en-US"));

  it("keeps the same keys in both dictionaries and fills every value", () => {
    expect(Object.keys(tr).sort()).toEqual(Object.keys(en).sort());
    for (const value of [...Object.values(en), ...Object.values(tr)]) expect(value.length).toBeGreaterThan(0);
  });

  it("uses the same placeholders in both languages", () => {
    const names = (text: string) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
    for (const key of Object.keys(en) as (keyof typeof en)[]) expect(names(tr[key])).toEqual(names(en[key]));
  });

  it("resolves auto to Turkish only for tr* browser languages", () => {
    stubBrowser("tr-TR");
    expect(setLanguage("auto")).toBe("tr");
    stubBrowser("de");
    expect(setLanguage("auto")).toBe("en");
  });

  it("honours an explicit language and substitutes placeholders", () => {
    setLanguage("tr");
    expect(t("toast.sent_to", { agent: "claude" })).toBe("Gönderildi → claude");
    expect(t("app.name")).toBe("Fırça");
    setLanguage("en");
    expect(t("hud.send_all", { n: 3 })).toBe("Send all (3)");
    expect(t("app.name")).toBe("Firca");
  });

  it("carries the host-missing and copied texts", () => {
    setLanguage("en");
    expect(t("popup.host_missing_title")).toBe("Local program not installed");
    expect(t("toast.copied")).toBe("Copied to clipboard: paste it into your agent");
    setLanguage("tr");
    expect(t("popup.host_missing_body")).toBe("firca-host'u kurup firca-host install çalıştır.");
  });

  it("loads the stored preference and falls back to auto on junk", async () => {
    stubBrowser("en", "tr");
    expect(await loadLanguage()).toBe("tr");
    stubBrowser("tr", "klingon");
    expect(await loadLanguage()).toBe("tr");
    expect(currentLanguage()).toBe("tr");
  });
});
