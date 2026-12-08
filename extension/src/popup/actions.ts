import { sendToBackground } from "../messaging";
import { writeAttachErrors, writePinsVisible, writeShowDone, writeTargetAgent } from "../settings";
import { tellTab } from "./data";
import { pinnableAgent, type PopupData } from "./model";
import type { PopupActions } from "./sections";

export function createActions(data: PopupData, rerender: () => Promise<void>): PopupActions {
  const reload = (action: () => Promise<unknown>) => async (): Promise<void> => {
    await action();
    await rerender();
  };
  return {
    setPicker: (open) => reload(() => tellTab(data.tabId, { type: "picker_set", open }))(),
    setPinsVisible: (visible) =>
      reload(async () => {
        await writePinsVisible(visible);
        await tellTab(data.tabId, { type: "set_visible", visible }).catch(() => undefined);
      })(),
    setShowDone: (show) => reload(() => writeShowDone(show))(),
    setAttachErrors: (enabled) => reload(() => writeAttachErrors(enabled))(),
    setTarget: (agent) => writeTargetAgent(agent),
    pinSite: async () => {
      const agent = pinnableAgent(data.target, data.agents);
      if (data.url === null || agent === null) return false;
      const reply = await sendToBackground({ type: "pin_site", url: data.url, agent: agent.address, space: agent.space, folder: agent.folder });
      return reply.ok;
    },
    openInHerdr: async (agent) => (await sendToBackground({ type: "open_in_herdr", agent })).ok,
    resizeViewport: async (presetId) => (await sendToBackground({ type: "resize_viewport", presetId, url: data.url ?? undefined })).ok,
    resetViewport: async () => (await sendToBackground({ type: "reset_viewport" })).ok,
    clearDone: async () => {
      if (data.url === null) return;
      const reply = await sendToBackground({ type: "clear_done", url: data.url });
      if (reply.ok) await tellTab(data.tabId, { type: "refresh" }).catch(() => undefined);
      await rerender();
    },
    openSettings: () => void chrome.runtime.openOptionsPage(),
  };
}
