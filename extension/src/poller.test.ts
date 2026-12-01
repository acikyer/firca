import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createPoller, nextInterval } from "./poller";

const FAST_INTERVAL_MS = 2_500;
const SLOW_INTERVAL_MS = 20_000;

describe("nextInterval", () => {
  it("is 2.5 s while a pin is pending or started", () => {
    expect(nextInterval([{ status: "pending" }])).toBe(FAST_INTERVAL_MS);
    expect(nextInterval([{ status: "done" }, { status: "started" }])).toBe(FAST_INTERVAL_MS);
  });
  it("is slow when nothing is active, undelivered included", () => {
    expect(nextInterval([])).toBe(SLOW_INTERVAL_MS);
    expect(nextInterval([{ status: "done" }, { status: "undelivered" }])).toBe(SLOW_INTERVAL_MS);
  });
});

describe("createPoller", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("reschedules at 2.5 s while active and 20 s otherwise", async () => {
    const fetchPins = vi.fn().mockResolvedValueOnce([{ status: "started" }]).mockResolvedValue([]);
    const poller = createPoller({ fetchPins, isVisible: () => true });
    await poller.poll();
    expect(fetchPins).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(FAST_INTERVAL_MS - 1);
    expect(fetchPins).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(fetchPins).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(SLOW_INTERVAL_MS - 1);
    expect(fetchPins).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(1);
    expect(fetchPins).toHaveBeenCalledTimes(3);
    poller.stop();
  });

  it("falls back to the slow interval when the fetch fails", async () => {
    const fetchPins = vi.fn().mockResolvedValue(null);
    const poller = createPoller({ fetchPins, isVisible: () => true });
    await poller.poll();
    await vi.advanceTimersByTimeAsync(FAST_INTERVAL_MS);
    expect(fetchPins).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(SLOW_INTERVAL_MS);
    expect(fetchPins).toHaveBeenCalledTimes(2);
    poller.stop();
  });

  it("does not schedule while the tab is hidden and stop cancels the timer", async () => {
    let visible = false;
    const fetchPins = vi.fn().mockResolvedValue([{ status: "pending" }]);
    const poller = createPoller({ fetchPins, isVisible: () => visible });
    await poller.poll();
    await vi.advanceTimersByTimeAsync(SLOW_INTERVAL_MS * 2);
    expect(fetchPins).toHaveBeenCalledTimes(1);
    visible = true;
    await poller.poll();
    poller.stop();
    await vi.advanceTimersByTimeAsync(SLOW_INTERVAL_MS * 2);
    expect(fetchPins).toHaveBeenCalledTimes(2);
  });
});
