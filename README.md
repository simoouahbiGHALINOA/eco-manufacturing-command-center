# eco-manufacturing-command-center

A deterministic production-shift board that evaluates work-cell availability, performance, quality, and maintenance timing.

## What it does

`AssessWorkCells` validates machine-shift snapshots, calculates OEE components and expected capacity, assigns an operational state, and ranks attention items:

- Maintenance due or overdue.
- Work cell stopped for the full planned shift.
- Bottleneck candidate below 60% OEE.
- Running cells for routine monitoring.

Input validation rejects duplicate cell IDs, impossible downtime/quantity values, invalid cycle rates, missing maintenance dates, and zero evaluation times. No production schedule or machine control is changed.

## Run

```powershell
go run ./cmd/demo
```

The sample uses invented work-cell names and shift metrics only. It is offline, makes no network calls, and does not connect to PLCs, MES, or maintenance systems.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Documentation

- [Architecture](docs/architecture.md)
- [Production board overview](docs/index.html)

The Pages workflow publishes the static `docs/` directory; repository Pages settings are not changed by this project.
