# Gator

A blog aggregotor CLI built with Go and PostgreSQL.

## Prerequisites

You will need Go and Postgres installed to run and work with this project.

## Install the Gator CLI

```sh
go install github.com/sabelyn/gator@latest
```

Or, from a clone of this repo, run `go install .`

Make sure Go's bin directory (usually `~/go/bin`) is on your `PATH`.

## Config File and Database Setup

1. Create a Postgres database:

   ```sh
   createdb gator
   ```

2. Create `~/.gatorconfig.json` with your connection string:

   ```json
   {
     "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
   }
   ```

   Gator adds `current_user_name` to this file when you register or log in.

3. Install [goose](https://github.com/pressly/goose) and run the migrations from a clone of this repo, using the same connection string:

   ```sh
   go install github.com/pressly/goose/v3/cmd/goose@latest
   cd sql/schema
   goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up
   ```

## Using the Program

Register a user, add a feed, and start collecting posts:

```sh
gator register alice
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator agg 1m
```

`agg` runs until you stop it with Ctrl+C, fetching one feed per interval. While it runs, read posts from another terminal with `gator browse`.

| Command | Description |
| --- | --- |
| `register <name>` | Create a user and log in as them |
| `login <name>` | Switch to an existing user |
| `users` | List all users |
| `addfeed <name> <url>` | Add a feed and follow it |
| `feeds` | List all feeds |
| `follow <url>` | Follow a feed that has already been added |
| `unfollow <url>` | Unfollow a feed |
| `following` | List the feeds you follow |
| `agg <interval>` | Fetch feeds continuously, e.g. every `30s`, `1m` or `1h` |
| `browse [limit]` | Show posts from the feeds you follow (default 2) |
| `reset` | Delete all users, along with their feeds and posts |
