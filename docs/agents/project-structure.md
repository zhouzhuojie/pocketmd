# Project Structure

```
pocketmd/
├── plugin.go               # Plugin registration & Go API
├── routes.go               # Route handlers with content negotiation
├── render/
│   ├── markdown.go         # Markdown table generator
│   ├── pages.go            # HTML page renderer
│   └── static_assets.go    # Generated asset hashes
├── static/                 # Source static files (edit these)
│   ├── style.css           # Default theme (CSS variables)
│   └── table.js            # Client-side sort/filter
├── examples/
│   ├── basic/main.go       # Minimal setup
│   ├── themed/main.go      # Custom theme
│   └── landing/main.go     # With landing page
└── test/
    └── e2e_test.go         # E2E tests
```
