# `gym` — Coding Gym CLI

A pure-stdlib Python 3 CLI that drives the local Coding Gym server. It wraps the HTTP
API and adds two niceties on top: opening the right page in your browser and capturing
screenshots with headless Chrome.

```
$ ./cli/gym books
📖  go-exercises               24/26    92%   Go Exercises
🧱  python-exercises            0/3      0%   Databricks

$ ./cli/gym url exercise go-exercises 03-two-pointers 1
http://127.0.0.1:8080/index.html?book=go-exercises#03-two-pointers/1

$ ./cli/gym run go-exercises --file solution.go
[1 2 4 7]
ok
```

## Install

It's one file with no dependencies. Either run it in place:

```
./cli/gym <command>
```

…or symlink it onto your PATH:

```
ln -s "$PWD/cli/gym" /usr/local/bin/gym
```

Python 3.10+ is required (uses `str | None` typing syntax).

## Commands

### Discovery

| Command | Description |
|---|---|
| `gym books` | List books with progress |
| `gym book <slug>` | Book detail (chapters + stats) |
| `gym chapters <slug>` | List chapters in a book |
| `gym chapter <slug> <chapter-slug>` | Print chapter content (markdown + exercises) |
| `gym progress <slug>` | Progress JSON for a book |

### Work

| Command | Description |
|---|---|
| `gym solution <slug> <chapter> <n>` | Print the current saved solution |
| `gym save <slug> <chapter> <n> <file>` | Save solution from file (use `-` for stdin) |
| `gym run <slug> --file <path>` | Run code; also `--stdin` or inline |

### Profile

| Command | Description |
|---|---|
| `gym profile <slug>` | Summary |
| `gym skills <slug>` | Current skill levels |
| `gym errors <slug>` | Error patterns |
| `gym insights <slug>` | Insights derived from your runs |

### Web UI

`gym url` prints; `gym open` prints **and** opens in your default browser.

```
gym url home
gym url book <slug>
gym url exercise <slug> <chapter> <n>
gym url profile <slug>
```

### Screenshots (headless Chrome)

```
gym shot <url-or-path> <out.png> [--width N --height N --wait MS]
gym shots [--out DIR]      # captures home + each book's exercise & profile
```

`gym shots` writes the standard set to `docs/screenshots/` by default, which is exactly
what the GitHub Pages site at `docs/index.html` consumes.

### Server lifecycle

```
gym up [--port N]    # go build + run in background, write pid file
gym down             # stop the background server
gym status           # show target URL + listening state
```

## Environment

| Variable | Default | Purpose |
|---|---|---|
| `GYM_URL` | `http://127.0.0.1:8080` | Server base URL |
| `GYM_CHROME` | `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` | Path to Chrome for screenshots |
