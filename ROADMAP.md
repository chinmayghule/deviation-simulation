# Future Ideas & Roadmap

This file captures proposed features and direction for the project so work can be resumed in a fresh session without prior conversation context.

## Project snapshot

- **Repository:** https://github.com/chinmayghule/deviation-simulation
- **License:** MIT
- **Stack:** Go 1.22 (standard library HTTP server) plus a single-file vanilla HTML/CSS/JS frontend embedded into the Go binary.
- **Entry point:** `./server.sh start` builds and serves the app at `http://127.0.0.1:8787/` by default. `./server.sh stop` stops it.
- **Current branches:** `main` and `feature/theater-stage` point to the same commit. The theater-stage work is already merged into `main`.
- **No build step or CDN:** `individual-vs-collective.html` is standalone and must stay that way unless a deliberate architecture decision changes it.

### Core files

| File | Role |
|---|---|
| `individual-vs-collective.html` | Entire Observatory UI: stage, player, sidebar settings, tabs, analysis views, import/export, API panel. |
| `main.go`, `api.go` | HTTP server, embedded UI, JSON endpoints, OpenAPI, validation. |
| `simulation.go` | Deterministic paired simulation: seeded world, movement, elastic collisions, proximity clusters, comparison frames. |
| `analysis.go` | Plain-language single-run story, batch story, cluster descriptions, aggregate statistics. |
| `archive.go` | Self-describing schema v3 archive with `llmGuide` and `dataDictionary`. |
| `simulation_test.go` | Go tests. Run `go test ./...` and `go vet ./...`. |
| `SERVER.md` | Server, API, archive, and troubleshooting documentation. |
| `README.md` | Project overview, experiment rules, interpretation guide, limitations. |
| `design-system/` | Design tokens and master notes for the UI. |

### Current UI foundation

- Viewport-fitting video-style stage with a full-screen theater mode.
- Timeline controls over the player: play/pause, scrubber, speed, start/nudge/end jumps, and step sizes of 1 s, 0.5 s, and 0.25 s.
- Keyboard shortcuts: Space (play/pause), Left/Right (step), Home/End (jump), F (full screen), Esc (close sidebar first).
- Settings moved into a gear-triggered overlay sidebar: room presets, custom width/height and people count, chosen person, turn timing and size, seed, observation length, nearness distance, batch size.
- Overlay and side-by-side comparison views, automatic proximity clusters, cluster hulls and labels, cluster membership list.
- Plain-language Analysis tab with headline, narrative, final rosters, six story beats, a caveat, and collapsible technical figures.
- Import/export of schema v2/v3 archives, summary-only export for LLMs, and an API & Docs tab with an "Open stage settings" button.
- Accessibility/quality expectations already established: accessible names on controls, focus handling for the sidebar, no duplicate IDs, no missing element references, no console errors, and no horizontal overflow at phone/tablet/desktop widths.

### What the simulation does

- Each person is a disc in a rectangular room. A baseline run and a changed run share identical starting conditions.
- At one chosen moment, exactly one person's direction is rotated by a small amount while speed is preserved. Both worlds then continue under the same rules.
- Proximity at each frame defines connected components: alone, pair, or group.
- The analysis compares the baseline and changed worlds: who moved, who met whom, who ended up alone, together, or in groups, and what stayed the same.
- Defaults are starting points, not fixed truths: 24 people, 60 simulated seconds, 720×440 room, 56 px nearness threshold, 0.0001° change at 12 s.

### Quality bar for future changes

- Keep `go test ./...` and `go vet ./...` passing.
- Update `README.md` and `SERVER.md` when behavior, APIs, or settings change.
- Preserve the single-file UI and offline/no-CDN approach.
- Test at desktop, tablet, and phone widths; keep the player, controls, and sidebar usable without horizontal overflow.
- Avoid unhandled console errors and maintain existing accessibility behavior.
- Any new simulation behavior should remain deterministic for a given seed and configuration.
- If archive or API shapes change, bump the schema/version appropriately and keep old archives importable where practical.

## Suggested repository positioning

These were suggested for the GitHub repository description and can be applied or adapted:

- **Recommended description:** "A paired simulation and visual observatory exploring how one tiny individual change ripples through a larger collective."
- **Short alternative:** "One tiny change, two worlds: a visual experiment in how individual actions ripple through a society."
- **Suggested topics:** `simulation`, `complex-systems`, `agent-based-modeling`, `social-science`, `golang`, `data-visualization`, `sensitivity-analysis`

## Proposed additions

The ideas below are intentionally ordered by impact and fit with the current project. They were all suggested as possible next steps; none are implemented yet.

### High-impact ideas

#### 1. Butterfly Finder

Batch-run every person, seed, and deviation size, then surface discoveries such as:

- "Smallest nudge, biggest breakup"
- "The quiet person who changed nothing"
- "The social hub whose tiny move reshuffled the room"
- "A 0.0001° change that altered 14 people"

A leaderboard of these outcomes would be the project's signature feature and makes exploration feel like discovery rather than manual trial and error.

Implementation direction:
- Use the existing batch simulation capability and/or loop over seeds, people, deviation sizes, and nudge timings.
- Define clear, comparable discovery metrics (for example: number of people changed, social arrangement changes, first-divergence time, smallest deviation that produced a large effect).
- Present top results as cards or a leaderboard that can open directly in the stage.
- Keep runs reproducible and allow the user to jump to the exact configuration behind any result.

#### 2. Replay Duel / Ghost Mode

Show both worlds together with fading "ghost paths" and timeline markers for:

- the nudge,
- first divergence,
- first changed meeting,
- first changed group,
- final outcome.

