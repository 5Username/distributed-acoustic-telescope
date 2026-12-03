# Privacy and Dual-Use Analysis

## Capabilities that create risk
- Wide-area acoustic sensing can reveal human activity patterns.
- Buried and floating sensors can be difficult for the public to notice.
- Localization turns detection into tracking of sources over time.
- Scale (thousands of nodes) multiplies both utility and misuse potential.

## Design mitigations (mandatory)
1. **No continuous audio** — nodes never stream or store long raw recordings for off-site use.
2. **On-device / edge processing** — classification and initial localization features computed locally or at a nearby edge aggregator.
3. **Metadata + estimates only** — outbound data limited to event class, confidence, timestamp, node ID / rough position, and localization result (e.g. estimated source coordinates + uncertainty). No waveforms, no spectrograms of field audio, no speaker embeddings.
4. **Purpose limitation** — software and documentation state authorized research / environmental / community-security use only.
5. **Transparency** — open firmware and protocols so independent parties can verify the absence of hidden audio exfiltration paths.
6. **Access control** — operator dashboard and APIs require authentication; audit logging of queries.
7. **Retention limits** — event metadata retained only as long as the authorizing purpose requires.

## Dual-use statement
The same technology that can help detect illegal shooting, protect wildlife, or monitor infrastructure can be misused for population monitoring. Technical controls reduce but do not eliminate this risk. Deployment without proper authorization and oversight is prohibited by the project charter.

## Residual risks
- Metadata alone can still be sensitive when collected at scale and combined with other data.
- Physical security of nodes (tampering, relocation, theft).
- Regulatory status of radio and of acoustic monitoring in the deployment jurisdiction.

These risks must be addressed procedurally (authorization, governance, review) in addition to the technical measures above.
