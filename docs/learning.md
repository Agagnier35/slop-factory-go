# Learn Go through this factory

The working base is yours to change. Ask for **coach mode** when you want hints rather than a completed patch; ask for **build mode** when you want an implementation with an explanation; ask for **review mode** for feedback on your own attempt.

For practice with the demo, use the [roadmap and exercise checkpoint](roadmap.md). It lists what to build next, relevant files, Go concepts, acceptance criteria and coaching prompts. Your next task is **M1-C: Separate terrain from buildings**, promoted to required foundation work after your [inline code review](code-review.md). Coordinate/lookup clarity and the original CountBuildings exercise follow. All exercise solutions and tests remain yours unless you ask for implementation help.

## Read the loop
1. `cmd/slop-factory/main.go`: imports, `main`, pointers returned from constructors, error handling.
2. `internal/sim/world.go`: named integer types and `iota`, structs, methods with pointer receivers, fixed arrays, loops and guards.
3. `internal/sim/editor.go`: value copies, slices, functions passed as arguments, undo history.
4. `internal/sim/group.go`: rectangular snapshots, coordinate transforms and validating an entire edit on a value copy before committing it.
5. `internal/controls/controls.go`: a struct representing input for one engine update, explicit gesture state, and testing interaction without a display.
6. `internal/game/game.go`: satisfying Ebitengine's Game interface with `Update`, `Draw`, `Layout`; adapting mouse input to world coordinates.

Go copies the `World` value including its fixed array. This makes prototype undo straightforward. Replacing that array with a slice later would require explicit deep copies: copying a slice only copies its descriptor.

Group editing uses the same idea: `next := *world` creates an independent candidate world. A move clears its source in that candidate, validates each destination, then returns the whole candidate only when every check passes. Returning an error discards the candidate, so a collision cannot leave half a group moved. A clockwise rotation maps local `(x, y)` to `(height-1-y, x)` and swaps width/height. The tests use nonsquare groups so swapping the wrong dimension cannot hide behind a square example.

## Naming in this project

The code should explain its roles without requiring a glossary of initials. Use `building`, `destinationBuilding`, `controller`, `group` and `cellIndex` rather than `b`, `dst`, `c`, `g` and `i`. Coordinates `x`/`y`, the conventional error name `err`, and `t` for Go's test helper remain useful short names. Receiver names such as `world` and `editor` make method bodies easier to follow.

Units also belong in names: `ProcessingTicks` records machine progress, `ElapsedTicks` records elapsed simulation steps, and `TicksPerSecond` specifies their rate. The game adapter's `updateCount` counts engine updates; it does not count pictures drawn. `DeliveredPlates` counts the plates received by depots.

## How the world grid is stored

The world is a two-dimensional grid represented by **one flat array** of 24 × 16 = 384 buildings. It is not an array of arrays. Each slot describes a building or an empty cell. The coordinate `(x, y)` maps to index `y*Width+x`: the first row occupies indices 0–23, the second 24–47, and so on.

That describes the code today. The next exercise, M1-C, will make each slot a cell containing separate terrain and building state. The grid can remain flat: what a cell owns and how cells are stored are different decisions. Ground stays at its position when the building moves; held machine inventory moves with the building.

A cell lookup takes the same number of operations regardless of map size. Contiguous storage and predictable row order suit a dense, bounded factory grid. A map keyed by coordinates is not automatically faster; it is more attractive when most of a very large area is empty, and deterministic iteration would need explicit handling.

There are real limits to the current implementation:

- Dimensions are compile-time constants, so different site sizes cannot be selected at runtime.
- A simulation step scans the cells and copies them for transport; its work grows with the number of cells.
- Editing copies whole worlds for rollback, history and group previews. Up to 64 undo states are retained. Preview generation also runs while drawing, so increasing the grid makes interaction more expensive as well as simulation.
- Groups reserve storage for the maximum current map size even when selecting only a few cells.

