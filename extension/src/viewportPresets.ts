import type { MessageKey } from "./i18n";

export type ViewportGroup = "mobile" | "tablet" | "desktop";

export interface ViewportPreset {
  id: string;
  labelKey: MessageKey;
  width: number;
  height: number;
  group: ViewportGroup;
  popup: boolean;
}

export const VIEWPORT_PRESETS: readonly ViewportPreset[] = [
  { id: "mobile-sm", labelKey: "viewport.mobile_sm", width: 360, height: 800, group: "mobile", popup: true },
  { id: "mobile-md", labelKey: "viewport.mobile_md", width: 390, height: 844, group: "mobile", popup: true },
  { id: "mobile-lg", labelKey: "viewport.mobile_lg", width: 430, height: 932, group: "mobile", popup: true },
  { id: "tablet-portrait", labelKey: "viewport.tablet_portrait", width: 768, height: 1024, group: "tablet", popup: false },
  { id: "tablet-landscape", labelKey: "viewport.tablet_landscape", width: 1024, height: 768, group: "tablet", popup: false },
  { id: "laptop", labelKey: "viewport.laptop", width: 1280, height: 800, group: "desktop", popup: false },
  { id: "desktop", labelKey: "viewport.desktop", width: 1440, height: 900, group: "desktop", popup: false },
  { id: "fhd", labelKey: "viewport.fhd", width: 1920, height: 1080, group: "desktop", popup: false },
];

export function findViewportPreset(id: string): ViewportPreset | undefined {
  return VIEWPORT_PRESETS.find((preset) => preset.id === id);
}
