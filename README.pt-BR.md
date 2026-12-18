# ARA 1864 — Bridges and Tunnels Explorer

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1864 logo" width="420">

> Atravesse as grandes pontes e túneis do mundo da sua própria mesa.

## O que faz

Um explorador local de pontes e túneis famosos: comprimentos totais, faixas ou vias, anos de abertura, comparação ponte × túnel, contagem por era e filtro por tipo e comprimento mínimo.

**Comprimento (km)** · **Faixas / vias** · Maior túnel ÷ maior ponte: **0.35**

## Dados da demo (determinística, offline)

| Bridges and Tunnels Explorer | País | Comprimento (km) | Faixas / vias | Ano |
|---|---|---:|---:|---:|
| Danyang–Kunshan Grand Bridge | China | 164.8 | 2 | 2011 |
| Gotthard Base Tunnel | Switzerland | 57.1 | 2 | 2016 |
| Seikan Tunnel | Japan | 53.85 | 2 | 1988 |
| Channel Tunnel | United Kingdom / France | 50.45 | 2 | 1994 |
| Lærdal Tunnel | Norway | 24.5 | 2 | 2000 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```sh
make serve        # or: ./bin/ara1864 serve
./bin/ara1864 demo
./bin/ara1864 explore exemplo/dados.json
```

Depois abra http://127.0.0.1:18640 — inglês por padrão, com seletor PT/ES salvo no navegador.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/explore` com `{"threshold": número, "kind": "all"}`. CLI: `demo`, `explore exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Testes

```sh
make check
```

`make check` roda os testes (incluindo paridade de chaves i18n EN/PT/ES e links dos READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o exemplo.

## Privacidade

Local primeiro: o servidor escuta só em `127.0.0.1:18640`, usa só a biblioteca padrão, zero dependências, sem CDN e sem telemetria. Nada sai da sua máquina.

## Limites honestos

Os comprimentos são valores públicos arredondados para exploração e aprendizado; as definições variam (comprimento total × vão principal). Verifique dados de engenharia em fontes oficiais antes de qualquer projeto real.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