For this demo's 384 cells, keep the simple representation. If variable site sizes are introduced, a flat `[]Building` with width/height fields is a natural next step, alongside explicit clone/equality operations. Merely replacing the array with a slice would make `next := *world` share cell storage and break rollback; `World` would also stop supporting `==`. For substantially larger sites, consider recording changed cells for undo and avoiding full-world copies on every preview. Sparse chunks or active-building lists should follow a measured need. These are migration options, not features to build before M0-A.

## Simulation time and rendering

Three rates have different jobs:

| Term | Current meaning |
| --- | --- |
| Rendered frames / FPS | How often `Draw` presents the factory; depends on rendering/display settings |
| Engine updates | `Update` handles controls at an explicitly configured 60 updates/second |
| Simulation ticks | `World.Step` advances the factory 20 times per simulation second; one tick represents 50 ms |

The adapter calls `World.Step` every three engine updates while running. Ebitengine schedules its update loop separately from rendering; an update is not tied one-to-one to a drawn frame. See the [Ebitengine game-loop documentation](https://ebitengine.org/en/documents/cheatsheet.html#ebiten.RunGame). We explicitly call `ebiten.SetTPS(game.UpdatesPerSecond)` at startup rather than relying on the default. The update-rate constant must remain a positive multiple of the simulation rate; construction checks this relationship.

A furnace needs 40 processing ticks: 40 × 50 ms = two seconds of simulation time, whether the display draws at 30, 60 or 144 FPS, provided the machine sustains the update workload. Pausing stops simulation progress. An overloaded or suspended application is not guaranteed to keep pace with wall-clock time; there is no offline production or unlimited catch-up promise.

Fixed ticks let tests advance exactly the needed steps without sleeping and make item movement and competing transfers repeatable. Using variable elapsed time inside each machine would introduce different boundary cases without fixing a current FPS dependency. Real-time clocks belong at the scheduling boundary if we later need a different scheduler; animation can interpolate between simulation states independently.

## First exercise — yours to implement

Roadmap ID: [M0-A](roadmap.md#m0-a-count-buildings). Record progress in the roadmap's checkpoint so the next coaching session can resume here.

This original feature exercise is still unsolved. Complete [M1-C](roadmap.md#m1-c-separate-terrain-from-buildings) and then [M0-C](roadmap.md#m0-c-clarify-coordinate-and-lookup-contracts) before it, so the count method uses the clarified cell/lookup model. Do not solve it as a side effect of the terrain refactor.

Add `func (world *World) CountBuildings(kind Kind) int` in `internal/sim/world.go`.

Acceptance criteria: a new world reports zero belts; Demo reports eight belts; placing one belt increases the count; removing it decreases the count. Decide whether counting Empty is meaningful and document your choice. Add a table-driven test in `world_test.go`, then run `make test`. Finally show the selected building's count in the HUD.

Hints, if needed: range over `world.Cells`, inspect each `Building.Kind`, increment a local integer. Return the integer. Start with the test before changing the HUD. No solution is provided in the starter.

## Next steps

The foundation order is [M1-C: Separate terrain from buildings](roadmap.md#m1-c-separate-terrain-from-buildings) → M0-C → M0-A → [M0-B: Verify editing and snapshots](roadmap.md#m0-b-verify-editing-and-snapshots) → [M0-D: Extract machine processing](roadmap.md#m0-d-extract-machine-processing) → [M0-E: Extract transport rules](roadmap.md#m0-e-extract-transport-rules). The roadmap is the ordered task list; this document remains the introduction to reading and learning from the code.

To resume with help, say:

> Coach mode. Read docs/roadmap.md and its checkpoint, inspect my current attempt, and help me take the next small step. Don't implement the exercise or write its tests for me.

For feedback on an attempt, say:

> Review mode. Review exercise M0-A against docs/roadmap.md. Explain any issues and leave the fixes to me. Help record the result and next task in the checkpoint.

Useful references: [A Tour of Go](https://go.dev/tour/), [Go tutorials](https://go.dev/doc/tutorial/), [Ebitengine examples](https://ebitengine.org/en/examples/).
