# Controlled Test-Range Experiment Plan

**Authorization-first.** No field activity under this plan may begin without written authorization covering purpose, area, duration, and data handling.

## 1. Objectives (limited)
- Validate on-node detection of controlled impulsive sources (e.g. starter pistol or certified blank at a safe test range).
- Validate timing pipeline and EventNotice generation.
- Exercise cluster aggregation + TDOA localization on a small fixed array (3–8 nodes).
- Measure (not claim) practical localization residual under known geometry.

## 2. Non-objectives
- Wide-area deployment
- Covert placement
- Collection of ambient human speech
- Performance claims for operational use

## 3. Preconditions
- [ ] Written authorization from the range operator / landowner / relevant authority
- [ ] Safety plan for any acoustic sources used
- [ ] Privacy review acknowledged (see project dual-use docs)
- [ ] Node positions surveyed in a local metric frame
- [ ] Retention limit defined for any temporary debug logs

## 4. Array layout (example)
- 4–6 surface nodes in a non-collinear polygon, baseline tens to a few hundred meters
- Known GPS or total-station positions converted to local meters
- One cluster aggregator with pre-loaded node geometry

## 5. Procedure (high level)
1. Deploy nodes, verify heartbeats and timebase sync method under test.
2. Emit controlled sources at surveyed locations.
3. Record only EventNotices and LocalizedEvents (no raw audio archive).
4. Compare estimated positions + uncertainty proxy to surveyed source positions.
5. Document residuals, failures, and any false notices from ambient noise.
6. Wipe volatile buffers; retain only metadata needed for the analysis report.

## 6. Success criteria for this experiment type
- System produces LocalizedEvents with required uncertainty field.
- No raw audio leaves the nodes.
- Duplicate notices are suppressed.
- Residuals are documented honestly (including failures).

## 7. Report contents
- Authorization reference
- Geometry and source log
- Detection / localization results table
- Explicit statement of limitations and non-transferability to other environments
