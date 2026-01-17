(function() {
  const searchInput = document.getElementById('global-search');
  const prevBtn = document.getElementById('prev-btn');
  const nextBtn = document.getElementById('next-btn');
  const pageInfo = document.getElementById('page-info');
  const perPageSelect = document.getElementById('per-page-select');
  const filterInput = document.getElementById('filter-input');
  const filterApply = document.getElementById('filter-apply');
  const exampleItems = document.querySelectorAll('.example-item');
  const syntaxDropdown = document.getElementById('syntax-dropdown');
  const syntaxToggle = document.getElementById('syntax-toggle');
  const syntaxBtns = document.querySelectorAll('.syntax-btn');

  const table = document.getElementById('data');
  const headers = table ? table.querySelectorAll('th') : [];

  // Initialize from server params
  let currentParams = { ...window.serverParams };
  let currentSort = currentParams.sort || '';
  const searchableFields = Array.isArray(window.searchableFields) ? window.searchableFields : [];

  function escapeFilterValue(value) {
    return String(value).replace(/"/g, '\\"');
  }

  function buildSearchFilter(term, fields) {
    const trimmed = (term || '').trim();
    if (!trimmed) return '';
    if (!fields.length) return '';
    const escaped = escapeFilterValue(trimmed);
    const parts = fields.map(field => `${field} ~ "${escaped}"`);
    return parts.length ? '(' + parts.join(' || ') + ')' : '';
  }

  function buildCombinedFilter(params) {
    const searchFilter = buildSearchFilter(params.search, searchableFields);
    const explicitFilter = (params.filter || '').trim();
    if (searchFilter && explicitFilter) {
      return `${searchFilter} && (${explicitFilter})`;
    }
    return searchFilter || explicitFilter || '';
  }

  // Initialize filter input with current filter
  if (currentParams.filter) {
    filterInput.value = currentParams.filter;
  }

  // Build URL with params
  function buildURL(params) {
    const url = new URL(window.location);
    const clearParams = ['search', 'filter', 'sort', 'page', 'per_page'];
    clearParams.forEach(param => url.searchParams.delete(param));
    
    setTrimmedParam(url, 'search', params.search);
    setTrimmedParam(url, 'filter', params.filter);
    setTrimmedParam(url, 'sort', params.sort);
    if (params.page > 1) url.searchParams.set('page', String(params.page));
    if (params.perPage !== 50) url.searchParams.set('per_page', String(params.perPage));
    
    return url.toString();
  }

  function setTrimmedParam(url, key, value) {
    const trimmed = (value || '').trim();
    if (trimmed) {
      url.searchParams.set(key, trimmed);
    }
  }

  function parseJsonResponse(response) {
    if (!response.ok) {
      throw new Error('Request failed (' + response.status + ')');
    }
    const contentType = response.headers.get('content-type') || '';
    if (!contentType.includes('application/json')) {
      return response.text().then(text => {
        const snippet = (text || '').trim().slice(0, 160);
        const label = contentType ? contentType : 'unknown content-type';
        throw new Error('Expected JSON but got ' + label + (snippet ? ': ' + snippet : ''));
      });
    }
    return response.json();
  }

  // Navigate to new params
  function navigate(params) {
    window.location.href = buildURL(params);
  }

  function applyParamAndNavigate(key, value) {
    currentParams[key] = value;
    currentParams.page = 1;
    navigate(currentParams);
  }

  // === Global Search ===
  if (searchInput) {
    searchInput.addEventListener('keypress', function(e) {
      if (e.key === 'Enter') {
        applyParamAndNavigate('search', e.target.value);
      }
    });
    if (currentParams.search) {
      searchInput.value = currentParams.search;
    }
  }

  // === Filter Input ===
  if (filterApply) {
    filterApply.addEventListener('click', function() {
      applyParamAndNavigate('filter', filterInput.value);
    });
  }
  
  if (filterInput) {
    filterInput.addEventListener('keypress', function(e) {
      if (e.key === 'Enter') {
        applyParamAndNavigate('filter', filterInput.value);
      }
    });
  }

  // === Examples ===
  exampleItems.forEach(function(item) {
    item.addEventListener('click', function() {
      var filter = item.getAttribute('data-filter');
      filterInput.value = filter;
      applyParamAndNavigate('filter', filter);
    });
  });

  // === Syntax Dropdown ===
  if (syntaxToggle && syntaxDropdown) {
    syntaxToggle.addEventListener('click', function(e) {
      e.stopPropagation();
      syntaxDropdown.classList.toggle('open');
    });

    syntaxBtns.forEach(function(btn) {
      btn.addEventListener('click', function() {
        var filter = btn.getAttribute('data-filter');
        filterInput.value = filter;
        applyParamAndNavigate('filter', filter);
      });
    });
  }

  // Close dropdown when clicking outside
  document.addEventListener('click', function(e) {
    if (syntaxDropdown && !syntaxDropdown.contains(e.target)) {
      syntaxDropdown.classList.remove('open');
    }
  });

  // === Pagination ===
  if (prevBtn) {
    prevBtn.addEventListener('click', function() {
      if (currentParams.page > 1) {
        currentParams.page--;
        navigate(currentParams);
      }
    });
  }
  
  if (nextBtn) {
    nextBtn.addEventListener('click', function() {
      currentParams.page++;
      navigate(currentParams);
    });
  }
  
  if (perPageSelect) {
    perPageSelect.addEventListener('change', function(e) {
      currentParams.perPage = parseInt(e.target.value, 10);
      currentParams.page = 1;
      navigate(currentParams);
    });
  }

  // === Column Sort ===
  headers.forEach(function(th) {
    th.addEventListener('click', function() {
      var col = th.dataset.col;
      if (!col) return;
      
      var newSort = '';
      
      if (currentSort === col) {
        newSort = '-' + col;
      } else if (currentSort === '-' + col) {
        newSort = '';
      } else {
        newSort = col;
      }
      
      // Fix for "updated" column when it is the default sort
      // If the current actual sort is empty (meaning default -updated), and user clicks updated,
      // they expect to toggle it.
      // But visually "off" looks like "desc".
      // So if we are "off" (default), we are effectively -updated.
      // If user clicks updated, we should go to updated (asc).
      // If user clicks updated again, we go to -updated (desc).
      // If user clicks updated again, we go to off (default -updated).
      
      // However, the issue described is "why I clicked UPDATED multiple times and it can't be set to not sort by UPDATED".
      // If default IS -updated, then "not sort by UPDATED" IS -updated.
      // So you can never "turn off" sorting by updated because that's the base state.
      
      currentParams.sort = newSort;
      currentParams.page = 1;
      navigate(currentParams);
    });
  });

  // Apply sort indicator
  function applySortIndicator() {
    headers.forEach(function(th) {
      th.classList.remove('sorted-asc', 'sorted-desc');
      var col = th.dataset.col;
      if (!col) return;
      
      if (currentSort === col) {
        th.classList.add('sorted-asc');
      } else if (currentSort === '-' + col) {
        th.classList.add('sorted-desc');
      }
    });
  }

  // Update pagination UI
  function updatePagination() {
    if (pageInfo) {
      pageInfo.textContent = 'Page ' + currentParams.page;
    }
    if (prevBtn) {
      prevBtn.disabled = currentParams.page <= 1;
    }
  }

  // === Keyboard Shortcuts ===
  document.addEventListener('keydown', function(e) {
    // Ignore if user is typing in an input
    if (document.activeElement.tagName === 'INPUT' || document.activeElement.tagName === 'SELECT') {
      if (e.key === 'Escape') {
        document.activeElement.blur();
      }
      return;
    }

    // / to focus search
    if (e.key === '/') {
      e.preventDefault();
      if (searchInput) searchInput.focus();
    }

    // s to focus filter
    if (e.key === 's') {
      e.preventDefault();
      if (filterInput) filterInput.focus();
    }

    // n for next page
    if (e.key === 'n') {
      if (nextBtn && !nextBtn.disabled) nextBtn.click();
    }

    // p for prev page
    if (e.key === 'p') {
      if (prevBtn && !prevBtn.disabled) prevBtn.click();
    }

    // j/k for row highlighting (visual only)
    if (e.key === 'j' || e.key === 'k') {
      const rows = table.querySelectorAll('tbody tr');
      let activeIndex = -1;
      rows.forEach((row, i) => {
        if (row.classList.contains('active-row')) activeIndex = i;
      });
      
      if (activeIndex !== -1) rows[activeIndex].classList.remove('active-row');
      
      let newIndex = activeIndex;
      if (e.key === 'j') {
        newIndex = Math.min(newIndex + 1, rows.length - 1);
        if (activeIndex === -1) newIndex = 0;
      } else {
        newIndex = Math.max(newIndex - 1, 0);
      }
      
      rows[newIndex].classList.add('active-row');
      rows[newIndex].scrollIntoView({ block: 'nearest' });
    }
  });

  // Initialize
  applySortIndicator();
  updatePagination();

  // Sync URL to reflect server-applied default sort
  const urlParams = new URLSearchParams(window.location.search);
  if (currentParams.sort && !urlParams.has('sort')) {
    history.replaceState(null, '', buildURL(currentParams));
  }

  // Ensure currentSort is synced with currentParams after URL sync
  currentSort = currentParams.sort || '';

  // === Clear Buttons ===
  const searchClear = document.getElementById('search-clear');
  if (searchClear) {
    searchClear.addEventListener('click', function() {
      applyParamAndNavigate('search', '');
    });
  }

  const filterClear = document.getElementById('filter-clear');
  if (filterClear) {
    filterClear.addEventListener('click', function() {
      applyParamAndNavigate('filter', '');
    });
  }

  // === Focus Restoration ===
  // If search param is present, focus search input and move cursor to end
  if (currentParams.search && searchInput) {
    searchInput.focus();
    const len = searchInput.value.length;
    searchInput.setSelectionRange(len, len);
  } else if (currentParams.filter && filterInput) {
     // If no search but filter is present, focus filter
    filterInput.focus();
    const len = filterInput.value.length;
    filterInput.setSelectionRange(len, len);
  }

  // === Search Highlighting ===
  function escapeRegex(str) {
    return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function highlightSearch(term) {
    if (!term) return;
    const cells = document.querySelectorAll('tbody td');
    const regex = new RegExp(`(${escapeRegex(term)})`, 'gi');

    cells.forEach(cell => {
      // Skip cells with special formatting (links, ids, numbers)
      if (cell.querySelector('a, span.type-id, span.type-number, span.type-bool-true, span.type-bool-false')) return;

      // Only process text content, preserve structure
      const walker = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT, null, false);
      const textNodes = [];
      while (walker.nextNode()) textNodes.push(walker.currentNode);

      textNodes.forEach(node => {
        const text = node.textContent;
        if (!text.trim()) return;

        const span = document.createElement('span');
        span.innerHTML = text.replace(regex, '<span class="search-highlight">$1</span>');
        node.replaceWith(...span.childNodes);
      });
    });
  }

  if (currentParams.search) {
    highlightSearch(currentParams.search);
  }

  // === Side Panel (no tabs) ===
  const sidePanel = document.getElementById('side-panel');
  const sidePanelOverlay = document.getElementById('side-panel-overlay');
  const sidePanelClose = document.getElementById('side-panel-close');
  const sidePanelTitle = document.getElementById('side-panel-title');
  const curlMdCode = document.getElementById('curl-md-code');
  const curlJsonCode = document.getElementById('curl-json-code');
  const mdResult = document.getElementById('md-result');
  const jsonResult = document.getElementById('json-result');
  const copyCurlMd = document.getElementById('copy-curl-md');
  const copyCurlJson = document.getElementById('copy-curl-json');
  const copyMdResult = document.getElementById('copy-md-result');
  const copyJsonResult = document.getElementById('copy-json-result');

  let currentRecordData = { curlMd: '', curlJson: '', md: '', json: '' };

  function openSidePanel(title, curlMd, curlJson, md, json) {
    currentRecordData = { curlMd, curlJson, md, json };
    sidePanelTitle.textContent = title || 'Record Details';
    curlMdCode.textContent = curlMd || '';
    curlJsonCode.textContent = curlJson || '';
    mdResult.textContent = md || '';
    jsonResult.textContent = json || '';
    
    sidePanel.classList.add('open');
    sidePanelOverlay.classList.add('open');
    document.body.style.overflow = 'hidden';
  }

  function closeSidePanel() {
    sidePanel.classList.remove('open');
    sidePanelOverlay.classList.remove('open');
    document.body.style.overflow = '';
  }

  if (sidePanelClose) {
    sidePanelClose.addEventListener('click', closeSidePanel);
  }
  if (sidePanelOverlay) {
    sidePanelOverlay.addEventListener('click', closeSidePanel);
  }

  // Close on Escape key
  document.addEventListener('keydown', function(e) {
    if (e.key === 'Escape' && sidePanel && sidePanel.classList.contains('open')) {
      closeSidePanel();
    }
  });

  // Copy button handlers
  function copyWithFeedback(btn, text) {
    if (!text) return;
    navigator.clipboard.writeText(text).then(() => {
      const originalText = btn.textContent;
      // Check if button is an icon button (has .icon-copy-btn class or contains copy-symbol)
      const isIcon = btn.classList.contains('icon-copy-btn') || btn.querySelector('.copy-symbol');
      
      if (!isIcon) {
        btn.textContent = 'COPIED!';
      }
      
      btn.classList.add('copied');
      
      setTimeout(() => {
        if (!isIcon) btn.textContent = originalText;
        btn.classList.remove('copied');
      }, 1500);
    }).catch(err => {
      console.error('Failed to copy:', err);
    });
  }

  if (copyCurlMd) {
    copyCurlMd.addEventListener('click', function() {
      copyWithFeedback(copyCurlMd, curlMdCode.textContent);
    });
  }

  if (copyCurlJson) {
    copyCurlJson.addEventListener('click', function() {
      copyWithFeedback(copyCurlJson, curlJsonCode.textContent);
    });
  }

  if (copyMdResult) {
    copyMdResult.addEventListener('click', function() {
      copyWithFeedback(copyMdResult, mdResult.textContent);
    });
  }

  if (copyJsonResult) {
    copyJsonResult.addEventListener('click', function() {
      copyWithFeedback(copyJsonResult, jsonResult.textContent);
    });
  }

  // === Copy cURL Button ===
  const copyCurlBtn = document.getElementById('copy-curl-btn');
  if (copyCurlBtn) {
    copyCurlBtn.addEventListener('click', function() {
      const url = new URL(window.location);
      const curlMd = `curl -H "Accept: text/markdown" "${url.href}"`;
      const curlJson = `curl -H "Accept: application/json" "${url.href}"`;
      
      openSidePanel('Collection Markdown', curlMd, curlJson, 'Loading...', 'Loading...');
      
      // Fetch the markdown result
      fetch(url.href, {
        headers: { 'Accept': 'text/markdown' }
      })
      .then(response => response.text())
      .then(markdown => {
        currentRecordData.md = markdown;
        mdResult.textContent = markdown;
      })
      .catch(err => {
        mdResult.textContent = 'Error fetching markdown: ' + err.message;
      });
      
      // Also fetch JSON
      fetch(url.href, {
        headers: { 'Accept': 'application/json' }
      })
      .then(parseJsonResponse)
      .then(data => {
        currentRecordData.json = JSON.stringify(data, null, 2);
        jsonResult.textContent = currentRecordData.json;
      })
      .catch(err => {
        jsonResult.textContent = 'Error fetching JSON: ' + err.message;
      });
    });
  }

  // === Inline Copy Button (replaces row action dropdown) ===
  const inlineCopyBtns = document.querySelectorAll('.inline-copy-btn');
  inlineCopyBtns.forEach(function(btn) {
    btn.addEventListener('click', function(e) {
      e.stopPropagation();
      const recordId = this.dataset.id;
      const baseUrl = window.location.origin + window.location.pathname;
      const recordUrl = baseUrl + '/' + recordId;
      
      // Get MD curl command
      const mdCurl = `curl -H "Accept: text/markdown" "${recordUrl}"`;
      const jsonCurl = `curl -H "Accept: application/json" "${recordUrl}"`;
      
      openSidePanel('Record: ' + recordId, mdCurl, jsonCurl, 'Loading...', 'Loading...');
      
      // Fetch markdown
      fetch(recordUrl, {
        headers: { 'Accept': 'text/markdown' }
      })
      .then(response => response.text())
      .then(content => {
        currentRecordData.md = content;
        mdResult.textContent = content;
      })
      .catch(err => {
        mdResult.textContent = 'Error: ' + err.message;
      });
      
      // Fetch JSON
      fetch(recordUrl, {
        headers: { 'Accept': 'application/json' }
      })
      .then(parseJsonResponse)
      .then(data => {
        currentRecordData.json = JSON.stringify(data, null, 2);
        jsonResult.textContent = currentRecordData.json;
      })
      .catch(err => {
        jsonResult.textContent = 'Error: ' + err.message;
      });
    });
  });

  // === Cell Copy Buttons ===
  const cellCopyBtns = document.querySelectorAll('.cell-copy-btn');
  cellCopyBtns.forEach(function(btn) {
    btn.addEventListener('click', function(e) {
      e.stopPropagation();
      const value = this.dataset.value || this.closest('td').querySelector('.cell-content').textContent;
      const column = this.dataset.column;
      
      navigator.clipboard.writeText(value).then(() => {
        this.classList.add('copied');
        this.querySelector('.copy-icon').textContent = '✓';
        
        setTimeout(() => {
          this.classList.remove('copied');
          this.querySelector('.copy-icon').textContent = '⧉';
        }, 1500);
      }).catch(err => {
        console.error('Failed to copy:', err);
      });
    });
  });


  // === Live Refresh (SSE) using PocketBase built-in /api/realtime ===
  const liveIndicator = document.getElementById('live-indicator');
  let eventSource = null;
  let currentCollection = null;
  let currentColumns = [];
  let reconnectTimeout = null;
  let isConnecting = false;

  function updateLiveStatus(message) {
    if (!liveIndicator) return;
    if (message) {
      liveIndicator.classList.add('updating');
      liveIndicator.setAttribute('title', message);
    } else {
      liveIndicator.classList.remove('updating');
      liveIndicator.setAttribute('title', 'Live streaming realtime data');
    }
  }

  function flashRow(recordId) {
    const row = document.querySelector('tr[data-id="' + recordId + '"]');
    if (row) {
      row.classList.add('row-updated');
      setTimeout(() => {
        row.classList.remove('row-updated');
      }, 2000);
    }
  }

  function flashCell(recordId, action) {
    const row = document.querySelector('tr[data-id="' + recordId + '"]');
    if (!row) return;

    if (action === 'delete') {
      row.classList.add('row-deleted');
      setTimeout(() => {
        row.classList.remove('row-deleted');
      }, 2000);
    } else {
      row.classList.add('row-updated');
      const cells = row.querySelectorAll('td[data-col]');
      cells.forEach((cell, index) => {
        setTimeout(() => {
          cell.classList.add('cell-updated');
          setTimeout(() => {
            cell.classList.remove('cell-updated');
          }, 500);
        }, index * 50);
      });
      setTimeout(() => {
        row.classList.remove('row-updated');
      }, cells.length * 50 + 500);
    }
  }

  function formatCellValue(value, column) {
    if (value === null || value === undefined) {
      return '<span class="type-nil">-</span>';
    }
    if (typeof value === 'boolean') {
      return value
        ? '<span class="type-bool-true">TRUE</span>'
        : '<span class="type-bool-false">FALSE</span>';
    }
    if (typeof value === 'string') {
      if (value.startsWith('http')) {
        return '<a href="' + value + '" target="_blank" class="type-link">link</a>';
      }
      if (value.length > 50) {
        return '<span title="' + value.replace(/"/g, '&quot;') + '">' + value.substring(0, 47) + '...</span>';
      }
      return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
    }
    if (typeof value === 'number') {
      if (value === Math.floor(value)) {
        return '<span class="type-number">' + value + '</span>';
      }
      return '<span class="type-number">' + value.toFixed(2) + '</span>';
    }
    return String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  function escapeHtml(str) {
    if (str === null || str === undefined) return '';
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function createRow(record, columns) {
    const tr = document.createElement('tr');
    tr.dataset.id = record.id;

    let html = '<td data-col="id" class="id-cell">';
    html += '<span class="id-value">' + escapeHtml(record.id) + '</span>';
    html += '<button class="inline-copy-btn" data-id="' + escapeHtml(record.id) + '" title="Copy MD/JSON">';
    html += '<span class="copy-symbol">⧉</span>';
    html += '</button>';
    html += '</td>';

    for (const col of columns) {
      if (col === 'id') continue;
      const value = record.get ? record.get(col) : record[col];
      html += '<td data-col="' + escapeHtml(col) + '">';
      html += '<span class="cell-content" data-value="' + escapeHtml(String(value)) + '">';
      html += formatCellValue(value, col);
      html += '</span> ';
      html += '<button class="cell-copy-btn" data-column="' + escapeHtml(col) + '" data-value="' + escapeHtml(String(value)) + '" title="Copy">';
      html += '<span class="copy-icon">⧉</span>';
      html += '</button>';
      html += '</td>';
    }

    tr.innerHTML = html;
    return tr;
  }

  function parseDate(val) {
    const cleaned = val.trim();
    const date = new Date(cleaned);
    return isNaN(date.getTime()) ? 0 : date.getTime();
  }

  function updateRow(record, columns) {
    let row = document.querySelector('tr[data-id="' + record.id + '"]');

    const newRow = createRow(record, columns);

    if (row) {
      row.replaceWith(newRow);
      row = newRow;
      return;
    }

    const tbody = document.querySelector('tbody');
    if (!tbody) return;

    const sortValue = currentParams.sort || '';
    const sortField = sortValue ? sortValue.replace(/^-/, '') : '';
    const sortDesc = sortValue.startsWith('-');

    if (sortField && sortField !== 'id') {
      const existingRows = Array.from(tbody.querySelectorAll('tr'));
      let inserted = false;

      for (let i = 0; i < existingRows.length; i++) {
        const existingRow = existingRows[i];
        const existingTd = existingRow.querySelector('td[data-col="' + sortField + '"]');
        const newTd = newRow.querySelector('td[data-col="' + sortField + '"]');

          if (existingTd && newTd) {
            const existingContent = existingTd.querySelector('.cell-content');
            const newContent = newTd.querySelector('.cell-content');

            const existingRaw = existingContent?.dataset?.value || '';
            const newRaw = newContent?.dataset?.value || '';

            let existingVal = existingRaw;
            let newVal = newRaw;

          if ((existingRaw.includes('T') || existingRaw.includes(' ')) && 
              (newRaw.includes('T') || newRaw.includes(' '))) {
            existingVal = parseDate(existingRaw);
            newVal = parseDate(newRaw);
          } else if (!isNaN(parseFloat(existingRaw)) && !isNaN(parseFloat(newRaw))) {
            existingVal = parseFloat(existingRaw);
            newVal = parseFloat(newRaw);
          }

          const shouldInsertBefore = sortDesc ? (newVal > existingVal) : (newVal < existingVal);

          if (shouldInsertBefore) {
            existingRow.parentNode.insertBefore(newRow, existingRow);
            inserted = true;
            break;
          }
        }
      }

      if (!inserted) {
        tbody.appendChild(newRow);
      }
    } else {
      tbody.appendChild(newRow);
    }
  }

  async function subscribeToCollection(collection, clientId) {
    try {
      const response = await fetch('/api/realtime', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          clientId: clientId,
          subscriptions: [collection + '/*'],
        }),
      });
      return response.ok;
    } catch (err) {
      console.error('Subscription failed:', err);
      return false;
    }
  }

  function connectLive() {
    // Prevent multiple simultaneous connections
    if (isConnecting || eventSource?.readyState === EventSource.CONNECTING) {
      return;
    }

    if (eventSource) {
      eventSource.close();
    }

    isConnecting = true;
    eventSource = new EventSource('/api/realtime');

    eventSource.addEventListener('open', function() {
      isConnecting = false;
      if (liveIndicator) {
        liveIndicator.classList.add('active');
        liveIndicator.setAttribute('title', 'Live streaming realtime data');
      }
    });

    eventSource.addEventListener('PB_CONNECT', async function(e) {
      const data = JSON.parse(e.data);
      const clientId = data.clientId;

      if (window.serverParams && window.serverParams.collection) {
        currentCollection = window.serverParams.collection;
        await subscribeToCollection(currentCollection, clientId);

        eventSource.addEventListener(currentCollection + '/*', async function(e) {
          try {
            const data = JSON.parse(e.data);

            if (data.action && data.record && data.record.id) {
              const statusMsg = data.action === 'delete' ? 'Record deleted' : (data.action === 'create' ? 'Record created' : 'Record updated');
              updateLiveStatus(statusMsg);

              if (data.action === 'delete') {
                const row = document.querySelector('tr[data-id="' + data.record.id + '"]');
                if (row) {
                  flashCell(data.record.id, 'delete');
                  setTimeout(() => {
                    row.remove();
                  }, 2000);
                }
              } else {
                const shouldInclude = await recordMatchesFilters(data.record.id);
                const existingRow = document.querySelector('tr[data-id="' + data.record.id + '"]');
                if (!shouldInclude) {
                  if (existingRow) {
                    flashCell(data.record.id, 'delete');
                    setTimeout(() => {
                      existingRow.remove();
                    }, 2000);
                  }
                  return;
                }

                if (currentColumns.length > 0) {
                  updateRow(data.record, currentColumns);
                  flashCell(data.record.id, 'update');
                }
              }
            }
          } catch (err) {
            console.error('Error handling realtime message:', err);
          }
        });
      }
    });

    eventSource.onerror = function() {
      isConnecting = false;
      if (liveIndicator) {
        liveIndicator.classList.remove('active');
        liveIndicator.setAttribute('title', 'Disconnected');
      }

      // Only reconnect if page is still visible
      if (!document.hidden) {
        clearTimeout(reconnectTimeout);
        reconnectTimeout = setTimeout(() => {
          connectLive();
        }, 3000);
      }
    };
  }

  // Store columns for realtime updates
  const thElements = document.querySelectorAll('th[data-col]');
  currentColumns = Array.from(thElements).map(th => th.dataset.col);

  // Auto-connect to realtime on page load
  connectLive();

  // Handle page visibility - pause SSE when hidden, reconnect when visible
  document.addEventListener('visibilitychange', function() {
    if (document.hidden) {
      // Page is hidden, close SSE connection
      if (eventSource) {
        eventSource.close();
        eventSource = null;
      }
    } else {
      // Page is visible again, reconnect
      clearTimeout(reconnectTimeout);
      connectLive();
    }
  });

  async function recordMatchesFilters(recordId) {
    if (!currentCollection) return true;
    const filterExpr = buildCombinedFilter(currentParams);
    if (!filterExpr) return true;

    const idFilter = `id="${escapeFilterValue(recordId)}"`;
    const combined = `${idFilter} && (${filterExpr})`;
    const url = new URL(`/api/collections/${currentCollection}/records`, window.location.origin);
    url.searchParams.set('filter', combined);
    url.searchParams.set('perPage', '1');
    url.searchParams.set('fields', 'id');

    try {
      const response = await fetch(url.toString(), { credentials: 'same-origin' });
      if (!response.ok) {
        throw new Error(`Filter check failed: ${response.status}`);
      }
      const data = await response.json();
      return Array.isArray(data.items) && data.items.length > 0;
    } catch (err) {
      console.error('Realtime filter check failed:', err);
      return false;
    }
  }

  // === Datastar Compatible Functions ===
  // These functions are called by Datastar's data-on:* attributes

  // Copy ID to clipboard (called from InlineCopyButton)
  window.copyId = function(recordId) {
    const text = recordId;
    navigator.clipboard.writeText(text).then(() => {
      // Visual feedback via Datastar will handle styling
      console.log('Copied:', text);
    }).catch(err => {
      console.error('Failed to copy:', err);
    });
  };

  // Search table (called from global-search input)
  window.searchTable = function(value) {
    // Update Datastar store
    if (window.Datastar) {
      window.Datastar.store().search = value;
    }
    // Debounce actual search
    clearTimeout(searchDebounce);
    searchDebounce = setTimeout(() => {
      currentParams.search = value;
      currentParams.page = 1;
      navigateWithParams(currentParams);
    }, 300);
  };

  // Clear search
  window.clearSearch = function() {
    if (window.Datastar) {
      window.Datastar.store().search = '';
    }
    searchInput.value = '';
    currentParams.search = '';
    currentParams.page = 1;
    navigateWithParams(currentParams);
  };

  // Pagination functions
  window.prevPage = function() {
    if (currentParams.page > 1) {
      currentParams.page--;
      if (window.Datastar) {
        window.Datastar.store().page = currentParams.page;
      }
      navigateWithParams(currentParams);
    }
  };

  window.nextPage = function() {
    currentParams.page++;
    if (window.Datastar) {
      window.Datastar.store().page = currentParams.page;
    }
    navigateWithParams(currentParams);
  };

  // Change per-page setting
  window.changePerPage = function(value) {
    currentParams.perPage = parseInt(value, 10);
    currentParams.page = 1;
    if (window.Datastar) {
      window.Datastar.store().perPage = currentParams.perPage;
      window.Datastar.store().page = 1;
    }
    navigateWithParams(currentParams);
  };

  // Handle realtime updates from Datastar SSE
  window.handleRealtimeUpdate = function(eventData) {
    console.log('Datastar SSE update:', eventData);
    // eventData contains the SSE message data
    // Parse and update table accordingly
    if (eventData && eventData.action && eventData.record) {
      handleRecordUpdate(eventData);
    }
  };

  let searchDebounce = null;
})();
