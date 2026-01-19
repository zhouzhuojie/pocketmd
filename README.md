# PocketMD

**PocketMD** is a dual-mode interface for PocketBase: **HTML tables for humans**, **Markdown for AI agents**.

> [!NOTE]
> **Why?** LLMs read Markdown tables 3x faster (fewer tokens) than JSON. PocketMD serves raw Markdown to agents via content negotiation while providing a zero-JS, TUI-style interface for humans.

<p align="center">
  <img src="docs/screenshots/landing.png" width="80%" />
  <img src="docs/screenshots/table.png" width="80%" />
  <img src="docs/screenshots/side_panel.png" width="80%" />
</p>

## Integration

1. **Install**: `go get github.com/zhouzhuojie/pocketmd`
2. **Register**: Add to your `main.go`.

```go
package main

import (
    "github.com/pocketbase/pocketbase"
    "github.com/zhouzhuojie/pocketmd"
)

func main() {
    app := pocketbase.New()

    // Mounts at /pocketmd with native auth & RBAC support
    pocketmd.Register(app, pocketmd.Options{
        Prefix: "/pocketmd",
        Collections: []pocketmd.CollectionConfig{
            {Name: "posts"},
            {Name: "public_*"}, // Pattern matching supported
        },
    })

    app.Start()
}
```

## AI Agent Usage

PocketMD allows agents to negotiate content type for optimal context window usage.

### 1. Markdown (Optimized)
**Request**:
```bash
curl -H "Accept: text/markdown" http://localhost:8090/pocketmd/posts
```
**Response**:
```markdown
| id      | title       | views |
|---------|-------------|-------|
| rec_123 | Hello World | 150   |
```

### 2. JSON (Standard)
**Request**:
```bash
curl -H "Accept: application/json" http://localhost:8090/pocketmd/posts
```
**Response**:
```json
{
  "collection": "posts",
  "items": [
    { "id": "rec_123", "title": "Hello World", "views": 150 }
  ],
  "totalItems": 1
}
```

### Efficiency Comparison (50 Records)
| Format | Structure | Tokens (approx) | Savings |
|--------|-----------|-----------------|------------|
| **Markdown** | Headers once + pipe separators | **~800** | ✅ **3x Savings** |
| **JSON** | Repeated keys + braces/quotes | ~2,500 | ❌ Verbose |

## Human Features

- **TUI Aesthetic**: High-contrast, keyboard-friendly (vim-style `j`/`k` nav).
- **Zero-Build Runtime**: Pure Go for the app; Node is only needed for optional Playwright E2E tests.
- **Power Filters**: Supports full PocketBase syntax (e.g., `views > 100 && active = true`).
- **Live Preview**: Inspect JSON/Markdown via the side panel.

## Performance & Security

- **Lean payloads**: Markdown responses reduce tokens and bandwidth for agents.
- **Server-rendered HTML**: Keeps the UI deterministic and easy to reason about under load.
- **Native access control**: List/view rules are respected across HTML, JSON, Markdown, and realtime updates; unauthorized records never reach the browser.

## Implementation Notes

PocketMD uses minimal client-side enhancements to keep the UI reactive. Datastar provides the lightweight hypermedia hooks that keep page updates fast without introducing a heavy frontend stack.

## Development

Prerequisites: [mise](https://mise.jdx.dev).

```bash
mise install      # Install dependencies
mise run dev      # Start dev server w/ file watcher (http://localhost:8090/pocketmd)
mise run codegen  # Regenerate templates/assets
mise run e2e      # Run Playwright E2E (uses ./test package.json)
mise run test     # Run unit tests + E2E (starts its own dev server)
```

Note: `mise run dev` uses `mise watch`, which requires `watchexec`.
Install once with:

```bash
mise use -g watchexec@latest
```

## License

Apache 2.0
