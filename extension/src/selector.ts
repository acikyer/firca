import type { Selector } from "./contract";
import { readReactInfo } from "./reactInspect";

const PRIORITY_DATA = ["data-testid", "data-test", "data-cy", "data-qa", "data-id", "data-name"];
const SKIPPED_DATA = new Set(["data-reactid", "data-reactroot", "data-react-checksum"]);
const LABELED_TAGS = new Set(["h1", "h2", "h3", "h4", "h5", "h6", "button", "a", "label", "summary"]);
const LANDMARK_TAGS = new Set(["main", "nav", "header", "footer", "form", "aside", "section", "dialog"]);
const MAX_TEXT = 80;
const MAX_PATH_PARTS = 4;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const GENERATED_ID = /^(?:ember|react|vue|ng|mui|css|svelte|radix|headlessui|chakra|rc|floating-ui|react-aria|downshift|aria)[-_:]|^_r_|^:r/i;

function isStableId(id: string): boolean {
  if (id.length < 1 || id.length > 80) return false;
  if (/^\d/.test(id) || id.includes(":")) return false;
  if (GENERATED_ID.test(id)) return false;
  if (UUID.test(id) || /^[0-9a-f]{16,}$/i.test(id)) return false;
  return !/__[A-Za-z0-9]{5,}$/.test(id);
}

function cssEscape(value: string): string {
  if (typeof CSS !== "undefined" && typeof CSS.escape === "function") return CSS.escape(value);
  return value.replace(/[^a-zA-Z0-9_-]/g, (char) => `\\${char}`);
}

function xpathLiteral(value: string): string {
  if (!value.includes('"')) return `"${value}"`;
  if (!value.includes("'")) return `'${value}'`;
  return `concat("${value.replace(/"/g, '", \'"\', "')}")`;
}

function isUnique(selector: string, doc: Document): boolean {
  try {
    return doc.querySelectorAll(selector).length === 1;
  } catch {
    return false;
  }
}

function dataCandidates(el: Element): string[] {
  const candidates: string[] = [];
  for (const name of PRIORITY_DATA) {
    const value = el.getAttribute(name);
    if (value) candidates.push(`[${cssEscape(name)}=${cssEscape(value)}]`);
  }
  for (const attr of el.attributes) {
    if (!attr.name.startsWith("data-") || PRIORITY_DATA.includes(attr.name)) continue;
    if (SKIPPED_DATA.has(attr.name) || attr.name.startsWith("data-v-")) continue;
    candidates.push(`[${cssEscape(attr.name)}=${cssEscape(attr.value)}]`);
  }
  return candidates;
}

function cssSelector(el: Element, doc: Document): string | undefined {
  if (el.id && isStableId(el.id)) {
    const selector = `#${cssEscape(el.id)}`;
    if (isUnique(selector, doc)) return selector;
  }
  return dataCandidates(el).find((candidate) => isUnique(candidate, doc));
}

function xpathSegment(node: Element, parent: Element): string {
  const tag = node.tagName.toLowerCase();
  const siblings = [...parent.children].filter((sibling) => sibling.tagName === node.tagName);
  return `${tag}[${siblings.indexOf(node) + 1}]`;
}

function xpathOf(el: Element, doc: Document): string {
  const parts: string[] = [];
  let node: Element | null = el;
  while (node && node.nodeType === Node.ELEMENT_NODE) {
    if (node === doc.documentElement) {
      parts.unshift("html");
      break;
    }
    if (node.id && isStableId(node.id) && doc.querySelectorAll(`[id=${cssEscape(node.id)}]`).length === 1) {
      parts.unshift(`*[@id=${xpathLiteral(node.id)}]`);
      return `//${parts.join("/")}`;
    }
    const parent: Element | null = node.parentElement;
    if (!parent) {
      parts.unshift(node.tagName.toLowerCase());
      break;
    }
    parts.unshift(xpathSegment(node, parent));
    node = parent;
  }
  return `/${parts.join("/")}`;
}

function shortText(el: Element): string | undefined {
  const direct = [...el.childNodes]
    .filter((node) => node.nodeType === Node.TEXT_NODE)
    .map((node) => node.textContent ?? "")
    .join(" ")
    .replace(/\s+/g, " ")
    .trim();
  const fallback = el.childElementCount <= 2 ? (el.textContent ?? "").replace(/\s+/g, " ").trim() : "";
  const text = direct || fallback;
  if (!text || text.length > MAX_TEXT) return undefined;
  return text;
}

function pathPartName(el: Element, isTarget: boolean): string | null {
  const aria = el.getAttribute("aria-label")?.trim();
  if (aria) return aria.slice(0, MAX_TEXT);
  const tag = el.tagName.toLowerCase();
  if (isTarget || LABELED_TAGS.has(tag)) {
    const text = shortText(el);
    if (text) return text;
  }
  const testId = el.getAttribute("data-testid")?.trim();
  if (testId) return testId.slice(0, MAX_TEXT);
  const className = [...el.classList].find((name) => name.length > 0 && name.length < 40 && !name.includes("_"));
  if (className) return `${tag}.${className}`.slice(0, MAX_TEXT);
  return isTarget || LANDMARK_TAGS.has(tag) ? tag : null;
}

function buildPath(el: Element): string[] {
  const parts: string[] = [];
  let node: Element | null = el;
  let isTarget = true;
  while (node && node.tagName !== "BODY" && node.tagName !== "HTML" && parts.length < MAX_PATH_PARTS) {
    const name = pathPartName(node, isTarget);
    if (name) parts.push(name);
    isTarget = false;
    node = node.parentElement;
  }
  if (parts.length === 0) parts.push(el.tagName.toLowerCase());
  return parts.reverse();
}

export function buildSelector(el: Element, clickX: number, clickY: number, doc: Document = document): Selector {
  const rect = el.getBoundingClientRect();
  const ratioX = Math.min(1, Math.max(0, (clickX - rect.left) / (rect.width || 1)));
  const ratioY = Math.min(1, Math.max(0, (clickY - rect.top) / (rect.height || 1)));
  const view = doc.defaultView;
  const text = shortText(el);
  const tag = el.tagName.toLowerCase();
  const react = readReactInfo(el, doc);
  return {
    css: cssSelector(el, doc),
    xpath: xpathOf(el, doc),
    text,
    tag,
    name: (el.getAttribute("aria-label")?.trim() || text || tag).slice(0, 120),
    path: buildPath(el),
    component: react.component,
    source: react.source,
    position: {
      x: rect.left + (view?.scrollX ?? 0),
      y: rect.top + (view?.scrollY ?? 0),
      width: rect.width,
      height: rect.height,
      visible_x: rect.left,
      visible_y: rect.top,
      ratio_x: ratioX,
      ratio_y: ratioY,
      page_width: doc.documentElement.scrollWidth,
      page_height: doc.documentElement.scrollHeight,
      viewport_width: view?.innerWidth ?? 0,
      viewport_height: view?.innerHeight ?? 0,
      device_pixel_ratio: view?.devicePixelRatio || 1,
    },
  };
}
