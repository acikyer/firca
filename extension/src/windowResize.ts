import { findViewportPreset } from "./viewportPresets";

const DEFAULT_FRAME_W = 16;
const DEFAULT_FRAME_H = 88;
const POPUP_FRAME_W = 16;
const POPUP_FRAME_H = 40;

export interface WindowBounds {
  state?: chrome.windows.Window["state"];
  width?: number;
  height?: number;
  left?: number;
  top?: number;
}

export interface WindowResizeApi {
  getWindow(windowId: number): Promise<WindowBounds>;
  updateWindow(windowId: number, info: WindowBounds): Promise<void>;
  createPopup(url: string, width: number, height: number): Promise<void>;
  activeTabUrl(windowId: number): Promise<string | undefined>;
}

export interface ResizeInput {
  presetId: string;
  windowId: number | undefined;
  url?: string;
  innerWidth?: number;
  innerHeight?: number;
}

export interface WindowResizer {
  apply(input: ResizeInput): Promise<boolean>;
  reset(windowId: number | undefined): Promise<boolean>;
  forget(windowId: number): void;
}

function frameDelta(outer: number | undefined, inner: number | undefined, fallback: number): number {
  if (!outer || !inner) return fallback;
  const diff = outer - inner;
  return diff >= 0 && diff <= 260 ? diff : fallback;
}

export function createWindowResizer(api: WindowResizeApi): WindowResizer {
  const saved = new Map<number, WindowBounds>();

  return {
    async apply(input) {
      const preset = findViewportPreset(input.presetId);
      if (!preset || input.windowId === undefined) return false;
      if (preset.popup) {
        const url = input.url ?? (await api.activeTabUrl(input.windowId));
        if (!url) return false;
        await api.createPopup(url, preset.width + POPUP_FRAME_W, preset.height + POPUP_FRAME_H);
        return true;
      }
      const win = await api.getWindow(input.windowId);
      if (!saved.has(input.windowId)) {
        saved.set(input.windowId, { state: win.state, width: win.width, height: win.height, left: win.left, top: win.top });
      }
      const dx = frameDelta(win.width, input.innerWidth, DEFAULT_FRAME_W);
      const dy = frameDelta(win.height, input.innerHeight, DEFAULT_FRAME_H);
      if (win.state && win.state !== "normal") {
        await api.updateWindow(input.windowId, { state: "normal" });
      }
      await api.updateWindow(input.windowId, { width: Math.round(preset.width + dx), height: Math.round(preset.height + dy) });
      return true;
    },

    async reset(windowId) {
      if (windowId === undefined) return false;
      const original = saved.get(windowId);
      if (!original) return false;
      saved.delete(windowId);
      if (original.state === "maximized" || original.state === "fullscreen") {
        await api.updateWindow(windowId, { state: original.state });
        return true;
      }
      await api.updateWindow(windowId, {
        state: "normal",
        width: original.width,
        height: original.height,
        left: original.left,
        top: original.top,
      });
      return true;
    },

    forget(windowId) {
      saved.delete(windowId);
    },
  };
}
