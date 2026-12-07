import { pageUrl } from "./address";
import { updateBadge } from "./badge";
import {
  type Counts,
  CodedError,
  type ExtMessage,
  type Pin,
  type PinSiteInput,
  type Reply,
  type ReplyBodies,
  type RequestMeta,
  type SiteRule,
  type Status,
  type WireFile,
  type Agent,
} from "./contract";
import { type HostCaller, SEND_TIMEOUT_MS, toErrorCode } from "./host";
import { buildCreateRequest, type SendDeps } from "./send";
import { readTargetAgent } from "./settings";

export interface RouterDeps {
  call: HostCaller;
  send: SendDeps;
  copy: (tabId: number | undefined, text: string) => Promise<boolean>;
}

export interface Sender {
  tabId?: number;
  windowId?: number;
}

interface PinsPage {
  pins: Pin[];
  counts: Counts;
  next_cursor: string;
}

interface Created {
  id: string;
  status: Status;
  agent: string | null;
  agent_app: string | null;
  prompt?: string;
}

async function listAllPins(call: HostCaller, url: string): Promise<ReplyBodies["list_pins"]> {
  const pins: Pin[] = [];
  let counts: Counts | undefined;
  let cursor = "";
  do {
    const page: PinsPage = await call("list_pins", "pins", cursor ? { url, cursor } : { url });
    pins.push(...page.pins);
    counts ??= page.counts;
    cursor = page.next_cursor;
  } while (cursor !== "");
  return { pins, counts: counts ?? { pending: 0, started: 0, done: 0 } };
}

async function sendRequest(
  deps: RouterDeps,
  meta: RequestMeta,
  files: WireFile[],
  extraImages: Record<number, WireFile> | undefined,
  sender: Sender,
): Promise<ReplyBodies["send"]> {
  const target = meta.target_agent ?? (await readTargetAgent());
  const withTarget: RequestMeta = target === undefined ? meta : { ...meta, target_agent: target };
  const body = await buildCreateRequest(withTarget, files, sender.windowId, deps.send, extraImages);
  const created: Created = await deps.call("create_request", "request_created", body, SEND_TIMEOUT_MS);
  const result = { id: created.id, status: created.status, agent: created.agent, agent_app: created.agent_app };
  if (created.status !== "undelivered" || !created.prompt) return result;
  const copied = await deps.copy(sender.tabId, created.prompt);
  // A failed copy hands the prompt back so the page can retry on its next user gesture.
  return copied ? { ...result, copied } : { ...result, copied, prompt: created.prompt };
}

function pinSitePayload(input: PinSiteInput): { pattern: string; agent: string; space?: string; folder?: string } {
  let origin: string;
  try {
    origin = new URL(input.url).origin;
  } catch {
    throw new CodedError("invalid", `not a valid page address: ${input.url}`);
  }
  return { pattern: `${origin}/*`, agent: input.agent, space: input.space, folder: input.folder };
}

async function handlePins(deps: RouterDeps, url: string, sender: Sender): Promise<ReplyBodies["list_pins"]> {
  const page = pageUrl(url);
  if (!page) throw new CodedError("invalid", `not a page address: ${url}`);
  const result = await listAllPins(deps.call, page);
  await updateBadge(sender.tabId, result.counts);
  return result;
}

async function handleClear(call: HostCaller, url: string): Promise<ReplyBodies["clear_done"]> {
  const page = pageUrl(url);
  if (!page) throw new CodedError("invalid", `not a page address: ${url}`);
  return call("clear_done", "done_cleared", { url: page });
}

async function dispatch(deps: RouterDeps, message: ExtMessage, sender: Sender): Promise<ReplyBodies[ExtMessage["type"]]> {
  const { call } = deps;
  switch (message.type) {
    case "send":
      return sendRequest(deps, message.meta, message.files, message.extraImages, sender);
    case "list_pins":
      return handlePins(deps, message.url, sender);
    case "list_agents":
      return call<{ agents: Agent[]; focused: string | null }>("list_agents", "agents");
    case "remove_pin":
      return call("remove_pin", "pin_removed", { id: message.id });
    case "clear_done":
      return handleClear(call, message.url);
    case "pin_site":
      return call<{ rule: SiteRule }>("save_rule", "rule_saved", pinSitePayload(message));
    case "open_in_herdr":
      return call("focus_agent", "agent_focused", { agent: message.agent });
    case "stop_request":
      return call("stop_request", "request_stopped", { id: message.id });
    case "list_rules":
      return call<{ rules: SiteRule[] }>("list_rules", "rules");
    case "ping":
      return call<{ version: string }>("ping", "pong");
    case "delete_rule":
      return call("delete_rule", "rule_deleted", { id: message.id });
    default:
      throw new CodedError("invalid", `unrouted message type: ${message.type}`);
  }
}

export async function route<K extends ExtMessage["type"]>(
  deps: RouterDeps,
  message: Extract<ExtMessage, { type: K }>,
  sender: Sender,
): Promise<Reply<K>> {
  try {
    const body = await dispatch(deps, message, sender);
    return { ok: true, ...body } as unknown as Reply<K>;
  } catch (error) {
    return { ok: false, error: toErrorCode(error) } as unknown as Reply<K>;
  }
}
