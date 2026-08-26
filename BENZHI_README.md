# abrams-fc: Go headless HTTP API and CLI for Abrams water-cement strength

abrams-fc evaluates 28-day and age-adjusted concrete compressive strength from the water-cement ratio using Abrams, Bolomey or Feret, and serves the same kernels over HTTP.

## What it does

- Computes f_c28 and ACI age-adjusted f_c from w/c, cement class, and age.
- Inverts a target 28-day strength to the required water-cement ratio.
- Converts a curing-temperature history to Nurse-Saul equivalent age.
- Writes a versioned JSON mix snapshot and refuses empty or truncated files on read-back.

## How to run

```
go run . serve
go run . strength example/c30-0p5.json
```

## API

- `POST /api/strength` — mix JSON returns f_c, f_c28, and the design-grade verdict; illegal w/c or grade returns HTTP 422.
- `POST /api/design` — same kernel plus the gap to the design grade; unknown cement class returns HTTP 422.
- `GET /api/health` — liveness.

## Build

```
go build ./...
go test ./...
```
