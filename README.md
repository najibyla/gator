# gator

`gator` is a command-line RSS feed aggregator written in Go. It lets several
users register on the same machine, follow RSS feeds, fetch them on a timer and
browse the collected posts straight from the terminal.

## Requirements

You need two things installed before you can run `gator`:

- **Go 1.27 or newer** — <https://go.dev/doc/install>
- **PostgreSQL 15 or newer** — <https://www.postgresql.org/download/>

PostgreSQL must be running and reachable, and you must be able to create a
database on it.

## Installation

Install the CLI with `go install`:

```bash
go install github.com/najibyla/gator@latest
```

This compiles a static binary and drops it in `$(go env GOPATH)/bin`. Make sure
that directory is on your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

You should now be able to run `gator` from anywhere. Because Go produces a
statically linked binary, the Go toolchain is no longer needed at runtime.

## Setup

### 1. Create the database

```bash
createdb gator
```

### 2. Create the config file

`gator` reads its configuration from `~/.gatorconfig.json`. Create it with your
own connection string:

```json
{
  "db_url": "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable"
}
```

The `current_user_name` field is written for you by the `login` and `register`
commands, so you do not need to set it by hand.

Since the file holds a database password, restrict its permissions:

```bash
chmod 600 ~/.gatorconfig.json
```

### 3. Apply the database schema

Migrations live in `sql/schema` and are managed with
[goose](https://github.com/pressly/goose):

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
cd sql/schema
goose postgres "postgres://USER:PASSWORD@localhost:5432/gator?sslmode=disable" up
```

## Usage

```bash
gator <command> [args...]
```

### Users

```bash
gator register alice     # create a user and log in as them
gator login alice        # switch to an existing user
gator users              # list every user, marking the current one
gator reset              # delete all users (and everything that hangs off them)
```

### Feeds

```bash
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
gator feeds              # list every feed and who added it
gator follow https://blog.boot.dev/index.xml
gator following          # list the feeds the current user follows
gator unfollow https://blog.boot.dev/index.xml
```

`addfeed` automatically makes the current user follow the feed it creates.

### Aggregating

```bash
gator agg 1m             # fetch the least recently fetched feed every minute
```

`agg` is a long-running process: it fetches one feed, waits for the interval to
elapse, then fetches the next least recently fetched feed, and so on. Stop it
with `Ctrl+C`. Be considerate with the interval — a few seconds is fine for
testing, but do not hammer other people's servers.

### Browsing

```bash
gator browse             # show the 2 most recent posts from followed feeds
gator browse 10          # show the 10 most recent
```

## Project layout

```
main.go               entry point, command registration
commands.go           command registry and dispatch
handler_*.go          one file per group of commands
middleware.go         middleware requiring a logged-in user
rss.go                RSS fetching and XML decoding
internal/config       reading and writing ~/.gatorconfig.json
internal/database     sqlc-generated database access code
sql/schema            goose migrations
sql/queries           SQL queries compiled by sqlc
```

Database code is generated with [sqlc](https://sqlc.dev); regenerate it with
`sqlc generate` after editing anything in `sql/`.

## License

MIT
