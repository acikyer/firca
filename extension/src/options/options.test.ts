import { beforeEach, describe, expect, it, vi } from "vitest";
import type { SiteRule } from "../contract";
import { setLanguage } from "../i18n";
import { hostSection, languageSection, rulesSection } from "./sections";

const rule: SiteRule = { id: "r1", pattern: "https://a.test/*", agent: "t5", space: null, folder: null, created_at: 1 };

describe("options sections", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "tr" }, runtime: { getURL: (p: string) => p } });
    setLanguage("tr");
  });

  it("shows the empty text without rules and the failure text when loading failed", () => {
    expect(rulesSection([], async () => true).textContent).toContain("Henüz site kuralı yok");
    expect(rulesSection(null, async () => true).textContent).toContain("Site kuralları yüklenemedi");
  });

  it("lists a rule and removes it through the callback", () => {
    const remove = vi.fn(async () => true);
    const box = rulesSection([rule], remove);
    expect(box.querySelector(".frc-rule-pattern")?.textContent).toBe("https://a.test/*");
    expect(box.querySelector(".frc-rule-target")?.textContent).toBe("t5");
    box.querySelector("button")?.click();
    expect(remove).toHaveBeenCalledWith(rule);
  });

  it("re-enables the button and reports a failed removal", async () => {
    const box = rulesSection([rule], async () => false);
    const button = box.querySelector("button");
    button?.click();
    await Promise.resolve();
    await Promise.resolve();
    expect(button?.disabled).toBe(false);
    expect(box.querySelector(".frc-rule-error")?.textContent).toBe("Kural silinemedi.");
  });

  it("offers auto, Turkish and English and reports the choice", () => {
    const onChange = vi.fn();
    const select = languageSection("tr", onChange).querySelector("select")!;
    expect([...select.options].map((o) => o.value)).toEqual(["auto", "tr", "en"]);
    expect(select.value).toBe("tr");
    select.value = "en";
    select.dispatchEvent(new Event("change"));
    expect(onChange).toHaveBeenCalledWith("en");
  });

  it("shows the version, the install card or the offline warning", () => {
    expect(hostSection({ state: "running", version: "1.2.3" }).textContent).toContain("sürüm 1.2.3");
    expect(hostSection({ state: "missing" }).querySelector("a")?.href).toBe("https://github.com/acikyer/firca#install-for-developers");
    expect(hostSection({ state: "unreachable" }).querySelector(".frc-warning")?.textContent).toBe("Yerel program yanıt vermiyor.");
  });
});
