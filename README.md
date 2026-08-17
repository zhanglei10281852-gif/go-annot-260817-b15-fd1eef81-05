# evsim — European EV Transition Capacity & Employment Simulator

A self-contained command-line tool that quantifies the production-capacity and
employment reallocation effects of electric-vehicle (EV) transition across
European countries. It ingests a structured per-country data table, validates
and cleans the data, computes base-year metrics, runs a configurable multi-year
scenario simulation, and outputs unified result tables with a horizontal
comparison of France, Germany, Italy, and Spain.

## Features

- **Offline**: no network access required; pure standard-library Go.
- **Data cleaning**: handles missing values (NaN) and out-of-bounds records.
- **Scenario simulation**: configurable penetration growth, employment
  coefficients, and investment elasticity.
- **Checkpoint & resume**: every pipeline step saves an intermediate JSON
  checkpoint. After interruption, re-running resumes from the latest completed
  step—no full recomputation.
- **Idempotent**: identical inputs always produce byte-for-byte identical output.
- **Readable errors**: invalid parameters, missing columns, or out-of-range
  penetration are reported with the offending field and location.

## Prerequisites

- Go 1.26

## Build

```sh
go build -o evsim ./cmd/evsim
```

## Usage

```sh
evsim -input examples/europe_input.csv -config examples/scenario.json -output output/ -checkpoints checkpoints/
```

### Flags

| Flag            | Default        | Description                                       |
|-----------------|----------------|---------------------------------------------------|
| `-input`        | *(required)*   | Path to the input CSV data file.                  |
| `-config`       | *(required)*   | Path to the scenario config JSON file.            |
| `-output`       | `output`       | Directory for result files.                       |
| `-checkpoints`  | `checkpoints`  | Directory for intermediate checkpoint files.     |
| `-clean`        | `false`        | Remove existing checkpoints before running.      |

## Input Format (CSV)

Required columns:

| Column               | Description                                  |
|----------------------|----------------------------------------------|
| `country`            | Country name.                                |
| `bev_registrations`  | Pure-electric registrations.                  |
| `hev_registrations`  | Hybrid registrations (may be empty → 0).      |
| `ice_registrations`  | Internal-combustion registrations.            |
| `domestic_production`| Domestic production volume.                   |
| `domestic_share`     | Domestic share of market [0,1] (may clamp).   |
| `employment`         | Automotive employment base (must be > 0).     |
| `gov_funding`        | Government special-program funding (millions).|

See `examples/europe_input.csv`.

## Scenario Config (JSON)

| Field                    | Legal range      | Description                         |
|--------------------------|------------------|-------------------------------------|
| `penetration_growth_rate`| [0, 1]           | Annual penetration growth rate.     |
| `employment_per_vehicle` | (0, 10]          | Jobs per BEV produced.              |
| `investment_elasticity`  | [0, 1]           | Jobs per unit of gov funding.       |
| `start_year`             | [2000, 2100]     | Simulation start year.              |
| `years_to_simulate`      | [1, 50]          | Number of years to simulate.        |
| `max_penetration`        | (0, 1]           | Penetration cap.                    |

See `examples/scenario.json`.

## Output Files

| File               | Description                                   |
|--------------------|-----------------------------------------------|
| `year_results.csv` | Year-by-year results for every country.       |
| `summary.csv`      | Aggregated base vs. final-year summary.       |
| `comparison.txt`   | Horizontal comparison of focus countries.     |

Intermediate checkpoints are written as JSON to the checkpoints directory.

## Checkpoint & Resume

Every step (parse → validate → configure → base metrics → simulate-year-N →
aggregate → compare → report) saves a checkpoint file. If the process is
interrupted (power loss, write failure, Ctrl-C), re-running resumes from the
last completed checkpoint. Use `-clean` to force a full recomputation.

## Simulation Model

For each country and year `t` (1-indexed from the start year):

```
penetration(t)   = min(penetration_0 × (1 + g)^t, max_penetration)
bev_production(t)= domestic_production × penetration(t)
prod_emp_delta   = (bev_production(t) − bev_production(0)) × employment_per_vehicle
inv_emp          = gov_funding × investment_elasticity
total_employment = employment_base + prod_emp_delta + inv_emp
```

## Testing

```sh
go test -timeout=120s -count=1 ./...
```

Tests cover normal paths, error paths, state transitions, concurrency /
cancellation, and failure recovery (checkpoint resume + idempotency).

## Docker

```sh
# Build (supports amd64 and arm64 via buildx)
docker buildx build --platform linux/amd64,linux/arm64 -t evsim:1.0 .

# Or a plain single-platform build
docker build -t evsim:1.0 .

# Run — mount input/config and an output volume
docker run --rm \
  -v "$(pwd)/examples:/data:ro" \
  -v "$(pwd)/output:/output" \
  -v "$(pwd)/checkpoints:/checkpoints" \
  evsim:1.0 \
  -input /data/europe_input.csv \
  -config /data/scenario.json \
  -output /output \
  -checkpoints /checkpoints
```

The final image contains only the `evsim` binary and minimal runtime
dependencies. No ports are exposed (this is a CLI tool, not a service).
