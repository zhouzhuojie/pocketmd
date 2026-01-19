# Product Behavior

## Filters (PocketBase Native)

The filter input accepts PocketBase filter syntax (extended SQL-like).

Examples:

- `title ~ "test"`
- `views > 100`
- `(views > 100 && verified = true)`

## Content Negotiation

- `Accept: text/markdown` returns a raw markdown table.
- Other Accept values return HTML with the interactive table (sort/filter).
