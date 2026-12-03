import EventMap from "./components/EventMap";
import { listEvents } from "../lib/store";

export default async function Home() {
  const stored = await listEvents(50).catch(() => []);
  const events =
    stored.length > 0
      ? stored.map((e) => ({
          id: e.id,
          class: e.class,
          confidence: e.confidence,
          lat: e.lat,
          lon: e.lon,
          uncertainty_m: e.uncertainty_m,
          timestamp: e.timestamp,
        }))
      : [
          {
            id: "demo-1",
            class: "GunshotLike",
            confidence: 0.91,
            lat: 0.52,
            lon: 35.27,
            uncertainty_m: 45,
            timestamp: Date.now() - 600000,
          },
          {
            id: "demo-2",
            class: "Vehicle",
            confidence: 0.84,
            lat: 0.48,
            lon: 35.22,
            uncertainty_m: 80,
            timestamp: Date.now() - 300000,
          },
        ];

  return (
    <main style={{ padding: "1.5rem", fontFamily: "system-ui", maxWidth: 1000, margin: "0 auto" }}>
      <h1>Distributed Acoustic Telescope</h1>
      <p style={{ color: "#444" }}>
        Localized events with uncertainty. Metadata only — no audio. API requires DAT_API_KEY.
      </p>
      <EventMap events={events} />
      <section style={{ marginTop: "1.5rem" }}>
        <h2>Recent events</h2>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "2px solid #ddd" }}>
              <th style={{ padding: 6 }}>Class</th>
              <th style={{ padding: 6 }}>Conf</th>
              <th style={{ padding: 6 }}>Uncertainty</th>
              <th style={{ padding: 6 }}>Nodes</th>
              <th style={{ padding: 6 }}>Location</th>
            </tr>
          </thead>
          <tbody>
            {events.map((e: any) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #eee" }}>
                <td style={{ padding: 6 }}>{e.class}</td>
                <td style={{ padding: 6 }}>{(e.confidence * 100).toFixed(0)}%</td>
                <td style={{ padding: 6 }}>±{Number(e.uncertainty_m).toFixed(0)} m</td>
                <td style={{ padding: 6 }}>{e.node_count ?? "—"}</td>
                <td style={{ padding: 6 }}>
                  {Number(e.lat).toFixed(3)}, {Number(e.lon).toFixed(3)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </main>
  );
}
