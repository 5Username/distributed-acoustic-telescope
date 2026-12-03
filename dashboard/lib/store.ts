export type LocalizedEvent = {
  id: string;
  class: string;
  confidence: number;
  timestamp: number;
  lat: number;
  lon: number;
  uncertainty_m: number;
  node_count: number;
  aggregator_id?: string;
  received_at: number;
};

const g = globalThis as unknown as { __dat_events?: LocalizedEvent[] };
if (!g.__dat_events) g.__dat_events = [];

export async function insertEvent(e: LocalizedEvent): Promise<void> {
  g.__dat_events!.push(e);
  if (g.__dat_events!.length > 1000) {
    g.__dat_events!.splice(0, g.__dat_events!.length - 1000);
  }
}

export async function listEvents(limit = 50): Promise<LocalizedEvent[]> {
  return [...(g.__dat_events || [])]
    .sort((a, b) => b.received_at - a.received_at)
    .slice(0, limit);
}
