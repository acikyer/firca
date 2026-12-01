import { describe, expect, it } from "vitest";
import type { Agent } from "../contract";
import { agentsOutcome, connectionOf, effectiveTarget, pinnableAgent } from "./model";

const agent = (address: string): Agent => ({
  address, app: "omp", status: "idle", name: null, space: "sp", space_name: "S", folder: "D:\\x", machine: null, focused: false, local: true,
});

describe("popup model", () => {
  it("keeps the old chip order: picking, connected, missing host, herdr offline", () => {
    expect(connectionOf({ picking: true, agentError: "host_missing" })).toBe("picking");
    expect(connectionOf({ picking: true, agentError: null })).toBe("picking");
    expect(connectionOf({ picking: false, agentError: "host_missing" })).toBe("host_missing");
    expect(connectionOf({ picking: false, agentError: null })).toBe("connected");
    expect(connectionOf({ picking: false, agentError: "connection" })).toBe("herdr_offline");
    expect(connectionOf({ picking: false, agentError: "server" })).toBe("herdr_offline");
  });

  it("keeps the agent list and error from a reply", () => {
    expect(agentsOutcome({ ok: true, agents: [agent("t1")], focused: "t1" })).toEqual({ agents: [agent("t1")], focused: "t1", agentError: null });
    expect(agentsOutcome({ ok: false, error: "host_missing" })).toEqual({ agents: [], focused: null, agentError: "host_missing" });
  });

  it("resolves the open target from the selection, falling back to the focused agent", () => {
    expect(effectiveTarget("t2", "t1")).toBe("t2");
    expect(effectiveTarget("auto", "t1")).toBe("t1");
    expect(effectiveTarget("auto", null)).toBeNull();
  });

  it("only pins a concrete agent that is still listed", () => {
    expect(pinnableAgent("auto", [agent("t1")])).toBeNull();
    expect(pinnableAgent("t9", [agent("t1")])).toBeNull();
    expect(pinnableAgent("t1", [agent("t1")])?.address).toBe("t1");
  });
});
