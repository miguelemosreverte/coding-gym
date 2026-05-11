# coding-gym

A local IDE that turns Claude into a curriculum. Books of Claude-generated exercises with
theory, hints, and a built-in runner; a Monaco editor in the browser; a profile page that
plots every error you make.

**Site & screenshots:** <https://miguelemosreverte.github.io/coding-gym/>

## What it is

- **Single Go binary** that serves the web UI, runs your code, and persists a learner profile in SQLite.
- **Books** of chapters, each chapter a topic + theory + a handful of exercises. Both the
  bundled Go and Python books were authored by Claude through the in-app chapter generator.
- **CLI** (`./cli/gym`) — pure-stdlib Python — that wraps the HTTP API and drives the UI from
  the shell. Includes a headless-Chrome screenshot command (`gym shot`, `gym shots`) used to
  generate the GitHub Pages site.

## Quick start

Requires Go 1.22+ and Python 3.10+. Chrome optional, for screenshots.

```
git clone https://github.com/miguelemosreverte/coding-gym
cd coding-gym

./cli/gym up           # go build && run on :8080
./cli/gym open         # opens the bookshelf in your browser
./cli/gym books        # or talk to it from the shell
```

See [`cli/README.md`](cli/README.md) for the full CLI reference.

## Layout

```
coding-gym/
├── main.go              Go server: HTTP API, book/chapter loading, profile DB
├── config.json          Default per-language run config
├── books/               Each book is a folder of markdown chapters + a SQLite profile
│   ├── go-exercises/
│   └── python-exercises/
├── static/              home.html · index.html (IDE) · profile.html
├── cli/
│   ├── gym              The CLI (Python 3, stdlib only)
│   └── README.md
└── docs/                GitHub Pages site
    ├── index.html
    └── screenshots/     Captured by `./cli/gym shots`
```

## HTTP API (used by the CLI)

| Method | Path | What it does |
|---|---|---|
| GET | `/api/books` | List books with progress |
| GET | `/api/books/{slug}` | Book detail |
| GET | `/api/books/{slug}/chapters` | List chapters |
| GET | `/api/books/{slug}/chapters/{slug}` | One chapter |
| GET | `/api/books/{slug}/solutions/{ch}/{n}` | Current solution |
| PUT | `/api/books/{slug}/solutions/{ch}/{n}` | Save solution |
| POST | `/api/books/{slug}/run` | Run code |
| GET | `/api/books/{slug}/progress` | Progress |
| GET | `/api/books/{slug}/profile/summary` | Learner profile summary |
| GET | `/api/books/{slug}/profile/skills` | Skill levels |
| GET | `/api/books/{slug}/profile/errors` | Error patterns |
| GET | `/api/books/{slug}/profile/insights` | Insights |

See `main.go` for the full route list.
