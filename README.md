# PocketMD

PocketMD is a dual-mode interface for PocketBase: it serves **pure Markdown for AI agents** and **blazing fast, simple HTML tables for humans**.

Built with a "HTML-First" philosophy, it provides a retro-futuristic TUI (Terminal User Interface) aesthetic. By rendering pure HTML on the server, we achieve **Blazing Fast Performance** without the overhead of heavy SPAs.

### Why PocketMD?

- **🔌 Simple Integration**: Plugs directly into your existing PocketBase app as a single-file Go plugin.
- **🛡️ Native Auth Support**: Respects PocketBase's collection rules and record-level permissions out of the box.
- **🤖 LLM Optimized**: Content negotiation allows AI agents to request raw Markdown—making it a token-efficient, ready-to-use API for LLMs.
- **📦 OSS & Self-Hosting Friendly**: Designed for tech-savvy users who want a lightweight, transparent view into their data without a complex dashboard.
- **✨ Zero Build Step**: No NPM, no Webpack, no complexity. Just Go.

![Landing Page](docs/screenshots/landing.png)
![Table View](docs/screenshots/table.png)
![API Access](docs/screenshots/landing_api.png)

## Features

- **TUI Aesthetic**: High-contrast, green-on-black terminal look.
- **Filtering**: Powerful filtering capabilities using PocketBase syntax (e.g., `title ~ 'promo'`, `views > 100`).
- **Sorting**: Click column headers to sort ascending or descending.
- **Pagination**: Browse large collections with tailored page sizes.
- **Side Panel**: Click cURL button or row action buttons to preview markdown/JSON in a slide-out panel.
  
  ![Side Panel](docs/screenshots/side_panel.png)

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
