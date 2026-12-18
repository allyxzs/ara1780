# ARA 1780 — Coach Session Planner

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1780 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1780 logo">

> Session blocks, load and constraints on one whiteboard — planned before you reach the pitch.

Local and private: it runs only on `127.0.0.1:17800`, standard library only, zero dependencies, no telemetry, nothing leaves your machine. The interface and this documentation are trilingual — English first, with Portuguese and Spanish (selector in the page, preference saved locally).

## What it does

- Session load in arbitrary units (minutes × intensity) per block and in total.
- Time check against your available minutes, with over-time warnings.
- Intensity-jump warnings so ramps and breathers get planned, not improvised.

![ARA 1780 print](assets/print.png)

![ARA 1780 chart](assets/grafico.svg)

## Demo

```console
$ ./bin/ara1780 demo
ARA 1780 — Coach Session Planner (demo, fixed offline data)
total_min: 77 min
total_load: 488 AU
avg_intensity: 6.3 / 10
blocks: 5
- Warm-up | 12 min | 4 / 10 | 48 AU
- Rondo | 15 min | 6 / 10 | 90 AU
- Small-sided game | 24 min | 8 / 10 | 192 AU
- Finishing | 18 min | 7 / 10 | 126 AU
- Cool-down | 8 min | 4 / 10 | 32 AU
```

## Run it

```console
./bin/ara1780 serve
./bin/ara1780 analyze exemplo/sessao.json
./bin/ara1780 grafico assets/grafico.svg
```

Then open http://127.0.0.1:17800 — English by default, EN/PT/ES selector in the header.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1780","porta":17800}` · `GET /api/demo` → demo result · `POST /api/analyze` with the JSON shape from `exemplo/sessao.json` → cards, rows and warning codes.

## Tests

`make check` runs the test suite (core math, HTTP API, trilingual page dictionaries and README links), verifies `assets/grafico.svg` byte-for-byte against the `grafico` command, and runs the demo plus the main command on the example file.

## Privacy

No accounts, no cloud, no external requests. Your input stays in the page/CLI on this machine; the only stored preference is the interface language in `localStorage`.

## Honest limits

Load units are a simple planning heuristic (session-RPE style), not a physiological measurement. Adapt to your athletes, age group and medical guidance; this planner does not replace qualified coaching or health professionals.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
