# liftlog: learn Go by building a workout-tracker API

You write every line. Claude explains, sets the exercise, and reviews.
Stack: Go 1.27 standard library (`net/http`, `database/sql`) + SQLite (`modernc.org/sqlite`, pure Go). Postgres swap in Phase 5.

The app: users log workouts. A workout has exercises, an exercise has sets (reps x weight).
End result: a JSON REST API with auth, tests, and stats like "personal best per exercise".

Tick a box when the lesson's exercise runs, then commit and push to GitHub (one commit per lesson minimum).

## Phase 1: Go basics (a CLI, no server yet)
- [ ] L1  Setup, `go mod`, `package main`, `fmt`, variables, types, zero values, constants
- [ ] L2  `if`, `for`, `switch`, functions, multiple returns, the `error` value
- [ ] L3  Structs, methods, pointers (`Workout`, `Set`)
- [ ] L4  Slices, maps, `range` (total volume, best set per exercise)
- [ ] L5  Interfaces, custom errors, `errors.Is` / `errors.As`, `%w` wrapping

## Phase 2: Project shape + HTTP
- [ ] L6  Packages, `internal/`, `cmd/`, exported vs unexported names
- [ ] L7  `net/http`, `ServeMux` route patterns (`GET /workouts/{id}`), handlers
- [ ] L8  JSON in and out, struct tags, validation, error responses

## Phase 3: SQL
- [ ] L9  `database/sql`, SQLite, schema file, `Exec`, `QueryRow`, `Scan`, `sql.ErrNoRows`
- [ ] L10 Full CRUD for workouts; repository pattern behind an interface
- [ ] L11 Joins, `GROUP BY`, aggregates (stats endpoint), indexes, `EXPLAIN QUERY PLAN`
- [ ] L12 Transactions (create workout + its sets atomically), `context.Context`, timeouts

## Phase 4: Making it real
- [ ] L13 Middleware with closures: logging, panic recovery, request IDs
- [ ] L14 Auth: signup/login, bcrypt, tokens, per-user data
- [ ] L15 Testing: table-driven tests, `httptest`, test database
- [ ] L16 Concurrency: goroutines, channels, `sync.WaitGroup`, `select`, graceful shutdown

## Phase 5: Polish
- [ ] L17 Generics (a `Page[T]` response type), config from env
- [ ] L18 Swap SQLite for Postgres (`pgx`), Docker compose
- [ ] L19 Migrations tool, pagination, README, deploy
