const CHUNK = 0x8000;

export function bytesToBase64(bytes: Uint8Array): string {
  let binary = "";
  for (let i = 0; i < bytes.length; i += CHUNK) {
    binary += String.fromCharCode(...bytes.subarray(i, i + CHUNK));
  }
  return btoa(binary);
}

const BASE64_CHARS = /^[A-Za-z0-9+/]*={0,2}$/;

// Linear checks only: a nested-group regex overflows the stack on multi-megabyte input.
export function isPaddedBase64(text: string): boolean {
  return text.length > 0 && text.length % 4 === 0 && BASE64_CHARS.test(text);
}

export function decodedLength(base64: string): number {
  const padding = base64.endsWith("==") ? 2 : base64.endsWith("=") ? 1 : 0;
  return (base64.length / 4) * 3 - padding;
}
