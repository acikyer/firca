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

const TERMINAL_ICON =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 8l4.5 4L6 16"/><path d="M12 16h6"/></svg>';

// Order matters: the first matching rule wins.
const RULES: readonly (readonly [RegExp, string])[] = [
  [/claude|anthropic/, claude],
  [/codex|openai/, codex],
  [/opencode/, opencode],
  [/cursor/, cursor],
  [/copilot/, copilot],
  [/antigravity|\bagy\b/, antigravity],
  [/gemini/, gemini],
  [/grok/, grok],
  [/hermes/, hermes],
  [/oh-my-pi|\bomp\b/, omp],
  [/\bpi\b/, pi],
  [/\bamp\b/, amp],
  [/goose/, goose],
  [/kimi/, kimi],
  [/kiro/, kiro],
];

export function agentIconSvg(app: string, agent: string): string {
  const key = `${app} ${agent}`.toLowerCase();
  const icon = RULES.find(([pattern]) => pattern.test(key))?.[1];
  return icon === undefined ? TERMINAL_ICON : hideFromScreenReaders(icon);
}

// Asset files end with a newline the legacy inline strings never had.
function hideFromScreenReaders(raw: string): string {
  const svg = raw.trim();
  const rootEnd = svg.indexOf(">");
  if (svg.slice(0, rootEnd).includes("aria-hidden=")) return svg;
  return svg.replace("<svg ", '<svg aria-hidden="true" ');
}

// Several inlined SVGs on one page must not share ids, or masks and gradients collide.
export function uniqueSvgIds(svg: string, suffix: string): string {
  const ids = [...svg.matchAll(/\bid="([^"]+)"/g)].map((m) => m[1] as string);
  if (ids.length === 0) return svg;
  const escaped = ids.map((id) => id.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  return svg
    .replace(new RegExp(`\\bid="(${escaped.join("|")})"`, "g"), `id="$1${suffix}"`)
    .replace(new RegExp(`url\\(#(${escaped.join("|")})\\)`, "g"), `url(#$1${suffix})`);
}
