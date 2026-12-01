// Builds firca-setup: extension first, then the host, then the setup binary that embeds both.
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const hostDir = join(root, "host");
const assets = join(hostDir, "cmd", "firca-setup", "assets");
const outDir = join(hostDir, "dist");
const targets = [
  ["windows", "amd64"],
  ["windows", "arm64"],
  ["darwin", "arm64"],
  ["darwin", "amd64"],
  ["linux", "amd64"],
  ["linux", "arm64"],
];
const goversioninfo = "github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0";

const args = process.argv.slice(2);
const version = valueOf("--version") ?? "dev";
const only = valueOf("--target");
const selected = only ? targets.filter(([os, arch]) => `${os}/${arch}` === only) : targets;
if (selected.length === 0) fail(`unknown --target ${only}; expected one of ${targets.map((t) => t.join("/")).join(", ")}`);

function valueOf(flag) {
  const i = args.indexOf(flag);
  return i >= 0 ? args[i + 1] : undefined;
}

function fail(message) {
  console.error(`build-setup: ${message}`);
  process.exit(1);
}

function run(cmd, cmdArgs, options = {}) {
  execFileSync(cmd, cmdArgs, { stdio: "inherit", shell: process.platform === "win32" && cmd === "npm", ...options });
}

function cleanAssets() {
  for (const name of readdirSync(assets)) if (name !== "README.txt") rmSync(join(assets, name), { recursive: true, force: true });
}

function goEnv(os, arch) {
  return { ...process.env, CGO_ENABLED: "0", GOOS: os, GOARCH: arch };
}

function buildGo(os, arch, pkg, output) {
  const flags = ["build", "-trimpath", "-ldflags", `-s -w -X main.version=${version}`, "-o", output, pkg];
  run("go", flags, { cwd: hostDir, env: goEnv(os, arch) });
}

function windowsResource(arch) {
  const semver = version.replace(/^v/, "").split(/[.-]/).map((n) => Number.parseInt(n, 10) || 0);
  const info = {
    FixedFileInfo: { FileVersion: { Major: semver[0] ?? 0, Minor: semver[1] ?? 0, Patch: semver[2] ?? 0, Build: 0 } },
    StringFileInfo: { ProductName: "Firca", FileDescription: "Firca setup", ProductVersion: version.replace(/^v/, ""), OriginalFilename: "firca-setup.exe" },
    IconPath: join(root, "docs", "assets", "firca.ico"),
  };
  const jsonPath = join(assets, "versioninfo.json");
  writeFileSync(jsonPath, JSON.stringify(info));
  const out = join(hostDir, "cmd", "firca-setup", `resource_windows_${arch}.syso`);
  run("go", ["run", goversioninfo, ...(arch === "arm64" ? ["-arm", "-64"] : arch === "amd64" ? ["-64"] : []), "-o", out, jsonPath], { cwd: hostDir });
  rmSync(jsonPath);
  return out;
}

if (valueOf("--version")) process.env.FIRCA_VERSION = version;
run("npm", ["run", "build", "--workspace", "extension"], { cwd: root });
mkdirSync(outDir, { recursive: true });
for (const [os, arch] of selected) {
  cleanAssets();
  buildGo(os, arch, "./cmd/firca-host", join(assets, "firca-host.bin"));
  cpSync(join(root, "extension", "dist"), join(assets, "extension"), { recursive: true });
  const syso = os === "windows" ? windowsResource(arch) : undefined;
  const name = `firca-setup-${os === "darwin" ? "macos" : os}-${arch}${os === "windows" ? ".exe" : ""}`;
  try {
    buildGo(os, arch, "./cmd/firca-setup", join(outDir, name));
  } finally {
    if (syso) rmSync(syso, { force: true });
  }
  console.log(`built ${join(outDir, name)}`);
}
cleanAssets();
