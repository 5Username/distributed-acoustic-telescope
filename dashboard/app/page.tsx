import EventMap from "./components/EventMap";

// Demo events with uncertainty — replace with API data in production.
const demoEvents = [
  {
    id: "1",
    class: "GunshotLike",
    confidence: 0.91,
    lat: 0.52,
    lon: 35.27,
    uncertainty_m: 45,
    timestamp: Date.now() - 600000,
  },
  {
    id: "2",
    class: "Vehicle",
    confidence: 0.84,
    lat: 0.48,
    lon: 35.22,
    uncertainty_m: 80,
    timestamp: Date.now() - 300000,
  },
  {
    id: "3",
    class: "Wildlife",
    confidence: 0.77,
    lat: 0.55,
    lon: 35.33,
    uncertainty_m: 120,
    timestamp: Date.now() - 120000,
  },
];

export default function Home() {
  return (
    <main style={{ padding: "1.5rem", fontFamily: "system-ui", maxWidth: 1000, margin: "0 auto" }}>
      <h1>Distributed Acoustic Telescope</h1>
      <p style={{ color: "#444" }}>
        Localized events with uncertainty. Metadata only — no audio.
      </p>
      <EventMap events={demoEvents} />
      <section style={{ marginTop: "1.5rem" }}>
        <h2>Recent events</h2>
        <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 14 }}>
          <thead>
            <tr style={{ textAlign: "left", borderBottom: "2px solid #ddd" }}>
              <th style={{ padding: 6 }}>Class</th>
              <th style={{ padding: 6 }}>Conf</th>
              <th style={{ padding: 6 }}>Uncertainty</th>
              <th style={{ padding: 6 }}>Location</th>
            </tr>
          </thead>
          <tbody>
            {demoEvents.map((e) => (
              <tr key={e.id} style={{ borderBottom: "1px solid #eee" }}>
                <td style={{ padding: 6 }}>{e.class}</td>
                <td style={{ padding: 6 }}>{(e.confidence * 100).toFixed(0)}%</td>
                <td style={{ padding: 6 }}>±{e.uncertainty_m} m</td>
                <td style={{ padding: 6 }}>
                  {e.lat.toFixed(3)}, {e.lon.toFixed(3)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </main>
  );
}
