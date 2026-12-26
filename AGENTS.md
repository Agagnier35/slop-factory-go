# Slop Factory Go

This public repository contains a small, playable factory demo and Go learning exercises. Keep documentation focused on the code, current controls and learner progress. Keep private concepts, planning notes and references to other projects out of files, examples and commit messages.

## Collaboration and learning contract
- Carry authorized implementation through appropriate verification. Ask only for real product choices, unavailable observations or enforced approval boundaries.
- Default to small working slices. Explain the relevant Go concept and why the code is structured this way. Avoid overwhelming the learner with abstractions.
- Honor explicit mode: **build** implements and explains; **coach** gives hints and a small exercise without solving it; **review** comments on the owner's code before proposing changes. Default to build for action requests and coach for requests to learn/practice.
- Never finish a learner-owned exercise unless asked. All exercises in `docs/roadmap.md` belong to the learner unless they explicitly delegate a particular exercise or subtask. The starter's CountBuildings exercise remains unsolved, while the running base is complete.
- For coaching, review of an exercise, or “what should I work on next?”, read `docs/roadmap.md` and its current checkpoint, then inspect the relevant code and tests. Use its stable exercise IDs and acceptance criteria. Coach one small step at a time without writing the solution or tests for the learner. Update the checkpoint with actual attempts, verification and the next step; do not mark work complete from a plan alone.
- Use [the code review](docs/code-review.md) to interpret the learner's inline questions. Preserve technical notes. Start with M1-C before M0-C and keep the current miner and undo rules.
- Prefer structs, values, slices, explicit loops and ordinary functions. Add interfaces at real boundaries. No ECS, reflection framework, global service registry or per-machine goroutines without a demonstrated need.
- Prefer descriptive names in production code and tests: `building`, `destinationBuilding`, `controller`, `group`, `cellIndex` and `ProcessingTicks`. Coordinates `x`/`y`, conventional `err` and test receiver `t` are fine; avoid unexplained initials and contractions. Make time units explicit and distinguish engine updates, simulation ticks and rendered frames. Use ordinary multi-line functions and readable expressions rather than compressing code to save lines.
- Do not spawn agents automatically for every edit. When asked to delegate, use the project roles below, assign non-overlapping file ownership and integrate their results. Preparing agents does not authorize background ongoing work.
- Do not push, deploy, buy assets, use credentials, or publish anything without authorization. Respect the active sandbox; this project path may need a workspace-specific approval.

## Stack and commands
Go 1.27.5 locally, Ebitengine v2 (exact version pinned in go.mod/go.sum), Go standard library tests. No external physics, UI framework, ECS or asset dependency yet.

- `./scripts/setup-go`: install a checksum-verified Go toolchain under the user's home (Linux amd64); no system package or shell-profile changes.
- `make run`: run the game. Requires a graphical desktop/X11 or XWayland and working graphics drivers.
- `make test`: headless simulation and input-controller tests with race detector (requires a C compiler).
- `make check`: simulation/input tests, vet, and compile all packages. Graphics-package execution is not required. In the managed workspace use `GOCACHE=/tmp/slop-factory-go-build GOFLAGS=-buildvcs=false make check` because the default cache and `.git` are read-only.
- `make smoke`: real window smoke test, exits after 120 updates. Requires desktop access.
- `make fmt`, `make build`, `make tools`: format, build binary, install pinned gopls locally.
- `./scripts/go …` uses the local Go installation, falling back to PATH on other setups.

## Architecture and invariants
- `cmd/slop-factory`: process startup and flags.
- `internal/sim`: pure Go world, deterministic fixed ticks, placement rules, bulk editing and undo. Never import Ebitengine here. Use integer simulation time and stable iteration order. The current bounded site uses one flat `[Width * Height]Building` array, not nested arrays. Whole-world snapshots simplify undo but cost proportional to all cells; revisit cloning, equality and edit history when introducing runtime-sized or much larger sites. See `docs/learning.md` for the trade-offs.
- `internal/controls`: display-independent input gestures, selection and placement-preview state. Tests drive engine-update inputs directly; no simulation ticks or rendering here.
- `internal/game`: input and rendering adapter. Startup explicitly configures 60 engine updates/second; the adapter advances simulation at `sim.TicksPerSecond` (20, or 50 ms per step). Render FPS does not set production speed. Rendering never changes world state; do not use wall-clock deltas inside deterministic machine rules.
- `assets`: see [graphics notes](assets/README.md). The demo draws its visuals in Go.
- Every transport operation must conserve items. Full destinations apply backpressure. One item moves at most one tile per tick. Row-major contention is deterministic but not fair yet.
- Editing and entering selection mode pause simulation. Undo is capped at 64 successful edit transactions and only covers the current paused session. Resume clears undo/redo and pending gestures. Successful new edits clear redo; failed/no-op edits preserve it. Bulk removal and group placement are single transactions; painting currently records each tile separately. Do not silently change these semantics.
- Q selects rectangular groups, C copies, X moves, R rotates previews, Y redoes. Copies reset item/progress state; moves preserve it and can overlap their own source. Preview and commit share validation. No partial placement: full bounds, collision and ore checks must pass. Empty group cells do not erase destination buildings; the whole rectangle must fit. Cancellation leaves the factory unchanged; undo/redo cancel pending previews. A move rejects a changed source snapshot.
- Prototype map is 24x16; miners produce free ore on marked deposits; furnaces need two seconds to make a plate; depots count plates. Removing a machine discards its contents unless undone before resuming.
- Add meaningful tests for conservation, processing timing, merges, edit atomicity, and bounds. Keep headless tests independent of display availability.

## Learning and documentation

[The exercise guide](docs/roadmap.md) covers the existing simulation, editor and HUD. Follow M1-C → M0-C → M0-A → M0-B → M0-D → M0-E. Retain the IDs so coaching sessions can resume from the checkpoint.

[Development roles](docs/agents.md) are available as TOML definitions in `docs/agent-definitions/`. Do not assume the client has installed them. Assign separate files when delegation is requested.

Keep the README focused on the demo and AI-assisted Go learning. Put setup, controls and commands in [the game guide](docs/game-guide.md), explanations in [the learning guide](docs/learning.md), and verification and limitations in [status](docs/status.md). Update this file when the working agreements, architecture or commands change. Edit only `AGENTS.md` because `agents.md` is a compatibility symlink.
