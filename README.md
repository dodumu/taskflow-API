# taskflow-api

A small Go REST API: users, cookie-based sessions, and SQLite-backed tasks.

## Structure

```
taskflow-api/
├── go.mod
├── main.go                 wires everything together, starts the server
├── models/                 plain data shapes — no DB or HTTP logic
│   ├── user.go
│   ├── task.go
│   └── session.go
├── database/                all SQL lives here
│   ├── database.go          connection setup + schema (CREATE TABLE)
│   ├── users.go              user queries
│   ├── tasks.go               task queries
│   └── sessions.go             session queries
├── handlers/                HTTP request/response logic
│   ├── auth.go               register / login / logout
│   └── tasks.go               task CRUD
├── middleware/
│   └── auth.go               RequireAuth — checks the session cookie
└── utils/
    ├── password.go           bcrypt hashing helpers
    └── session_id.go          crypto/rand session ID generator
```

## Running it

```
go mod tidy   # downloads golang.org/x/crypto and modernc.org/sqlite
go run .
```

The server listens on `:8080` and creates `taskflow.db` in the working
directory on first run.

## Endpoints

| Method | Path         | Auth required | Body                                              |
|--------|--------------|----------------|----------------------------------------------------|
| POST   | /register    | no             | `{"username","password"}`                          |
| POST   | /login       | no             | `{"username","password"}` → sets `session_id` cookie |
| POST   | /logout      | yes (cookie)   | —                                                    |
| POST   | /tasks       | yes            | `{"title","description","status","priority"}`       |
| GET    | /tasks       | yes            | —                                                    |
| GET    | /tasks/{id}  | yes            | —                                                    |
| PUT    | /tasks/{id}  | yes            | `{"title","description","status","priority"}`       |
| DELETE | /tasks/{id}  | yes            | —                                                    |

## Quick manual test

```bash
curl -c cookies.txt -X POST localhost:8080/register \
  -d '{"username":"david","password":"secret123"}'

curl -c cookies.txt -X POST localhost:8080/login \
  -d '{"username":"david","password":"secret123"}'

curl -b cookies.txt -X POST localhost:8080/tasks \
  -d '{"title":"Drink water","priority":"high"}'

curl -b cookies.txt localhost:8080/tasks
```

## Things worth revisiting as you learn

- **No input length/format validation yet** — e.g. `status` and
  `priority` accept any string, not just an allowed set.
- **No rate limiting on /login** — nothing currently stops a brute-force
  password-guessing loop.
- **DeleteExpiredSessions is never called** — it exists in
  `database/sessions.go` but nothing schedules it (a background
  goroutine with `time.Ticker`, or a cron-style call at startup, would
  do it).
- **Single global `*sql.DB`** — fine here, but worth understanding *why*
  it's safe (connection pooling) once you're past the basics.
