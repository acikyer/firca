import { build } from "esbuild";
import { cp, mkdir, rm } from "node:fs/promises";

const out = new URL("../dist/", import.meta.url);

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
await build({
  entryPoints: ["src/background.ts"],
  bundle: true,
  format: "esm",
  target: "chrome120",
  outfile: "dist/background.js",
});
await cp("src/manifest.json", "dist/manifest.json");
await cp("src/_locales", "dist/_locales", { recursive: true });