Let users scrub directly between those markers.

Implementation direction:
- Reconstruct fading paths from stored comparison frames on the canvas; avoid adding video assets.
- Add clickable/keyboard-accessible timeline markers that jump playback to the relevant time.
- Consider using the existing overlay/side-by-side stage modes as the two replay surfaces.

#### 3. Curated What-If Gallery

Built-in seed presets with dramatic, named scenarios:

- "The One Who Broke a Pair"
- "The Lonely Spark"
- "The Room That Barely Noticed"
- "The Chain Reaction"

Each opens in one click with a short narrative and a challenge: *Can you find a smaller change that causes more chaos?*

Implementation direction:
- Run Butterfly Finder or a search script first to find genuinely interesting seeds; do not invent outcomes for presets.
- Store each preset as configuration plus a short verified description.
- Put the gallery in an easy-to-find position, such as the landing state or a dedicated tab/card row.

#### 4. Shareable Result Cards

Generate a PNG story card from any run containing:

- headline,
- before/after arrangements,
- who changed,
- a link that recreates the exact seed and settings.

This is the easiest route to social sharing.

Implementation direction:
- Render the card client-side on a canvas and offer download/share.
- Include the permalink (see idea 5) on the card and in the UI.
- Make the card legible at social-preview sizes and include project attribution.

#### 5. Copy-Link for Every Experiment

Encode seed, population, room size, nudge time, person, deviation, and observation length in the URL so every interesting run is directly shareable.

Implementation direction:
- Build on all existing stage settings, including room dimensions, chosen person, turn timing and size, seed, observation length, nearness distance, and batch size.
- Restore the exact setup when a link is opened, then run or load the result.
- Validate URL parameters gracefully; show a helpful message for malformed links.
- Keep the URL compact and document the parameters in `SERVER.md` if they are user-facing.

### Narrative and entertainment ideas

#### 6. Chapter-Style Story Mode

Turn the Analysis tab into a short web-novel-style chapter:

- "Chapter 1: The Nudge"
- "Chapter 2: The First Ripple"
- "Chapter 3: Who Ended Up Together"

The current story beats are close to this; adding titles, pacing, and an illustrated card would make it much more fun.

Implementation direction:
- Build on the existing plain-language story and six story beats in `analysis.go`.
- Keep narrative grounded in simulation data; do not invent personality traits or backstories as if measured.
- Preserve the existing distinction between observed data, reasonable inference, and storytelling interpretation.

#### 7. Daily Deviation

A fixed seed and scenario for each day. Everyone gets the same room and answers questions such as: *What happens if you nudge Person 17 by 0.01°?*

One daily puzzle gives people a reason to return.

Implementation direction:
- Derive the daily seed and scenario deterministically from the date.
- Show the day's challenge prominently and allow sharing the result.
- Keep old daily challenges accessible so late visitors can still try them.

#### 8. Chain-Reaction Tree

A visual branching diagram showing how the first changed contact led to other changes. Instead of numbers, users see the ripple spread person by person.

Implementation direction:
- Derive the first time each person becomes measurably different from the baseline.
- Link people in order of first divergence / changed interactions to show the likely propagation chain.
- Clearly label inference versus directly observed differences.
- Render as accessible HTML/SVG with a text alternative.

#### 9. Relationship Web

A "constellation" view with people as points and proximity groups as visible clusters. Hovering or focusing a person shows how their group changed between worlds.

Implementation direction:
- Reuse cluster membership for the current frame in both worlds.
- Show baseline, changed, or a combined comparison state.
- Ensure hover information is also available by keyboard focus and touch.

#### 10. Sensitivity Heatmap

Run a sweep of deviation sizes and show which are stable, chaotic, or catastrophic. Users can run a "tiny nudge versus big nudge" comparison in one view.

Implementation direction:
- Use the batch simulation capability to sweep deviation sizes (and optionally seeds or people).
- Visualize outcomes across the grid and let users open an interesting cell in the stage.
- Include a clear explanation of what the colors/values mean.

### Engineering and polish ideas

#### 11. GitHub Actions CI

Run `go test` and `go vet` on every push.

Implementation direction:
- Add `.github/workflows/ci.yml` with Go 1.22 and `go test ./...` plus `go vet ./...`.
- Add browser smoke tests later if a lightweight headless setup is introduced.

#### 12. Onboarding Tour

A short, dismissible three-step intro over the player:

- "This is the world"
- "This is the tiny change"
- "Watch who ends up different"

Implementation direction:
- Keep it keyboard accessible, respect reduced-motion preferences, and remember dismissal.
- Do not block the core controls.

#### 13. More Control Over the Intervention

Let users experiment with:

- multiple nudges,
- different timing,
- nudging a group instead of one person.

This creates a natural next level: "one person changed" versus "a small group changed."

Implementation direction:
- This changes the core simulation model; update the Go simulation, API validation, archive schema, and UI settings together.
- Keep single-nudge behavior unchanged as the default so existing archives and URLs still work.
- Add tests for multi-nudge and group-nudge cases, determinism, and archive round-trips.

## Recommended next milestone

If only three ideas are pursued, build these first:

1. **Butterfly Finder**
2. **Shareable Result Cards with permalinks**
3. **Curated What-If Gallery**

A practical order is:

1. Add **Copy-Link for Every Experiment** first, since cards, gallery entries, and Butterfly Finder results all benefit from shareable configurations.
2. Add **Shareable Result Cards** on top of those permalinks.
3. Build **Butterfly Finder** to discover genuinely interesting runs.
4. Use its results to populate the **Curated What-If Gallery** rather than guessing scenarios.

Together these turn the project from a simulator into something people explore, compare, and share.
