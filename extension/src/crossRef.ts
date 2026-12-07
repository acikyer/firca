import { bytesToBase64 } from "./base64";
import type { Selector, TabMessage, Viewport, WireFile } from "./contract";
import { intersectsView } from "./crop";
import type { SendDeps } from "./send";

interface PendingCrossRef {
  sourceTabId: number;
  sourceWindowId?: number;
  activeTargetTabId: number | null;
}

export interface CrossRefDeps {
  send: SendDeps;
  sendToTab: (tabId: number, message: TabMessage) => Promise<void>;
  activateTab: (tabId: number, windowId?: number) => Promise<void>;
}

export interface CrossRefCoordinator {
  request(sourceTabId: number | undefined, sourceWindowId?: number): boolean;
  onTabActivated(tabId: number): Promise<void>;
  onTabRemoved(tabId: number): Promise<void>;
  complete(senderTabId: number | undefined, senderWindowId: number | undefined, data: { selector: Selector; viewport: Viewport; url: string }): Promise<boolean>;
  cancel(senderTabId: number | undefined): Promise<boolean>;
}

async function captureReferenceCrop(
  windowId: number | undefined,
  selector: Selector,
  viewport: Viewport,
  deps: SendDeps,
): Promise<WireFile | undefined> {
  if (windowId === undefined) return undefined;
  const p = selector.position;
  const area = {
    visibleX: p.visible_x,
    visibleY: p.visible_y,
    width: p.width,
    height: p.height,
    viewportW: p.viewport_width || viewport.width,
    viewportH: p.viewport_height || viewport.height,
  };
  if (!intersectsView(area)) return undefined;
  try {
    const image = await deps.open(await deps.capture(windowId));
    try {
      const blob = await image.crop(area);
      return { name: "referans.png", mime: "image/png", data: bytesToBase64(new Uint8Array(await blob.arrayBuffer())) };
    } finally {
      image.close();
    }
  } catch (error) {
    console.warn("firca: could not crop cross-tab reference", error);
    return undefined;
  }
}

async function safeSend(deps: CrossRefDeps, tabId: number, message: TabMessage): Promise<void> {
  try {
    await deps.sendToTab(tabId, message);
  } catch {
    // Target tab may be an internal Chrome page or already closed.
  }
}

class Coordinator implements CrossRefCoordinator {
  private pending: PendingCrossRef | null = null;

  constructor(private readonly deps: CrossRefDeps) {}

  request(sourceTabId: number | undefined, sourceWindowId?: number): boolean {
    if (sourceTabId === undefined) return false;
    this.pending = { sourceTabId, sourceWindowId, activeTargetTabId: null };
    return true;
  }

  async onTabActivated(tabId: number): Promise<void> {
    if (!this.pending) return;
    if (tabId === this.pending.sourceTabId) {
      const { activeTargetTabId, sourceTabId } = this.pending;
      this.pending = null;
      if (activeTargetTabId !== null) await safeSend(this.deps, activeTargetTabId, { type: "cross_ref_stop" });
      await safeSend(this.deps, sourceTabId, { type: "cross_ref_cancelled" });
      return;
    }
    if (this.pending.activeTargetTabId === tabId) return;
    if (this.pending.activeTargetTabId !== null) {
      await safeSend(this.deps, this.pending.activeTargetTabId, { type: "cross_ref_stop" });
    }
    this.pending.activeTargetTabId = tabId;
    await safeSend(this.deps, tabId, { type: "cross_ref_start" });
  }

  async onTabRemoved(tabId: number): Promise<void> {
    if (!this.pending) return;
    if (tabId === this.pending.sourceTabId) {
      const prev = this.pending.activeTargetTabId;
      this.pending = null;
      if (prev !== null) await safeSend(this.deps, prev, { type: "cross_ref_stop" });
    } else if (tabId === this.pending.activeTargetTabId) {
      this.pending.activeTargetTabId = null;
    }
  }

  async complete(
    _senderTabId: number | undefined,
    senderWindowId: number | undefined,
    data: { selector: Selector; viewport: Viewport; url: string },
  ): Promise<boolean> {
    const current = this.pending;
    if (!current) return false;
    this.pending = null;
    const image = await captureReferenceCrop(senderWindowId, data.selector, data.viewport, this.deps.send);
    await safeSend(this.deps, current.sourceTabId, { type: "cross_ref_picked", selector: data.selector, url: data.url, image });
    await this.deps.activateTab(current.sourceTabId, current.sourceWindowId);
    return true;
  }

  async cancel(senderTabId: number | undefined): Promise<boolean> {
    const current = this.pending;
    if (!current) return false;
    this.pending = null;
    if (current.activeTargetTabId !== null && current.activeTargetTabId !== senderTabId) {
      await safeSend(this.deps, current.activeTargetTabId, { type: "cross_ref_stop" });
    }
    await safeSend(this.deps, current.sourceTabId, { type: "cross_ref_cancelled" });
    if (senderTabId !== undefined && senderTabId !== current.sourceTabId) {
      await this.deps.activateTab(current.sourceTabId, current.sourceWindowId);
    }
    return true;
  }
}

export function createCrossRefCoordinator(deps: CrossRefDeps): CrossRefCoordinator {
  return new Coordinator(deps);
}
