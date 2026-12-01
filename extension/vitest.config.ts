import { readFileSync } from "node:fs";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [
    {
      name: "svg-text",
      transform(_code, id) {
        if (!id.endsWith(".svg")) return null;
        return `export default ${JSON.stringify(readFileSync(id, "utf8"))};`;
      },
    },
  ],
  test: { environment: "happy-dom", include: ["src/**/*.test.ts"] },
});
