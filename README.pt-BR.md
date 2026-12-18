# ARA 1688 · Explorador de Supercondutividade

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Explora supercondutores e criogenia: margem térmica abaixo de Tc, razão de operação e esforço ideal de refrigeração para manter o frio.

## O que faz

YBCO Tc≈92 K (nitrogênio líquido, 77 K); NbTi Tc≈9,2 K (hélio líquido).

- Temperatura crítica Tc (K): `92`
- Temperatura de operação (K): `77`
- Temperatura do lado quente (K): `300`

Entradas da demo `[92, 77, 300]` → **Margem térmica = 15 K**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```sh
make serve   # http://127.0.0.1:16880
./bin/ara1688 demo
./bin/ara1688 calc exemplo/entrada.json
./bin/ara1688 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1688","porta":16880}` · `GET /api/demo` · `POST /api/calc` com `{"x":…,"y":…,"z":…}`.

## Testes

```sh
make check   # testes + demo + diff do grafico + exemplo
```
Os testes cobrem a fórmula central, a página trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor, preferência salva) e os três READMEs.

## Privacidade

Local e privado: escuta só em `127.0.0.1:16880`, só biblioteca padrão, zero dependências, sem CDN, sem telemetria, sem conta. A demo é determinística e offline (data de referência fixa 2026-12-18, entradas fictícias).

## Limites honestos

Explorador educacional — líquidos criogênicos causam queimaduras graves; siga procedimentos oficiais de segurança. Modelo educacional simplificado — as entradas não são validadas contra instrumentos reais e os resultados carregam a incerteza dos fatores declarados.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
