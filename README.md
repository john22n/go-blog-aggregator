# Gator

Gator is a command-line RSS feed aggregator. Add and follow feeds, collect posts
into PostgreSQL, and browse posts from the feeds you follow.

## Why collection and browsing run separately

`gator agg` [fetches one feed per interval](handler_agg.go). PostgreSQL picks
the [least recently updated feed](sql/queries/feeds.sql), and the
[collector](handler_feed.go) advances its timestamp before making the HTTP
request. A broken feed therefore gives the next feed a turn. The cost is that
a failed request waits for another rotation before Gator retries it.

`gator browse` [reads saved posts through the current user's follows](sql/queries/posts.sql).
It works when publishers are offline, but new posts only appear after the
collector fetches them. With ten feeds and a one-minute interval, expect about
ten minutes between visits to a feed if requests finish within the interval.

## Run the tests

Run `go test ./...` from the repo root. The [RSS tests](tests/rss_test.go)
use a local HTTP server to check item order, escaped text and incomplete XML.
They need neither a PostgreSQL instance nor a live feed. [CI](.github/workflows/ci.yml)
runs the same command on pushes and pull requests.

## Prerequisites

- **Go 1.27.2 or newer** to build and install the CLI. Install it from
  [go.dev](https://go.dev/doc/install).
- **PostgreSQL 18 or newer**, running locally or on a server you can reach.
  Install it from [postgresql.org](https://www.postgresql.org/download/).
  The migrations use `uuidv7()`, which requires PostgreSQL 18 or newer.
- **Git** to download the source, and **Goose** to apply the database migrations.

Go is needed for installation, not for running the installed program. Gator is a
compiled Go binary: after `go install` or `go build`, you can run it without the Go
toolchain. PostgreSQL must still be running and reachable.

## Install the CLI

Clone the public repository and install from its root:

```sh
git clone https://github.com/john22n/go-blog-aggregator.git
cd go-blog-aggregator
go install .
```

This installs `gator` into `$(go env GOPATH)/bin` by default, or `$GOBIN` if set.
Add that directory to your shell's `PATH`; for the default location:

```sh
export PATH="$(go env GOPATH)/bin:$PATH"
```

Put that export in your shell profile to keep it across sessions. Installation
uses `go install .` because the repository name (`go-blog-aggregator`) differs
from the declared Go module name (`github.com/john22n/gator`).

Alternatively, `go build -o gator .` creates a binary in the current directory,
which you can run as `./gator`. Use `go run .` only during development; use the
installed `gator` command for normal use.

## Set up the database

Start PostgreSQL using your platform's service manager. Connect as a database
administrator (for example, `psql postgres` on a local installation) and create
a dedicated role and database:

```sql
CREATE ROLE gator WITH LOGIN PASSWORD 'replace-with-a-strong-password';
CREATE DATABASE gator OWNER gator;
```

Install Goose, then apply the schema from the cloned repository's root:

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING='postgres://gator:replace-with-a-strong-password@localhost:5432/gator?sslmode=disable'
goose -dir ./sql/schema up
```

Replace the example password in both places. URL-encode special characters in
connection URL credentials. `sslmode=disable` is for local development only;
use the TLS settings required by your provider for a remote database.

The migrations create the users, feeds, feed follows, and posts tables. Goose and
the source checkout are only needed for schema setup or future migrations, not
for running the installed CLI.

## Configure Gator

Create `.gatorconfig.json` in your **home directory**, not the repository:

```json
{
  "db_url": "postgres://gator:replace-with-a-strong-password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Use the same database connection URL as above. Gator reads this file on startup;
it does not read its connection settings from `.env`. Registration and login
update `current_user_name` automatically. Keep this file out of version control
and restrict access because it contains your database password:

```sh
chmod 600 ~/.gatorconfig.json
```

## Run Gator

Register a user, add an RSS feed (which also follows it), and start collecting:

```sh
gator register alice
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
gator agg 1m
```

`agg` runs continuously, fetching one feed immediately and then one feed per
interval. Use a positive duration such as `30s`, `1m`, or `1h`; avoid very short
intervals that overload feed servers. Stop it with Ctrl+C.

While the collector is running, open another terminal to browse saved posts:

```sh
gator browse 5
```

You can also stop the collector and browse the posts it has already saved.

### Commands

| Command | Purpose |
| --- | --- |
| `gator register <name>` | Create a user and make them the current user. |
| `gator login <name>` | Switch to an existing user. |
| `gator users` | List users and mark the current user. |
| `gator addfeed <name> <url>` | Add a feed and follow it as the current user. |
| `gator feeds` | List all feeds. |
| `gator follow <url>` | Follow a feed already added to the database. |
| `gator following` | List the current user's followed feeds. |
| `gator unfollow <url>` | Stop following a feed. |
| `gator agg <duration>` | Continuously collect posts from registered feeds. |
| `gator browse [limit]` | Show posts from followed feeds; defaults to 2 posts. |

User selection is a local convenience, not password-based authentication.
Use Gator with a database you trust and control.

**Destructive command:** `gator reset` deletes all users and, through cascading
deletes, their feeds, follows, and posts. Do not run it unless you intend to erase
that data.
