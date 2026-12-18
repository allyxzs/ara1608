# ARA 1608 · Laboratorio de Circuitos Eléctricos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Tres resistencias, dos topologías, una placa.

## Qué hace

Compara las mismas tres resistencias en serie y en paralelo: resistencia equivalente, corriente y potencia con la ley de Ohm. Resistencias y fuente ideales: las piezas reales tienen tolerancia, calentamiento y resistencia interna.

Interface: circuit board traces · accent `#e879f9` · Go · trilingual EN/PT/ES (English default, selector + saved preference).

## Demo (determinista, sin conexión)

Input: `voltage_v=12`, `r1_ohm=100`, `r2_ohm=220`, `r3_ohm=470`

| | |
|---|---|
| Equivalente en serie (Ω) | 790 |
| Corriente en serie (A) | 0.0152 |
| Equivalente en paralelo (Ω) | 59.9768 |
| Corriente total en paralelo (A) | 0.2001 |
| Potencia total en paralelo (W) | 2.4009 |

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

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

## Pruebas

`make check` ejecuta la suite completa (incluidas comprobaciones trilingües), regenera el gráfico y lo compara, y ejecuta la demo y el comando principal con el ejemplo.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:16080`, sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar).

## Límites honestos

Simulador educativo con las simplificaciones declaradas en la interfaz. No sustituye a un docente, un manual de laboratorio ni el juicio profesional. Resistencias y fuente ideales: las piezas reales tienen tolerancia, calentamiento y resistencia interna.

## Licencia

MIT © 2026 allyxzs
