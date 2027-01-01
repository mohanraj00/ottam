// The record of the size and of the start time of the browser form, for Node.js 22 or later. README.md gives the method.
//
// Usage: node measure.mjs <page.html> <ottam.wasm> <browser>. The page is the output of make_page.py with
// --measure. Each run uses a new
// process of the browser with a new profile, so it has no compiled code from an earlier run. The numbers are a record of one
// machine, not a claim of speed.
import {spawn} from 'node:child_process';
import {mkdtempSync, readFileSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {brotliCompressSync, gzipSync} from 'node:zlib';

const [pagePath, wasmPath, browser] = process.argv.slice(2);
if (!browser) {
  process.stderr.write('usage: node measure.mjs <page.html> <ottam.wasm> <browser>\n');
  process.exit(2);
}
const RUNS = 10;
const SLOWDOWNS = [1, 4, 6];

// The time of load has the compilation of the build and the start of the Go program. The bytes are in memory before it.
const MEASURE = `(async () => {
  const bytes = (id) => Uint8Array.from(atob(document.getElementById(id).textContent.trim()), (c) => c.charCodeAt(0));
  const files = Object.fromEntries(['wasm', 'activation', 'declaration', 'graph', 'table'].map((id) => [id, bytes(id)]));
  const script = () => ({status: 'active', timers: [], cancel: [], notifications: []});
  const begin = performance.now();
  const {start} = await ottamBrowser.load(files.wasm);
  const loaded = performance.now();
  const host = await start({...files, decide: () => ({decision: 'admit'}), authorize: () => ({decision: 'allow'}),
    scripts: {renew: script, reserve: script, collect: script}});
  const started = performance.now();
  await host.submit({id: 'form-1', source: 'desk-app', type: 'member-form', data: {confirms: [], proposals: [
    {id: 'p1', field: 'member.card_number', value: 'LIB0042', source: 'user'},
    {id: 'p2', field: 'member.branch', value: 'North', source: 'user'}]}});
  await host.run();
  const ended = performance.now();
  if ((await host.state()).router.list.length !== 2) {
    throw new Error('the list is not the list of the library desk');
  }
  return {load: loaded - begin, start: started - loaded, turn: ended - started};
})()`;

async function connect(url) {
  const socket = new WebSocket(url);
  await new Promise((done, fail) => { socket.onopen = done; socket.onerror = () => fail(new Error('no connection to the browser')); });
  const waiting = new Map();
  let last = 0;
  socket.onmessage = ({data}) => {
    const {id, result, error} = JSON.parse(data);
    if (waiting.has(id)) {
      const {done, fail} = waiting.get(id);
      waiting.delete(id);
      error ? fail(new Error(error.message)) : done(result);
    }
  };
  return (method, params = {}, sessionId) => new Promise((done, fail) => {
    waiting.set(++last, {done, fail});
    socket.send(JSON.stringify({id: last, method, params, sessionId}));
  });
}

async function run(page, slowdown) {
  const profile = mkdtempSync(join(tmpdir(), 'ottam-measure-'));
  const root = process.getuid && process.getuid() === 0;
  const child = spawn(browser, ['--headless', '--disable-gpu', '--no-first-run', '--disable-extensions', '--disable-background-networking',
    '--disable-component-update', '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
    '--user-data-dir=' + profile, '--remote-debugging-port=0', ...(root ? ['--no-sandbox'] : []), 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']});
  const ended = new Promise((done) => child.once('exit', done));
  let close = async () => child.kill();
  try {
    const url = await new Promise((done, fail) => {
      let text = '';
      child.once('error', fail);
      child.once('exit', () => fail(new Error('the browser stopped')));
      child.stderr.on('data', (data) => {
        text += data;
        const found = /DevTools listening on (\S+)/.exec(text);
        if (found) {
          done(found[1]);
        }
      });
    });
    const send = await connect(url);
    close = () => send('Browser.close');
    const {product} = await send('Browser.getVersion');
    const {targetId} = await send('Target.createTarget', {url: 'about:blank'});
    const {sessionId} = await send('Target.attachToTarget', {targetId, flatten: true});
    await send('Page.navigate', {url: pathToFileURL(page).href}, sessionId);
    const evaluate = async (expression) => {
      const {result, exceptionDetails} = await send('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true}, sessionId);
      if (exceptionDetails) {
        throw new Error((exceptionDetails.exception && exceptionDetails.exception.description) || exceptionDetails.text);
      }
      return result.value;
    };
    for (let i = 0; !(await evaluate("document.readyState === 'complete' && !!document.getElementById('table')")); i++) {
      if (i === 1000) {
        throw new Error('the page did not load');
      }
      await new Promise((done) => setTimeout(done, 10));
    }
    await send('Emulation.setCPUThrottlingRate', {rate: slowdown}, sessionId);
    return {product, times: await evaluate(MEASURE)};
  } finally {
    await close();
    await ended;
    rmSync(profile, {recursive: true, force: true, maxRetries: 10, retryDelay: 100});
  }
}

const wasm = readFileSync(wasmPath);
const record = {platform: process.platform + ' ' + process.arch, browser: '', runs: RUNS, wasm_bytes: wasm.length,
  gzip_bytes: gzipSync(wasm, {level: 9}).length, brotli_bytes: brotliCompressSync(wasm).length, times_ms: []};
for (const slowdown of SLOWDOWNS) {
  const found = [];
  for (let i = 0; i < RUNS; i++) {
    const {product, times} = await run(resolve(pagePath), slowdown);
    record.browser = product;
    found.push({...times, total: times.load + times.start});
  }
  const entry = {cpu_slowdown: slowdown};
  for (const name of ['load', 'start', 'total', 'turn']) {
    const sorted = found.map((times) => times[name]).sort((a, b) => a - b);
    entry[name] = {median: Math.round((sorted[RUNS / 2 - 1] + sorted[RUNS / 2]) / 2), maximum: Math.round(sorted[RUNS - 1])};
  }
  record.times_ms.push(entry);
}
process.stdout.write(JSON.stringify(record, null, 2) + '\n');
process.exit(0);
