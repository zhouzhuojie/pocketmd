const { chromium } = require('playwright');
const http = require('http');

const BASE_URL = 'http://localhost:8090';

function httpRequest(method, path, body = null, headers = {}) {
  return new Promise((resolve, reject) => {
    const options = {
      hostname: 'localhost',
      port: 8090,
      path: path,
      method: method,
      headers: { 'Content-Type': 'application/json', ...headers }
    };

    const req = http.request(options, (res) => {
      let data = '';
      res.on('data', chunk => data += chunk);
      res.on('end', () => {
        try {
          resolve({ status: res.statusCode, data: JSON.parse(data) });
        } catch (e) {
          resolve({ status: res.statusCode, data: null });
        }
      });
    });

    req.on('error', reject);
    if (body) req.write(JSON.stringify(body));
    req.end();
  });
}

async function authenticate() {
  console.log('Authenticating as superuser...');
  const result = await httpRequest('POST', '/api/collections/_superusers/auth-with-password', {
    identity: 'test@example.com',
    password: 'please-change-me'
  });

  if (result.status !== 200) {
    throw new Error(`Auth failed with status ${result.status}. Superuser may not exist. Run 'mise run dev' first to seed data.`);
  }

  console.log('Authenticated successfully');
  return result.data.token;
}

async function createRecord(token, title) {
  console.log(`Creating record: ${title}`);
  const result = await httpRequest('POST', '/api/collections/posts/records', {
    title: title,
    author: 'test@example.com',
    views: Math.floor(Math.random() * 10000),
    class: 'A',
    verified: true
  }, { 'Authorization': token });

  if (result.status !== 200) {
    throw new Error(`Create failed with status ${result.status}`);
  }

  console.log(`Created record: ${result.data.id}`);
  return result.data.id;
}

async function updateRecord(token, id, newTitle) {
  console.log(`Updating record: ${id} with title: ${newTitle}`);
  const result = await httpRequest('PATCH', `/api/collections/posts/records/${id}`, {
    title: newTitle,
    views: 99999
  }, { 'Authorization': token });

  if (result.status !== 200) {
    throw new Error(`Update failed with status ${result.status}`);
  }

  console.log(`Updated record: ${id}`);
}

async function deleteRecord(token, id) {
  console.log(`Deleting record: ${id}`);
  const result = await httpRequest('DELETE', `/api/collections/posts/records/${id}`, null, { 'Authorization': token });

  if (result.status !== 204 && result.status !== 200) {
    throw new Error(`Delete failed with status ${result.status}`);
  }

  console.log(`Deleted record: ${id}`);
}

