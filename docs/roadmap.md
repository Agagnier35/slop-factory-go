# Go exercises for the factory demo

Practice Go by tracing the existing simulation, making small changes and testing the results. Keep the production and editing rules described in the [game guide](game-guide.md).

## Current checkpoint

- **Next exercise** is [M1-C](#m1-c-separate-terrain-from-buildings). No exercises are complete.
- **Latest work** consists of inline questions about the simulation and editor, collected in the [code review](code-review.md). The [demo checks](status.md#verification) cover the starter code. No learner implementation has been verified.
- **First step** is to describe what stays at a position when a furnace containing ore moves to another tile. Which values belong to the tile, and which travel with the furnace?
- **Desktop check** of the group editor remains pending. Headless work can continue.

Use the original exercise IDs in this order.

| Exercise | Go practice |
| --- | --- |
| [M1-C](#m1-c-separate-terrain-from-buildings) | Struct composition and data ownership |
| [M0-C](#m0-c-clarify-coordinate-and-lookup-contracts) | Zero values, bounds and multiple return values |
| [M0-A](#m0-a-count-buildings) | Methods, loops and table-driven tests |
| [M0-B](#m0-b-verify-editing-and-snapshots) | Value copies and history stacks |
| [M0-D](#m0-d-extract-machine-processing) | Pointer receivers and local state changes |
| [M0-E](#m0-e-extract-transport-rules) | Coordinating transfers in a deterministic order |

## Working with a coach

Start a session with this request.

> Coach mode. Read AGENTS.md and the checkpoint in docs/roadmap.md. Inspect my attempt, explain one Go concept and give me one small step. Leave the code and tests to me.

Ask for a hint, a pointer to the relevant code or a small analogous example as needed. In review mode, ask for findings against the exercise criteria before making changes. Delegating one step in build mode leaves the remaining work with the learner.

After a reviewed attempt, record the ID, files changed, verification results, remaining questions and next step in the checkpoint. Record desktop observations separately from automated checks.

## Checks used throughout

Run from the repository root. These `env` forms also work in Fish:

```sh
env GOCACHE=/tmp/slop-factory-go-build GOFLAGS=-buildvcs=false ./scripts/go test ./internal/sim -run TestCountBuildings
env GOCACHE=/tmp/slop-factory-go-build GOFLAGS=-buildvcs=false make check
env GOCACHE=/tmp/slop-factory-go-build GOFLAGS=-buildvcs=false make run
```

The first command becomes useful once you write that test; use the appropriate package/test name for later exercises. After each exercise, format changed Go files with `make fmt` and run `make check`. Desktop checks use `make run`; `make smoke` only checks that a window runs briefly. Neither can establish visual correctness without a person observing the game.

Keep tests for `internal/sim` and `internal/controls` independent of a graphical display.

## Exercises

### M1-C: Separate terrain from buildings

**Learn:** struct composition, data ownership and adapting callers while preserving behavior.

**Read/change:** world/cell representation and setup in `internal/sim`, placement/group/edit tests, terrain drawing in `internal/game/game.go`, affected controller/tests and the learning guide's storage explanation.

Introduce a small cell value that distinguishes terrain from the building occupying it. Store terrain data in each world rather than deriving it globally from coordinate ranges. Keep the flat fixed-size grid, ordinary structs and current simulation rules.

Take this in small passes: define ownership and a valid zero cell; move the starter's ore patch into explicit setup and migrate terrain queries/rendering; then adapt placement, simulation and group editing to the cell representation. Use plain ground with no building as the zero cell. The playable demo still gets its existing ore patch and production line; tests that need deposits must use an explicit terrain setup rather than rely on global coordinates. Preserve the current deposit-bound miner rule. Keep existing coordinate lookup behavior during this exercise; M0-C handles its API refinement afterward.

**Acceptance:** two worlds can contain different terrain at the same coordinate; the demo retains its original 4×4 patch. Ore queries, rendering and miner validation read the same per-world terrain data. Placing/removing/moving a building preserves ground at both source and destination. Copying or rotating a group copies/rotates buildings, not terrain; invalid miner destinations still fail atomically. Group source validation detects changed buildings and held items. Whole-world snapshots remain independent; undo/redo restores building contents without relocating terrain. Existing production timing, transport conservation and controller behavior remain correct after adapting fixtures. Do not implement CountBuildings while migrating its future input representation.

**First step** — sketch the data for two tiles before and after a move. Use only plain ground and ore. Keep held inventory with its building.

**Coach prompt:** “Coach mode: start M1-C from docs/roadmap.md. Help me distinguish terrain, placed buildings and machine inventory. Give me one small step, and leave the implementation and tests to me.”

### M0-C: Clarify coordinate and lookup contracts

**Learn:** function contracts, multiple return values, zero values, value copies and names that communicate intent.

**Read/change:** `internal/sim/world.go`, `world_test.go`; callers in `group.go`, controller/rendering code and tests. Read the [review findings](code-review.md#review-of-each-note) first.

Work in two small passes. First choose clear names/comments for the direction-offset and tile-bounds functions and update their callers. Then replace the ambiguous `At` lookup contract with a building value plus a boolean indicating whether the coordinates are in bounds. Keep returned buildings as independent values; a pointer is not necessary simply to express absence. Name the boolean so a valid empty tile is not confused with an invalid coordinate.

Explain how `Building{}` clears a slot and why the current `Building` return type cannot be `nil`. Document placement as a validated operation that can fail. Update callers to handle lookup validity deliberately; simply ignoring the new boolean everywhere does not resolve the ambiguity.

**Acceptance:** test all four direction offsets and map edges, including negative coordinates and coordinates equal to width/height. A valid empty tile is distinguishable from an out-of-bounds query. A filled tile returns the expected value, and modifying the returned value does not mutate the world. Existing placement failures remain atomic, removal retains its current zero-value semantics, and rendering/preview callers handle invalid coordinates without panic. Existing simulation and editing tests pass after adapting call sites.

**First step:** choose the name and describe two direction-offset examples. Do not start a coordinate-type framework or change grid storage.

**Coach prompt:** “Coach mode: help me with M0-C. Start with the difference between coordinates and offsets, then let me choose the name and write the tests.”

### M0-A: Count buildings

**Learn:** methods, receiver values/pointers, `range`, local variables and table-driven tests.

**Read/change:** `internal/sim/world.go`, `internal/sim/world_test.go`, then the HUD in `internal/game/game.go`.

Before coding, read the learning guide's [naming conventions](learning.md#naming-in-this-project), [grid representation](learning.md#how-the-world-grid-is-stored) and [simulation time](learning.md#simulation-time-and-rendering). The foundation now uses descriptive names and explicit engine timing; none of the learner exercises has been completed by that cleanup.

Implement `func (world *World) CountBuildings(kind Kind) int`, write its tests, and show the selected building's count in the HUD. Decide and document whether asking for `Empty` counts empty cells or returns zero.

**Acceptance:** an empty world has zero belts; `Demo()` has eight; placing a belt increases the count; removing it decreases the count. Other building kinds are counted independently. Counting does not change the world. The HUD changes when selection or placement changes and does not advance simulation.

**First step:** name the input and expected result for two test cases before writing the loop.

### M0-B: Verify editing and snapshots

**Learn:** struct/array value copies, slices used as history stacks and testing state transitions.

**Read/change:** `internal/sim/editor.go`, `editor_test.go`, `group.go`, `group_test.go`; consult `internal/controls/controls_test.go` and [the game guide](game-guide.md#edit-groups).

Write a focused regression test connecting your new count method to placement → undo → redo. Explain why copying a world with its current fixed array gives an independent snapshot. Desktop-test painting, group copy/move/rotation, invalid placement, cancellation, and resume clearing history; record actual findings in `docs/status.md`. Fix an observed issue as a separate small task if needed.

Your review also questioned restoring items through history. Trace the supported controller/game path: an edit pauses before the next simulation step, and resume clears history. Add a focused case that removes a furnace containing ore and partial progress, undoes it, and redoes it. Reuse existing history/gesture tests rather than duplicating their full coverage. Explain that the simulation itself has no editor-pause guard; this boundary is enforced by the application.

**Acceptance:** your tests check counts and complete building/item/progress restoration; redo removes those contents again; failed edits preserve redo. A controller resume makes prior undo and redo unavailable before production advances. Do not enable undo across running production or discard extra items as part of this exercise. The documented controls have been observed on a desktop, or that check remains explicitly pending while headless work continues.

### M0-D: Extract machine processing

**Learn:** methods on concrete structs, pointer receivers and separating local state changes from orchestration.

**Read/change:** `internal/sim/world.go`, focused building-processing code/tests if helpful, and existing timing tests.

Move miner/furnace processing into a small method on `Building` that advances only that building's processing by one simulation tick. Keep `World.Step` responsible for advancing time and coordinating the processing pass before the transport pass. Go methods on a struct are sufficient; no interface or class hierarchy is required here.

**Acceptance:** miner and furnace timing, held output, and blocked behavior match the existing game. The method does not advance world time, access neighbor cells, transfer items or modify depot delivery totals. Test the tick just before completion, completion itself and a held output. A newly received ore item starts processing on the next tick, as before. Existing determinism and conservation tests still pass.

**First step:** list which fields the current miner/furnace branches read and write, then distinguish them from the fields needed by transport.

**Coach prompt:** “Coach mode: guide M0-D. Help me identify a building's local responsibilities before I move any code.”

### M0-E: Extract transport rules

**Learn:** pure queries, shared coordination, snapshots and deterministic contention.

**Read/change:** `internal/sim/world.go`, building input/output policy methods and tests, existing transport tests.

Extract the questions a building can answer locally: whether its held item is ready to leave and whether it accepts an incoming item. Keep transfer scheduling in the world, where the original snapshot, current destination occupancy and row-major ordering are available together. Split the transfer pass into a named function if that clarifies `Step`; do not let each building independently mutate neighboring cells.

**Acceptance:** miners/belts can release held items; furnaces release finished plates but retain unprocessed ore; depots do not output. Acceptance tests cover supported kinds/items and full destinations. One item moves at most one tile per tick, a destination occupied at the start of transfers cannot be refilled that same tick, merges conserve items and preserve existing priority, and depot accounting remains exactly once. Preserve processing-before-transport ordering and paused-edit behavior. No per-machine goroutines or new fairness policy.

**First step:** write a small input/output rules table for the existing buildings before choosing method signatures.

**Coach prompt:** “Coach mode: help me with M0-E. Ask me why local push calls could move one item twice, then help me choose the policy boundaries without writing them.”
