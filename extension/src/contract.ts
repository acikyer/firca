export interface Position {
  x: number;
  y: number;
  width: number;
  height: number;
  visible_x: number;
  visible_y: number;
  ratio_x: number;
  ratio_y: number;
  page_width: number;
  page_height: number;
  viewport_width: number;
  viewport_height: number;
  device_pixel_ratio: number;
}

export interface Selector {
  css?: string;
  xpath: string;
  text?: string;
  tag: string;
  name: string;
  path: string[];
  component?: string;
  source?: string;
  position: Position;
}

export interface Viewport {
  width: number;
  height: number;
  device_pixel_ratio: number;
  scroll_x: number;
  scroll_y: number;
}

export type ItemRole = "target" | "reference";

export interface ExtraItem {
  note?: string;
  role?: ItemRole;
  url?: string;
  selector: Selector;
}

export interface RequestMeta {
  url: string;
  title: string;
  note: string;
  target_agent?: string;
  extra_items?: ExtraItem[];
  errors?: string[];
  selector: Selector;
  viewport: Viewport;
}

export interface WireFile {
  name: string;
  mime: string;
  data: string;
}

export type Status = "pending" | "started" | "done" | "undelivered";

export type Activity = "queued" | "blocked" | "working";

export interface Pin {
  id: string;
  status: Status;
  activity?: Activity;
  agent: string | null;
  agent_app: string | null;
  answer: string | null;
  selector: Selector;
  extra_items?: ExtraItem[];
  note: string;
  created_at: number;
}

export interface Counts {
  pending: number;
  started: number;
  done: number;
}

export interface SiteRule {
  id: string;
  pattern: string;
  agent: string | null;
  space: string | null;
  folder: string | null;
  created_at: number;
}

export interface Agent {
  address: string;
  app: string | null;
  status: string;
  name: string | null;
  space: string;
  space_name: string;
  folder: string;
  machine: string | null;
  focused: boolean;
  local: boolean;
}

export const HOST_ERROR_CODES = [
  "invalid",
  "too_large",
  "not_found",
  "server",
  "connection",
  "no_agent",
  "agent_not_found",
  "remote_agent",
  "agent_blocked",
  "agent_not_started",
] as const;

export type ErrorCode = (typeof HOST_ERROR_CODES)[number] | "capture_failed" | "attachment" | "host_missing";

export class CodedError extends Error {
  constructor(
    readonly code: ErrorCode,
    message: string,
  ) {
    super(message);
    this.name = "CodedError";
  }
}

export interface PinSiteInput {
  url: string;
  agent: string;
  space?: string;
  folder?: string;
}

export type ExtMessage =
  | { type: "send"; meta: RequestMeta; files: WireFile[]; extraImages?: Record<number, WireFile> }
  | { type: "list_pins"; url: string }
  | { type: "list_agents" }
  | { type: "remove_pin"; id: string }
  | { type: "clear_done"; url: string }
  | ({ type: "pin_site" } & PinSiteInput)
  | { type: "open_in_herdr"; agent: string }
  | { type: "stop_request"; id: string }
  | { type: "list_rules" }
  | { type: "ping" }
  | { type: "delete_rule"; id: string }
  | { type: "cross_ref_request" }
  | { type: "cross_ref_cancel" }
  | { type: "cross_ref_complete"; selector: Selector; viewport: Viewport; url: string }
  | { type: "resize_viewport"; presetId: string; url?: string; innerWidth?: number; innerHeight?: number }
  | { type: "reset_viewport" };

export interface ReplyBodies {
  send: { id: string; status: Status; agent: string | null; agent_app: string | null; copied?: boolean; prompt?: string };
  list_pins: { pins: Pin[]; counts: Counts };
  list_agents: { agents: Agent[]; focused: string | null };
  remove_pin: { removed: boolean };
  clear_done: { cleared: number };
  pin_site: { rule: SiteRule };
  open_in_herdr: { focused: boolean };
  stop_request: { stopped: boolean; status: Status };
  list_rules: { rules: SiteRule[] };
  delete_rule: { deleted: boolean };
  ping: { version: string };
  cross_ref_request: { waiting: boolean };
  cross_ref_cancel: { cancelled: boolean };
  cross_ref_complete: { delivered: boolean };
  resize_viewport: { resized: boolean };
  reset_viewport: { reset: boolean };
}

export type Reply<K extends ExtMessage["type"]> = ({ ok: true } & ReplyBodies[K]) | { ok: false; error: ErrorCode };

export interface CrossRefResult {
  selector: Selector;
  url: string;
  image?: WireFile;
}

export type TabMessage =
  | { type: "picker_get" }
  | { type: "picker_set"; open: boolean }
  | { type: "set_visible"; visible: boolean }
  | { type: "refresh" }
  | { type: "copy_text"; text: string }
  | { type: "cross_ref_start" }
  | { type: "cross_ref_stop" }
  | ({ type: "cross_ref_picked" } & CrossRefResult)
  | { type: "cross_ref_cancelled" };

export interface PickerState {
  open: boolean;
}
