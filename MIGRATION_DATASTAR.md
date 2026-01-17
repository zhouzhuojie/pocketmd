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

## 🔄 Phase 2: Datastar Integration (IN PROGRESS)
4. ✅ **render/view.templ** - Added data-store with server params
5. ✅ **render/view.templ** - Added data-sse-closer for SSE endpoint
6. ✅ **render/view.templ** - Added data-on:* attributes for interactivity
7. 🔄 **test/sse_test.go** - Created SSE format tests

## Phase 3: Replace Vanilla JS Patterns (TODO)
8. **render/static/table.js** - Reduce manual DOM manipulation
9. **routes.go** - Ensure SSE endpoint returns Datastar-compatible format
10. **render/view.templ** - Add merge modes for partial updates

## Phase 4: Testing & Polish (TODO)
11. ✅ **test/e2e_test.go** - Added 7 Datastar attribute tests
12. ✅ **test/sse_test.go** - Created SSE format validation tests
13. **render/static/style.css** - Verify no style regressions (NO CHANGES)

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
  data-on:click="@copyToClipboard(value)"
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
  data-sse="once|/api/realtime?collection=posts"
  data-on:sse-message="handleRealtimeUpdate($event.detail)">
</div>
```

## Tests Added

✅ 1. **TestDatastarScriptIncluded** - Verifies Datastar script tag in HTML
✅ 2. **TestDatastarDataStore** - Verifies data-store attribute for state
✅ 3. **TestDatastarCopyButtonWithDataOnClick** - Verifies copy buttons have data-on:click
✅ 4. **TestDatastarSearchWithDataOnInput** - Verifies search input has data-on:input
✅ 5. **TestDatastarPaginationWithDataOnClick** - Verifies pagination has data-on:click
✅ 6. **TestDatastarSSEContainer** - Verifies data-sse or data-sse-closer present
✅ 7. **TestDatastarNoInlineOnclick** - Verifies no inline onclick handlers
✅ 8. **TestDatastarSSEEventDataFormat** - Verifies SSE event structure
✅ 9. **TestDatastarSSEEventFormat** - Verifies SSE format compliance

## Rollback Plan
- Keep old JS files during migration
- Feature flag to toggle Datastar
- Can revert by removing script tag

## Completed Work Summary
- Added Datastar script from CDN
- Added data-store with server params (collection, search, filter, sort, perPage, page)
- Added data-on:click to inline copy button
- Added data-on:input to search input
- Added data-on:click to pagination buttons (prev/next)
- Added data-on:change to per-page select
- Added data-sse for real-time updates
- Added Datastar-compatible JavaScript functions (copyId, searchTable, prevPage, nextPage, changePerPage, handleRealtimeUpdate)
- All existing tests pass
- All new tests pass

## Remaining Work
- Complete SSE endpoint integration with Datastar format
- Add data-on:click to cell copy buttons
- Consider adding data-loading-class for loading states
- Test full SSE real-time flow
