# Society Observatory — local server and API

The project ships as a small Go server with an embedded web interface. The browser never runs the physics itself: every experiment is executed by the Go engine through `POST /api/simulate`, and the page shows the returned archive. There are no third-party runtime dependencies and no build step for the frontend.

## Requirements

- Go 1.22 or newer (developed and tested with Go 1.27).
- A modern browser (for the optional browser UI).
- `curl` is optional; `server.sh` uses it only to wait for the health check.

## Quick start

From the project root:

```bash
./server.sh start     # builds if needed, starts in the background, waits for health
./server.sh status    # shows the PID and URL
./server.sh logs      # last 40 log lines (useful if something goes wrong)
./server.sh stop      # stops the background server
```

Then open **http://127.0.0.1:8787/**.

Other commands:

```bash
./server.sh restart   # stop, then start again
./server.sh build     # build only
./server.sh run       # run in the foreground; press Ctrl+C to stop
```

Editing a Go file, `go.mod`, or `individual-vs-collective.html` makes `server.sh start` rebuild automatically, because the page is embedded into the binary. If you edit the page while the server is already running, restart it:

```bash
./server.sh restart
```

### Changing host or port

Defaults are `HOST=127.0.0.1`, `PORT=8787`. Override either when calling the script:

```bash
PORT=9000 ./server.sh start       # http://127.0.0.1:9000
HOST=0.0.0.0 PORT=8787 ./server.sh start   # reachable from other machines on your network
ADDR=127.0.0.1:9100 ./server.sh start      # explicit host:port wins
```

`HOST=0.0.0.0` exposes the server beyond your machine; only do that on a network you trust. The server has no authentication or rate limiting and is intended for local use.

### Files created at runtime

- `.society-observatory.pid` — process ID while the background server is running.
- `.society-observatory.log` — combined stdout/stderr log.
- `society-observatory` — compiled binary (built by `server.sh` or `go build -o society-observatory .`).

These are listed in `.gitignore`.

## Manual start without the script

```bash
go build -o society-observatory .
./society-observatory -addr 127.0.0.1:8787
```

Press Ctrl+C to stop. `ADDR` is also read from the environment; the `-addr` flag wins when both are set.

## Run tests

```bash
go test ./...
```

Tests cover automatic cluster detection, the default archive contract, determinism for a fixed seed, and validation errors.

## Web interface tour

- **Stage** (always at the top): overlay or side-by-side comparison, automatic cluster hulls refreshed at every frame, play/pause, timeline scrub, speed control, step buttons, and jumps to the start, nudge moment, and end. Clusters are detected automatically from the current frame; nothing is pre-baked.
- **Overview**: the question, current run facts, and the result in three plain-language notes.
- **Simulation**: live before/after cluster lists for the frame you are viewing, plus the current frame gap.
- **Analysis**: the plain-language story (headline, summary, chosen person, who ended up with whom, a six-beat narrative, batch story when applicable, caveat) with names rather than raw tables. Detailed numbers live behind a collapsed "Numbers and method details" fold-out.
- **People**: per-person before/after clusters, whether their cluster changed, final shift in body-widths, and first measurable difference. Sortable and filterable, with a stacked layout on narrow screens.
- **Setup & API**: five size presets plus custom width/height and people count, chosen person, timing, turn size presets, seed, observation length, nearness distance, batch size, and copy-ready API examples.

### Changing canvas size

Use a preset (Small 560×360, Medium 720×440, Large 960×600, Very large 1200×760, Humongous 1500×900) or type any custom width/height. Limits: width 480–2000, height 320–1400, people 6–200 and no more than `floor(width × height / 6500)` (clamped to 6–200). The stage keeps the selected world's aspect ratio and scales the drawing and labels for the available width.

### Import and export

- **Export** (top bar, always available) downloads the current result as a schema v3 JSON archive. It works with freshly run results and with imported archives, not just during setup.
- **Import** (top bar) reads schema v2 and v3 archives. A summary-only archive (`recordFrames: false`) is accepted for the Analysis/Overview rosters, while the stage and per-person table explain that timeline frames are absent.
- **Download summary-only JSON** (Setup & API, expanded "For scripts and LLMs") runs the current form settings with `recordFrames: false` and downloads a compact archive suitable for handing to a language model.

Archives include:

- `settings` and `initialPeople` (starting positions, velocities, radius, color)
- `result.baselineFrames` / `result.alteredFrames` (time + flat `[x0,y0,x1,y1,…]` positions only, to keep files small)
- `result.divergence` (per-frame mean, RMS, max, median gaps and counts)
- `result.summary` with automatic clusters at the final frame, relationship changes, contacts, collisions, energy, peak gap, per-person divergence times, and `plainLanguage`
- `batchSummaries` and `batchAggregate` for batches; only the first seed stores frames
- `llmGuide` (`purpose`, `howToRead`, `suggestedQuestions`, `caveats`) and `dataDictionary` so another LLM can analyse the file without guessing field names

## API reference

