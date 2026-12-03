# Roadmap

## Phase 0 — Charter & skeleton (current)
- Privacy / dual-use analysis
- Architecture
- Repository layout
- Language skeletons

## Phase 1 — Single-node detection
- Rust DSP + classifier scaffold on a low-cost MCU
- Event metadata serial output only

## Phase 2 — Small array localization
- Time-stamped event notices
- Simple TDOA or energy localization in Python/Go for a handful of nodes
- Controlled test range only

## Phase 3 — Mesh & DTN
- Go networking, store-and-forward, cluster aggregator

## Phase 4 — Operator surface
- TypeScript dashboard (map, timeline, uncertainty visualization)
- Authenticated API, audit log

## Phase 5 — Scale & hardening
- Simulation of large arrays
- Power, cost, and deployment studies (measured, not claimed)
- External privacy / dual-use review before any wide-area pilot

No deployment at “thousands of nodes” scale until Phases 0–5 and external review are complete.
