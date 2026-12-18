# ARA 1688 · Superconductivity Explorer

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Explores superconductors and cryogenics: thermal margin below Tc, operating ratio and the ideal cooling effort to stay cold.

## What it does

YBCO Tc≈92 K (liquid nitrogen, 77 K); NbTi Tc≈9.2 K (liquid helium).

- Critical temperature Tc (K): `92`
- Operating temperature (K): `77`
- Hot side temperature (K): `300`

Demo inputs `[92, 77, 300]` → **Thermal margin = 15 K**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```sh
make serve   # http://127.0.0.1:16880
./bin/ara1688 demo
./bin/ara1688 calc exemplo/entrada.json
./bin/ara1688 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1688","porta":16880}` · `GET /api/demo` · `POST /api/calc` with `{"x":…,"y":…,"z":…}`.

## Tests

```sh
make check   # tests + demo + grafico diff + example
```
Tests cover the core formula, the trilingual page (EN/PT/ES dictionaries with identical keys, selector, saved preference) and the three READMEs.

## Privacy

Local-first and private: binds only to `127.0.0.1:16880`, standard library only, zero dependencies, no CDN, no telemetry, no account. The demo is deterministic and offline (fixed reference date 2026-12-18, fictional inputs).

## Honest limits

Educational explorer only — cryogenic liquids cause severe burns; follow official safety procedures. Simplified educational model — inputs are not validated against real instruments and results carry the uncertainty of the stated factors.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
