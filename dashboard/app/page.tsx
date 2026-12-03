export default function Home() {
  return (
    <main style={{ padding: "2rem", fontFamily: "system-ui", maxWidth: 900 }}>
      <h1>Distributed Acoustic Telescope</h1>
      <p>
        Operator surface (scaffold). Displays localized event metadata and
        uncertainty only. No audio playback or waveform views exist by design.
      </p>
      <ul>
        <li>Map of localized events with uncertainty cues</li>
        <li>Timeline and class filters</li>
        <li>Node health / array geometry (future)</li>
      </ul>
    </main>
  );
}
