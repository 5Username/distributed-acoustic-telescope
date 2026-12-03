# Distributed Acoustic Telescope

Privacy-preserving distributed acoustic sensing for **authorized** research, environmental monitoring, and community security.

**Hard rules:** no continuous raw audio backhaul; on-device / edge processing; metadata + localization estimates only; uncertainty required; open for audit.

## Cycle 2 status
- Python TDOA mathematics + small-array simulation
- Rust on-node pipeline + timing model
- Go cluster aggregator protocol (EventNotice → LocalizedEvent)
- Operator map with uncertainty circles
- Strict data-minimization & authorization protocol

## Quick links
- [Architecture](docs/architecture.md)
- [Privacy & dual-use](docs/privacy-and-dual-use.md)
- [Authorization & minimization](docs/authorization-and-minimization.md)

## Local demo (dashboard)
```bash
cd dashboard && npm install && npm run dev
```

## Localization simulation
```bash
cd analysis/localization
python tdoa.py
```

## License
See LICENSE.
