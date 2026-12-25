# One Individual, Two Outcomes

> **New here? Run it first.** The project now includes a Go server, a redesigned browser UI ("Society Observatory"), and a JSON API for scripts and LLMs.
>
> ```bash
> ./server.sh start   # builds if needed and prints the URL
> ./server.sh stop
> ```
>
> Open **http://127.0.0.1:8787/**. Full server, API, archive, and troubleshooting notes are in [SERVER.md](SERVER.md). The original experiment idea and interpretation guide follow below.

## What is in this project?

| File | What it does |
|---|---|
| `individual-vs-collective.html` | The single-page Observatory UI (embedded into the Go binary; no CDN or build step). |
| `main.go`, `api.go` | HTTP server, embedded page, JSON endpoints, OpenAPI, validation. |
| `simulation.go` | Go port of the paired experiment: seeded starting room, movement, direct meetings, automatic proximity clusters, divergence timeline. |
| `analysis.go` | Plain-language story, batch story, cluster descriptions, aggregate statistics. |
| `archive.go` | Schema v3 self-describing archive (`llmGuide`, `dataDictionary`, settings, frames, summary). |
| `server.sh` | Start / stop / restart / status / logs / build / run helper. |
| `simulation_test.go` | Go tests (`go test ./...`). |
| `SERVER.md` | How to start and stop the server, API reference, import/export details, troubleshooting. |

### Web UI capabilities

- **Viewport-fit player**: the stage sizes itself to the screen so the canvas and its timeline controls stay visible together without scrolling. A full-screen button switches to a YouTube-style theater view.
- **Critical controls on the video**: play/pause, step back or forward by 1 s, 0.5 s, or 0.25 s, a scrub slider, speed, and jumps to the start, nudge moment, or end sit on the player. Arrow keys step by the chosen amount, Space plays/pauses, Home/End jump, and F toggles full screen.
- **Settings sidebar over the canvas**: the gear icon opens an overlay panel for room size presets, custom width/height and people count, chosen person, turn timing and size, seed, observation length, nearness distance, and batch size. Running from the sidebar applies the settings and closes it to show the result.
- **Canvas and room size**: five presets from Small to Humongous, plus custom width/height and people count. The stage keeps the room's aspect ratio and adapts to phone, tablet, and desktop widths.
- **Automatic cluster detection**: clusters (alone, couple, group) are re-detected from proximity at every frame. The stage draws cluster hulls and labels; the Simulation tab lists who stands together at the current frame; the Analysis tab gives final rosters.
- **Plain-language analysis**: a headline, a short narrative, names of who ended up together or alone, six story beats, and a caveat. Technical figures are folded away for readers who want them.
- **Playback and comparison**: overlay or side-by-side viewing, crisp canvas scaling, always-visible player controls, and cluster labels that stay readable as the stage resizes or enters full screen.
- **Import and export anytime**: export the current results from the top bar at any point, import schema v2/v3 archives, or download a compact summary-only archive for an LLM.
- **API**: `POST /api/simulate`, `GET /api/simulate`, `GET /api/meta`, `GET /api/health`, `GET /openapi.json`.


## What is this experiment about?

The project explores how much one individual matters to a much larger collective system.

Take a large group, such as a country or an industry. It is easy to assume that one person's actions are insignificant because their contribution gets rounded off when compared with the size of the whole system.

For example, one customer choosing not to watch a particular film, or one reader cancelling a subscription, is unlikely to visibly change that industry. At that scale, an individual decision is practically invisible.

The more interesting question is: **what happens to the collective system when one individual makes a different decision, even if that difference is extremely small?** Does the change simply disappear into the larger system, or can it propagate through interactions and eventually produce a noticeably different outcome?

The project focuses on the relationship between three things:

1. How large the initial deviation is.
2. How much the changed individual interacts with other individuals.
3. How much the overall system changes as a result.

A working hypothesis is that the size of the initial change alone does not determine the final impact. The amount and nature of interaction with other individuals should matter as well. A tiny change in the path of someone who barely interacts with anybody might remain local. The same tiny change in someone who interacts with several people could propagate much further.

This is a hypothesis to test, not an assumption: the point of the project is to experiment and see what actually happens.

## The basic experiment

The experiment creates a small enclosed world containing a number of individuals. Each individual is represented by a solid disc moving around inside a rectangular area.

The same world is run twice:

- **Baseline run:** Everyone follows the original course of events.
- **Changed run:** Everything starts exactly the same, but at one selected moment one individual changes their direction by a tiny amount.

Only one thing is deliberately changed. The selected individual's speed is preserved; only the direction of their motion is rotated. Both worlds have identical starting positions, velocities, population and other settings.

After that intervention, both worlds continue under the same rules and their outcomes are compared.

