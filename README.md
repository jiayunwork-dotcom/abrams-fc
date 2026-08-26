# abrams-fc

`abrams-fc` evaluates concrete compressive strength from the water-cement
ratio. It is delivered as a headless HTTP service and a small CLI; it
serves no web frontend.

You give it a water-cement ratio, a cement strength class (32.5 / 42.5 /
52.5), and an age. It reports 28-day strength, the ACI age factor, the
age-adjusted f_c, and whether that value meets a design grade. Three
pinned formulas are available: Abrams, Bolomey, and Feret. A Nurse-Saul
equivalent-age path converts a curing-temperature history into the age
that the maturity curve actually sees. EN 206 exposure classes cap the
allowed w/c independently of the strength verdict. Mix results can be
written as a versioned JSON snapshot and read back.

The kernel is a water-cement / paste-concentration strength calculator.
It is not a full mix-design optimiser and does not schedule production.

## How the calculation works

Abrams:

    f_c28 = A / B^(w/c)

Bolomey:

    f_c28 = K (c/w − κ)

Feret:

    γ     = V_c / (V_c + V_w + V_a)
    f_c28 = K_f · γ²

ACI age factor:

    f(t) = f_28 · t / (a + b·t)

with a + 28b = 28, so the factor at 28 days is exactly 1.

Nurse-Saul equivalent age (datum −10 °C, reference 20 °C):

    t_e = Σ (T − T0) Δt  /  (T_ref − T0)

Raising only the curing temperature raises t_e and therefore f_c at a
fixed calendar age. A temperature at or below the datum is rejected.

## HTTP API

With no arguments, or with the `serve` subcommand, the process listens
on `:8080`:

```
go run .
go run . serve
```

`GET /api/health` returns `{"status":"ok"}`.

`POST /api/strength` evaluates a mix:

```
{
  "waterCementRatio": 0.5,
  "cementGrade": "42.5",
  "ageDays": 28,
  "designGradeMpa": 30,
  "model": "abrams"
}
```

`POST /api/design` returns the same kernel result plus the gap to the
design grade.

Illegal domain input (w/c ≤ 0, unknown cement class, non-positive age)
returns HTTP 422. Malformed JSON returns HTTP 400.

## CLI usage

```
go build -o abrams-fc .
./abrams-fc strength example/c30-0p5.json
./abrams-fc design example/c30-0p5.json --target 35
./abrams-fc sweep example/c30-0p5.json
```

| Subcommand | Role |
|---|---|
| `strength <file.json>` | compute f_c and the design-grade verdict |
| `design <file.json> [--target M]` | invert the 28-day target to a water-cement ratio |
| `sweep <file.json>` | 28-day strength over w/c 0.40–0.80 |
| `maturity <file.json>` | age factors at 3/7/14/21/28/56 days |
| `compare [--wc 0.5] [--model abrams]` | three cement classes at one w/c |
| `verify <file.json>` | kernel cross-consistency rules |
| `serve` | start the HTTP API on :8080 |

Scenario JSON fields:

- `waterCementRatio`: required, 0 < w/c ≤ 1.2
- `cementGrade`: 32.5, 42.5 or 52.5 (labels such as `P.O 42.5` are accepted)
- `ageDays`: positive age in days
- `designGradeMpa`: optional, default 30
- `model`: `abrams` (default), `bolomey`, or `feret`

## Build and test

```
go build ./...
go test ./...
```

Needs Go 1.21. Standard library only.

## License

MIT, see LICENSE.
