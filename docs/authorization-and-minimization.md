# Data Minimization & Authorization Protocol

## Purpose limitation
Distributed Acoustic Telescope may only be deployed under documented authorization for research, environmental monitoring, or community-security purposes. Covert monitoring of persons or groups without authorization is prohibited by the project charter.

## Data minimization rules
1. Nodes emit **EventNotice** only (timestamp, class, confidence, short non-semantic features). No waveforms.
2. Aggregators emit **LocalizedEvent** only (class, confidence, timestamp, location, **uncertainty**, node count). No waveforms.
3. Operator store retains LocalizedEvents for the minimum period required by the authorizing purpose, then deletes or anonymizes.
4. Raw intermediate samples exist only in volatile on-node buffers and are discarded after feature extraction.
5. Debugging captures of raw audio, if ever required in a lab, must be covered by a separate authorization and retention limit.

## Authorization checklist (before any field deployment)
- [ ] Written scope: who authorizes, geographic area, duration, target event classes
- [ ] Privacy / dual-use review completed or waived in writing by the authorizing body
- [ ] Node placement plan (buried / surface / floating) and public-notice policy if applicable
- [ ] Retention schedule for metadata
- [ ] Access-control list for the operator dashboard
- [ ] Radio and environmental permits as required by jurisdiction
- [ ] Incident process for misuse or data breach

## Prohibited configurations
- Continuous audio streaming endpoints
- Central archives of field waveforms
- Speaker identification or speech recognition modules
- Silent deployment in private spaces without authorization

## Review trigger
Any change that adds a new data type leaving the node or cluster requires an updated dual-use assessment and re-authorization.
