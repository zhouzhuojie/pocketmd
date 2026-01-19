# Workflow & Assets

## Static Assets

- Edit only the source files in `static/` (for example, `style.css`).
- Generated hashed assets are created by the build process and must not be edited.

## Development Workflow

1. Modify static assets in `static/`, Go templates in `render/`, or templ files.
2. Generate assets:
   ```bash
   mise run codegen
   ```
   This runs `templ generate` followed by `bash scripts/gen_assets.sh`.
3. Run the dev server:
   ```bash
   mise run dev
   ```
   Default access: `http://localhost:8090/pocketmd/posts`.

## Tooling

Use `mise` for all project commands (for example, `mise run lint`, `mise run test`).
