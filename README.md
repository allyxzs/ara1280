# ARA 1280 — Meeting Manager

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="ARA 1280 logo">

**Every meeting with an agenda, a decision and a follow-up — or a flag saying why not.**

ARA 1280 is a local, private meeting-process organizer (ARA 12xx family). You feed it a
week of meetings — title, start, duration, participants, average hourly cost, timed agenda
items, decisions and follow-up actions with owner/due date — and it computes weekly meeting
hours, person-hours, estimated cost, agenda coverage (agenda minutes vs duration), meetings
without agenda or decision, overdue/pending actions against a reference date, time conflicts,
and deterministic organization suggestions. The web UI is a navy agenda board: a day-by-day
timeline where each meeting shows its agenda items, participants and warning flags.
Interface in English, Portuguese and Spanish (selector, saved preference, English default).

## Demo (real output, fictional fixed data, reference 2026-12-17)

```text
$ ./bin/ara1280 demo
ARA 1280 — Meeting Manager (demo week, reference 2026-12-17)
- 2026-12-14 09:00  Weekly planning     60 min  4 people  agenda  55 min ( 91.7%)  cost  320.00  decisions 1
- 2026-12-16 11:00  Status sync         30 min  6 people  agenda   0 min (  0.0%)  cost  225.00  decisions 0
- 2026-12-16 11:15  Budget committee    60 min  3 people  agenda  65 min (108.3%)  cost  360.00  decisions 1
meetings 6 · weekly 5.75 h · person-hours 28.75 · estimated cost 2382.50 · agenda coverage 85.5%
no agenda 1 · no decision 2 · conflicts 1 · actions 1 done / 5 pending / 2 overdue
  overdue: Publish roadmap draft (Ana, due 2026-12-16, from Weekly planning)
  suggestion: Add an agenda to Status sync
  suggestion: Resolve the overlap Status sync × Budget committee
```

![print](assets/print.png)

![chart](assets/grafico.svg)

## Run

```sh
./bin/ara1280 demo                 # deterministic demo (--lang en|pt|es)
./bin/ara1280 plan exemplo/reunioes.json
./bin/ara1280 grafico assets/grafico.svg
./bin/ara1280 serve                # http://127.0.0.1:12800
./bin/ara1280 --version
make check                         # vet + tests + chart diff + demo + example
```

Requires Go 1.22+ (standard library only, zero dependencies). The `bin/ara1280` launcher
compiles with `go build` on first use.

## Input format

```json
{"reference_date": "2026-12-17", "meetings": [
  {"title": "Weekly planning", "start": "2026-12-14T09:00", "duration_min": 60,
   "participants": ["Ana", "Bruno"], "hourly_cost": 80,
   "agenda": [{"topic": "Priorities", "minutes": 40}],
   "decisions": ["Freeze scope"],
   "actions": [{"task": "Publish draft", "owner": "Ana", "due": "2026-12-16", "done": false}]}]}
```

## API (local only, 127.0.0.1:12800)

- `GET /api/health` → `{"ok":true,"agente":"ara1280","porta":12800}`
- `GET /api/demo` → summary JSON of the fixed demo week
- `POST /api/plan` → summary JSON for the posted input (400 on invalid data, 405 on non-POST)

## Tests

`go test ./...` — 13 tests: totals/cost, coverage and gaps, conflicts (including
back-to-back), overdue/pending/done actions, suggestions, validation, sorting, deterministic
chart, health/demo/plan endpoints, trilingual page (equal i18n key sets EN/PT/ES) and the
three cross-linked READMEs.

## Privacy

Local and private: the server binds only to `127.0.0.1`, no external network, no CDN, no
telemetry, no dependencies. Your meeting data never leaves your machine.

## Honest limits

Indicators come only from the meetings, costs and dates you provide, and the set is treated
as one working week. Cost is a simple duration × participants × average hourly cost estimate,
not payroll accounting. It organizes the meeting process — it does not judge meeting quality
or replace your team's agreements.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
