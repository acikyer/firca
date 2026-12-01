import { describe, expect, it } from "vitest";
import { agentIconSvg, uniqueSvgIds } from "./agentIcons";
import amp from "./icons/cli/amp.svg";
import antigravity from "./icons/cli/antigravity.svg";
import claude from "./icons/cli/claude.svg";
import codex from "./icons/cli/codex.svg";
import copilot from "./icons/cli/copilot.svg";
import cursor from "./icons/cli/cursor.svg";
import gemini from "./icons/cli/gemini.svg";
import goose from "./icons/cli/goose.svg";
import grok from "./icons/cli/grok.svg";
import hermes from "./icons/cli/hermes.svg";
import kimi from "./icons/cli/kimi.svg";
import kiro from "./icons/cli/kiro.svg";
import omp from "./icons/cli/omp.svg";
import opencode from "./icons/cli/opencode.svg";
import pi from "./icons/cli/pi.svg";

const terminal = agentIconSvg("", "unknown-tool");
const TERMINAL_SVG =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 8l4.5 4L6 16"/><path d="M12 16h6"/></svg>';
const LEGACY_CLAUDE_SVG =
  '<svg aria-hidden="true" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path clip-rule="evenodd" d="M20.998 10.949H24v3.102h-3v3.028h-1.487V20H18v-2.921h-1.487V20H15v-2.921H9V20H7.488v-2.921H6V20H4.487v-2.921H3V14.05H0V10.95h3V5h17.998v5.949zM6 10.949h1.488V8.102H6v2.847zm10.51 0H18V8.102h-1.49v2.847z" fill="#D97757" fill-rule="evenodd"></path></svg>';
const ALL_NAMES = ["amp", "antigravity", "claude", "codex", "copilot", "cursor", "gemini", "goose", "grok", "hermes", "kimi", "kiro", "omp", "opencode", "pi"];
const withAria = (svg: string): string => svg.trim().replace("<svg ", '<svg aria-hidden="true" ');
const ALL_ICONS = [amp, antigravity, claude, codex, copilot, cursor, gemini, goose, grok, hermes, kimi, kiro, omp, opencode, pi];

describe("agentIconSvg", () => {
  it.each([
    ["claude", claude],
    ["anthropic", claude],
    ["codex", codex],
    ["openai", codex],
    ["opencode", opencode],
    ["cursor", cursor],
    ["copilot", copilot],
    ["antigravity", antigravity],
    ["agy", antigravity],
    ["gemini", gemini],
    ["grok", grok],
    ["hermes", hermes],
    ["oh-my-pi", omp],
    ["omp", omp],
    ["pi", pi],
    ["amp", amp],
    ["goose", goose],
    ["kimi", kimi],
    ["kiro", kiro],
  ])("maps %s to its icon", (name, icon) => {
    expect(agentIconSvg("", name)).toBe(withAria(icon));
    expect(agentIconSvg(name.toUpperCase(), "")).toBe(withAria(icon));
  });

  it("matches app and agent together", () => {
    expect(agentIconSvg("herdr", "Claude Code")).toBe(withAria(claude));
  });

  it("keeps the first rule when several match", () => {
    expect(agentIconSvg("opencode", "openai")).toBe(withAria(codex));
  });

  it("matches pi and amp only as whole words", () => {
    expect(agentIconSvg("", "pipeline")).toBe(terminal);
    expect(agentIconSvg("", "example")).toBe(terminal);
    expect(agentIconSvg("", "my pi agent")).toBe(withAria(pi));
  });

  it("falls back to the terminal icon", () => {
    expect(agentIconSvg("", "")).toBe(TERMINAL_SVG);
    expect(terminal).toBe(TERMINAL_SVG);
  });

  it("marks every CLI icon aria-hidden exactly once on the root", () => {
    for (const icon of ALL_ICONS) {
      const out = agentIconSvg("", ALL_NAMES[ALL_ICONS.indexOf(icon)] as string);
      const root = out.slice(0, out.indexOf(">"));
      expect(root.match(/aria-hidden="true"/g)).toHaveLength(1);
    }
  });

  it("matches the legacy claude icon byte for byte", () => {
    expect(agentIconSvg("", "claude")).toBe(LEGACY_CLAUDE_SVG);
  });
});

describe("uniqueSvgIds", () => {
  it("suffixes ids and url references", () => {
    const out = uniqueSvgIds(kiro, "-p1");
    expect(out).toContain('id="mask0_1106_4856-p1"');
    expect(out).toContain("url(#mask0_1106_4856-p1)");
    expect(out).not.toContain('id="mask0_1106_4856"');
  });

  it("updates every reference of a multi-gradient icon", () => {
    const out = uniqueSvgIds(antigravity, "-x");
    const ids = [...out.matchAll(/\bid="([^"]+)"/g)].map((m) => m[1]);
    const refs = [...out.matchAll(/url\(#([^)]+)\)/g)].map((m) => m[1]);
    expect(ids.length).toBeGreaterThan(1);
    expect(ids.every((id) => id?.endsWith("-x"))).toBe(true);
    expect(refs.every((ref) => ids.includes(ref))).toBe(true);
  });

  it("leaves icons without ids untouched", () => {
    expect(uniqueSvgIds(claude, "-p1")).toBe(claude);
  });
});
