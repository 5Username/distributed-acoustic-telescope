import { NextRequest, NextResponse } from "next/server";
import { verifyApiKey, extractBearer } from "../../../lib/auth";
import { insertEvent, listEvents, LocalizedEvent } from "../../../lib/store";

export async function POST(req: NextRequest) {
  const key = extractBearer(req);
  if (!verifyApiKey(key)) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }

  const body = await req.json().catch(() => null);
  if (!body || typeof body !== "object") {
    return NextResponse.json({ error: "invalid" }, { status: 400 });
  }
  if (body.audio || body.waveform || body.samples || body.pcm) {
    return NextResponse.json({ error: "audio payloads are not accepted" }, { status: 400 });
  }
  if (!body.class || typeof body.confidence !== "number") {
    return NextResponse.json({ error: "missing fields" }, { status: 400 });
  }
  if (typeof body.uncertainty_m !== "number") {
    return NextResponse.json({ error: "uncertainty_m is required" }, { status: 400 });
  }

  const rec: LocalizedEvent = {
    id: body.event_id || `${body.class}-${Date.now()}`,
    class: String(body.class).slice(0, 32),
    confidence: Number(body.confidence),
    timestamp: Number(body.timestamp) || Date.now(),
    lat: Number(body.lat) || 0,
    lon: Number(body.lon) || 0,
    uncertainty_m: Number(body.uncertainty_m),
    node_count: Number(body.node_count) || 0,
    aggregator_id: body.aggregator_id ? String(body.aggregator_id) : undefined,
    received_at: Date.now(),
  };

  await insertEvent(rec);
  return NextResponse.json({ ok: true, id: rec.id });
}

export async function GET(req: NextRequest) {
  const key = extractBearer(req);
  if (!verifyApiKey(key)) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }
  const limit = Math.min(Number(req.nextUrl.searchParams.get("limit")) || 50, 200);
  const events = await listEvents(limit);
  return NextResponse.json({ events });
}
