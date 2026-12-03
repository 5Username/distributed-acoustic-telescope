# Architecture (Cycle 1)

## High-level concept
A large number of low-cost acoustic nodes form one or more arrays. Nodes detect events of interest locally, exchange minimal timing / feature information with neighbors or aggregators, and participate in distributed or hierarchical localization. Only compact event reports reach the operator.

## Node classes (conceptual)
- **Buried / ground-coupled** — geophone or protected microphone for ground-borne and near-surface events.
- **Surface / elevated** — conventional MEMS or low-cost mic for air-borne events (gunshots, vehicles, wildlife).
- **Floating** — buoy-style for water / wetland environments (future).

## Processing tiers
1. **On-node (Rust)**  
   Continuous or duty-cycled sampling → DSP → lightweight classifier → confidence gate.  
   Emits only: event notice + compact feature vector + precise local timestamp.

2. **Local cluster / edge (Go + optional Python)**  
   Collects notices from multiple nodes, performs time-difference or energy-based localization, suppresses duplicates, forwards a single localized event report upstream.

3. **Regional / operator (TypeScript on Vercel + Python analysis)**  
   Ingests localized events, displays map + timeline, supports offline re-analysis and model updates. No raw audio.

## Localization approach (conceptual only)
- Time-difference of arrival (TDOA) using synchronized or partially synchronized clocks.
- Energy / amplitude ratios as a coarse complement.
- Hierarchical: local cluster first, wider net only for high-value events.
- Uncertainty must be reported with every estimate.

No accuracy or range figures are stated; they depend on geometry, synchronization, propagation, and SNR and must be measured.

## Networking
- Low-power local radio (LoRa-class or equivalent) and/or wired segments where available.
- Delay-tolerant, store-and-forward mesh (Go).
- Aggressive duty-cycling and data minimization.

## Explicit non-goals
- Continuous audio streaming or central spectrogram archives of field audio.
- Speaker identification or speech recognition.
- Covert deployment without authorization.