Even a very small change can eventually lead to a noticeably different arrangement. A person might end up somewhere else, meet a different person, or fail to meet somebody they would otherwise have encountered. That second person can then follow a different path, interact with somebody else, and so on.

In other words, the original change can travel through a chain of interactions.

## Personifying the simulation

The simulation is more useful when viewed as a small society rather than only as moving particles: **each disc represents a person, and the whole collection represents a community**.

This is an abstraction, but it makes the results easier to understand.

| Simulation element | Interpretation |
|---|---|
| A disc | An individual person |
| The direction a disc is moving | The direction that person's life is currently taking |
| A small change in velocity direction | A small change in one person's decision or action |
| A direct encounter between two discs | A direct interaction between two people |
| A change caused by an interaction | The effect that the interaction has on the subsequent course of both people |
| Two people within the proximity threshold | Two people who are close to each other or in each other's company |
| A pair | Two people who have ended up together, with nobody else connected to them |
| A group | Three or more people who are connected through proximity |
| An individual alone | Someone who is not currently connected to anybody else |
| The final arrangement | One possible state of the society at the end of the observation period |

For example, Person 04 and Person 17 might end up together in the baseline run, forming a pair. After changing the direction of Person 09, the final arrangement could be different: Person 04 is alone, Person 17 is now with Person 22, and Person 09 has joined a larger group.

The simulation itself does not model romance, friendship, family, social status or personal preferences. It only tracks positions, velocities, direct encounters and proximity. The personification is a storytelling layer placed on top of those results.

This framing is useful because a tiny change in one person's decision could change who meets whom, who ends up together, who remains alone, and which groups form. The point is not that a disc literally represents a relationship, but that personification makes the consequences of a small individual deviation easier to reason about.

## What the current simulation actually does

The world is a two-dimensional rectangle. Each person is represented by a circular body. The current model uses the following rules:

- All individuals have the same mass and radius.
- Individuals start at different positions and with different velocity directions and speeds.
- They move at constant speed until they encounter another person or a wall.
- Hitting a wall causes the individual to bounce back into the world.
- When two individuals meet, they exchange momentum through an ideal elastic collision. Both can therefore have their subsequent movement changed.
- At the intervention time, the direction of exactly one selected individual is rotated. Their speed is not changed.
- The baseline world does not receive this intervention.
- Both worlds then continue under the same rules.

The current world is 720 by 440 simulation pixels. Each person has a radius of 12 pixels. Initial speeds are generated between 52 and 112 pixels per simulated second. The simulation advances in small time steps and stores a comparison frame every 0.05 simulated seconds.

The default experiment uses 24 people, runs for 60 simulated seconds, and changes one person's direction by 0.0001 degrees at 12 seconds. These are only starting values and should be varied rather than treated as the one correct configuration.

The experiment can also be run multiple times with different deterministic starting arrangements. Each paired run still compares a baseline and a changed world that share the same starting conditions. The starting seed makes a run reproducible.

## What counts as a relationship?

The simulation also has a proximity rule. If the centres of two people are within the configured proximity threshold, they are considered connected at that moment.

The default threshold is 56 pixels. This is not the same thing as a direct encounter. Two people can be close without physically interacting.

The simulation looks at these proximity connections and identifies connected components:

- A component containing one person is someone alone.
- A component containing exactly two people is a pair.
- A component containing three or more people is a larger group.

This is a deliberately simple way to describe the final social arrangement. It also means that a group is connected through proximity, not necessarily that every member is close to every other member. For example, Person 01 can be close to Person 02, and Person 02 can be close to Person 03, even if Person 01 is not itself within the proximity threshold of Person 03.

The analysis compares the relationships in both worlds. It can identify connections that appeared, connections that disappeared, and people whose group membership changed.

These are snapshots of proximity at a particular time, not proof of a durable friendship or relationship. The current simulation does not model relationship history.

## Research questions

Several related questions guide the project.

### 1. How far does a small deviation propagate?

If one person's direction changes by 1 degree, 0.1 degrees, 0.01 degrees, 0.001 degrees, or something even smaller, how many other people eventually end up in different positions?

Does the effect remain limited to the selected person and their immediate contacts, or does it spread through several layers of interactions?

The aim is to measure not only the final average displacement, but also which people were affected and when they first became measurably different from their baseline counterparts.

### 2. Does interaction determine the size of the impact?

One hypothesis is that the number of interactions matters.

For example, suppose the changed individual meets five different people after the intervention. Does that generally produce a larger deviation than a run where they only meet one person, or none at all?

Does the timing of those interactions matter? Does an early interaction have more time to propagate than an interaction near the end of the simulation?

And does it matter who the changed person interacts with? An interaction with someone who subsequently interacts with many others might have a different effect from an interaction with someone who barely interacts with anybody.

