import { describe, expect, it } from "vitest";
import { manifestVersion } from "./version.mjs";

describe("manifestVersion", () => {
  it("strips the leading v and accepts up to four numbers", () => {
    expect(manifestVersion("v1.2.3", "0.0.1")).toBe("1.2.3");
    expect(manifestVersion("2", "0.0.1")).toBe("2");
    expect(manifestVersion("1.2.3.4", "0.0.1")).toBe("1.2.3.4");
    expect(manifestVersion("v0.65535.0", "0.0.1")).toBe("0.65535.0");
  });

  it("keeps the source version when nothing is requested", () => {
    expect(manifestVersion(undefined, "0.0.1")).toBe("0.0.1");
    expect(manifestVersion("", "0.0.1")).toBe("0.0.1");
  });

  it("refuses versions Chrome would reject", () => {
    for (const bad of ["dev", "v0.2.0-rc.1", "1.2.3.4.5", "v", "1..2", "01.2.3", "1.02", "70000", "1.65536"]) {
      expect(() => manifestVersion(bad, "0.0.1")).toThrow(/not a Chrome extension version/);
    }
  });
});
