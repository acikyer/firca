import { build } from "esbuild";
import { cp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { manifestVersion } from "./version.mjs";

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
await build({
  ...common,
  entryPoints: { popup: "src/popup/popup.ts", options: "src/options/options.ts" },
  format: "iife",
});
const pageStyles = await Promise.all(["base", "box"].map((name) => readFile(`src/ui/css/${name}.css`, "utf8")));
await writeFile("dist/pages.css", [...pageStyles, await readFile("src/pages/pages.css", "utf8")].join("\n"));
await cp("src/popup/popup.html", "dist/popup.html");
await cp("src/options/options.html", "dist/options.html");
const manifest = JSON.parse(await readFile("src/manifest.json", "utf8"));
manifest.version = manifestVersion(process.env.FIRCA_VERSION, manifest.version);
await writeFile("dist/manifest.json", `${JSON.stringify(manifest, null, 2)}\n`);
await cp("src/_locales", "dist/_locales", { recursive: true });
await cp("src/icons", "dist/icons", { recursive: true });
await cp("src/fonts", "dist/fonts", { recursive: true });
