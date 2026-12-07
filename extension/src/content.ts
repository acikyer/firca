import type { TabMessage } from "./contract";
import { isLanguagePreference, LANGUAGE_STORAGE_KEY, loadLanguage, setLanguage } from "./i18n";
import { readPageErrors } from "./errorBridge";
import { sendToBackground } from "./messaging";
import { createPageState } from "./pageState";
import { fetchPagePins } from "./pinPoll";
import { createPoller } from "./poller";
import {
  PINS_VISIBLE_KEY,
  readAttachErrors,
  readPinsVisible,
  readShowDone,
  SHOW_DONE_KEY,
  readTargetAgent,
  writeAttachErrors,
  writeTargetAgent,
} from "./settings";
import { handleTabMessage } from "./tabMessages";
import { loadFonts } from "./ui/fonts";
import { mountUi } from "./ui";

async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch (error) {
    console.error("firca: clipboard write failed", error);
    return false;
  }
}

async function start(): Promise<void> {
  await Promise.all([loadLanguage(), loadFonts()]);
  const [pinsVisible, showDone] = await Promise.all([readPinsVisible(), readShowDone()]);
  const store = createPageState(pinsVisible, showDone);
  const poller = createPoller({
    isVisible: () => document.visibilityState === "visible",
    fetchPins: () => fetchPagePins(location.href, sendToBackground, store.setPins),
  });

  const ui = mountUi(store, {
    send: sendToBackground,
    readTarget: readTargetAgent,
    writeTarget: writeTargetAgent,
    readAttachErrors,
    writeAttachErrors,
    pageErrors: readPageErrors,
    copy: copyText,
    refresh: () => void poller.poll(),
  });

  chrome.storage.onChanged.addListener((changes, area) => {
    if (area !== "local") return;
    if (changes[PINS_VISIBLE_KEY]) store.setPinsVisible(changes[PINS_VISIBLE_KEY].newValue !== false);
    if (changes[SHOW_DONE_KEY]) store.setShowDone(changes[SHOW_DONE_KEY].newValue === true);
    const language = changes[LANGUAGE_STORAGE_KEY]?.newValue;
    if (isLanguagePreference(language)) setLanguage(language);
  });
  chrome.runtime.onMessage.addListener((message: TabMessage, _sender, respond) =>
    handleTabMessage(
      message,
      store,
      {
        refresh: () => void poller.poll(),
        copy: copyText,
        crossRefStart: () => ui.startCrossRefTarget(),
        crossRefStop: () => ui.stopCrossRefTarget(),
        crossRefPicked: (result) => ui.receiveCrossRef(result),
        crossRefCancelled: () => ui.cancelCrossRefWait(),
      },
      respond,
    ),
  );
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") void poller.poll();
    else poller.stop();
  });
  await poller.poll();
}

void start();
