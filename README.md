# PocketMD

PocketMD is a dual-mode interface for PocketBase designed to serve **pure Markdown for AI agents** and **high-performance HTML tables for human users**.

Adopting an "HTML-First" architecture, it delivers a TUI-inspired aesthetic with server-side rendering, ensuring minimal latency and resource usage by eliminating client-side hydration overhead.

### Key Features

- **Seamless Integration**: Functions as a single-file Go plugin within existing PocketBase applications.
- **Native Authentication**: Integrates directly with PocketBase's RBAC system, respecting collection rules and record-level permissions.
- **LLM Optimization**: Implements content negotiation to serve raw Markdown, providing a token-efficient API interface for AI agents.
- **Self-Hostable**: Engineered for lightweight deployment, offering transparent data visualization without the complexity of heavy administrative dashboards.
- **Zero Build Dependencies**: Purely Go-based implementation requiring no Node.js runtime, build pipelines, or complex asset bundling.

<p align="center">
  <img src="docs/screenshots/landing.png" width="70%" />
  <img src="docs/screenshots/table.png" width="70%" />
  <img src="docs/screenshots/side_panel.png" width="70%" />
</p>

## Features

- **TUI Aesthetic**: High-contrast, green-on-black terminal look.
- **Filtering**: Powerful filtering capabilities using PocketBase syntax (e.g., `title ~ 'promo'`, `views > 100`).
- **Sorting**: Click column headers to sort ascending or descending.
- **Pagination**: Browse large collections with tailored page sizes.
- **Side Panel**: Click cURL button or row action buttons to preview markdown/JSON in a slide-out panel.
  

- **Keyboard Shortcuts**:
  - `/`: Focus search/filter
  - `j` / `k`: Highlight rows (vim-style)
  - `n` / `p`: Next / Previous page

## Integration

To add PocketMD to your own PocketBase project:

1. **Install the package**:
   ```bash
   go get github.com/zhouzhuojie/pocketmd
   ```

2. **Register the plugin**:
   In your `main.go` where you initialize PocketBase:

   ```go
   package main

   import (
       "log"

       "github.com/pocketbase/pocketbase"
       "github.com/zhouzhuojie/pocketmd"
   )

   func main() {
       app := pocketbase.New()

       pocketmd.Register(app, pocketmd.Options{
           Prefix:             "/pocketmd",
           EnableLanding:      true,
           AllowedCollections: []string{"posts", "public_*"}, // Mandatory: Whitelist collections (wildcards supported)
       })

       if err := app.Start(); err != nil {
           log.Fatal(err)
       }
   }
   ```

## Configuration

The `pocketmd.Options` struct allows you to customize the plugin behavior:

```go
type Options struct {
    // Prefix is the URL prefix for the PocketMD routes (default: "/pocketmd")
    Prefix string
    // EnableLanding enables the landing page that lists all allowed collections
    EnableLanding bool
    // AllowedCollections is a mandatory whitelist for security.
    // Use "*" to allow all collections (not recommended for production).
    // Supports prefix matching with "*" suffix (e.g., "public_*").
    AllowedCollections []string
    // SiteTitle is the title displayed in the header and metadata
    SiteTitle string
    // SiteDescription is the description used for SEO metadata
    SiteDescription string
}
```


## Development

### Prerequisites
- Install [mise](https://mise.jdx.dev)
- Go (managed by mise)
- PocketBase

### Running Locally

1. **Install dependencies**:
   ```bash
   mise install
   ```

2. **Start the server**:
   ```bash
   mise run dev
   ```
   This command starts the PocketMD server on port 8090 with hot-reload enabled.

3. **Open in Browser**:
   Navigate to `http://localhost:8090/pocketmd` to see your collections.

### Other Commands
- **Generate code**: `mise run codegen`
- **Run tests**: `mise run test`

## License

Apache 2.0
