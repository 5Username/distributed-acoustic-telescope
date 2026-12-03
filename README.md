# Distributed Acoustic Telescope

**Privacy-preserving distributed acoustic sensing for authorized research, environmental monitoring, and community security.**

## Mandate
Design arrays of large numbers of low-cost sensors (buried, surface, or floating) that detect and localize:
- Gunshot-like impulsive events
- Wildlife
- Vehicles
- Certain underground / ground-coupled acoustic activity

across wide areas (conceptually tens of kilometers scale).

## Non-negotiable constraints
- **No continuous raw audio backhaul**
- On-device or near-edge heavy filtering and feature extraction
- Only high-confidence event metadata, coarse features, and localization estimates leave the local network
- Privacy-preserving and dual-use aware by design
- Open architecture for independent audit

## Intended use
Authorized research, environmental (wildlife), and community-security applications. Covert mass surveillance or unauthorized monitoring of people is explicitly out of scope.

## Languages & stack
- **Rust** — edge firmware, real-time DSP, on-device classification
- **Python** — offline analysis, localization solvers, model training, Grok integration
- **Go** — mesh / delay-tolerant networking, gateway services
- **TypeScript** — Vercel operator dashboard and API

## Status
Cycle 1 — charter, architecture, privacy/dual-use analysis, repository skeleton.

No performance, range, or localization-accuracy numbers are claimed.