### 3. Can a small change alter the final social arrangement?

Can a tiny change turn a pair into two isolated individuals? Can it cause two people who would otherwise remain apart to become a pair? Can it change the composition of a group? Can someone who would have ended up alone become part of a group instead?

The analysis describes these changes as stories about the people in the simulation, not only as a table of numbers.

### 4. Can individual outcomes change while the collective picture stays similar?

A particularly interesting possibility is that both worlds might look very different at the individual level while remaining similar at the collective level.

For example, almost everybody might end up in a different position, and several pairs might change, but the overall number of people, total kinetic energy, and broad population distribution could remain similar.

This would suggest that the exact outcome for an individual can be sensitive to small changes even when some aggregate properties of the collective system remain stable.

The reverse is also worth investigating: perhaps most individuals barely change, but one or two structural changes have a disproportionately large effect on the collective arrangement.

### 5. Is there a relationship between the initial deviation and the final outcome?

The project compares experiments with different deviation sizes, and different starting arrangements, because the same tiny change might have a very different result depending on where everybody happens to be and who they interact with.

A deviation of 0.0001 degrees might produce a large change in one starting arrangement and almost no observable change in another. That difference is itself part of what the experiment aims to understand.

## What the analysis should do with the experiments

The analysis layer acts as an observer and storyteller for the artificial society.

When given experiment archives or simulation results, it should analyse the actual data and then personify the individuals to explain what happened. The point is to make the results understandable as stories while keeping those stories grounded in the simulation.

For each paired run, the analysis should provide:

1. The initial intervention: who changed their direction, by how much, and at what point in the simulation.
2. What happened to that person after the change: who they met, who their first contact was, and how many distinct people they interacted with.
3. The propagation: which other people first developed a measurable difference, and in what order. Did the changed person's interactions appear to be followed by further changes in the population?
4. The final arrangement in both worlds: who was alone, who formed pairs, and which larger groups appeared.
5. The story of the differences: for example, how a pair in the baseline world became separated in the changed world, or how two people ended up together in one world but not the other.
6. What stayed the same: whether the collective structure remained broadly similar despite individual changes, and whether some aggregate properties remained stable.
7. A final interpretation of how significant the original individual's change was in that particular run.

When there are multiple runs, the analysis should compare them and identify whether the same pattern keeps appearing or whether results are highly dependent on the initial arrangement.

For example, a tiny deviation might produce a large chain reaction in one run because the changed person met several others early, but have little effect in another run because the changed person did not meet anyone for a long time. That is only an example of the kind of explanation a report can give; the actual sequence of events must be determined from the data.

The analysis should use stable identities such as Person 01, Person 02, etc. across the baseline and changed versions of the same run. It can give the people a light narrative identity when telling the story, but it should not invent personality traits, intentions, preferences or backstories and then present them as if the simulation had measured those things.

Most importantly, the analysis must distinguish between:

- What the data directly shows.
- What can reasonably be inferred from the sequence of events.
- What is only a storytelling interpretation.

If the data does not support a claim, it should say so. If a relationship changed but there is no interaction history supporting a particular explanation, it must not invent one.

## Important limitations

This is not a realistic society simulator, and results should not be presented as scientific proof of how human societies behave.

Real people do not move around randomly at constant speeds. They have goals, preferences, memories, relationships, resources, institutions, unequal influence, and the ability to deliberately seek or avoid other people. A physical encounter is not equivalent to a conversation, friendship, argument, business transaction or any other human interaction.

The simulation is useful because it gives a controlled environment where one thing can be changed and the rest of the system observed. It can demonstrate how small differences in an interconnected system may propagate, remain local, or produce different outcomes depending on the surrounding conditions.

It cannot, by itself, tell us how often this happens in real life or how much one person's choices matter to an actual country, industry or society.

There is another important distinction: a large difference in exact positions does not automatically mean a large difference in the collective system. Analysis should not treat every changed trajectory as a major social consequence. It should separately consider individual displacement, direct interactions, proximity relationships, group composition and aggregate properties.

## The bigger idea

Ultimately, this is an experiment about the significance of an individual within a collective.

At a large enough scale, an individual action can look insignificant because its direct contribution is tiny compared to the whole. But the individual is not necessarily isolated from the rest of the system. They interact with other people, and those people interact with others.

So perhaps the real question is not simply whether one person matters to a group of millions or billions. Perhaps it is also about **where that person sits in the network of interactions, who they affect, when they affect them, and how those effects propagate**.

A person might be statistically insignificant to the overall system but still be extremely significant to a small number of other people. And those people might, in turn, affect others.

This distinction is what the simulations are intended to explore, with results explained as stories rather than only as raw statistics.
