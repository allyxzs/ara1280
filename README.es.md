# ARA 1280 — Gestor de Reuniones

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo ARA 1280">

**Cada reunión con agenda, decisión y acción de seguimiento, o una alerta que dice por qué no.**

ARA 1280 es un organizador local y privado de procesos de reuniones (familia ARA 12xx).
Le pasas una semana de reuniones — título, inicio, duración, participantes, coste por hora
medio, temas de agenda cronometrados, decisiones y acciones con responsable/fecha — y
calcula horas semanales en reunión, horas-persona, coste estimado, cobertura de agenda
(minutos de agenda frente a duración), reuniones sin agenda o decisión, acciones
vencidas/pendientes contra una fecha de referencia, conflictos de horario y sugerencias
deterministas de organización. La interfaz web es un tablero de agenda azul marino: línea
de tiempo día a día donde cada reunión muestra temas, participantes y alertas. Interfaz en
inglés, portugués y español (selector, preferencia guardada, inglés por defecto).

## Demo (salida real, datos ficticios fijos, referencia 2026-12-17)

```text
$ ./bin/ara1280 demo --lang es
ARA 1280 — Gestor de Reuniones (semana demo, referencia 2026-12-17)
- 2026-12-14 09:00  Weekly planning     60 min  4 people  agenda  55 min ( 91.7%)  cost  320.00  decisions 1
- 2026-12-16 11:00  Status sync         30 min  6 people  agenda   0 min (  0.0%)  cost  225.00  decisions 0
- 2026-12-16 11:15  Budget committee    60 min  3 people  agenda  65 min (108.3%)  cost  360.00  decisions 1
meetings 6 · weekly 5.75 h · person-hours 28.75 · estimated cost 2382.50 · agenda coverage 85.5%
no agenda 1 · no decision 2 · conflicts 1 · actions 1 done / 5 pending / 2 overdue
  overdue: Publish roadmap draft (Ana, due 2026-12-16, from Weekly planning)
  suggestion: Añade una agenda a Status sync
  suggestion: Resuelve el solape Status sync × Budget committee
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutar

```sh
./bin/ara1280 demo                 # demo determinista (--lang en|pt|es)
./bin/ara1280 plan exemplo/reunioes.json
./bin/ara1280 grafico assets/grafico.svg
./bin/ara1280 serve                # http://127.0.0.1:12800
./bin/ara1280 --version
make check                         # vet + tests + diff del grafico + demo + ejemplo
```

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias). El lanzador `bin/ara1280`
compila con `go build` en el primer uso.

## Formato de entrada

```json
{"reference_date": "2026-12-17", "meetings": [
  {"title": "Weekly planning", "start": "2026-12-14T09:00", "duration_min": 60,
   "participants": ["Ana", "Bruno"], "hourly_cost": 80,
   "agenda": [{"topic": "Priorities", "minutes": 40}],
   "decisions": ["Freeze scope"],
   "actions": [{"task": "Publish draft", "owner": "Ana", "due": "2026-12-16", "done": false}]}]}
```

## API (solo local, 127.0.0.1:12800)

- `GET /api/health` → `{"ok":true,"agente":"ara1280","porta":12800}`
- `GET /api/demo` → JSON del resumen de la semana demo fija
- `POST /api/plan` → JSON del resumen de la entrada enviada (400 no válido, 405 no-POST)

## Tests

`go test ./...` — 13 tests: totales/coste, cobertura y vacíos, conflictos (incluidas
reuniones pegadas), acciones vencidas/pendientes/completadas, sugerencias, validación,
ordenación, grafico determinista, endpoints health/demo/plan, página trilingüe (conjuntos
de claves i18n iguales EN/PT/ES) y los tres READMEs enlazados.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, sin red externa, sin CDN, sin
telemetría, sin dependencias. Tus datos de reuniones nunca salen de tu máquina.

## Límites honestos

Los indicadores vienen solo de las reuniones, costes y fechas que aportas, y el conjunto se
trata como una semana laboral. El coste es una estimación simple (duración × participantes
× coste por hora medio), no contabilidad salarial. Organiza el proceso: no juzga la calidad
de las reuniones ni sustituye los acuerdos del equipo.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Véase [LICENSE](LICENSE).
