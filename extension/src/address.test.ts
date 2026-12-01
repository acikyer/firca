import { describe, expect, it } from "vitest";
import { pageUrl } from "./address";

describe("pageUrl", () => {
  it("keeps scheme, host, port and pathname only", () => {
    expect(pageUrl("https://example.com:8443/a/b?code=secret&x=1#frag")).toBe("https://example.com:8443/a/b");
  });
  it("rejects non-http schemes and garbage", () => {
    expect(pageUrl("javascript:alert(1)")).toBeNull();
    expect(pageUrl("chrome://extensions")).toBeNull();
    expect(pageUrl("not a url")).toBeNull();
  });
});
