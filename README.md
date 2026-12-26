# Slop Factory Go

A small 2D factory simulator for learning Go with Ebitengine. Run a production line on a 24 × 16 grid, follow ore from a miner to a furnace, and watch the depot count finished plates.

[Install and play](docs/game-guide.md) · [Learn Go](docs/learning.md) · [Exercises](docs/roadmap.md) · [Project status](docs/status.md)

## Try the demo

On Linux with a graphical desktop, run these commands from the repository root.

```sh
./scripts/setup-go
make run
```

Watch the starter line deliver a plate. Press **Q** and drag from the miner to the depot, press **C**, then click one row above the original miner. Press **Space** to resume and watch both lines run. The [game guide](docs/game-guide.md) covers placement, rotation, moving groups and undo.

## Learn by changing the factory

The simulation and input controller have headless tests. Run `make check` to test those packages with the race detector, run vet and compile the game.

Development combines learner-written Go with AI assistance. Choose a mode to control how much help you get.

| Mode | What to expect |
| --- | --- |
| Coach | Get a small exercise and hints. You write the code and tests. |
| Review | Get feedback on correctness, clarity and Go idioms before making changes. |
| Build | Delegate a specific change and get a walkthrough of the implementation and checks. |

The [exercise checkpoint](docs/roadmap.md#current-checkpoint) starts with a question about moving a furnace. Which values travel with the furnace and which stay on the tile? Later exercises cover coordinate lookups, counting buildings, undo snapshots and deterministic item transfers.

See [AGENTS.md](AGENTS.md) for contributor guidance and [development roles](docs/agents.md) for examples of working with an AI partner.
