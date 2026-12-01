import { build } from "esbuild";
import { cp, mkdir, rm } from "node:fs/promises";

const out = new URL("../dist/", import.meta.url);
const common = { bundle: true, target: "chrome120", outdir: "dist", loader: { ".svg": "text", ".css": "text" } };

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
await build({ ...common, entryPoints: { background: "src/background.ts" }, format: "esm" });
await build({
  ...common,
  entryPoints: { errorCapture: "src/errorCapture.ts", content: "src/content.ts" },
  format: "iife",
});
await cp("src/manifest.json", "dist/manifest.json");
await cp("src/_locales", "dist/_locales", { recursive: true });
await cp("src/icons", "dist/icons", { recursive: true });
await cp("src/fonts", "dist/fonts", { recursive: true });