async function runSmokeTests(page, consoleMessages, consoleErrors) {
  console.log('Testing PocketMD Datastar Migration...\n');

  // Test 1: Landing page loads
  console.log('1. Testing landing page...');
  await page.goto(`${BASE_URL}/pocketmd/`, { waitUntil: 'domcontentloaded' });
  const title = await page.title();
  console.log(`   Title: ${title}`);

  // Test 2: Navigate to posts collection
  console.log('\n2. Testing posts collection page...');
  await page.goto(`${BASE_URL}/pocketmd/posts?debug=1`, { waitUntil: 'domcontentloaded' });
  const postsTitle = await page.title();
  console.log(`   Title: ${postsTitle}`);

  // Check for Datastar attributes
  const dataStore = await page.$('[data-store]');
  console.log(`   data-store attribute: ${dataStore ? 'Present' : 'MISSING'}`);

  const dataSse = await page.$('[data-sse]');
  console.log(`   data-sse attribute: ${dataSse ? 'Present' : 'MISSING'}`);

  const datastarScript = await page.$('script[src*="datastar"]');
  console.log(`   Datastar script: ${datastarScript ? 'Present' : 'MISSING'}`);

  // Test 3: Check table renders
  console.log('\n3. Checking table renders...');
  const tableRows = await page.$$('tbody tr');
  console.log(`   Table rows: ${tableRows.length}`);

  // Test 4: Check search input
  console.log('\n4. Checking search input...');
  const searchInput = await page.$('#global-search');
  console.log(`   Search input: ${searchInput ? 'Present' : 'MISSING'}`);

  const searchDataModel = await page.$('#global-search[data-model]');
  console.log(`   Search has data-model: ${searchDataModel ? 'Yes' : 'No'}`);

  // Test 5: Check pagination
  console.log('\n5. Checking pagination...');
  const prevBtn = await page.$('#prev-btn');
  const nextBtn = await page.$('#next-btn');
  console.log(`   Prev button: ${prevBtn ? 'Present' : 'MISSING'}`);
  console.log(`   Next button: ${nextBtn ? 'Present' : 'MISSING'}`);

  // Test 6: Check filter input
  console.log('\n6. Checking filter input...');
  const filterInput = await page.$('#filter-input');
  console.log(`   Filter input: ${filterInput ? 'Present' : 'MISSING'}`);

  // Test 7: Test search functionality
  console.log('\n7. Testing search...');
  await page.fill('#global-search', 'test');
  await page.press('#global-search', 'Enter');
  await page.waitForLoadState('load');
  const currentUrl = page.url();
  console.log(`   URL after search: ${currentUrl}`);
  const hasSearchParam = currentUrl.includes('search=test');
  console.log(`   URL has search param: ${hasSearchParam ? 'Yes' : 'No'}`);
  if (!hasSearchParam) {
    throw new Error('Search did not update URL with search param');
  }

  // Test 8: Test filter functionality
  console.log('\n8. Testing filter...');
  await page.fill('#filter-input', 'views > 10');
  await page.press('#filter-input', 'Enter');
  await page.waitForLoadState('load');
  const filterUrl = page.url();
  console.log(`   URL after filter: ${filterUrl}`);
  const hasFilterParam = filterUrl.includes('filter=views');
  console.log(`   URL has filter param: ${hasFilterParam ? 'Yes' : 'No'}`);
  if (!hasFilterParam) {
    throw new Error('Filter did not update URL with filter param');
  }

  // Test 9: Test pagination
  console.log('\n9. Testing pagination...');
  await page.goto(`${BASE_URL}/pocketmd/posts?per_page=50&page=1&debug=1`, { waitUntil: 'domcontentloaded' });
  const perPageSelect = await page.$('#per-page-select');
  const perPageValue = await perPageSelect.inputValue();
  console.log(`   Per-page value: ${perPageValue}`);

  // Test pagination - click next
  console.log('\n10. Testing next/prev page...');
  let pageInfo = await page.textContent('.page-info');
  console.log(`   Initial page info: "${pageInfo}"`);

  await page.click('#next-btn');
  await page.waitForLoadState('load');
  pageInfo = await page.textContent('.page-info');
  console.log(`   After next click, page info: "${pageInfo}"`);
  console.log(`   URL: ${page.url()}`);

  await page.click('#prev-btn');
  await page.waitForLoadState('load');
  pageInfo = await page.textContent('.page-info');
  console.log(`   After prev click, page info: "${pageInfo}"`);

  // Test 11: Change per-page
  console.log('\n11. Testing per-page change...');
  const perPageChange = page.selectOption('#per-page-select', '100');
  try {
    await Promise.all([
      page.waitForURL(/per_page=100/, { waitUntil: 'load' }),
      perPageChange,
    ]);
  } catch (error) {
    await perPageChange;
  }
  await page.waitForLoadState('load');
  await page.waitForFunction(() => {
    const select = document.querySelector('#per-page-select');
    return select && select.value === '100';
  });
  const newPerPageValue = await page.inputValue('#per-page-select');
  console.log(`   Per-page after change: ${newPerPageValue}`);
  const rows = await page.locator('tbody tr').count();
  console.log(`   Row count after per-page change: ${rows}`);

  // Test 12: Check for inline copy buttons
  console.log('\n12. Checking inline copy buttons...');
  const inlineCopyBtns = await page.$$('.inline-copy-btn');
  console.log(`   Inline copy buttons: ${inlineCopyBtns.length}`);

  // Test 13: Check for cell copy buttons
  const cellCopyBtns = await page.$$('.cell-copy-btn');
  console.log(`   Cell copy buttons: ${cellCopyBtns.length}`);

  console.log('\n=== Console Errors ===');
  if (consoleErrors.length === 0) {
    console.log('No console errors detected!');
  } else {
    consoleErrors.forEach(err => {
      console.log(`ERROR: ${err.text}`);
      if (err.location) {
        console.log(`  Location: ${JSON.stringify(err.location)}`);
      }
      if (err.stack) {
        console.log(`  Stack: ${err.stack}`);
      }
    });
  }

  console.log('\n=== Console Messages ===');
  consoleMessages.forEach(msg => {
    if (msg.type !== 'log' || msg.text.includes('Datastar') || msg.text.includes('SSE')) {
      console.log(`[${msg.type}] ${msg.text}`);
      if (msg.location) {
        console.log(`  Location: ${JSON.stringify(msg.location)}`);
      }
    }
  });

  console.log('\n=== Test Summary ===');
  console.log(`Total console messages: ${consoleMessages.length}`);
  console.log(`Total console errors: ${consoleErrors.length}`);

  return consoleErrors.length === 0;
}

