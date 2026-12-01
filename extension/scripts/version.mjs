const VERSION = /^v?((?:0|[1-9]\d{0,4})(?:\.(?:0|[1-9]\d{0,4})){0,3})$/;
const MAX_PART = 65535;

// Chrome accepts one to four dot-separated integers from 0 to 65535 without leading zeros; an unset variable keeps the source version.
export function manifestVersion(requested, fallback) {
  if (requested === undefined || requested === "") return fallback;
  const match = VERSION.exec(requested);
  if (!match || match[1].split(".").some((part) => Number(part) > MAX_PART)) {
    throw new Error(`FIRCA_VERSION "${requested}" is not a Chrome extension version (expected v1.2.3)`);
  }
  return match[1];
}
