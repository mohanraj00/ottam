// Runs a page in headless Chrome or Chromium through its debug pipe. The page test and the measurement use it.
import {spawn} from 'node:child_process';
import {mkdtempSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {pathToFileURL} from 'node:url';

// Gives the function that sends a command of the debug protocol. The browser reads from the pipe 3 and writes to the pipe 4. A
// zero byte ends each message.
function connect(child) {
  const waiting = new Map();
  let last = 0;
  let text = '';
  const stop = (reason) => {
    for (const {fail} of waiting.values()) {
      fail(new Error(reason));
    }
    waiting.clear();
  };
  child.once('error', (error) => stop('the browser did not start: ' + error.message));
  child.once('exit', () => stop('the browser stopped'));
  child.stdio[3].on('error', () => stop('the browser stopped'));
  child.stdio[4].setEncoding('utf8').on('data', (data) => {
    const messages = (text + data).split('\0');
    text = messages.pop();
    for (const {id, result, error} of messages.map((message) => JSON.parse(message))) {
      if (waiting.has(id)) {
        const {done, fail} = waiting.get(id);
        waiting.delete(id);
        error ? fail(new Error(error.message)) : done(result);
      }
    }
  });
  return (method, params = {}, sessionId) => new Promise((done, fail) => {
    waiting.set(++last, {done, fail});
    child.stdio[3].write(JSON.stringify({id: last, method, params, sessionId}) + '\0');
  });
}

// Opens a page file in a new process of the browser with a new profile and no network. Then it evaluates an expression in
// the page, in real time, and gives its value. slowdown is the slowdown of the processor.
export async function evaluatePage(browser, page, expression, slowdown = 1) {
  const profile = mkdtempSync(join(tmpdir(), 'ottam-page-'));
  // The sandbox of the browser needs user namespaces, which a CI host and the root user do not have.
  const open = process.env.CI === 'true' || (process.getuid && process.getuid() === 0);
  const child = spawn(browser, ['--headless', '--disable-gpu', '--no-first-run', '--disable-extensions', '--disable-background-networking',
    '--disable-component-update',
    // Each host name resolves to no address, and each request goes to a closed port.
    '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
    '--user-data-dir=' + profile, '--remote-debugging-pipe', ...(open ? ['--no-sandbox'] : []), 'about:blank'], {stdio: ['ignore', 'ignore', 'ignore', 'pipe', 'pipe']});
  const ended = new Promise((done) => { child.once('exit', done); child.once('error', done); });
  const send = connect(child);
  try {
    const {product} = await send('Browser.getVersion');
    const {targetId} = await send('Target.createTarget', {url: 'about:blank'});
    const {sessionId} = await send('Target.attachToTarget', {targetId, flatten: true});
    await send('Page.navigate', {url: pathToFileURL(resolve(page)).href}, sessionId);
    const evaluate = async (expression) => {
      const {result, exceptionDetails} = await send('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true}, sessionId);
      if (exceptionDetails) {
        throw new Error((exceptionDetails.exception && exceptionDetails.exception.description) || exceptionDetails.text);
      }
      return result.value;
    };
    const end = Date.now() + 60000;
    while (!(await evaluate("document.readyState === 'complete' && !!document.getElementById('table')"))) {
      if (Date.now() > end) {
        throw new Error('the page did not load');
      }
      await new Promise((done) => setTimeout(done, 10));
    }
    await send('Emulation.setCPUThrottlingRate', {rate: slowdown}, sessionId);
    return {product, value: await evaluate(expression)};
  } finally {
    send('Browser.close').catch(() => {});
    await ended;
    rmSync(profile, {recursive: true, force: true, maxRetries: 10, retryDelay: 100});
  }
}
