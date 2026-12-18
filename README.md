# ARA 1864 — Bridges and Tunnels Explorer

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1864 logo" width="420">

> Cross the world's great spans and bores from your own desk.

## What it does

A local explorer of famous bridges and tunnels: total lengths, lanes or tracks, opening years, bridge-vs-tunnel comparisons, era counts and a filter by type and minimum length.

**Length (km)** · **Lanes / tracks** · Longest tunnel ÷ longest bridge: **0.35**

## Demo data (deterministic, offline)

| Bridges and Tunnels Explorer | Country | Length (km) | Lanes / tracks | Year |
|---|---|---:|---:|---:|
| Danyang–Kunshan Grand Bridge | China | 164.8 | 2 | 2011 |
| Gotthard Base Tunnel | Switzerland | 57.1 | 2 | 2016 |
| Seikan Tunnel | Japan | 53.85 | 2 | 1988 |
| Channel Tunnel | United Kingdom / France | 50.45 | 2 | 1994 |
| Lærdal Tunnel | Norway | 24.5 | 2 | 2000 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```sh
make serve        # or: ./bin/ara1864 serve
./bin/ara1864 demo
./bin/ara1864 explore exemplo/dados.json
```

Then open http://127.0.0.1:18640 — English by default, with PT/ES selector saved in your browser.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/explore` with `{"threshold": number, "kind": "all"}`. CLI: `demo`, `explore exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Tests

```sh
make check
```

`make check` runs the test suite (including EN/PT/ES i18n key parity and README links), regenerates the chart and diffs it byte-for-byte, and runs the demo and the example file.

## Privacy

Local-first: the server binds only to `127.0.0.1:18640`, uses only the standard library, has zero dependencies, no CDN and no telemetry. Nothing leaves your machine.

## Honest limits

Lengths are rounded public figures for exploration and learning; definitions vary (total length vs main span). Verify engineering data with official sources before any real project.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
