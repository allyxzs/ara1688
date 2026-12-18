# ARA 1688 · Explorador de Superconductividad

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Explora superconductores y criogenia: margen térmico bajo Tc, razón de operación y esfuerzo ideal de refrigeración para mantener el frío.

## Qué hace

YBCO Tc≈92 K (nitrógeno líquido, 77 K); NbTi Tc≈9,2 K (helio líquido).

- Temperatura crítica Tc (K): `92`
- Temperatura de operación (K): `77`
- Temperatura del lado caliente (K): `300`

Entradas de la demo `[92, 77, 300]` → **Margen térmico = 15 K**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make serve   # http://127.0.0.1:16880
./bin/ara1688 demo
./bin/ara1688 calc exemplo/entrada.json
./bin/ara1688 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1688","porta":16880}` · `GET /api/demo` · `POST /api/calc` con `{"x":…,"y":…,"z":…}`.

## Pruebas

```sh
make check   # pruebas + demo + diff del gráfico + ejemplo
```
Las pruebas cubren la fórmula central, la página trilingüe (diccionarios EN/PT/ES con claves idénticas, selector, preferencia guardada) y los tres README.

## Privacidad

Local y privado: escucha solo en `127.0.0.1:16880`, solo biblioteca estándar, cero dependencias, sin CDN, sin telemetría, sin cuenta. La demo es determinista y offline (fecha de referencia fija 2026-12-18, entradas ficticias).

## Límites honestos

Explorador educativo — los líquidos criogénicos causan quemaduras graves; sigue procedimientos oficiales de seguridad. Modelo educativo simplificado — las entradas no se validan contra instrumentos reales y los resultados llevan la incertidumbre de los factores declarados.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
