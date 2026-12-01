import { t } from "../i18n";
import { el } from "../ui/dom";

export const INSTALL_URL = "https://github.com/acikyer/firca#install-for-developers";

export function hostMissingCard(): HTMLElement {
  const card = el("div", "frc-group frc-host-missing");
  const link = el("a", "frc-btn secondary frc-cta", t("popup.host_missing_link"));
  link.href = INSTALL_URL;
  link.target = "_blank";
  link.rel = "noreferrer";
  card.append(el("div", "frc-group-title", t("popup.host_missing_title")), el("div", "frc-note", t("popup.host_missing_body")), link);
  return card;
}
