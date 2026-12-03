import { NextRequest, NextResponse } from "next/server";

// Accepts LocalizedEvent metadata only.

export async function POST(req: NextRequest) {
  const body = await req.json().catch(() => null);
  if (!body || typeof body !== "object") {
    return NextResponse.json({ error: "invalid" }, { status: 400 });
  }
  if (body.audio || body.waveform || body.samples || body.pcm) {
    return NextResponse.json(
      { error: "audio payloads are not accepted" },
      { status: 400 }
    );
  }
  if (!body.class || typeof body.confidence !== "number") {
    return NextResponse.json({ error: "missing fields" }, { status: 400 });
  }
  // TODO: auth, persistence, uncertainty validation
  return NextResponse.json({ ok: true });
}

export async function GET() {
  return NextResponse.json({ events: [] });
}
