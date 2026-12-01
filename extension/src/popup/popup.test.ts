import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Agent } from "../contract";
import { setLanguage } from "../i18n";
import { type PopupData } from "./model";
import { agentCard, counters, header, hostCard, notices, togglesCard, type PopupActions } from "./sections";

const agent: Agent = { address: "t5", app: "omp", status: "idle", name: null, space: "sp1", space_name: "Y", folder: "D:\\p", machine: null, focused: true, local: true };

const data = (over: Partial<PopupData> = {}): PopupData => ({
  tabId: 1, url: "https://a.test/p", supported: true, picking: false, shortcut: "Alt+Shift+F",
  counts: { pending: 2, started: 1, done: 3 }, agents: [agent], focused: "t5", agentError: null,
  target: "auto", pinsVisible: true, showDone: false, attachErrors: true, ...over,
});

function actions(): PopupActions & { calls: string[] } {
  const calls: string[] = [];
  return {
    calls,
    setPicker: async (open) => void calls.push(`picker:${open}`),
    setPinsVisible: async (v) => void calls.push(`pins:${v}`),
    setShowDone: async (v) => void calls.push(`done:${v}`),
    setAttachErrors: async (v) => void calls.push(`errors:${v}`),
    setTarget: async (a) => void calls.push(`target:${a}`),
    pinSite: async () => (calls.push("pin"), true),
    openInHerdr: async (a) => (calls.push(`open:${a}`), true),
    clearDone: async () => void calls.push("clear"),
    openSettings: () => void calls.push("settings"),
  };
}

describe("popup sections", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "tr" }, runtime: { getURL: (p: string) => p } });
    setLanguage("tr");
  });
  afterEach(() => vi.unstubAllGlobals());

  it("renders the status chip for each connection state", () => {
    expect(header("picking").querySelector(".frc-chip.blue")?.textContent).toBe("Seçim açık");
    expect(header("connected").querySelector(".frc-chip.green")?.textContent).toBe("Herdr bağlı");
    expect(header("herdr_offline").querySelector(".frc-chip.amber")?.textContent).toBe("Herdr kapalı");
    expect(header("host_missing").querySelector(".frc-chip.red")?.textContent).toBe("Yerel program kurulu değil");
  });

  it("shows the install card with the README link when the host is missing", () => {
    const [card] = hostCard(data({ agentError: "host_missing" }));
    expect(card?.querySelector("a")?.href).toBe("https://github.com/acikyer/firca#install");
    expect(card?.textContent).toContain("Yerel program kurulu değil");
    expect(hostCard(data({ agentError: "connection" }))).toEqual([]);
    expect(hostCard(data())).toEqual([]);
  });

  it("warns about Herdr only for a connection error", () => {
    const warn = (error: PopupData["agentError"]) => notices(data({ agentError: error })).map((n) => n.textContent);
    expect(warn("connection")).toEqual(["Herdr köprüsüne ulaşılamıyor. Herdr'ın açık olduğundan emin ol."]);
    expect(warn("host_missing")).toEqual([]);
    expect(warn("server")).toEqual([]);
    expect(warn(null)).toEqual([]);
  });

  it("warns about an unassigned shortcut and an internal page", () => {
    const texts = notices(data({ shortcut: "", supported: false })).map((n) => n.textContent);
    expect(texts).toEqual(["Kısayol atanmamış (chrome://extensions/shortcuts).", "Tarayıcı iç sayfalarında Fırça kullanılamaz."]);
  });

  it("disables the picker switch on unsupported pages and reports toggles", () => {
    const a = actions();
    const off = togglesCard(data({ supported: false }), a).querySelectorAll<HTMLButtonElement>(".frc-switch");
    expect(off[0]?.disabled).toBe(true);
    const on = togglesCard(data({ picking: true }), a);
    const switches = on.querySelectorAll<HTMLButtonElement>(".frc-switch");
    expect(switches[0]?.getAttribute("aria-checked")).toBe("true");
    expect(switches[2]?.getAttribute("aria-checked")).toBe("false");
    switches[0]?.click();
    switches[1]?.click();
    switches[2]?.click();
    switches[3]?.click();
    expect(a.calls).toEqual(["picker:false", "pins:false", "done:true", "errors:false"]);
  });

  it("enables pin only for a concrete agent and opens the focused agent on auto", () => {
    const a = actions();
    const auto = agentCard(data(), a);
    const [pin, open] = auto.querySelectorAll<HTMLButtonElement>(".frc-pair button");
    expect(pin?.disabled).toBe(true);
    expect(open?.disabled).toBe(false);
    open?.click();
    expect(a.calls).toEqual(["open:t5"]);
    const chosen = agentCard(data({ target: "t5" }), a).querySelectorAll<HTMLButtonElement>(".frc-pair button");
    expect(chosen[0]?.disabled).toBe(false);
  });

  it("disables open without any target and pin without a page address", () => {
    const none = agentCard(data({ agents: [], focused: null }), actions()).querySelectorAll<HTMLButtonElement>(".frc-pair button");
    expect(none[1]?.disabled).toBe(true);
    const internal = agentCard(data({ target: "t5", url: null }), actions()).querySelectorAll<HTMLButtonElement>(".frc-pair button");
    expect(internal[0]?.disabled).toBe(true);
  });

  it("prints the three counters", () => {
    const values = [...counters({ pending: 2, started: 1, done: 3 }).querySelectorAll("b")].map((b) => b.textContent);
    expect(values).toEqual(["2", "1", "3"]);
  });
});

