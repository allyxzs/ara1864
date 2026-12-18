# ARA 1864 — Bridges and Tunnels Explorer

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1864 logo" width="420">

> Cruza los grandes puentes y túneles del mundo desde tu propio escritorio.

## Qué hace

Un explorador local de puentes y túneles famosos: longitudes totales, carriles o vías, años de apertura, comparación puente × túnel, conteo por era y filtro por tipo y longitud mínima.

**Longitud (km)** · **Carriles / vías** · Túnel más largo ÷ puente más largo: **0.35**

## Datos de la demo (determinista, sin conexión)

| Bridges and Tunnels Explorer | País | Longitud (km) | Carriles / vías | Año |
|---|---|---:|---:|---:|
| Danyang–Kunshan Grand Bridge | China | 164.8 | 2 | 2011 |
| Gotthard Base Tunnel | Switzerland | 57.1 | 2 | 2016 |
| Seikan Tunnel | Japan | 53.85 | 2 | 1988 |
| Channel Tunnel | United Kingdom / France | 50.45 | 2 | 1994 |
| Lærdal Tunnel | Norway | 24.5 | 2 | 2000 |

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make serve        # or: ./bin/ara1864 serve
./bin/ara1864 demo
./bin/ara1864 explore exemplo/dados.json
```

Luego abre http://127.0.0.1:18640 — inglés por defecto, con selector PT/ES guardado en el navegador.

## API

`GET /api/health`, `GET /api/demo`, `POST /api/explore` con `{"threshold": número, "kind": "all"}`. CLI: `demo`, `explore exemplo/dados.json`, `grafico`, `serve`, `--version`.

## Pruebas

```sh
make check
```

`make check` ejecuta las pruebas (incluida la paridad de claves i18n EN/PT/ES y enlaces de los README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el ejemplo.

## Privacidad

Local primero: el servidor escucha solo en `127.0.0.1:18640`, usa solo la biblioteca estándar, cero dependencias, sin CDN y sin telemetría. Nada sale de tu máquina.

## Límites honestos

Las longitudes son cifras públicas redondeadas para explorar y aprender; las definiciones varían (longitud total × vano principal). Verifica los datos de ingeniería en fuentes oficiales antes de cualquier proyecto real.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
