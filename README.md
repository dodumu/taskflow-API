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
├── utils/
│   ├── password.go           bcrypt hashing helpers
│   └── session_id.go          crypto/rand session ID generator
└── static/                  the frontend — served directly by main.go
    ├── index.html            landing page (description + sign in / sign up)
    ├── login.html
    ├── register.html
    ├── dashboard.html         the board (post-login)
    ├── common.js              shared fetch wrapper + session check
    ├── auth.js                login/register form logic
    ├── dashboard.js           board logic (CRUD, rendering)
    └── styles.css
```

## Running it

```
go mod tidy   # downloads golang.org/x/crypto and modernc.org/sqlite
go run .
```

Then open **http://localhost:8080** in a browser — the Go server
serves `static/` at `/` and the API at the same origin, so there's no
CORS setup and the session cookie just works.

The server listens on `:8080` and creates `taskflow.db` in the working
directory on first run.

## Frontend

Plain HTML/CSS/JS, no build step and no framework — four real pages
instead of one script juggling hidden `<div>`s:

- **`index.html`** — a landing page describing the app, with Sign in /
  Create account links. If a visitor already has a valid session
  cookie, it redirects straight to the dashboard.
- **`login.html`** / **`register.html`** — one form each. Registering
  chains straight into a login call, then redirects to the dashboard,
  so it feels like one step even though the backend keeps them as two
  separate endpoints.
- **`dashboard.html`** — the board. On load it calls `GET /me`; if
  that fails (no valid session), it redirects to `/login.html` before
  rendering anything.
- **Board view** — tasks are grouped into Pending / In progress / Done
  columns, matching the `status` field's real flow rather than a flat
  list.
- **Flow bar** — the thin bar in the header is done-tasks ÷ total —
  the one visual signature tying back to "TaskFlow."
- Changing a task's status or editing it sends a full `PUT /tasks/{id}`
  body (current values merged with the change) — the backend replaces
  all mutable fields at once, it doesn't support partial updates.

`common.js` holds the one thing every page needs (`api()`, a toast
helper, and `getSession()`); `auth.js` and `dashboard.js` each hold
logic specific to their pages.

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
  `priority` accept any string, not just an allowed set (the frontend
  only ever sends the three valid statuses, but the API itself doesn't
  enforce that).
- **No rate limiting on /login** — nothing currently stops a brute-force
  password-guessing loop.
- **DeleteExpiredSessions is never called** — it exists in
  `database/sessions.go` but nothing schedules it (a background
  goroutine with `time.Ticker`, or a cron-style call at startup, would
  do it).
- **Single global `*sql.DB`** — fine here, but worth understanding *why*
  it's safe (connection pooling) once you're past the basics.
- **No client-side route protection beyond the cookie** — anyone can
  view `dashboard.html`'s markup, and the redirect-if-not-logged-in
  check happens in JS after the page loads. Every real check happens
  API-side via `RequireAuth`, which is the correct place for it, but
  worth being able to explain why in an interview.
