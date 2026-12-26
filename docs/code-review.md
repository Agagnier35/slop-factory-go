# Foundation review and exercise follow-up

Reviewed 2026-12-22 from the owner's inline notes in [world.go](../internal/sim/world.go) and [editor.go](../internal/sim/editor.go). The table covers the technical questions behind those notes. This records explanations and proposed learner work, not implemented fixes. The [roadmap checkpoint](roadmap.md#current-checkpoint) tracks progress.

Needing a comment is useful evidence, but the cause varies. A name should explain a function's role; its contract should explain edge cases; a learning note can explain an unfamiliar Go concept. More verbose names alone cannot explain value semantics or undo rules.

## Review of each note

| Location / your note | Finding | Follow-up |
| --- | --- | --- |
| `Direction.Delta`: new coordinates from a direction | It returns an offset, such as one tile east, not an absolute position. The caller adds it to the current coordinates. `Offset` or `TileOffset` would express that more clearly. | [M0-C](roadmap.md#m0-c-clarify-coordinate-and-lookup-contracts): name the contract and test all directions. |
| `Inside`: cursor position validation | It checks grid bounds for any tile coordinate, including item destinations. The simulation has no cursor knowledge. A name such as `IsInsideMap` would clarify the domain. | M0-C: separate tile bounds from screen/input coordinates in naming and tests. |
| `HasOre`: hardcoded patch and a possible cell object | The hardcoding is real. Inclusive ranges 2–5 and 6–9 produce a **4×4** patch, not 3×3. A cell containing terrain and a building separates ownership without requiring a different grid storage structure. | [M1-C](roadmap.md#m1-c-separate-terrain-from-buildings): required next exercise, preserving current ore rules. |
| `At`: why an empty building instead of null? | Its return type is the value `Building`, which cannot be `nil`. `Building{}` is the zero value: `Empty`, `None`, zero progress, and the zero direction value. Both an empty tile and an invalid lookup currently return that value, hiding a useful distinction. | M0-C: use an explicit found/in-bounds result while retaining value returns; update callers deliberately. |
| `Place`: writing cell contents with an output direction | That describes the successful path. It first checks bounds, collision and the miner's ore requirement; failure returns false without changing the world. Direction is normalized to the four current directions. | M0-C: document success/failure semantics and check rejected placement does not mutate the world. |
| `RemoveRect`: deleting by setting a new building? | Assigning `Building{}` replaces the slot with its zero value. It clears kind, held item and progress; it does not spawn an entity. Direct removal discards held contents. The editor can restore them by undoing within the same paused session. | [M0-B](roadmap.md#m0-b-verify-editing-and-snapshots): verify removal/restoration of a partly processed machine. |
| Miner/furnace logic in `Step`: let each machine process itself | Local processing is a useful responsibility to extract. A method on the concrete `Building` struct can express it without introducing a class hierarchy. The world should still coordinate when all machines process and when transfers begin. | [M0-D](roadmap.md#m0-d-extract-machine-processing): behavior-preserving refactoring. |
| Transport loop: each implementation pushes/accepts items | Per-building output/acceptance rules can move into focused methods. Transfer scheduling still needs a shared snapshot and deterministic arbitration: immediately pushing into the next machine and processing it later in the same loop can move an item multiple tiles or process an arrival too soon. | [M0-E](roadmap.md#m0-e-extract-transport-rules): extract policy while retaining world-level coordination. |
| `Demo`: hardcoded starting factory | Correct. A small explicit setup is useful as a starter level and reproducible test fixture. Hardcoding this one scenario is not, by itself, a reason to add a level loader or generator. | Keep it for now; inspect it in M0-A. |
| Undo history: how does a snapshot handle moving items? | Whole-world storage is a scaling concern, but it does not currently rewind running gameplay through the normal controller. Successful edits pause before the next simulation step; entering selection also pauses; resume clears undo/redo. A snapshot restores buildings and their held items together, so an incompatible building/item combination is not introduced by restoring a valid snapshot. | Extend M0-B to demonstrate the boundary. |

## Responsibilities to aim for

- **World:** owns positions and simulation time; coordinates processing, transport ordering and contention; accounts for depot deliveries.
- **Building:** owns its current processing state and held inventory; can answer local input/output questions.
- **Cell, planned in M1-C:** owns terrain at a position and the building placed on it. Moving a building should not move the ground beneath it.
- **Editor/controller:** applies reversible edits within the paused-session contract and prevents history from crossing resumed simulation.

The pause guarantee is an application rule, not a lock inside `World.Step`. A direct call to `Step` can still advance a world while an editor holds history. The exercise should test the supported game/controller path and explain that boundary, rather than claim every possible caller is prevented from violating it.

## Recommended order

Start with [M1-C](roadmap.md#m1-c-separate-terrain-from-buildings), then continue through M0-C → M0-A → M0-B → M0-D → M0-E. Preserve the demo's behavior throughout. The exercise IDs stay stable so earlier coaching prompts still work.