async function runRealtimeTests(page, token) {
  console.log('\n=== Real-time E2E Test ===\n');

  // Step 1: Open the posts page
  const searchTerm = 'topicA-' + Date.now();
  console.log(`1. Opening posts page with search=${searchTerm}...`);
  await page.goto(`${BASE_URL}/pocketmd/posts?search=${encodeURIComponent(searchTerm)}&debug=1`, { waitUntil: 'domcontentloaded' });

  // Wait for SSE connection
  console.log('2. Waiting for SSE connection (3s)...');
  await page.waitForTimeout(3000);

  // Check live indicator
  const hasSseAttr = await page.evaluate(() => {
    const el = document.getElementById('live-indicator');
    return el ? el.hasAttribute('data-sse') : false;
  });
  console.log(`   Live indicator has data-sse: ${hasSseAttr}`);

  if (!hasSseAttr) {
    console.log('WARNING: data-sse attribute missing - SSE may not be configured');
  }

  // Get initial table state
  const initialRows = await page.$$('tbody tr');
  const initialRowCount = initialRows.length;
  console.log(`   Initial table rows: ${initialRowCount}`);

  // Get the current page number
  let currentPage = await page.textContent('.page-info');
  console.log(`   Current page: ${currentPage}`);

  // Step 3: Create a matching record via API
  console.log('\n3. Creating matching record via API...');
  const testTitle = `${searchTerm} E2E REALTIME TEST`;
  const recordId = await createRecord(token, testTitle);
  console.log(`   Record ID: ${recordId}`);

  // Wait for SSE event to propagate and UI to update
  console.log('4. Waiting for SSE event and UI update (4s)...');
  await page.waitForTimeout(4000);

  // Check if new record appears in table
  const newRows = await page.$$('tbody tr');
  console.log(`   Table rows after create: ${newRows.length}`);

  // Look for the new record in the table
  const recordInTable = await page.evaluate((id) => {
    return !!document.querySelector(`tr[data-id="${id}"]`);
  }, recordId);
  console.log(`   Record ${recordId} in table: ${recordInTable}`);

  // Step 4: Create a non-matching record (should not appear)
  console.log('\n5. Creating non-matching record via API...');
  const nonMatchingTitle = 'topicB-' + Date.now();
  const nonMatchingId = await createRecord(token, nonMatchingTitle);
  console.log(`   Non-matching Record ID: ${nonMatchingId}`);

  console.log('6. Waiting for SSE event and UI update (3s)...');
  await page.waitForTimeout(3000);

  const nonMatchingInTable = await page.evaluate((id) => {
    return !!document.querySelector(`tr[data-id="${id}"]`);
  }, nonMatchingId);
  console.log(`   Non-matching record ${nonMatchingId} in table: ${nonMatchingInTable}`);

  // Step 5: Update the matching record
  console.log('\n7. Updating record via API...');
  const updatedTitle = `${searchTerm} E2E UPDATED TEST`;
  await updateRecord(token, recordId, updatedTitle);

  console.log('8. Waiting for update SSE event (3s)...');
  await page.waitForTimeout(3000);

  // Check if the title was updated in the table
  const titleInTable = await page.evaluate((id) => {
    const row = document.querySelector(`tr[data-id="${id}"]`);
    if (!row) return null;
    const titleTd = row.querySelector('td[data-col="title"]');
    return titleTd ? titleTd.textContent : null;
  }, recordId);
  console.log(`   Title in table after update: ${titleInTable?.substring(0, 30)}...`);

  // Step 6: Delete the record
  console.log('\n9. Deleting record via API...');
  await deleteRecord(token, recordId);

  console.log('10. Waiting for delete SSE event (3s)...');
  await page.waitForTimeout(3000);

  // Check if record is removed from table
  const recordStillInTable = await page.evaluate((id) => {
    return !!document.querySelector(`tr[data-id="${id}"]`);
  }, recordId);
  console.log(`   Record still in table after delete: ${recordStillInTable}`);

  // Cleanup non-matching record
  console.log('\n11. Cleaning up non-matching record...');
  await deleteRecord(token, nonMatchingId);

  // Summary
  console.log('\n=== SUMMARY ===');
  console.log(`Live indicator has data-sse: ${hasSseAttr ? 'YES' : 'NO'}`);
  console.log(`Record appeared after CREATE: ${recordInTable ? 'YES' : 'NO'}`);
  console.log(`Non-matching record stayed hidden: ${!nonMatchingInTable ? 'YES' : 'NO'}`);
  console.log(`Title updated after UPDATE: ${titleInTable?.includes('E2E UPDATED') ? 'YES' : 'PARTIAL/NO'}`);
  console.log(`Record removed after DELETE: ${!recordStillInTable ? 'YES' : 'NO'}`);

  const success = hasSseAttr && recordInTable && !nonMatchingInTable && titleInTable?.includes('E2E UPDATED') && !recordStillInTable;
  console.log(`\n=== TEST ${success ? 'PASSED' : 'FAILED'} ===`);

  return success;
}

