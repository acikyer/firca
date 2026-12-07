import type { CrossRefResult, PickerState, TabMessage } from "./contract";
import type { PageStateStore } from "./pageState";

export interface TabHandlers {
  refresh: () => void;
  copy: (text: string) => Promise<boolean>;
  crossRefStart?: () => void;
  crossRefStop?: () => void;
  crossRefPicked?: (result: CrossRefResult) => void;
  crossRefCancelled?: () => void;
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
    case "cross_ref_start":
      handlers.crossRefStart?.();
      respond({ ok: true });
      return false;
    case "cross_ref_stop":
      handlers.crossRefStop?.();
      respond({ ok: true });
      return false;
    case "cross_ref_picked":
      handlers.crossRefPicked?.({ selector: message.selector, url: message.url, image: message.image });
      respond({ ok: true });
      return false;
    case "cross_ref_cancelled":
      handlers.crossRefCancelled?.();
      respond({ ok: true });
      return false;
    default:
      return false;
  }
}
