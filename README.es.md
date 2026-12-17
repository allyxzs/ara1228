<p align="center"><img src="assets/demo.gif" alt="ARA 1228 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1228 logo" width="120"></p>

# ARA 1228 — Asistente de Producción Industrial

**Ordena las tareas repetitivas de producción por minutos ahorrados, comprueba el retorno de la puesta en marcha y simula el turno — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1228/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1228 · Asistente de Producción Industrial — automatiza la *planificación* de tareas repetitivas de producción industrial (familia ARA 12xx). Para cada tarea indicas su estación, el disparador (`schedule`, `sensor`, `batch` o `manual`), los minutos manuales y automatizados por ejecución, las ejecuciones por turno y el esfuerzo único de puesta en marcha. Entonces:

- Construye una **cola de automatización** ordenada por minutos ahorrados por turno, con % de ahorro, ahorro acumulado y **retorno de la puesta en marcha en turnos**
- Recomienda `automate_now` (≥ 60 min ahorrados/turno, retorno ≤ 5 turnos), `pilot` (≥ 20 min, retorno ≤ 20) o `keep_manual`
- Ejecuta una **simulación determinista del turno**: ejecuciones repartidas uniformemente por el turno (`offset_minutes` opcional para la primera), marcando las ejecuciones automatizadas solapadas en la misma estación como conflictos a reprogramar
- Muestra un panel de línea de producción en turquesa oscuro: cinta transportadora, estaciones y cola clicable que enciende la estación de la tarea
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; CLI + API JSON local; gráfico SVG generado por el propio código

## Interfaz

![ARA 1228](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1228 demo
./bin/ara1228 demo --lang pt        # o --lang es
./bin/ara1228 simulate exemplo/tarefas.json
./bin/ara1228 grafico assets/grafico.svg
./bin/ara1228 serve   # http://127.0.0.1:12280
make check
```

## Demo determinista

Datos ficticios fijos, fecha de referencia 2026-12-17, totalmente sin conexión:

```text
ARA 1228 — Industrial Production Assistant (demo, 2026-12-17)
#1 Torque log transcription     Assembly    sensor    60 runs  manual  240.0 -> auto   30.0 min  saved  210.0 min ( 87.5%)  payback 1.14 shifts  automate_now
#2 Label printing & check       Packing     batch     40 runs  manual  240.0 -> auto   40.0 min  saved  200.0 min ( 83.3%)  payback 0.90 shifts  automate_now
#3 Pallet counting              Warehouse   sensor    16 runs  manual  144.0 -> auto   32.0 min  saved  112.0 min ( 77.8%)  payback 2.68 shifts  automate_now
#6 Box seal inspection          Packing     sensor    80 runs  manual  240.0 -> auto  200.0 min  saved   40.0 min ( 16.7%)  payback 15.00 shifts  pilot
saved 730.0 min (12.17 h) per 480-min shift · 67.7% of manual time · 5 automate-now · 210 runs · 0 station conflicts
```

## Ejemplo de entrada

Consulta [`exemplo/tarefas.json`](exemplo/tarefas.json) — datos ficticios y fijos:

```json
{"shift_minutes": 480, "tasks": [{"name": "Label printing & check", "station": "Packing", "trigger": "batch", "manual_minutes": 6, "automated_minutes": 1, "runs_per_shift": 40, "setup_minutes": 180, "offset_minutes": 4}]}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1228","porta":12280}` |
| GET | `/api/demo` | simulación demo determinista (cola + eventos) |
| POST | `/api/simulate` | simula `{"shift_minutes":480,"tasks":[...]}` |

## Pruebas

```bash
make test
make check   # vet + pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren las bandas de recomendación, los totales de la demo, la detección de conflictos de estación (y su eliminación mediante offset), la validación de entrada, el determinismo del gráfico, la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector de idioma, `localStorage`) y los tres README enlazados.

## Privacidad

Funciona solo en `127.0.0.1:12280`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos de producción nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este agente **solo planifica y simula** con los números que aportas. **No** controla máquinas, robots ni PLC, y no ejecuta comandos externos. Las estimaciones de ahorro y retorno valen lo que valen tus tiempos manuales/automatizados y estimaciones de puesta en marcha; la simulación con reparto uniforme es una aproximación de planificación, no un estudio de equilibrado de línea ni de seguridad. Valida en planta con personal cualificado y revisión de seguridad antes de automatizar cualquier cosa.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
