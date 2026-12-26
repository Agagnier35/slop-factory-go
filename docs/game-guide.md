# Slop Factory game guide

[Back to the project](../README.md) · [Learn Go through the game](learning.md)

Slop Factory starts with a small production line: miners extract ore, belts carry it to a furnace, and a depot counts the finished plates. Build and rearrange the factory on a 24×16 grid. The current visuals are code-drawn placeholders, and the world resets when you restart.

## Install and run

From the repository root:

```sh
./scripts/setup-go
make run
```

The setup script installs the pinned Go toolchain locally on Linux amd64 and verifies its download checksum. It does not change system packages or shell profiles. On other platforms, install a compatible Go toolchain yourself; the version requirement is in [go.mod](../go.mod).

The game requires a graphical desktop and working graphics drivers. On Linux, use X11 or XWayland with OpenGL runtime libraries. See [Ebitengine installation](https://ebitengine.org/en/documents/install.html) for platform requirements. A C compiler is required for the race-detector tests.

## Your first factory

Watch the seeded line deliver a few plates, then pause with **Space** and experiment with it.

- **Miners** must sit on the brown ore deposit and produce free ore once per second when their output buffer is empty.
- **Belts** move items in their indicated direction. Full destinations block transfer; an item moves at most one tile per simulation tick.
- **Furnaces** turn one ore into one plate in two seconds.
- **Depots** accept plates and increase the delivered counter.

Construction is free. Select a building with **1–4**, rotate its output direction with **R**, and place it with the left mouse button. Successful edits pause the factory automatically. Press **Space** when you want production to continue.

## Controls

| Input | Action |
| --- | --- |
| 1 / 2 / 3 / 4 | Select miner / belt / furnace / depot and return to painting |
| Left mouse / drag | Place / paint the selected building |
| R | Rotate building placement or the group preview clockwise |
| Right mouse / drag | Remove buildings in painting mode |
| Shift + left drag | Preview and remove a rectangle on release, outside a group preview |
| Q | Enter/exit selection mode; drag a rectangle to select buildings |
| C / X | Preview a copy / move of the selected group; click to place |
| Escape | Cancel selection, rectangle or group preview |
| Z | Undo an edit in the paused session |
| Y | Redo an undone edit in the paused session |
| Space | Pause / resume; resuming commits edits and clears undo/redo |

## Edit groups

1. Press **Q** to enter selection mode and pause the factory.
2. Drag a rectangle around the buildings you want to edit.
3. Press **C** to copy them or **X** to move them.
4. Position the preview with the mouse. The cursor anchors its top-left corner. Press **R** to rotate the rectangle and every building's direction clockwise.
5. Check the placement preview and its status message, then click to place the entire group.

Copies contain empty machines and can be stamped repeatedly. Moves preserve held items and processing progress, including when the destination overlaps the original location. Empty spaces in the selection leave destination buildings intact.

The full rectangle must fit on the map. Buildings cannot overlap unrelated buildings, and miners still need ore beneath them. A failed placement changes nothing and explains what blocked it. **Escape** cancels a pending operation without changing the factory; **1–4** returns to painting.

## Remove, undo and redo

Hold **Shift** before starting a bulk-removal drag. The rectangle is removed when you release inside the map; releasing outside cancels it. Removing a building discards its held items unless you undo before resuming.

Each group placement or bulk removal is one undoable transaction. Painting records individual tiles separately. Undo retains up to 64 successful edits in the current paused session. A new successful edit clears redo; an invalid placement does not. **Space** resumes production and clears both histories and pending gestures, so edits cannot be undone across running simulation time.

## Development commands

Run commands from the repository root.

| Command | Purpose |
| --- | --- |
| `make run` | Launch the game |
| `make test` | Run headless simulation and input-controller tests with the race detector |
| `make check` | Run those tests, vet and compile every package |
| `make smoke` | Open the game window and exit after 120 updates |
| `make build` | Build `bin/slop-factory` |
| `make fmt` | Format Go code |
| `make tools` | Install the pinned gopls language server into `.tools/bin` |

`make smoke` uses `-smoke-updates 120`: it counts engine updates, not rendered frames. The old `-smoke-frames` flag remains an alias. Startup explicitly sets 60 engine updates per second; production uses a separate 20-tick-per-second simulation cadence. See [the timing explanation](learning.md#simulation-time-and-rendering).

Commands use [scripts/go](../scripts/go), which selects the local Go installation or falls back to Go on your PATH. No shell configuration changes are required. To use bare `go` temporarily with the local toolchain:

```sh
export PATH="$HOME/.local/share/slop-factory/toolchains/go1.27.5/go/bin:$PATH"
```

The recommended VS Code extension and editor settings live in [.vscode](../.vscode). The supplied SDK path targets the original Linux workstation; adjust it if using another installation.

### Managed workspace restrictions

If the default Go cache and `.git` directory are read-only, use temporary overrides:

```sh
GOCACHE=/tmp/slop-factory-go-build GOFLAGS=-buildvcs=false make check
```

The same overrides apply to `make run` and `make smoke`. They do not grant display access: graphical commands still need a reachable desktop. Headless checks can run without one.

See [project status](status.md) for known limitations and [the exercise guide](roadmap.md) for Go practice.
