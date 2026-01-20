# PocketMD

PocketMD is a dual-mode interface for PocketBase: HTML tables for humans and Markdown for AI agents.

> [!NOTE]
> Why? Markdown tables take fewer tokens than JSON. PocketMD uses content negotiation to serve raw Markdown to agents while keeping a zero-JS, TUI-style interface for humans.

<p align="center">
  <img src="docs/screenshots/landing.png" width="80%" />
  <img src="docs/screenshots/table.png" width="80%" />
  <img src="docs/screenshots/side_panel.png" width="80%" />
</p>

## Understanding Collections

PocketMD exposes your PocketBase collections through a configurable whitelist. When you register PocketMD, you specify which collections (tables) are accessible via the `/pocketmd/` endpoints.

### Collection Configuration

The `Collections` array in the options defines the whitelist:

```go
Collections: []pocketmd.CollectionConfig{
    {Name: "posts"},              // Exact match: only the "posts" collection
    {Name: "public_*"},           // Pattern match: any collection starting with "public_"
},
```

**Supported collection names:**
- **Exact name**: `{Name: "posts"}` — exposes only the `posts` collection
- **Pattern matching**: `{Name: "public_*"}` — exposes `public_posts`, `public_comments`, etc.
- **Wildcard**: `{Name: "*"}` — exposes all collections

### URL Structure

Once configured, PocketMD creates endpoints following this pattern:

| Endpoint | Description |
|----------|-------------|
| `/pocketmd/` | Landing page listing all whitelisted collections |
| `/pocketmd/{collection}` | View all records in a specific collection |
| `/pocketmd/{collection}/{id}` | View a single record by ID |

**Using the example configuration above:**
- `/pocketmd/` → shows: `posts`, `public_posts`, `public_comments`, etc.
- `/pocketmd/posts` → views all records in the `posts` collection
- `/pocketmd/public_posts` → views all records in the `public_posts` collection

## Integration

1. Install: `go get github.com/zhouzhuojie/pocketmd`
2. Register it in `main.go`.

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

Agents can access any whitelisted collection by its name. The `{collection}` segment in the URL corresponds to the collection names you configured in the `Collections` array.

For example, with `{Name: "posts"}` configured, the endpoint `/pocketmd/posts` exposes that collection.

### Accessing Whitelisted Collections

Agents can negotiate content type to keep context use low. The URL path `/pocketmd/posts` corresponds to the `posts` collection configured in the whitelist.

### 1. Markdown (optimized)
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

### 2. JSON (standard)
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

The `collection` field indicates which collection was accessed (e.g., `posts`, `public_posts`, etc.).

### Efficiency comparison (50 records)
| Format | Structure | Tokens (approx) | Savings |
|--------|-----------|-----------------|------------|
| Markdown | Headers once + pipe separators | ~800 | About 3x fewer tokens |
| JSON | Repeated keys + braces/quotes | ~2,500 | Verbose |

## Human features

- TUI aesthetic with high contrast and keyboard navigation (`j`/`k`).
- Zero-build runtime. The app is pure Go; Node is only needed for optional Playwright E2E tests.
- Full PocketBase filter syntax (for example, `views > 100 && active = true`).
- Side panel to inspect JSON/Markdown.

## Performance and security

- Markdown responses cut tokens and bandwidth for agents.
- Server-rendered HTML keeps the UI deterministic under load.
- Native access control is respected across HTML, JSON, Markdown, and realtime updates; unauthorized records never reach the browser.

## Implementation notes

PocketMD uses minimal client-side enhancements to keep the UI reactive. Datastar provides lightweight hypermedia hooks for fast updates without a heavy frontend stack.

## Development

Prerequisites: [mise](https://mise.jdx.dev).

```bash
mise install      # Install dependencies
mise run dev      # Start dev server with file watcher (http://localhost:8090/pocketmd)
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
