# PocketMD

A PocketBase plugin library that renders collection tables as markdown (for AI agents) or interactive HTML tables (for humans).

## Project Structure

```

pocketmd/
├── plugin.go               # Plugin registration & Go API
├── routes.go               # Route handlers with content negotiation
├── render/
│   ├── markdown.go         # Markdown table generator
│   ├── pages.go            # HTML page renderer
│   └── static_assets.go    # Generated asset hashes
├── static/                 # Source static files (EDIT THESE)
│   ├── style.css           # Default theme (CSS variables)
│   └── table.js            # Client-side sort/filter
├── examples/
│   ├── basic/main.go       # Minimal setup
│   ├── themed/main.go      # Custom theme
│   └── landing/main.go     # With landing page
└── test/
    └── e2e_test.go         # E2E tests
```

> [!NOTE]
> **Static Assets Workflow**: Always edit the source files in `static/` (e.g., `style.css`). The build process will automatically generate hashed versions (e.g., `style.hash.css`) for production serving to enable efficient CDN caching. Do not manually edit hashed files.


## Workflow (Agentic & Manual)

1.  **Modify** static assets in `render/static/`, Go templates in `render/`, or templ files.
2.  **Generate** assets:
    ```bash
    mise run codegen
    ```
    This runs `templ generate` followed by `bash scripts/gen_assets.sh` to update static assets.
3.  **Verify**:
    ```bash
    mise run dev
    ```
    Access at `http://localhost:8090/pocketmd/posts` (or similar).

> [!NOTE]
> Use `mise` for all project commands (e.g., `mise run lint`, `mise run test`) to avoid Go toolchain issues.

## Design Philosophy
- **TUI-like**: Simple, grid-based, high contrast, monospace friendly.
- **PocketBase Native**: Uses PB filter syntax directly.
- **Minimal Dependencies**: Vanilla JS, no build step (except asset hashing), single CSS file.

## Filter System
The filter input accepts PocketBase filter syntax (extended SQL-like).
Examples:
- `title ~ "test"`
- `views > 100`
- `(views > 100 && verified = true)`

## Content Negotiation
- `Accept: text/markdown` → Returns raw markdown table
- Other → Returns HTML with interactive table (sort/filter)
