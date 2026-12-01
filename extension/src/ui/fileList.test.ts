import { beforeEach, describe, expect, it, vi } from "vitest";
import { setLanguage } from "../i18n";
import { createFileList } from "./fileList";

const file = (name: string, type: string, size = 10): File => {
  const made = new File(["x"], name, { type });
  Object.defineProperty(made, "size", { value: size });
  return made;
};

describe("file list", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", { i18n: { getUILanguage: () => "en" }, storage: { local: { get: async () => ({}) } } });
    setLanguage("en");
  });

  it("accepts allowed files and reports each rejected one", () => {
    const owner = { files: [] as File[] };
    const errors: (string | null)[] = [];
    const list = createFileList(owner, (text) => errors.push(text));
    list.add([file("a.png", "image/png"), file("big.png", "image/png", 4 * 1024 * 1024 + 1), file("x.zip", "application/zip")]);
    expect(owner.files.map((f) => f.name)).toEqual(["a.png"]);
    expect(errors).toContain("File is too large (max 4 MB).");
    expect(errors.at(-1)).toBe("This file type is not supported.");
  });

  it("stops at five files", () => {
    const owner = { files: [] as File[] };
    const errors: (string | null)[] = [];
    const list = createFileList(owner, (text) => errors.push(text));
    list.add(Array.from({ length: 7 }, (_, i) => file(`f${i}.png`, "image/png")));
    expect(owner.files).toHaveLength(5);
    expect(errors.at(-1)).toBe("You can attach up to 5 files.");
  });

  it("removes a file with its × button", () => {
    const owner = { files: [] as File[] };
    const list = createFileList(owner, () => undefined);
    list.add([file("a.png", "image/png"), file("b.png", "image/png")]);
    list.root.querySelector("button")?.click();
    expect(owner.files.map((f) => f.name)).toEqual(["b.png"]);
  });
});
