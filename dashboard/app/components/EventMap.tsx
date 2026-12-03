"use client";

import { useEffect, useRef } from "react";

export type LocEvent = {
  id: string;
  class: string;
  confidence: number;
  lat: number;
  lon: number;
  uncertainty_m: number;
  timestamp: number;
};

export default function EventMap({ events }: { events: LocEvent[] }) {
  const ref = useRef<HTMLDivElement>(null);
  const mapRef = useRef<any>(null);

  useEffect(() => {
    if (typeof window === "undefined" || !ref.current) return;
    let cancelled = false;

    (async () => {
      const L = await import("leaflet");
      if (cancelled || !ref.current) return;
      if (mapRef.current) mapRef.current.remove();

      const map = L.map(ref.current).setView([0.5, 35.3], 8);
      L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
        attribution: "&copy; OpenStreetMap",
      }).addTo(map);

      events.forEach((e) => {
        const color =
          e.class === "GunshotLike"
            ? "#c0392b"
            : e.class === "Vehicle"
            ? "#2980b9"
            : e.class === "Wildlife"
            ? "#27ae60"
            : "#8e44ad";

        // Uncertainty visualized as a translucent circle (meters → rough degrees)
        const radiusM = Math.max(e.uncertainty_m, 10);
        L.circle([e.lat, e.lon], {
          radius: radiusM,
          color,
          fillColor: color,
          fillOpacity: 0.15,
          weight: 1,
        }).addTo(map);

        L.circleMarker([e.lat, e.lon], {
          radius: 6,
          color,
          fillColor: color,
          fillOpacity: 0.9,
        })
          .bindPopup(
            `<strong>${e.class}</strong><br/>conf ${(e.confidence * 100).toFixed(
              0
            )}%<br/>unc ±${e.uncertainty_m.toFixed(0)} m<br/>${new Date(
              e.timestamp
            ).toISOString()}`
          )
          .addTo(map);
      });

      if (events.length) {
        const b = L.latLngBounds(events.map((e) => [e.lat, e.lon] as [number, number]));
        map.fitBounds(b.pad(0.3));
      }
      mapRef.current = map;
    })();

    return () => {
      cancelled = true;
      if (mapRef.current) {
        mapRef.current.remove();
        mapRef.current = null;
      }
    };
  }, [events]);

  return (
    <div
      ref={ref}
      style={{ height: 420, width: "100%", borderRadius: 8, border: "1px solid #ccc" }}
    />
  );
}
