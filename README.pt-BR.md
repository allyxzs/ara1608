# ARA 1608 · Laboratório de Circuitos Elétricos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Três resistores, duas topologias, uma placa.

## O que faz

Compara os mesmos três resistores em série e em paralelo: resistência equivalente, corrente e potência pela lei de Ohm. Resistores e fonte ideais: peças reais têm tolerância, aquecimento e resistência interna.

Interface: circuit board traces · accent `#e879f9` · Go · trilingual EN/PT/ES (English default, selector + saved preference).

## Demo (determinística, offline)

Input: `voltage_v=12`, `r1_ohm=100`, `r2_ohm=220`, `r3_ohm=470`

| | |
|---|---|
| Equivalente em série (Ω) | 790 |
| Corrente em série (A) | 0.0152 |
| Equivalente em paralelo (Ω) | 59.9768 |
| Corrente total em paralelo (A) | 0.2001 |
| Potência total em paralelo (W) | 2.4009 |

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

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

## Testes

`make check` roda a suíte completa (incluindo checagens trilíngues), regenera o gráfico e faz diff, e roda a demo e o comando principal no exemplo.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:16080`, sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão).

## Limites honestos

Simulador educacional com as simplificações declaradas na interface. Não substitui professor, roteiro de laboratório nem julgamento profissional. Resistores e fonte ideais: peças reais têm tolerância, aquecimento e resistência interna.

## Licença

MIT © 2026 allyxzs
