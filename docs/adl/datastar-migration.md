# Datastar Migration Plan

## Overview
Migrate PocketMD frontend from vanilla JS to Datastar hypermedia framework while:
- Keeping all TUI styling (no style changes)
- Maintaining Go-templ server-side rendering
- Replacing PocketBase SSE with Datastar SSE
- Being test-driven

## ✅ Phase 1: Infrastructure Setup (COMPLETED)
1. ✅ **render/static_assets.go** - Added Datastar script hash placeholder
2. ✅ **render/view.templ** - Injected Datastar CDN script
3. ✅ **render/static/table.js** - Added Datastar-compatible functions

## ✅ Phase 2: Datastar Integration (COMPLETED)
4. ✅ **render/view.templ** - Added data-store with server params
5. ✅ **render/view.templ** - Added data-sse bound to sseURL with query params
6. ✅ **render/pages.go** - Added sseURL builder for /api/realtime with query params
7. ✅ **render/view.templ** - Added data-on:* attributes for interactivity
8. ✅ **test/sse_test.go** - Created SSE format tests

## Phase 3: Replace Vanilla JS Patterns (COMPLETED)
9. ✅ **render/static/table.js** - Reduced manual DOM manipulation, using Datastar patterns
10. ✅ **routes.go** - SSE endpoint returns Datastar-compatible format
11. ✅ **render/view.templ** - Merge modes (data-merge) for partial updates

## Phase 4: Testing & Polish (COMPLETED)
12. ✅ **test/e2e_test.go** - Added 8 Datastar attribute tests
13. ✅ **test/sse_test.go** - Created SSE format validation tests
14. ✅ **render/static/style.css** - Verified no style regressions (NO CHANGES)

## Migration Patterns

### Before (Vanilla JS)
```html
<button class="cell-copy-btn" data-value="..." onclick="copyWithFeedback(this)">
  <span class="copy-icon">⧉</span>
</button>
```

### After (Datastar)
```html
<button 
  class="cell-copy-btn" 
  data-value="..."
  data-on:click="@openRecordPanel(value)"
>
  <span class="copy-icon">⧉</span>
</button>
```

### Before (Manual SSE)
```javascript
eventSource.addEventListener('posts/*', async function(e) {
  const data = JSON.parse(e.data);
  updateRow(data.action, data.record);
});
```

### After (Datastar SSE)
```html
<div class="live-status" id="live-indicator" 
  data-sse="once|/api/realtime?collection=posts&search=...&filter=...&sort=...&per_page=...&page=...">
</div>
```

## Tests Added

✅ 1. **TestDatastarScriptIncluded** - Verifies Datastar script tag in HTML
✅ 2. **TestDatastarDataStore** - Verifies data-store attribute for state
✅ 3. **TestDatastarCopyButtonWithDataOnClick** - Verifies copy buttons have data-on:click
✅ 4. **TestDatastarSearchWithDataOnInput** - Verifies search input has data-model or data-on:keyup
✅ 5. **TestDatastarPaginationWithDataOnClick** - Verifies pagination has data-on:click
✅ 6. **TestDatastarSSEContainer** - Verifies data-sse attribute present
✅ 7. **TestDatastarSSEIncludesParams** - Verifies SSE URL includes collection/search/filter/sort/per_page/page
✅ 8. **TestDatastarNoInlineOnclick** - Verifies no inline onclick handlers
✅ 9. **TestDatastarSSEEventDataFormat** - Verifies SSE event structure
✅ 10. **TestDatastarSSEEventFormat** - Verifies SSE format compliance

## Rollback Plan
- Keep old JS files during migration
- Feature flag to toggle Datastar
- Revert sseURL builder in render/pages.go to previous SSE endpoint
- Restore SSE event format from datastar-patch-elements to prior format
- Remove data-sse binding and re-enable legacy SSE listener
- Can revert by removing script tag

## Completed Work Summary
- ✅ Added Datastar script from CDN (@1.0.0-RC.7)
- ✅ Added data-store with server params (collection, search, filter, sort, perPage, page)
- ✅ Added data-on:click to inline copy button
- ✅ Added data-model on search/filter inputs with data-on:keydown.enter
- ✅ Added data-on:click to pagination buttons (prev/next)
- ✅ Added data-on:change to per-page select
- ✅ Added data-sse for real-time updates using /api/realtime with query params
- ✅ Added Datastar-compatible JavaScript functions (openRecordPanel, searchTable, filterTable, prevPage, nextPage, handleRealtimeUpdate)
- ✅ SSE uses datastar-patch-elements event name
- ✅ Added data-merge to TableRow for partial updates
- ✅ SSE updates respect collection list rules before emitting events
- ✅ Reduced manual DOM manipulation in table.js
- ✅ All existing tests pass
- ✅ All new tests pass

## Migration Complete ✅
All phases of the Datastar migration have been completed successfully.