async function checkServer() {
  return new Promise((resolve) => {
    const req = http.request({
      hostname: 'localhost',
      port: 8090,
      path: '/pocketmd/posts',
      method: 'GET',
      timeout: 2000
    }, (res) => {
      resolve(res.statusCode === 200);
    });
    req.on('error', () => resolve(false));
    req.on('timeout', () => resolve(false));
    req.end();
  });
}

async function main() {
  console.log('Checking if dev server is running...');
  const serverRunning = await checkServer();

  if (!serverRunning) {
    console.log('Dev server not running! Please run "mise run dev" in a separate terminal.');
    console.log('Then run this test again.');
    process.exit(1);
  }

  console.log('Dev server is running. Starting E2E test...\n');

  let browser;

  try {
    const token = await authenticate();

    browser = await chromium.launch({ headless: true });
    const context = await browser.newContext();
    const page = await context.newPage();

    const consoleMessages = [];
    const consoleErrors = [];

    page.on('console', msg => {
      const text = msg.text();
      const location = msg.location();
      consoleMessages.push({ type: msg.type(), text, location });
      if (msg.type() === 'error') {
        consoleErrors.push({ text, location });
      }
    });

    page.on('pageerror', error => {
      consoleErrors.push({ text: error.message, stack: error.stack });
    });

    const smokeOk = await runSmokeTests(page, consoleMessages, consoleErrors);
    const realtimeOk = await runRealtimeTests(page, token);

    await browser.close();
    process.exit(smokeOk && realtimeOk ? 0 : 1);
  } catch (error) {
    console.error('Test failed:', error.message);
    if (browser) await browser.close();
    process.exit(1);
  }
}

main();
