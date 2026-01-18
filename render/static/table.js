(function () {
  // === Helper Functions ===
  const debugEnabled = new URLSearchParams(window.location.search).has('debug');

  function debugLog() {
    if (!debugEnabled) return;
    console.log.apply(console, arguments);
  }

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
    const searchFilter = buildSearchFilter(params.search, params.searchableFields);
    const explicitFilter = (params.filter || '').trim();
    if (searchFilter && explicitFilter) {
      return `${searchFilter} && (${explicitFilter})`;
    }
    return searchFilter || explicitFilter || '';
  }

  function parseRowHtml(html) {
    const template = document.createElement('template');
    template.innerHTML = html.trim();
    return template.content.firstElementChild;
  }

  function escapeRegex(str) {
    return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function highlightSearch(term) {
    if (!term) return;
    const cells = document.querySelectorAll('tbody td');
    const regex = new RegExp(`(${escapeRegex(term)})`, 'gi');

    cells.forEach(cell => {
      if (cell.querySelector('a, span.type-id, span.type-number, span.type-bool-true, span.type-bool-false')) return;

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

  function openSidePanel(title, curlMd, curlJson, md, json) {
    const sidePanelTitle = document.getElementById('side-panel-title');
    const curlMdCode = document.getElementById('curl-md-code');
    const curlJsonCode = document.getElementById('curl-json-code');
    const mdResult = document.getElementById('md-result');
    const jsonResult = document.getElementById('json-result');
    const sidePanel = document.getElementById('side-panel');
    const sidePanelOverlay = document.getElementById('side-panel-overlay');

    window.currentRecordData = { curlMd, curlJson, md, json };
    if (sidePanelTitle) sidePanelTitle.textContent = title || 'Record Details';
    if (curlMdCode) curlMdCode.textContent = curlMd || '';
    if (curlJsonCode) curlJsonCode.textContent = curlJson || '';
    if (mdResult) mdResult.textContent = md || '';
    if (jsonResult) jsonResult.textContent = json || '';

    if (sidePanel) sidePanel.classList.add('open');
    if (sidePanelOverlay) sidePanelOverlay.classList.add('open');
    document.body.style.overflow = 'hidden';
  }

  function closeSidePanel() {
    const sidePanel = document.getElementById('side-panel');
    const sidePanelOverlay = document.getElementById('side-panel-overlay');

    if (sidePanel) sidePanel.classList.remove('open');
    if (sidePanelOverlay) sidePanelOverlay.classList.remove('open');
    document.body.style.overflow = '';
  }

  function copyWithFeedback(btn, text) {
    if (!text) return;
    navigator.clipboard.writeText(text).then(() => {
      const originalText = btn.textContent;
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

  function navigateWithParams(params) {
    const url = new URL(window.location);
    const clearParams = ['search', 'filter', 'sort', 'page', 'per_page'];
    clearParams.forEach(param => url.searchParams.delete(param));

    const trimmed = (params.search || '').trim();
    if (trimmed) url.searchParams.set('search', trimmed);

    const filterTrimmed = (params.filter || '').trim();
    if (filterTrimmed) url.searchParams.set('filter', filterTrimmed);

    const sortTrimmed = (params.sort || '').trim();
    if (sortTrimmed) url.searchParams.set('sort', sortTrimmed);

    if (params.page > 1) url.searchParams.set('page', String(params.page));
    if (params.perPage !== 50) url.searchParams.set('per_page', String(params.perPage));

    window.location.href = url.toString();
  }

  function applyParamAndNavigate(key, value) {
    if (!window.serverParams) return;
    window.serverParams[key] = value;
    window.serverParams.page = 1;
    navigateWithParams(window.serverParams);
  }

  function updateLiveStatus(message) {
    const liveIndicator = document.getElementById('live-indicator');
    if (!liveIndicator) return;
    if (message) {
      liveIndicator.classList.add('updating');
      liveIndicator.setAttribute('title', message);
      setTimeout(() => {
        liveIndicator.classList.remove('updating');
        liveIndicator.setAttribute('title', 'Live streaming realtime data');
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

  // === Global Functions (Datastar compatible) ===
  // Note: Datastar doesn't expose a global window.Datastar - it uses ES module exports
  // The data-store and data-* attributes work via Datastar's reactive system

  window.copyId = function (recordId) {
    navigator.clipboard.writeText(recordId).then(() => {
      console.log('Copied:', recordId);
    }).catch(err => {
      console.error('Failed to copy:', err);
    });
  };

  window.openRecordPanel = function (recordId) {
    const baseUrl = window.location.origin + window.location.pathname;
    const recordUrl = baseUrl + '/' + recordId;

    const mdCurl = `curl -H "Accept: text/markdown" "${recordUrl}"`;
    const jsonCurl = `curl -H "Accept: application/json" "${recordUrl}"`;

    openSidePanel('Record: ' + recordId, mdCurl, jsonCurl, 'Loading...', 'Loading...');

    fetch(recordUrl, {
      headers: { 'Accept': 'text/markdown' }
    })
      .then(response => response.text())
      .then(content => {
        window.currentRecordData.md = content;
        const mdResult = document.getElementById('md-result');
        if (mdResult) mdResult.textContent = content;
      })
      .catch(err => {
        const mdResult = document.getElementById('md-result');
        if (mdResult) mdResult.textContent = 'Error: ' + err.message;
      });

    fetch(recordUrl, {
      headers: { 'Accept': 'application/json' }
    })
      .then(response => {
        if (!response.ok) {
          throw new Error('Request failed (' + response.status + ')');
        }
        const contentType = response.headers.get('content-type') || '';
        if (!contentType.includes('application/json')) {
          return response.text().then(text => {
            throw new Error('Expected JSON but got ' + contentType);
          });
        }
        return response.json();
      })
      .then(data => {
        window.currentRecordData.json = JSON.stringify(data, null, 2);
        const jsonResult = document.getElementById('json-result');
        if (jsonResult) jsonResult.textContent = window.currentRecordData.json;
      })
      .catch(err => {
        const jsonResult = document.getElementById('json-result');
        if (jsonResult) jsonResult.textContent = 'Error: ' + err.message;
      });
  };

  window.searchTable = function (value) {
    if (window.serverParams) {
      window.serverParams.search = value;
      window.serverParams.page = 1;
      navigateWithParams(window.serverParams);
    }
  };

  window.filterTable = function (value) {
    if (window.serverParams) {
      window.serverParams.filter = value;
      window.serverParams.page = 1;
      navigateWithParams(window.serverParams);
    }
  };

  window.clearSearch = function () {
    const searchInput = document.getElementById('global-search');
    if (searchInput) searchInput.value = '';
    if (window.serverParams) {
      window.serverParams.search = '';
      window.serverParams.page = 1;
      navigateWithParams(window.serverParams);
    }
  };

  window.prevPage = function () {
    if (window.serverParams && window.serverParams.page > 1) {
      window.serverParams.page--;
      updatePageInfo(window.serverParams.page);
      navigateWithParams(window.serverParams);
    }
  };

  window.nextPage = function () {
    if (window.serverParams) {
      window.serverParams.page++;
      updatePageInfo(window.serverParams.page);
      navigateWithParams(window.serverParams);
    }
  };

  window.changePerPage = function (value) {
    if (window.serverParams) {
      const perPage = parseInt(value, 10);
      if (!isNaN(perPage) && perPage > 0) {
        window.serverParams.perPage = perPage;
        window.serverParams.page = 1;
        updatePageInfo(1);
        navigateWithParams(window.serverParams);
      }
    }
  };

  // Update page info display
  function updatePageInfo(pageNum) {
    const pageInfo = document.querySelector('.page-info');
    if (pageInfo) {
      pageInfo.textContent = String(pageNum);
    }
  }

  window.handleRealtimeUpdate = function (eventData) {
    debugLog('Datastar SSE update:', eventData);

    if (eventData && eventData.action && eventData.record) {
      const { action, record } = eventData;
      const tbody = document.querySelector('tbody');

      if (action === 'delete') {
        const row = document.querySelector('tr[data-id="' + record.id + '"]');
        if (row) {
          flashCell(record.id, 'delete');
          setTimeout(() => {
            row.remove();
          }, 2000);
        }
        updateLiveStatus('Record deleted');
        return;
      } else if (!tbody) {
        return;
      }

      const targetAction = action === 'create' ? 'create' : 'update';

      const applyRowUpdate = function (rowHtml) {
        const newRow = parseRowHtml(rowHtml);
        if (!newRow) return;

        const existingRow = document.querySelector('tr[data-id="' + record.id + '"]');
        if (existingRow) {
          existingRow.replaceWith(newRow);
        } else {
          const firstRow = tbody.querySelector('tr');
          if (firstRow) {
            tbody.insertBefore(newRow, firstRow);
          } else {
            tbody.appendChild(newRow);
          }
        }

        bindCellCopyButtons(newRow);
        flashCell(record.id, targetAction);
        updateLiveStatus(targetAction === 'create' ? 'Record created' : 'Record updated');
      };

      if (eventData.rowHtml) {
        applyRowUpdate(eventData.rowHtml);
      } else {
        console.warn('SSE: Missing rowHtml payload, skipping row update');
      }
    }
  };

  function bindCellCopyButtons(root) {
    if (!root) return;

    const cellCopyBtns = root.querySelectorAll('.cell-copy-btn');
    cellCopyBtns.forEach(function (btn) {
      btn.addEventListener('click', function (e) {
        e.stopPropagation();
        const value = this.dataset.value || this.closest('td').querySelector('.cell-content').textContent;

        navigator.clipboard.writeText(value).then(() => {
          this.classList.add('copied');
          const icon = this.querySelector('.copy-icon');
          if (icon) icon.textContent = '✓';

          setTimeout(() => {
            this.classList.remove('copied');
            if (icon) icon.textContent = '⧉';
          }, 1500);
        }).catch(err => {
          console.error('Failed to copy:', err);
        });
      });
    });
  }


  // === DOM Ready - Initialize Event Handlers ===

  document.addEventListener('DOMContentLoaded', function () {
    const searchInput = document.getElementById('global-search');
    const filterInput = document.getElementById('filter-input');
    const syntaxDropdown = document.getElementById('syntax-dropdown');
    const syntaxToggle = document.getElementById('syntax-toggle');
    const syntaxBtns = document.querySelectorAll('.syntax-btn');
    const table = document.getElementById('data');
    const headers = table ? table.querySelectorAll('th') : [];
    let currentSort = '';

    // === Initialize Filter Input ===
    if (filterInput && window.serverParams && window.serverParams.filter) {
      filterInput.value = window.serverParams.filter;
    }

    // === Search/Filter Enter Handling (fallback if Datastar bindings don't fire) ===
    if (searchInput) {
      searchInput.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') {
          window.searchTable(searchInput.value);
        }
      });
    }
    if (filterInput) {
      filterInput.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') {
          window.filterTable(filterInput.value);
        }
      });
    }

    // === Syntax Dropdown ===
    if (syntaxToggle && syntaxDropdown) {
      syntaxToggle.addEventListener('click', function (e) {
        e.stopPropagation();
        syntaxDropdown.classList.toggle('open');
      });

      syntaxBtns.forEach(function (btn) {
        btn.addEventListener('click', function () {
          var filter = btn.getAttribute('data-filter');
          if (filterInput) filterInput.value = filter;
          applyParamAndNavigate('filter', filter);
        });
      });
    }

    // Close dropdown when clicking outside
    document.addEventListener('click', function (e) {
      if (syntaxDropdown && !syntaxDropdown.contains(e.target)) {
        syntaxDropdown.classList.remove('open');
      }
    });

    // === Column Sort ===
    headers.forEach(function (th) {
      th.addEventListener('click', function () {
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

        currentSort = newSort;
        applySortIndicator();
        applyParamAndNavigate('sort', newSort);
      });
    });

    // Apply sort indicator
    function applySortIndicator() {
      headers.forEach(function (th) {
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

    // === Keyboard Shortcuts ===
    document.addEventListener('keydown', function (e) {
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
    });

    // Initialize sort indicator
    if (window.serverParams && window.serverParams.sort) {
      currentSort = window.serverParams.sort;
    }
    applySortIndicator();

    // Initialize page info from server params
    if (window.serverParams && window.serverParams.page) {
      updatePageInfo(window.serverParams.page);
    }

    // === Per Page Select ===
    const perPageSelect = document.getElementById('per-page-select');
    if (perPageSelect) {
      perPageSelect.addEventListener('change', function () {
        window.changePerPage(this.value);
      });
    }

    // === Focus Restoration ===
    if (window.serverParams && window.serverParams.search && searchInput) {
      searchInput.focus();
      const len = searchInput.value.length;
      searchInput.setSelectionRange(len, len);
    } else if (window.serverParams && window.serverParams.filter && filterInput) {
      filterInput.focus();
      const len = filterInput.value.length;
      filterInput.setSelectionRange(len, len);
    }

    // === Search Highlighting ===
    if (window.serverParams && window.serverParams.search) {
      highlightSearch(window.serverParams.search);
    }

    // === Side Panel ===
    const sidePanelClose = document.getElementById('side-panel-close');
    const sidePanelOverlay = document.getElementById('side-panel-overlay');
    const copyCurlMd = document.getElementById('copy-curl-md');
    const copyCurlJson = document.getElementById('copy-curl-json');
    const copyMdResult = document.getElementById('copy-md-result');
    const copyJsonResult = document.getElementById('copy-json-result');

    if (sidePanelClose) {
      sidePanelClose.addEventListener('click', closeSidePanel);
    }
    if (sidePanelOverlay) {
      sidePanelOverlay.addEventListener('click', closeSidePanel);
    }

    // Close on Escape key
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') {
        const sidePanel = document.getElementById('side-panel');
        if (sidePanel && sidePanel.classList.contains('open')) {
          closeSidePanel();
        }
      }
    });

    if (copyCurlMd) {
      copyCurlMd.addEventListener('click', function () {
        const curlMdCode = document.getElementById('curl-md-code');
        copyWithFeedback(copyCurlMd, curlMdCode.textContent);
      });
    }

    if (copyCurlJson) {
      copyCurlJson.addEventListener('click', function () {
        const curlJsonCode = document.getElementById('curl-json-code');
        copyWithFeedback(copyCurlJson, curlJsonCode.textContent);
      });
    }

    if (copyMdResult) {
      copyMdResult.addEventListener('click', function () {
        const mdResult = document.getElementById('md-result');
        copyWithFeedback(copyMdResult, mdResult.textContent);
      });
    }

    if (copyJsonResult) {
      copyJsonResult.addEventListener('click', function () {
        const jsonResult = document.getElementById('json-result');
        copyWithFeedback(copyJsonResult, jsonResult.textContent);
      });
    }

    // === Copy cURL Button ===
    const copyCurlBtn = document.getElementById('copy-curl-btn');
    if (copyCurlBtn) {
      copyCurlBtn.addEventListener('click', function () {
        const url = new URL(window.location);
        const curlMd = `curl -H "Accept: text/markdown" "${url.href}"`;
        const curlJson = `curl -H "Accept: application/json" "${url.href}"`;

        openSidePanel('Collection Markdown', curlMd, curlJson, 'Loading...', 'Loading...');

        fetch(url.href, {
          headers: { 'Accept': 'text/markdown' }
        })
          .then(response => response.text())
          .then(markdown => {
            window.currentRecordData.md = markdown;
            const mdResult = document.getElementById('md-result');
            if (mdResult) mdResult.textContent = markdown;
          })
          .catch(err => {
            const mdResult = document.getElementById('md-result');
            if (mdResult) mdResult.textContent = 'Error fetching markdown: ' + err.message;
          });

        fetch(url.href, {
          headers: { 'Accept': 'application/json' }
        })
          .then(response => {
            if (!response.ok) {
              throw new Error('Request failed (' + response.status + ')');
            }
            const contentType = response.headers.get('content-type') || '';
            if (!contentType.includes('application/json')) {
              return response.text().then(text => {
                throw new Error('Expected JSON but got ' + contentType);
              });
            }
            return response.json();
          })
          .then(data => {
            window.currentRecordData.json = JSON.stringify(data, null, 2);
            const jsonResult = document.getElementById('json-result');
            if (jsonResult) jsonResult.textContent = window.currentRecordData.json;
          })
          .catch(err => {
            const jsonResult = document.getElementById('json-result');
            if (jsonResult) jsonResult.textContent = 'Error fetching JSON: ' + err.message;
          });
      });
    }

    bindCellCopyButtons(document);

    // === SSE Connection (Manual since Datastar ES module doesn't auto-init) ===
    const liveIndicator = document.getElementById('live-indicator');
    let eventSource = null;
    let reconnectTimeout = null;
    let reconnectAttempts = 0;
    const maxReconnectAttempts = 5;

    function connectSSE() {
      if (!liveIndicator) return;
      
      const dataSse = liveIndicator.getAttribute('data-sse');
      if (!dataSse) {
        console.warn('SSE: No data-sse attribute found');
        return;
      }
      
      // Get collection from serverParams
      const collection = window.serverParams?.collection;
      if (!collection) {
        console.warn('SSE: No collection in serverParams');
        return;
      }
      
      const sseUrl = dataSse;
    debugLog('SSE: Connecting to', sseUrl);
      
      try {
        eventSource = new EventSource(sseUrl);
        
        eventSource.onopen = function() {
          debugLog('SSE: Connected successfully');
          liveIndicator.classList.add('active');
          liveIndicator.setAttribute('title', 'Connected - receiving live updates');
          reconnectAttempts = 0;
        };
        
        eventSource.onerror = function(e) {
          debugLog('SSE: Connection error', e);
          liveIndicator.classList.remove('active');
          liveIndicator.setAttribute('title', 'Disconnected - reconnecting...');
          
          // Clean up and reconnect
          if (eventSource) {
            eventSource.close();
            eventSource = null;
          }
          
          // Reconnect after delay with exponential backoff
          if (reconnectAttempts < maxReconnectAttempts) {
            reconnectAttempts++;
            const delay = Math.min(1000 * Math.pow(2, reconnectAttempts), 30000);
            debugLog('SSE: Reconnecting in', delay, 'ms (attempt', reconnectAttempts, ')');
            clearTimeout(reconnectTimeout);
            reconnectTimeout = setTimeout(connectSSE, delay);
          } else {
            console.error('SSE: Max reconnection attempts reached');
            liveIndicator.setAttribute('title', 'Connection failed - please refresh');
          }
        };
        
        // Handle all messages (fallback)
        eventSource.onmessage = function(e) {
          debugLog('SSE: Received message event:', e.data);
          try {
            const data = JSON.parse(e.data);
            handleSSEEvent(data);
          } catch (err) {
            console.error('SSE: Failed to parse message:', err);
          }
        };
        
        // Listen for collection-specific events (e.g., "posts/*")
        const eventName = collection + '/*';
        eventSource.addEventListener(eventName, function(e) {
          debugLog('SSE: Received', eventName, 'event:', e.data);
          try {
            const data = JSON.parse(e.data);
            handleSSEEvent(data);
          } catch (err) {
            console.error('SSE: Failed to parse event:', err);
          }
        });
        
        // Also listen for "message" event type
        eventSource.addEventListener('message', function(e) {
          // Skip if it was already handled by the specific event listener
          if (e.event !== '' && e.event !== 'message') return;
          debugLog('SSE: Received generic message:', e.data);
          try {
            const data = JSON.parse(e.data);
            handleSSEEvent(data);
          } catch (err) {
            // Ignore parse errors for non-JSON messages
          }
        });
        
      } catch (err) {
        console.error('SSE: Connection error:', err);
      }
    }

    function disconnectSSE() {
      if (eventSource) {
        eventSource.close();
        eventSource = null;
      }
      if (reconnectTimeout) {
        clearTimeout(reconnectTimeout);
        reconnectTimeout = null;
      }
    }
    
    // Central event handler
    function handleSSEEvent(data) {
      debugLog('SSE: Handling event:', data);
      if (data.action && data.record) {
        window.handleRealtimeUpdate(data);
      }
    }
    
    // Start SSE connection after a short delay to ensure page is ready
    setTimeout(connectSSE, 500);

    // Ensure SSE disconnects on navigation/unload
    window.addEventListener('pagehide', disconnectSSE);
    window.addEventListener('beforeunload', disconnectSSE);
  });
})();
