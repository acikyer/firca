export const REACT_INSPECT_EVENT = "firca-react-inspect";

const ATTR_MARK = "data-firca-inspect";
const ATTR_COMPONENT = "data-firca-component";
const ATTR_SOURCE = "data-firca-source";
const MAX_COMPONENTS = 3;
const MAX_HOPS = 40;
const SKIP_NAMES = new Set(["Fragment", "Suspense", "StrictMode", "Provider", "Consumer", "Slot", "SlotClone", "Primitive", "Portal"]);

interface DebugSource {
  fileName?: string;
  lineNumber?: number;
}

interface FiberLike {
  type?: unknown;
  return?: FiberLike | null;
  _debugSource?: DebugSource;
  _debugOwner?: FiberLike | null;
}

function componentName(type: unknown): string | null {
  if (!type) return null;
  if (typeof type === "function") {
    const fn = type as { displayName?: string; name?: string };
    return fn.displayName || fn.name || null;
  }
  if (typeof type === "object") {
    const obj = type as { displayName?: string; render?: { displayName?: string; name?: string }; type?: unknown };
    return obj.displayName || obj.render?.displayName || obj.render?.name || componentName(obj.type);
  }
  return null;
}

function isUsefulName(name: string | null): name is string {
  if (!name || name.length <= 1 || SKIP_NAMES.has(name)) return false;
  if (/^[a-z]/.test(name) || name.startsWith("_")) return false;
  return !name.startsWith("Radix") && !name.startsWith("Primitive.");
}

function formatSource(src: DebugSource | undefined): string | null {
  if (!src?.fileName) return null;
  const normalized = src.fileName.replace(/\\/g, "/");
  const idx = normalized.lastIndexOf("/src/");
  const short = idx >= 0 ? normalized.slice(idx + 1) : normalized.split("/").slice(-3).join("/");
  return src.lineNumber ? `${short}:${src.lineNumber}` : short;
}

function findFiber(el: Element): FiberLike | null {
  const record = el as unknown as Record<string, unknown>;
  const key = Object.keys(record).find((k) => k.startsWith("__reactFiber$") || k.startsWith("__reactInternalInstance$"));
  return key ? (record[key] as FiberLike) : null;
}

function extractReactInfo(el: Element): { component?: string; source?: string } {
  let fiber = findFiber(el);
  const names: string[] = [];
  let source: string | null = null;
  for (let i = 0; fiber && i < MAX_HOPS; i += 1, fiber = fiber.return ?? null) {
    if (!source) source = formatSource(fiber._debugSource) ?? formatSource(fiber._debugOwner?._debugSource);
    const name = componentName(fiber.type);
    if (isUsefulName(name) && !names.includes(name) && names.length < MAX_COMPONENTS) names.push(name);
    if (names.length >= MAX_COMPONENTS && source) break;
  }
  return {
    component: names.length > 0 ? names.reverse().join(" › ").slice(0, 160) : undefined,
    source: source ? source.slice(0, 240) : undefined,
  };
}

// Installed in the MAIN world so it can read __reactFiber$ on the marked element synchronously.
export function installReactInspector(): void {
  document.addEventListener(REACT_INSPECT_EVENT, () => {
    const target = document.querySelector(`[${ATTR_MARK}="1"]`);
    if (!target) return;
    const info = extractReactInfo(target);
    if (info.component) target.setAttribute(ATTR_COMPONENT, info.component);
    if (info.source) target.setAttribute(ATTR_SOURCE, info.source);
  });
}

// Called from the ISOLATED world during element picking; cleans up its temporary data attributes immediately.
export function readReactInfo(el: Element, doc: Document): { component?: string; source?: string } {
  el.setAttribute(ATTR_MARK, "1");
  try {
    doc.dispatchEvent(new CustomEvent(REACT_INSPECT_EVENT));
    const component = el.getAttribute(ATTR_COMPONENT) ?? undefined;
    const source = el.getAttribute(ATTR_SOURCE) ?? undefined;
    return { component, source };
  } finally {
    el.removeAttribute(ATTR_MARK);
    el.removeAttribute(ATTR_COMPONENT);
    el.removeAttribute(ATTR_SOURCE);
  }
}
