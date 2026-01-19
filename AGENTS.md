# PocketMD

A PocketBase plugin library that renders collection tables as markdown (for AI agents) or interactive HTML tables (for humans).

## Essentials

- Package manager: `mise`. Use `mise run <task>` for project commands.
- Static assets source: edit only `render/static/`; generated hashed assets are auto-created and must not be edited.
- Non-standard commands:
  - `mise run codegen` (templ generate + asset hashing)
  - `mise run dev` (local dev server)
  - `mise run lint`
  - `mise run test`

## More Details

- [Project Structure](docs/agents/project-structure.md)
- [Workflow & Assets](docs/agents/workflow.md)
- [Product Behavior](docs/agents/product-behavior.md)
