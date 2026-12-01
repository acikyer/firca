import { describe, expect, it } from "vitest";
import { addEntry, clip, type ErrorEntry, recentErrors } from "./errorLog";

describe("error log", () => {
  it("reports only the last 30 seconds with the elapsed time", () => {
    const entries: ErrorEntry[] = [];
    addEntry(entries, "[http 401] GET /auth/me", 0);
    addEntry(entries, "[error] TypeError: x is null", 50_000);
    expect(recentErrors(entries, 60_000)).toEqual(["10 sn önce [error] TypeError: x is null"]);
  });

  it("keeps an entry exactly 30 seconds old", () => {
    const entries: ErrorEntry[] = [];
    addEntry(entries, "[error] edge", 0);
    expect(recentErrors(entries, 30_000)).toEqual(["30 sn önce [error] edge"]);
    expect(recentErrors(entries, 30_001)).toEqual([]);
  });

  it("collapses a repeated line into one entry and refreshes its time", () => {
    const entries: ErrorEntry[] = [];
    addEntry(entries, "[http 500] POST /api", 0);
    addEntry(entries, "[http 500] POST /api", 40_000);
    expect(recentErrors(entries, 45_000)).toEqual(["5 sn önce [http 500] POST /api"]);
  });

  it("keeps at most 20 entries and drops the oldest", () => {
    const entries: ErrorEntry[] = [];
    for (let i = 0; i < 25; i++) addEntry(entries, `error ${i}`, i);
    expect(entries).toHaveLength(20);
    expect(entries[0]?.line).toBe("error 5");
  });

  it("clips a line to 360 characters with an ellipsis and ignores blanks", () => {
    const entries: ErrorEntry[] = [];
    addEntry(entries, "a".repeat(400), 0);
    addEntry(entries, "   ", 0);
    expect(entries).toHaveLength(1);
    expect(entries[0]?.line).toHaveLength(360);
    expect(entries[0]?.line.endsWith("…")).toBe(true);
    expect(clip("a\n b")).toBe("a b");
  });
});
