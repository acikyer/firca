import type { Agent, ExtMessage, Pin, Reply, Selector } from "../contract";
import type { BoxHost } from "./boxHost";
import type { Stage } from "./stage";
import type { Toast } from "./toast";

export type Send = <K extends ExtMessage["type"]>(message: Extract<ExtMessage, { type: K }>) => Promise<Reply<K>>;

export interface Services {
  send: Send;
  readTarget(): Promise<string | undefined>;
  writeTarget(agent: string): Promise<void>;
  readAttachErrors(): Promise<boolean>;
  writeAttachErrors(enabled: boolean): Promise<void>;
  pageErrors(): string[];
  copy(text: string): Promise<boolean>;
  refresh(): void;
}

export interface LocalPin {
  key: string;
  element: Element | null;
  selector: Selector;
  note: string;
  files: File[];
  button: HTMLButtonElement;
}

export interface RemotePin {
  key: string;
  pin: Pin;
  selector: Selector;
  note: string;
  index: number;
  total: number;
  button: HTMLButtonElement;
}

export interface UiContext {
  stage: Stage;
  boxes: BoxHost;
  toast: Toast;
  services: Services;
  agents: { list: Agent[] };
  prompts: Map<string, string>;
  hideUi(hidden: boolean): void;
  localPins(): LocalPin[];
  removeLocal(pin: LocalPin): void;
  onQueued(): void;
  removeRemote(id: string): void;
  markRead(id: string): void;
}
