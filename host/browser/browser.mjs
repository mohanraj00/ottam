// Runs a page in headless Chrome or Chromium through its debug pipe. The page test and the measurement use it.
import {spawn} from 'node:child_process';
import {mkdtempSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {pathToFileURL} from 'node:url';

// Gives the function that sends a command of the debug protocol. The browser reads from the pipe 3 and writes to the pipe 4. A
// zero byte ends each message. listen gets each message of the browser that is not an answer.
function connect(child, listen) {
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
    for (const {id, result, error, method, params} of messages.map((message) => JSON.parse(message))) {
      if (method) {
        listen(method, params);
      }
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

// Starts a new process of the browser with a new profile and no network, and attaches to one page. use gets the page: evaluate
// evaluates an expression in real time and gives its value, and open goes to an address and waits for its element with the ID table.
// files has the HTML text for each address that the browser gets with no network.
export async function withPage(browser, use, files = {}) {
  const profile = mkdtempSync(join(tmpdir(), 'ottam-page-'));
  // The sandbox of the browser needs user namespaces, which a CI host and the root user do not have.
  const open = process.env.CI === 'true' || (process.getuid && process.getuid() === 0);
  const child = spawn(browser, ['--headless', '--disable-gpu', '--no-first-run', '--disable-extensions', '--disable-background-networking',
    '--disable-component-update',
    // Each host name resolves to no address, and each request goes to a closed port.
    '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
    '--user-data-dir=' + profile, '--remote-debugging-pipe', ...(open ? ['--no-sandbox'] : []), 'about:blank'], {stdio: ['ignore', 'ignore', 'ignore', 'pipe', 'pipe']});
  const ended = new Promise((done) => { child.once('exit', done); child.once('error', done); });
  let session;
  const send = connect(child, (method, params) => {
    if (method === 'Fetch.requestPaused') {
      const body = files[params.request.url];
      const answer = body === undefined ? ['Fetch.failRequest', {errorReason: 'AddressUnreachable'}] :
        ['Fetch.fulfillRequest', {responseCode: 200, responseHeaders: [{name: 'content-type', value: 'text/html'}], body: Buffer.from(body).toString('base64')}];
      send(answer[0], {requestId: params.requestId, ...answer[1]}, session).catch(() => {});
    }
  });
  try {
    const {product} = await send('Browser.getVersion');
    const {targetId} = await send('Target.createTarget', {url: 'about:blank'});
    const {sessionId} = await send('Target.attachToTarget', {targetId, flatten: true});
    session = sessionId;
    if (Object.keys(files).length > 0) {
      await send('Fetch.enable', {}, sessionId);
    }
    const evaluate = async (expression) => {
      const {result, exceptionDetails} = await send('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true}, sessionId);
      if (exceptionDetails) {
        throw new Error((exceptionDetails.exception && exceptionDetails.exception.description) || exceptionDetails.text);
      }
      return result.value;
    };
    // A wait: an expression can fail while the browser changes the page.
    const until = async (expression, name) => {
      const end = Date.now() + 60000;
      while (!(await evaluate(expression).catch(() => false))) {
        if (Date.now() > end) {
          throw new Error('no end of the wait for ' + name);
        }
        await new Promise((done) => setTimeout(done, 10));
      }
    };
    const open = async (url) => {
      await send('Page.navigate', {url}, sessionId);
      await until("document.readyState === 'complete' && !!document.getElementById('table')", 'the page');
    };
    return await use({product, evaluate, until, open, send: (method, params) => send(method, params, sessionId)});
  } finally {
    send('Browser.close').catch(() => {});
    await ended;
    rmSync(profile, {recursive: true, force: true, maxRetries: 10, retryDelay: 100});
  }
}

// Opens a page file and evaluates an expression in it. slowdown is the slowdown of the processor.
export function evaluatePage(browser, page, expression, slowdown = 1) {
  return withPage(browser, async ({product, evaluate, open, send}) => {
    await open(pathToFileURL(resolve(page)).href);
    await send('Emulation.setCPUThrottlingRate', {rate: slowdown});
    return {product, value: await evaluate(expression)};
  });
}
