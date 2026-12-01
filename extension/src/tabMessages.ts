import type { PickerState, TabMessage } from "./contract";
import type { PageStateStore } from "./pageState";

export interface TabHandlers {
  refresh: () => void;
  copy: (text: string) => Promise<boolean>;
}

type Respond = (reply: unknown) => void;

// Returns true when the reply is asynchronous, as chrome.runtime.onMessage expects.
export function handleTabMessage(
  message: TabMessage,
  store: PageStateStore,
  handlers: TabHandlers,
  respond: Respond,
): boolean {
  switch (message?.type) {
    case "picker_get": {
      const reply: PickerState = { open: store.get().pickerOpen };
      respond(reply);
      return false;
    }
    case "picker_set": {
      store.setPicker(Boolean(message.open));
      respond({ open: store.get().pickerOpen } satisfies PickerState);
      return false;
    }
    case "set_visible":
      store.setPinsVisible(message.visible !== false);
      respond({ ok: true });
      return false;
    case "refresh":
      handlers.refresh();
      respond({ ok: true });
      return false;
    case "copy_text":
      void handlers.copy(message.text).then((copied) => respond({ copied }));
      return true;
    default:
      return false;
  }
}
