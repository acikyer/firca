import { decodedLength, isPaddedBase64 } from "./base64";
import type { WireFile } from "./contract";

export const MAX_ATTACHMENTS = 5;
export const MAX_FILE_BYTES = 4 * 1024 * 1024;
const MAX_NAME_LENGTH = 120;
export const ALLOWED_MIME = new Set([
  "image/png",
  "image/jpeg",
  "image/webp",
  "image/gif",
  "text/plain",
  "application/pdf",
  "application/json",
]);

function isValid(file: WireFile): boolean {
  if (typeof file?.name !== "string" || !ALLOWED_MIME.has(file.mime)) return false;
  if (typeof file.data !== "string" || !isPaddedBase64(file.data)) return false;
  const size = decodedLength(file.data);
  return size > 0 && size <= MAX_FILE_BYTES;
}

// One bad file rejects the whole batch so the user never sends a partial attachment set.
export function parseAttachments(files: WireFile[]): WireFile[] | null {
  if (files.length > MAX_ATTACHMENTS) return null;
  if (!files.every(isValid)) return null;
  return files.map((file) => ({ ...file, name: file.name.slice(0, MAX_NAME_LENGTH) }));
}
