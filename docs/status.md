# Go prototype status

The [playable demo](game-guide.md) runs a miner, belts, a furnace and a depot on a 24 × 16 grid. Production advances at 20 ticks per second. The game draws the board in Go and starts from the same layout each time.

## Implemented

- Place, rotate, paint and remove buildings. Select a rectangle to copy, move or rotate a group.
- Preview the entire edit and report invalid placement. Copies start empty. Moves preserve contents and progress, allow overlap with the source and reject a changed source.
- Pause on edits and selection. Keep up to 64 undo transactions. Resuming clears history and pending gestures.
- Handle input separately from rendering so tests can drive the controller without a display.

## Verification

`make check` runs the simulation and controller tests with race detection, runs vet and compiles all packages. The tests cover processing time, transfer order, group placement, rollback, stale selections, undo limits, cancellation and mouse gestures.

The original starter passed a 120-update window smoke test. The current group editor still needs a full desktop check of painting, selection, copy, move, rotation, cancellation and undo/redo.

A direct connection failed during a playtest. A separate simulation check with an east-facing miner at (4, 8), furnace at (5, 8) and depot at (6, 8) delivered four plates in 200 ticks. The original failure remains unconfirmed. Record the positions, directions and pause state if it recurs.

## Known limits

The world resets on restart. When several sources compete for a tile, row-major order can repeatedly favor the same source. Removing a building discards its contents unless you undo before resuming.

See the [exercise checkpoint](roadmap.md#current-checkpoint) for learner progress and the [code review](code-review.md) for explanations of the existing implementation.
