# gator

gator is a little CLI aggregator for RSS feeds.

> It's just a GO practice project; nothing serious.

## Requirements

- [Postgres](https://www.postgresql.org/)
- [GO](https://go.dev/)[^go-bin]
- [Goose](https://github.com/pressly/goose)
- [SQLC](https://sqlc.dev/)

[^go-bin]: With GO bin dir in PATH; See: https://go.dev/doc/install

## Prerequisites

### Database Setup

1. Create a database called `gator`.
2. Configure the `db_url` matching your environment:

```json5
// `~/.gatorconfig.json`

{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

### Installation

```sh
git clone git@github.com:hettiger/gator.git
cd gator
make
```

## Usage

| COMMAND | DESCRIPTION |
| ------- | ----------- |
| `gator register [username]` | Register a new user |
| `gator login [username]` | Login as a user |
| `gator users` | List all users |
| `gator reset` | Delete all users and their data |
| `gator addfeed [name] [url]` | Add a RSS feed |
| `gator feeds` | List all RSS feeds |
| `gator agg [time_between_reqs]` | Aggregate RSS feeds data |
| `gator follow [url]` | Follow a RSS feed |
| `gator following` | List all RSS feeds followed by the current user |
| `gator unfollow [url]` | Stop following a RSS feed |
| `gator browse [limit]` | Browse the followed RSS feeds aggregated data |
