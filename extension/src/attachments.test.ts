import { describe, expect, it } from "vitest";
import { parseAttachments } from "./attachments";
import { bytesToBase64, decodedLength } from "./base64";

const file = (name = "a.png", mime = "image/png", size = 3) => ({
  name,
  mime,
  data: bytesToBase64(new Uint8Array(size).fill(7)),
});

describe("parseAttachments", () => {
  it("accepts up to 5 files and truncates names to 120 characters", () => {
    const parsed = parseAttachments([file("n".repeat(200)), file(), file(), file(), file()]);
    expect(parsed).toHaveLength(5);
    expect(parsed?.[0]?.name).toHaveLength(120);
  });

  it("rejects the whole batch for a sixth file", () => {
    expect(parseAttachments(Array.from({ length: 6 }, () => file()))).toBeNull();
  });

  it("rejects a disallowed type and malformed or empty data", () => {
    expect(parseAttachments([file("a.exe", "application/x-msdownload")])).toBeNull();
    expect(parseAttachments([{ name: "a", mime: "image/png", data: "not base64!" }])).toBeNull();
    expect(parseAttachments([{ name: "a", mime: "image/png", data: "" }])).toBeNull();
  });

  it("accepts exactly 4 MB and rejects one byte more", () => {
    expect(parseAttachments([file("a", "text/plain", 4 * 1024 * 1024)])).toHaveLength(1);
    expect(parseAttachments([file("a", "text/plain", 4 * 1024 * 1024 + 1)])).toBeNull();
  });

  it("round-trips base64 length with padding", () => {
    for (const size of [1, 2, 3, 4, 100_000]) {
      expect(decodedLength(bytesToBase64(new Uint8Array(size)))).toBe(size);
    }
  });
});

describe("isPaddedBase64 shape", () => {
  it("rejects bad length, interior padding and non-alphabet characters", async () => {
    const { isPaddedBase64 } = await import("./base64");
    expect(isPaddedBase64("QUJD")).toBe(true);
    expect(isPaddedBase64("QUJ")).toBe(false);
    expect(isPaddedBase64("QU=D")).toBe(false);
    expect(isPaddedBase64("QUJ-")).toBe(false);
    expect(isPaddedBase64("====")).toBe(false);
  });
});
