import type { Pin } from "./contract";

export interface PageState {
  pickerOpen: boolean;
  pinsVisible: boolean;
  showDone: boolean;
  pins: readonly Pin[];
}

type Listener = (state: PageState) => void;

export function createPageState(initialVisible: boolean, initialShowDone = false) {
  let state: PageState = { pickerOpen: false, pinsVisible: initialVisible, showDone: initialShowDone, pins: [] };
  const listeners = new Set<Listener>();

  const update = (patch: Partial<PageState>): void => {
    state = { ...state, ...patch };
    for (const listener of listeners) listener(state);
  };

  return {
    get: (): PageState => state,
    setPicker: (open: boolean): void => update({ pickerOpen: open }),
    setPinsVisible: (visible: boolean): void => update({ pinsVisible: visible }),
    setShowDone: (show: boolean): void => update({ showDone: show }),
    setPins: (pins: readonly Pin[]): void => update({ pins }),
    subscribe(listener: Listener): () => void {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}

export type PageStateStore = ReturnType<typeof createPageState>;
