# ARA 1608 · Electric Circuits Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Three resistors, two topologies, one board.

## What it does

Compares the same three resistors in series and in parallel: equivalent resistance, current and power via Ohm's law. Ideal resistors and source: real parts have tolerance, heating and internal resistance.

Interface: circuit board traces · accent `#e879f9` · Go · trilingual EN/PT/ES (English default, selector + saved preference).

## Demo (deterministic, offline)

Input: `voltage_v=12`, `r1_ohm=100`, `r2_ohm=220`, `r3_ohm=470`

| | |
|---|---|
| Series equivalent (Ω) | 790 |
| Series current (A) | 0.0152 |
| Parallel equivalent (Ω) | 59.9768 |
| Parallel total current (A) | 0.2001 |
| Parallel total power (W) | 2.4009 |

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```sh
./bin/ara1608 demo
./bin/ara1608 calculate exemplo/entrada.json
./bin/ara1608 grafico assets/grafico.svg
./bin/ara1608 serve   # http://127.0.0.1:16080
./bin/ara1608 --version
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1608","porta":16080}`
- `GET /api/demo`
- `POST /api/calculate` with a JSON body like `exemplo/entrada.json`

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs the demo and the main command on the example.

## Privacy

Local and private: the server binds only to `127.0.0.1:16080`, no external network, no CDN, no telemetry, zero dependencies (standard library only).

## Honest limits

Educational simulator with the simplifications stated in the interface. It does not replace a teacher, laboratory manual or professional judgement. Ideal resistors and source: real parts have tolerance, heating and internal resistance.

## License

MIT © 2026 allyxzs
