# ARA 1280 — Gestor de Reuniões

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo ARA 1280">

**Cada reunião com pauta, decisão e ação de acompanhamento — ou um alerta dizendo por que não.**

O ARA 1280 é um organizador local e privado de processos de reuniões (família ARA 12xx).
Você informa uma semana de reuniões — título, início, duração, participantes, custo-hora
médio, itens de pauta cronometrados, decisões e ações com responsável/prazo — e ele calcula
horas semanais em reunião, horas-pessoa, custo estimado, cobertura de pauta (minutos
pautados vs duração), reuniões sem pauta ou decisão, ações vencidas/pendentes contra uma
data de referência, conflitos de horário e sugestões determinísticas de organização. A
interface web é um quadro de agenda azul-marinho: linha do tempo dia a dia em que cada
reunião mostra pautas, participantes e alertas. Interface em inglês, português e espanhol
(seletor, preferência salva, inglês padrão).

## Demo (saída real, dados fictícios fixos, referência 2026-12-17)

```text
$ ./bin/ara1280 demo --lang pt
ARA 1280 — Gestor de Reuniões (semana demo, referência 2026-12-17)
- 2026-12-14 09:00  Weekly planning     60 min  4 people  agenda  55 min ( 91.7%)  cost  320.00  decisions 1
- 2026-12-16 11:00  Status sync         30 min  6 people  agenda   0 min (  0.0%)  cost  225.00  decisions 0
- 2026-12-16 11:15  Budget committee    60 min  3 people  agenda  65 min (108.3%)  cost  360.00  decisions 1
meetings 6 · weekly 5.75 h · person-hours 28.75 · estimated cost 2382.50 · agenda coverage 85.5%
no agenda 1 · no decision 2 · conflicts 1 · actions 1 done / 5 pending / 2 overdue
  overdue: Publish roadmap draft (Ana, due 2026-12-16, from Weekly planning)
  suggestion: Adicione uma pauta a Status sync
  suggestion: Resolva a sobreposição Status sync × Budget committee
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1280 demo                 # demo determinística (--lang en|pt|es)
./bin/ara1280 plan exemplo/reunioes.json
./bin/ara1280 grafico assets/grafico.svg
./bin/ara1280 serve                # http://127.0.0.1:12800
./bin/ara1280 --version
make check                         # vet + testes + diff do grafico + demo + exemplo
```

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador `bin/ara1280`
compila com `go build` no primeiro uso.

## Formato de entrada

```json
{"reference_date": "2026-12-17", "meetings": [
  {"title": "Weekly planning", "start": "2026-12-14T09:00", "duration_min": 60,
   "participants": ["Ana", "Bruno"], "hourly_cost": 80,
   "agenda": [{"topic": "Priorities", "minutes": 40}],
   "decisions": ["Freeze scope"],
   "actions": [{"task": "Publish draft", "owner": "Ana", "due": "2026-12-16", "done": false}]}]}
```

## API (só local, 127.0.0.1:12800)

- `GET /api/health` → `{"ok":true,"agente":"ara1280","porta":12800}`
- `GET /api/demo` → JSON do resumo da semana demo fixa
- `POST /api/plan` → JSON do resumo da entrada enviada (400 inválido, 405 não-POST)

## Testes

`go test ./...` — 13 testes: totais/custo, cobertura e lacunas, conflitos (incluindo
reuniões encostadas), ações vencidas/pendentes/concluídas, sugestões, validação, ordenação,
grafico determinístico, endpoints health/demo/plan, página trilíngue (conjuntos de chaves
i18n iguais EN/PT/ES) e os três READMEs interligados.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, sem rede externa, sem CDN, sem
telemetria, sem dependências. Seus dados de reuniões nunca saem da sua máquina.

## Limites honestos

Os indicadores vêm só das reuniões, custos e datas que você fornece, e o conjunto é tratado
como uma semana de trabalho. O custo é uma estimativa simples (duração × participantes ×
custo-hora médio), não contabilidade de folha. Ele organiza o processo — não julga a
qualidade das reuniões nem substitui os acordos da equipe.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
