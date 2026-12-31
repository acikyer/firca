import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Agent } from "../contract";
import { setLanguage } from "../i18n";
import { agentLabel, fillAgentOptions } from "./agentPicker";

const local: Agent = {
  address: "t5", app: "omp", status: "idle", name: null, space: "sp1", space_name: "Yonetim",
  folder: "D:\\Projeler\\firca", machine: null, focused: true, local: true,
};
const remote: Agent = { ...local, address: "poco/t8", name: "uzak", space_name: "Anaokulu", focused: false, local: false };

describe("agent picker", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "tr" }, storage: { local: { get: async () => ({}) } } });
    setLanguage("tr");
  });

  it("labels local focused and remote agents like the old UI", () => {
    expect(agentLabel(local)).toBe("t5 · Yonetim · omp ★");
    expect(agentLabel(remote)).toBe("poco/t8 (uzak) · Anaokulu · omp (uzak)");
  });

  it("offers remote agents and falls back to auto for unknown selections", () => {
    const select = document.createElement("select");
    fillAgentOptions(select, [local, remote], "t5");
    expect(select.options).toHaveLength(3);
    expect(select.value).toBe("t5");
    expect(select.options[2]?.disabled).toBe(false);
    fillAgentOptions(select, [local, remote], "poco/t8");
    expect(select.value).toBe("poco/t8");
    fillAgentOptions(select, [local], "poco/t8");
    expect(select.value).toBe("auto");
  });
});
