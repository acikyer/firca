import { beforeAll, describe, expect, it, vi } from "vitest";
import { readPageErrors } from "./errorBridge";

const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("errorCapture (MAIN world script)", () => {
  const originalFetch = vi.fn();
  beforeAll(async () => {
    originalFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes("boom")) throw new TypeError("Failed to fetch");
      return new Response("x", { status: url.includes("missing") ? 404 : 200 });
    });
    window.fetch = originalFetch as unknown as typeof window.fetch;
    await import("./errorCapture");
  });

  it("records window errors, rejections and resource failures in the bridge format", async () => {
    window.dispatchEvent(new ErrorEvent("error", { message: "x is null", filename: "https://a.test/app.js?v=1", lineno: 7 }));
    window.dispatchEvent(Object.assign(new Event("unhandledrejection"), { reason: new RangeError("deep") }));
    const img = document.createElement("img");
    img.setAttribute("src", "https://a.test/pic.png?token=s");
    document.body.append(img);
    img.dispatchEvent(new Event("error"));
    const lines = readPageErrors();
    expect(lines).toContain("0 sn önce [error] x is null (https://a.test/app.js:7)");
    expect(lines).toContain("0 sn önce [rejection] RangeError: deep");
    expect(lines).toContain("0 sn önce [resource] <img> https://a.test/pic.png");
  });

  it("records fetch HTTP errors and network failures, not successes", async () => {
    await window.fetch("https://a.test/ok");
    await window.fetch("https://a.test/missing?q=1", { method: "post" });
    await expect(window.fetch("https://a.test/boom")).rejects.toThrow("Failed to fetch");
    const lines = readPageErrors();
    expect(lines.some((l) => l.includes("[http 404] POST https://a.test/missing"))).toBe(true);
    expect(lines.some((l) => l.includes("[fetch] GET https://a.test/boom: TypeError: Failed to fetch"))).toBe(true);
    expect(lines.some((l) => l.includes("/ok"))).toBe(false);
    expect(lines.some((l) => l.includes("q=1"))).toBe(false);
  });

  it("records XHR HTTP errors", async () => {
    const xhr = new XMLHttpRequest();
    Object.defineProperty(xhr, "status", { value: 500 });
    xhr.open("get", "https://a.test/xhr?z=1");
    xhr.dispatchEvent(new Event("loadend"));
    await flush();
    expect(readPageErrors().some((l) => l.endsWith("[http 500] GET https://a.test/xhr"))).toBe(true);
  });

  it("attributes a reused XHR to its latest open() call only", () => {
    const xhr = new XMLHttpRequest();
    let status = 404;
    Object.defineProperty(xhr, "status", { get: () => status });
    xhr.open("get", "https://a.test/first-reused");
    xhr.dispatchEvent(new Event("loadend"));
    status = 500;
    xhr.open("post", "https://a.test/second-reused");
    xhr.dispatchEvent(new Event("loadend"));
    const lines = readPageErrors();
    expect(lines.filter((l) => l.includes("[http 500]") && l.includes("second-reused"))).toHaveLength(1);
    expect(lines.some((l) => l.includes("[http 500] GET https://a.test/first-reused"))).toBe(false);
    expect(lines.some((l) => l.includes("[http 404] GET https://a.test/first-reused"))).toBe(true);
  });

  it("sends at most the last 15 lines", () => {
    for (let i = 0; i < 20; i++) window.dispatchEvent(new ErrorEvent("error", { message: `bulk ${i}` }));
    const lines = readPageErrors();
    expect(lines).toHaveLength(15);
    expect(lines[14]).toContain("bulk 19");
  });
});
