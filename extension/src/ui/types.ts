import type { Agent, ExtMessage, ItemRole, Pin, Reply, Selector, WireFile } from "../contract";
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

export interface RelatedItem {
  key: string;
  role: ItemRole;
  url?: string;
  image?: WireFile;
  element: Element | null;
  selector: Selector;
  button: HTMLButtonElement | null;
}

export interface LocalPin {
  key: string;
  element: Element | null;
  selector: Selector;
  note: string;
  files: File[];
  related: RelatedItem[];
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
  startReferencePick(pin: LocalPin, onAdded: () => void): void;
  startCrossTabReferencePick(pin: LocalPin, onAdded: () => void): void;
  removeRelated(pin: LocalPin, key: string): void;
  onQueued(): void;
  removeRemote(id: string): void;
  markRead(id: string): void;
}
