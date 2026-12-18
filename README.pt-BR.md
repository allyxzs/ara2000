<p align="center"><img src="assets/demo.gif" alt="ARA 2000 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2000 logo" width="120"></p>

# ARA 2000 — Arquiteto de Futuros · Robôs Domésticos

**Desenhe cenários de robôs em casa com riscos e limites honestos — antes de qualquer robô cruzar sua porta.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2000/actions/workflows/ci.yml/badge.svg)

## O que faz

Avalia o quanto uma casa está pronta para robôs domésticos a partir de área, cômodos, moradores, pets, tarefas diárias, sensibilidade de privacidade, orçamento e escadas, estimando horas economizadas, robôs sugeridos, custo mensal e exposição de privacidade, com avisos explícitos.

- Interface única: palco de planta baixa com robôs domésticos (dark premium dashboard, accent `#22d3ee`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 2000](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara2000 demo
./bin/ara2000 scenario exemplo/entrada.json
./bin/ara2000 grafico assets/grafico.svg
./bin/ara2000 serve   # http://127.0.0.1:20000
make check
```

## Demo determinística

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

## Entrada de exemplo

See [`exemplo/entrada.json`](exemplo/entrada.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2000","porta":20000}` |
| GET | `/api/demo` | resultado da demo determinística |
| POST | `/api/scenario` | executa a análise com seu JSON |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Um esboço de cenário, não recomendação de compra. Não substitui avaliação de segurança, orientação de acessibilidade nem a leitura do manual, garantia e política de dados de um produto real.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
