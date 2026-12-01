import { ALLOWED_MIME, MAX_ATTACHMENTS, MAX_FILE_BYTES } from "../attachments";
import { t } from "../i18n";
import { button, el } from "./dom";

export interface FileList {
  root: HTMLElement;
  add(incoming: Iterable<File> | null | undefined): void;
  render(): void;
}

export interface FileOwner {
  files: File[];
}

// Each rejected file reports why; the first message stays visible until the next attempt.
export function createFileList(owner: FileOwner, showError: (text: string | null) => void): FileList {
  const root = el("div", "frc-files");

  const render = (): void => {
    root.replaceChildren();
    root.hidden = owner.files.length === 0;
    for (const file of owner.files) {
      const chip = el("span", "frc-file", file.name);
      const remove = button("", "×");
      remove.setAttribute("aria-label", t("button.remove_attachment"));
      remove.addEventListener("click", () => {
        owner.files = owner.files.filter((candidate) => candidate !== file);
        render();
      });
      chip.append(remove);
      root.append(chip);
    }
  };

  const reject = (file: File): string | null => {
    if (owner.files.length >= MAX_ATTACHMENTS) return t("error.file_count");
    if (file.size > MAX_FILE_BYTES) return t("error.file_too_large");
    if (!ALLOWED_MIME.has(file.type)) return t("error.file_type");
    return null;
  };

  const add = (incoming: Iterable<File> | null | undefined): void => {
    showError(null);
    for (const file of incoming ?? []) {
      const problem = reject(file);
      if (problem === null) owner.files.push(file);
      else showError(problem);
      if (owner.files.length >= MAX_ATTACHMENTS && problem === t("error.file_count")) break;
    }
    render();
  };

  return { root, add, render };
}
