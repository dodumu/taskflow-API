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
│   ├── auth.go               register / login / logout / me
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
    ├── profile.html           read-only account details (post-login)
    ├── common.js              shared fetch wrapper + session check
    ├── auth.js                login/register form logic
    ├── dashboard.js           board logic (CRUD, rendering)
    ├── profile.js             profile page rendering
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

> **If you already have a `taskflow.db` from before this update**:
> delete it before running again. The `users` table gained new
> required columns (`first_name`, `last_name`, `email`,
> `date_of_birth`), and `CREATE TABLE IF NOT EXISTS` only creates
> tables that don't exist yet — it won't retrofit columns onto one
> that's already there.

## Frontend

Plain HTML/CSS/JS, no build step and no framework — real pages
instead of one script juggling hidden `<div>`s:

- **`index.html`** — a landing page describing the app, with Sign in /
  Create account links. If a visitor already has a valid session
  cookie, it redirects straight to the dashboard.
- **`login.html`** — one form: username + password.
- **`register.html`** — first name, last name, email, date of birth,
  username, password. Registering chains straight into a login call,
  then redirects to the dashboard, so it feels like one step even
  though the backend keeps them as two separate endpoints.
- **`dashboard.html`** — the board. On load it calls `GET /me`; if
  that fails (no valid session), it redirects to `/login.html` before
  rendering anything.
- **`profile.html`** — a read-only account summary (name, username,
  email, date of birth, member-since date), reachable from the
  "Profile" button in the dashboard header. Same `GET /me`-backed
  session guard as the dashboard.
- **Board view** — tasks are grouped into Pending / In progress / Done
  columns, matching the `status` field's real flow rather than a flat
  list.
- **Flow bar** — the thin bar in the header is done-tasks ÷ total —
  the one visual signature tying back to "TaskFlow."
- Changing a task's status or editing it sends a full `PUT /tasks/{id}`
  body (current values merged with the change) — the backend replaces
  all mutable fields at once, it doesn't support partial updates.

`common.js` holds what every page needs — `api()`, a toast helper,
`getSession()`, and `requireSession()` (fetches the session and
redirects to `/login.html` if there isn't one; both `dashboard.js` and
`profile.js` use it instead of duplicating the check). `auth.js` holds
login/register form logic.

## Endpoints

| Method | Path         | Auth required | Body                                              |
|--------|--------------|----------------|----------------------------------------------------|
| POST   | /register    | no             | `{"username","password","first_name","last_name","email","date_of_birth"}` |
| POST   | /login       | no             | `{"username","password"}` → sets `session_id` cookie |
| POST   | /logout      | yes (cookie)   | —                                                    |
| GET    | /me          | yes            | — → full profile (used by dashboard, profile page, and session checks) |
| POST   | /tasks       | yes            | `{"title","description","status","priority"}`       |
| GET    | /tasks       | yes            | —                                                    |
| GET    | /tasks/{id}  | yes            | —                                                    |
| PUT    | /tasks/{id}  | yes            | `{"title","description","status","priority"}`       |
| DELETE | /tasks/{id}  | yes            | —                                                    |

`date_of_birth` is expected as `"YYYY-MM-DD"`. The API rejects
registration if any of the six fields is missing, the email has no
`@`, the date doesn't parse, or the date is in the future.

## Quick manual test

```bash
curl -c cookies.txt -X POST localhost:8080/register \
  -d '{"username":"david","password":"secret123","first_name":"David","last_name":"O","email":"david@example.com","date_of_birth":"2000-01-15"}'

curl -c cookies.txt -X POST localhost:8080/login \
  -d '{"username":"david","password":"secret123"}'

curl -b cookies.txt -X POST localhost:8080/tasks \
  -d '{"title":"Drink water","priority":"high"}'

curl -b cookies.txt localhost:8080/tasks
curl -b cookies.txt localhost:8080/me
```

## Things worth revisiting as you learn

- **No input length/format validation yet** — e.g. `status` and
  `priority` accept any string, not just an allowed set (the frontend
  only ever sends the three valid statuses, but the API itself doesn't
  enforce that).
- **Email validation is intentionally shallow** — it checks for an
  `@` and a `.` after it, not full RFC 5322 syntax. The only real
  verification of an email address is sending it something, which this
  app doesn't do.
- **No rate limiting on /login** — nothing currently stops a brute-force
  password-guessing loop.
- **DeleteExpiredSessions is never called** — it exists in
  `database/sessions.go` but nothing schedules it (a background
  goroutine with `time.Ticker`, or a cron-style call at startup, would
  do it).
- **Single global `*sql.DB`** — fine here, but worth understanding *why*
  it's safe (connection pooling) once you're past the basics.
- **No client-side route protection beyond the cookie** — anyone can
  view `dashboard.html`'s or `profile.html`'s markup, and the
  redirect-if-not-logged-in check happens in JS after the page loads.
  Every real check happens API-side via `RequireAuth`, which is the
  correct place for it, but worth being able to explain why in an
  interview.
- **No profile editing** — the profile page is read-only; adding a
  `PUT /me` (or similar) to let a user update their own details is a
  natural next step, and would need the same "merge current values
  with the change" pattern already used for tasks.
