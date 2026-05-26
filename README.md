# Gator - RSS Feed Aggregator

Gator is a command-line RSS feed aggregator built with Go and PostgreSQL. It lets you add RSS feeds, follow them, and browse posts — all from the terminal.

Multiple users can register, follow different feeds, and browse their own personalized feed of posts. A background aggregator scrapes feeds on a configurable interval and stores new posts in the database.

## Prerequisites

- [Go](https://go.dev/doc/install) (1.26+)
- [PostgreSQL](https://www.postgresql.org/download/) (running and accessible)

Both are only needed for building and setting up the database. Once compiled, the `gator` binary is a standalone executable that only requires a running PostgreSQL instance.

## Installation

```bash
go install github.com/bayar101/rss@latest
```

This installs the binary to your `$GOPATH/bin` directory. Make sure that's in your `PATH`:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

The installed binary will be named `rss`. You can rename it to `gator` if you prefer:

```bash
mv $(go env GOPATH)/bin/rss $(go env GOPATH)/bin/gator
```

## Database Setup

1. Start PostgreSQL and create a database:

```sql
CREATE DATABASE gator;
```

2. Run the schema migrations. You can use [goose](https://github.com/pressly/goose) or apply the SQL files in `sql/schema/` manually, in order (001 through 005).

With goose:

```bash
goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```

## Configuration

Gator reads its configuration from `~/.gatorconfig.json`. Create this file with your database connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your PostgreSQL credentials.

## Usage

### Register and log in

```bash
gator register alice       # create a new user and log in
gator login alice          # log in as an existing user
gator users                # list all users (current user is marked)
```

### Manage feeds

```bash
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
gator feeds                # list all feeds
gator follow "https://blog.boot.dev/index.xml"
gator unfollow "https://blog.boot.dev/index.xml"
gator following            # list feeds you follow
```

Adding a feed automatically follows it.

### Aggregate and browse

Start the aggregator to scrape feeds at a given interval:

```bash
gator agg 1m              # scrape feeds every 1 minute
```

The aggregator runs in a loop — leave it running in a separate terminal. It accepts any Go duration string (`10s`, `1m`, `5m`, etc.).

Browse posts from feeds you follow:

```bash
gator browse               # show 2 most recent posts (default)
gator browse 20            # show 20 most recent posts
```

### Other commands

| Command | Description |
|---------|-------------|
| `reset` | Delete all users and their data (use with caution) |
