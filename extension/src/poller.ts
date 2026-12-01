export const FAST_INTERVAL_MS = 2_500;
export const SLOW_INTERVAL_MS = 20_000;

export interface PollPin {
  status: string;
}

export function nextInterval(pins: readonly PollPin[]): number {
  const active = pins.some((pin) => pin.status === "pending" || pin.status === "started");
  return active ? FAST_INTERVAL_MS : SLOW_INTERVAL_MS;
}

export interface PollerDeps {
  fetchPins: () => Promise<readonly PollPin[] | null>;
  isVisible: () => boolean;
}

// Hidden tabs never poll; the visible tab polls fast only while a request is still in flight.
export function createPoller(deps: PollerDeps) {
  let timer: ReturnType<typeof setTimeout> | undefined;

  const schedule = (ms: number): void => {
    clearTimeout(timer);
    timer = setTimeout(() => {
      if (deps.isVisible()) void poll();
    }, ms);
  };

  async function poll(): Promise<void> {
    clearTimeout(timer);
    let interval = SLOW_INTERVAL_MS;
    try {
      const pins = await deps.fetchPins();
      if (pins) interval = nextInterval(pins);
    } finally {
      schedule(interval);
    }
  }

  const stop = (): void => clearTimeout(timer);
  return { poll, stop };
}
