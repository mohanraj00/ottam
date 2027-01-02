// The example page in a headless browser with no network, in real time. OTTAM_PAGE names the output of make_page.py, and
// OTTAM_BROWSER can name Chrome or Chromium.
import assert from 'node:assert/strict';
import {existsSync, readFileSync} from 'node:fs';
import {delimiter, join} from 'node:path';
import {test} from 'node:test';
import {evaluatePage, withPage} from './browser.mjs';

function findBrowser() {
  const names = ['google-chrome', 'google-chrome-stable', 'chromium', 'chromium-browser'];
  const paths = process.env.PATH.split(delimiter).flatMap((folder) => names.map((name) => join(folder, name)));
  const found = [process.env.OTTAM_BROWSER, ...paths, '/opt/pw-browsers/chromium', '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome']
    .find((path) => path && existsSync(path));
  assert.ok(found, 'no browser: set OTTAM_BROWSER to Chrome or Chromium');
  return found;
}

// The driver does what a person does: it types, it presses and it reads the text of the page. The page writes its message and
// then its steps, and the driver reads the two when the steps are there.
const DRIVER = `(async () => {
  const at = (id) => document.getElementById(id);
  const seen = [];
  const requests = [];
  document.addEventListener('securitypolicyviolation', (event) => requests.push(event.blockedURI));
  async function until(check, name) {
    const end = Date.now() + 60000;
    while (!check()) {
      if (Date.now() > end) {
        throw new Error('no end of the wait for ' + name + ': ' + at('message').textContent);
      }
      await new Promise((done) => setTimeout(done, 5));
    }
  }
  async function press(find) {
    let changed = false;
    const observer = new MutationObserver(() => { changed = true; });
    observer.observe(at('steps'), {childList: true});
    find().click();
    await until(() => changed, 'the steps');
    observer.disconnect();
    seen.push([at('message').textContent, [...document.querySelectorAll('#steps button')].map((b) => b.dataset.step)]);
  }
  await until(() => at('message').textContent !== 'The page starts.', 'the start');
  seen.push([at('message').textContent, []]);
  at('card').value = 'X';
  await press(() => at('save'));
  at('card').value = 'LIB0042';
  await press(() => at('save'));
  await press(() => document.querySelector('[data-step=renew-loan]'));
  await press(() => document.querySelector('[data-step=renew-loan]'));
  return {seen, requests, entries: performance.getEntriesByType('resource').length, stored: {local: localStorage.length,
    session: sessionStorage.length, cookie: document.cookie, databases: (await indexedDB.databases()).length,
    address: location.search + location.hash}};
})()`;

test('the library desk page does four turns, makes no request and stores nothing', async () => {
  const {value} = await evaluatePage(findBrowser(), process.env.OTTAM_PAGE, DRIVER);
  const steps = ['renew-loan', 'reserve-book'];
  assert.deepEqual(value.seen, [
    ['Ready.', []],
    // The card number has 6 or more bytes, so the gate refuses it. The branch alone does not meet member-known.
    ['Not saved: member.card_number (out-of-range).', []],
    ['Saved.', steps],
    ['Renew a loan: started.', steps],
    ['Renew a loan: refused (task-active).', steps],
  ]);
  assert.deepEqual(value.stored, {local: 0, session: 0, cookie: '', databases: 0, address: ''});
  assert.deepEqual([value.requests, value.entries], [[], 0]);
});

// What the page shows, and each place where a browser can keep data for a page. Cache Storage and the service workers need an
// HTTPS address.
const KEPT = `(async () => ({
  message: document.getElementById('message').textContent, steps: document.getElementById('steps').textContent,
  card: document.getElementById('card').value, branch: document.getElementById('branch').value,
  stored: [localStorage.length, sessionStorage.length, document.cookie, (await indexedDB.databases()).length, (await caches.keys()).length,
    (await navigator.serviceWorker.getRegistrations()).length, location.search + location.hash, JSON.stringify(history.state)],
}))()`;
const EMPTY = {message: 'Ready.', steps: 'None', card: '', branch: 'North', stored: [0, 0, '', 0, 0, 0, '', 'null']};
const READY = "document.readyState === 'complete' && document.getElementById('message').textContent === 'Ready.'";

// Opens the page, saves a card number and a branch, and gives the page to use.
async function withMember(use) {
  const address = 'https://desk.example/';
  const files = {[address]: readFileSync(process.env.OTTAM_PAGE, 'utf8'), [address + 'other']: '<!DOCTYPE html><title>Other</title><p id="table">Other'};
  await withPage(findBrowser(), async (page) => {
    await page.open(address);
    await page.until(READY, 'the start');
    await page.evaluate("document.getElementById('card').value = 'LIB0042'; document.getElementById('branch').value = 'West'; document.getElementById('save').click()");
    await page.until("document.querySelectorAll('#steps button').length === 2", 'the steps');
    const kept = await page.evaluate(KEPT);
    assert.deepEqual([kept.message, kept.card, kept.branch, kept.stored], ['Saved.', 'LIB0042', 'West', EMPTY.stored]);
    await use(page, address);
  }, files);
}

test('a reload ends the session: the new page has no data', async () => {
  await withMember(async (page) => {
    await page.evaluate('window.before = true; location.reload()');
    await page.until('!window.before && ' + READY, 'the reload');
    assert.deepEqual(await page.evaluate(KEPT), EMPTY);
  });
});

test('the Back button gives no data of the session before', async () => {
  await withMember(async (page, address) => {
    await page.open(address + 'other');
    await page.evaluate('history.back()');
    await page.until("location.pathname === '/' && " + READY, 'the page after Back');
    assert.deepEqual(await page.evaluate(KEPT), EMPTY);
  });
});
