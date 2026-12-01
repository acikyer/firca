import { loadLanguage, t } from "../i18n";
import { pageRoot } from "../pages/widgets";
import { el } from "../ui/dom";
import { loadFonts } from "../ui/fonts";
import { createActions } from "./actions";
import { popupBody } from "./body";
import { loadPopupData } from "./data";
import { connectionOf } from "./model";
import { footer, header } from "./sections";

const root = pageRoot();

async function render(): Promise<void> {
  const data = await loadPopupData();
  const connection = connectionOf(data);
  const actions = createActions(data, render);
  const card = el("div", "frc-popup");
  card.append(header(connection), popupBody(data, actions), footer(data, actions));
  root.replaceChildren(card);
  document.title = t("app.name");
}

async function start(): Promise<void> {
  await Promise.all([loadLanguage(), loadFonts()]);
  await render();
}

void start();
