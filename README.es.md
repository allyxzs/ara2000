<p align="center"><img src="assets/demo.gif" alt="ARA 2000 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2000 logo" width="120"></p>

# ARA 2000 — Arquitecto de Futuros · Robots Domésticos

**Diseña escenarios de robots en casa con riesgos y límites honestos, antes de que cualquier robot cruce tu puerta.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2000/actions/workflows/ci.yml/badge.svg)

## Qué hace

Evalúa qué tan listo está un hogar para robots domésticos según área, habitaciones, residentes, mascotas, tareas diarias, sensibilidad de privacidad, presupuesto y escaleras, estimando horas ahorradas, robots sugeridos, costo mensual y exposición de privacidad, con avisos explícitos.

- Interfaz única: escenario de plano con robots domésticos (dark premium dashboard, accent `#22d3ee`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 2000](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara2000 demo
./bin/ara2000 scenario exemplo/entrada.json
./bin/ara2000 grafico assets/grafico.svg
./bin/ara2000 serve   # http://127.0.0.1:20000
make check
```

## Demo determinista

```text
ARA 2000 — Future Architect · Home Robots (demo, 2026-12-18)
verdict: pilot
- readiness_pct: 50.90 %
- risk_pct: 56.20 %
- hours_saved_week: 11.97 h
- robots_suggested: 3.00
- monthly_cost: 174.00
- privacy_exposure_pct: 49.60 %
warnings: stairs, privacy_high, pets
```

## Entrada de ejemplo

See [`exemplo/entrada.json`](exemplo/entrada.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2000","porta":20000}` |
| GET | `/api/demo` | resultado de la demo determinista |
| POST | `/api/scenario` | ejecuta el análisis con tu JSON |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con preferencia guardada en `localStorage`.

## Límites honestos

Un boceto de escenario, no una recomendación de compra. No sustituye una evaluación de seguridad, asesoría de accesibilidad ni leer el manual, la garantía y la política de datos de un producto real.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
