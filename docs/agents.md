# Development agents

The five TOML files in `docs/agent-definitions/` describe optional roles for this demo. Installation and client discovery are unverified. Each role inherits the parent model, effort and permissions.

Example requests:
- "Use go_coach in coach mode to guide me through CountBuildings. Don't implement it."
- "Delegate the batch-placement simulation to factory_engineer; keep HUD files for the main agent."
- "Use factory_designer to check whether the guide explains placement errors clearly."
- "Use asset_director to check whether the ore and plate symbols are easy to distinguish."
- "Use quality_reviewer to review item conservation and undo, without edits."

Assign explicit file ownership before parallel implementation. Have the main agent integrate and run checks. For small tasks, one agent is enough. If your client does not load standalone TOML agents, read the corresponding developer_instructions as a role prompt in a normal task; do not imply a helper was actually spawned.

Format reference: [official custom-agent documentation](https://developers.openai.com/codex/subagents).

## Resuming a roadmap exercise

The [Go exercise guide](roadmap.md) is the task list for coaching, with stable exercise IDs, acceptance criteria and a current checkpoint. The preserved `go_coach` definition reads that checkpoint and inspects the current attempt before giving a next step. Exercise implementation and tests stay learner-owned unless explicitly delegated.

You can use the same workflow in ordinary chat without installing or spawning an agent:

> Coach mode. Read AGENTS.md and docs/roadmap.md. Resume the next exercise from its checkpoint, inspect my existing work and give me one small next step. Don't implement it or write the tests for me.
