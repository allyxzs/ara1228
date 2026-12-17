<p align="center"><img src="assets/demo.gif" alt="ARA 1228 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1228 logo" width="120"></p>

# ARA 1228 — Assistente de Produção Industrial

**Ordene tarefas repetitivas de produção pelos minutos economizados, confira o retorno do setup e simule o turno — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1228/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1228 · Assistente de Produção Industrial — automatiza o *planejamento* de tarefas repetitivas de produção industrial (família ARA 12xx). Para cada tarefa você informa a estação, o gatilho (`schedule`, `sensor`, `batch` ou `manual`), os minutos manuais e automatizados por execução, as execuções por turno e o esforço único de setup. Ele então:

- Monta uma **fila de automação** ordenada pelos minutos economizados por turno, com % de economia, economia acumulada e **retorno do setup em turnos**
- Recomenda `automate_now` (≥ 60 min economizados/turno, retorno ≤ 5 turnos), `pilot` (≥ 20 min, retorno ≤ 20) ou `keep_manual`
- Roda uma **simulação determinística do turno**: execuções distribuídas uniformemente pelo turno (`offset_minutes` opcional para a primeira), sinalizando execuções automatizadas sobrepostas na mesma estação como conflitos a reagendar
- Mostra um painel de linha de produção em turquesa escuro: esteira, estações e fila clicável que acende a estação da tarefa
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; CLI + API JSON local; gráfico SVG gerado pelo próprio código

## Interface

![ARA 1228](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só a biblioteca padrão do Go.

```bash
./bin/ara1228 demo
./bin/ara1228 demo --lang pt        # ou --lang es
./bin/ara1228 simulate exemplo/tarefas.json
./bin/ara1228 grafico assets/grafico.svg
./bin/ara1228 serve   # http://127.0.0.1:12280
make check
```

## Demo determinística

Dados fictícios fixos, data de referência 2026-12-17, totalmente offline:

```text
ARA 1228 — Industrial Production Assistant (demo, 2026-12-17)
#1 Torque log transcription     Assembly    sensor    60 runs  manual  240.0 -> auto   30.0 min  saved  210.0 min ( 87.5%)  payback 1.14 shifts  automate_now
#2 Label printing & check       Packing     batch     40 runs  manual  240.0 -> auto   40.0 min  saved  200.0 min ( 83.3%)  payback 0.90 shifts  automate_now
#3 Pallet counting              Warehouse   sensor    16 runs  manual  144.0 -> auto   32.0 min  saved  112.0 min ( 77.8%)  payback 2.68 shifts  automate_now
#6 Box seal inspection          Packing     sensor    80 runs  manual  240.0 -> auto  200.0 min  saved   40.0 min ( 16.7%)  payback 15.00 shifts  pilot
saved 730.0 min (12.17 h) per 480-min shift · 67.7% of manual time · 5 automate-now · 210 runs · 0 station conflicts
```

## Exemplo de entrada

Veja [`exemplo/tarefas.json`](exemplo/tarefas.json) — dados fictícios e fixos:

```json
{"shift_minutes": 480, "tasks": [{"name": "Label printing & check", "station": "Packing", "trigger": "batch", "manual_minutes": 6, "automated_minutes": 1, "runs_per_shift": 40, "setup_minutes": 180, "offset_minutes": 4}]}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1228","porta":12280}` |
| GET | `/api/demo` | simulação demo determinística (fila + eventos) |
| POST | `/api/simulate` | simula `{"shift_minutes":480,"tasks":[...]}` |

## Testes

```bash
make test
make check   # vet + testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem as faixas de recomendação, os totais da demo, a detecção de conflitos de estação (e sua remoção via offset), a validação de entrada, o determinismo do gráfico, a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor de idioma, `localStorage`) e os três READMEs linkados.

## Privacidade

Roda só em `127.0.0.1:12280`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados de produção nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este agente **apenas planeja e simula** com os números que você fornece. Ele **não** controla máquinas, robôs nem CLPs, e não executa comandos externos. As estimativas de economia e retorno valem o quanto valem seus tempos manuais/automatizados e estimativas de setup; a simulação com distribuição uniforme é uma aproximação de planejamento, não um estudo de balanceamento de linha nem de segurança. Valide no chão de fábrica com equipe qualificada e revisão de segurança antes de automatizar qualquer coisa.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
