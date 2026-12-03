# Distributed Acoustic Telescope

Privacy-preserving distributed acoustic sensing for **authorized** research, environmental monitoring, and community security.

**Hard rules:** no continuous raw audio; metadata + localization + uncertainty only; authorization required before field work.

## Cycle 3 status
- Go TDOA localizer integrated into cluster aggregator
- Dashboard API: API-key auth + persistence (uncertainty required)
- Multi-cluster simulation with duplicate suppression
- Controlled test-range experiment plan (authorization-first)

## Quick commands
```bash
# Multi-cluster simulation
cd mesh && go run ./cmd/sim_multicluster

# Aggregator demo
go run ./cmd/aggregator

# Dashboard
cd dashboard && npm install
DAT_API_KEY=devkey npm run dev
```

## Docs
- [Authorization & minimization](docs/authorization-and-minimization.md)
- [Test-range experiment plan](docs/test-range-experiment-plan.md)
- [Privacy & dual-use](docs/privacy-and-dual-use.md)

## License
See LICENSE.