Interactive descriptions are served by the running server at **`/openapi.json`**.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/health` | Liveness check; returns `{ok, service, status, version}` |
| `GET` | `/api/meta` | Defaults, limits, world presets, cluster rule, endpoint list |
| `POST` | `/api/simulate` | Run a paired experiment or batch; returns a schema v3 archive |
| `GET` | `/api/simulate?seed=…` | Same as POST with URL query parameters (convenient for quick checks) |
| `GET` | `/openapi.json` | OpenAPI document |
| `GET` | `/` or `/individual-vs-collective.html` | Embedded web interface |

### Request fields

All fields are optional in `POST` bodies; omitted fields use defaults. Unknown fields are ignored. Send `Content-Type: application/json`.

| Field | Type | Default | Allowed / notes |
|---|---|---|---|
| `agentCount` | integer | 24 | 6–200 and ≤ `floor(worldWidth × worldHeight / 6500)` |
| `worldWidth` | number | 720 | 480–2000 simulation pixels |
| `worldHeight` | number | 440 | 320–1400 simulation pixels |
| `duration` | number | 60 | 10–180 simulated seconds |
| `interventionTime` | number | 12 | `0 ≤ t < duration` |
| `personIndex` | integer | 0 | 0-based; `0` is written "Person 01" in prose |
| `angleDegrees` | number | 0.0001 | −180 to 180; sign chooses left or right turn |
| `proximityRadius` | number | 56 | 18–180 px; two people are linked when at or below this distance |
| `seed` | integer | 20261225 | 1–2147483647 |
| `batchCount` | integer | 1 | 1–20; seeds are `seed, seed+1, …` |
| `recordFrames` | boolean | true | Set `false` for a compact summary-only response |

Validation errors return HTTP 400 with `{"error":{"code":"invalid_request","field":"agentCount","message":"…"}}`.

### Examples

Default run, full archive:

```bash
curl -s -X POST http://127.0.0.1:8787/api/simulate \
  -H 'Content-Type: application/json' \
  -d '{}' > default-archive.json
```

Custom room and turn, compact summary only (best for LLM analysis):

```bash
curl -s -X POST http://127.0.0.1:8787/api/simulate \
  -H 'Content-Type: application/json' \
  -d '{"worldWidth":960,"worldHeight":600,"agentCount":40,"duration":60,"interventionTime":12,"personIndex":0,"angleDegrees":0.0001,"seed":20261225,"recordFrames":false}' \
  > summary.json
```

Batch of five starting rooms, full timeline only for the first seed:

```bash
curl -s -X POST http://127.0.0.1:8787/api/simulate \
  -H 'Content-Type: application/json' \
  -d '{"agentCount":24,"seed":20261225,"batchCount":5,"recordFrames":false}' \
  > batch.json
```

Quick GET request:

```bash
curl -s 'http://127.0.0.1:8787/api/simulate?agentCount=16&worldWidth=560&worldHeight=360&duration=20&interventionTime=5&recordFrames=false'
```

### Reading the archive with another LLM

Point the analyst at `result.summary.plainLanguage` first, then `dataDictionary` for field meanings and `llmGuide.howToRead` for conventions. Key facts:

- Prose uses one-based labels ("Person 01"); numeric arrays and `personIndex` use zero-based indices.
- A **cluster** is a connected component of the proximity graph at a stored frame: size 1 is a single, size 2 a pair/couple, size 3+ a group. Clusters are stored in `summary.baselineStructure.clusters` and `summary.alteredStructure.clusters`; the live UI recomputes them for every frame from the same rule.
- `result.divergence[i]` corresponds to frame `i`; `summary.firstPersonDivergence[id]` is the first sample time when that person's position differed from the baseline by more than 0.01 px, or `null` if never.
- `batchSummaries` contains summaries only (no frames); the full-timeline `result` is always the first seed in the batch.
- Frames in the JSON contain only `time` and `positions` (no velocities).

### Determinism note

A fixed settings object and seed produce the same result on the same server build and platform. The Go engine follows the original browser model's rules, but Go's trigonometric library can differ from V8's by about 1e-14. Because this is a chaotic system, that tiny floating-point difference can grow into a different late-time arrangement for the same seed compared with the earliest JavaScript-only page. The rules, statistics, and qualitative behaviour remain the same.

## Troubleshooting

- **Port already in use**: stop any old server (`./server.sh stop`, or use `PORT=9000 ./server.sh start`). If a server was started outside the script, find it with `ss -ltnp | grep 8787` or `lsof -i :8787`.
- **Page shows "Could not reach the simulation server"**: the static HTML is embedded, so this almost always means the Go server is not running or was opened from a different port. Start it with `./server.sh start` and open the URL it prints.
- **Changes to the page do not appear**: restart the server (`./server.sh restart`) so the embedded HTML is rebuilt.
- **Stale PID file**: `./server.sh status` reports it as not running if the process is gone; `./server.sh start` and `./server.sh stop` clean up stale files.
- **Large runs feel slow in the browser**: the batch workers use at most four goroutines, and frames for later batch seeds are not stored. Use `recordFrames: false` for compact API calls, and reduce duration/batch count if needed.
