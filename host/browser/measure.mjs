// The record of the size and of the start time of the browser form, for Node.js. README.md gives the method.
//
// Usage: node measure.mjs <page.html> <ottam.wasm> <browser>. The page is the output of make_page.py with
// --measure. Each run uses a new process of the browser with a new profile, so it has no compiled code from an earlier run.
// The numbers are a record of one machine, not a claim of speed.
import {readFileSync} from 'node:fs';
import {brotliCompressSync, gzipSync} from 'node:zlib';
import {evaluatePage} from './browser.mjs';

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

const wasm = readFileSync(wasmPath);
const record = {platform: process.platform + ' ' + process.arch, browser: '', runs: RUNS, wasm_bytes: wasm.length,
  gzip_bytes: gzipSync(wasm, {level: 9}).length, brotli_bytes: brotliCompressSync(wasm).length, times_ms: []};
for (const slowdown of SLOWDOWNS) {
  const found = [];
  for (let i = 0; i < RUNS; i++) {
    const {product, value: times} = await evaluatePage(browser, pagePath, MEASURE, slowdown);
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
