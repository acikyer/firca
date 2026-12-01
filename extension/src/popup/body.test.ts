import { beforeEach, describe, expect, it, vi } from "vitest";
import { setLanguage } from "../i18n";
import { popupBody } from "./body";
import type { PopupData } from "./model";
import type { PopupActions } from "./sections";

const data = (over: Partial<PopupData> = {}): PopupData => ({
  tabId: 1, url: "https://a.test/p", supported: true, picking: false, shortcut: "Alt+Shift+F",
  counts: { pending: 0, started: 0, done: 0 }, agents: [], focused: null, agentError: null,
  target: "auto", pinsVisible: true, showDone: false, attachErrors: true, ...over,
});
const noop = async (): Promise<void> => undefined;
const actions: PopupActions = {
  setPicker: noop, setPinsVisible: noop, setShowDone: noop, setAttachErrors: noop, setTarget: noop,
  pinSite: async () => true, openInHerdr: async () => true, clearDone: noop, openSettings: () => undefined,
};

describe("popup body", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "tr" }, runtime: { getURL: (p: string) => p } });
    setLanguage("tr");
  });

  it("puts the install card first when the local program is missing", () => {
    const body = popupBody(data({ agentError: "host_missing" }), actions);
    expect(body.firstElementChild?.classList.contains("frc-host-missing")).toBe(true);
    expect(body.querySelectorAll(".frc-host-missing")).toHaveLength(1);
  });

  it("starts with the toggles card when the host is present", () => {
    const body = popupBody(data(), actions);
    expect(body.querySelector(".frc-host-missing")).toBeNull();
    expect(body.firstElementChild?.querySelector(".frc-switch")).not.toBeNull();
  });
});
