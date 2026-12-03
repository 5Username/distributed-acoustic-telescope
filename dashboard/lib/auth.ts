import { timingSafeEqual } from "crypto";

export function verifyApiKey(provided: string | null | undefined): boolean {
  const expected = process.env.DAT_API_KEY;
  if (!expected) {
    if (process.env.DAT_ALLOW_INSECURE === "1") return true;
    return false;
  }
  if (!provided) return false;
  const a = Buffer.from(provided);
  const b = Buffer.from(expected);
  if (a.length !== b.length) return false;
  try {
    return timingSafeEqual(a, b);
  } catch {
    return false;
  }
}

export function extractBearer(req: Request): string | null {
  const h = req.headers.get("authorization") || "";
  if (h.startsWith("Bearer ")) return h.slice(7).trim();
  return req.headers.get("x-api-key");
}
