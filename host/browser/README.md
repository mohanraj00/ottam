# Browser form of the host

This folder has the host of [host/](../README.md) for a page or a worker of a web browser. It is one WebAssembly build of three Go packages: the host, the ottam core and the vazhi core. A caller in plain JavaScript starts it. The rules of [SPEC.md](../../SPEC.md) do not change.

The store is in memory only. The program writes nothing to a store of the browser, and it makes no network call. `close`, a reload of the page or the end of the worker ends the data, and no person can get it back. This form has no role `Writer` between two tabs: each tab has its own store. A store on the device is a later part of #14.

| File | Content |
|---|---|
| [main.go](main.go) | The program of the build. It sets the global function `ottamCall`, which only `ottam.js` uses. |
| [ottam.js](ottam.js) | The caller. It is a classic script that sets `globalThis.ottamBrowser`. |
| [example/page.html](example/page.html), [make_page.py](make_page.py) | The library desk as a page with each input inline. |
| [host.test.mjs](host.test.mjs), [page.test.mjs](page.test.mjs) | The tests of the caller and of the page. |
| [browser.mjs](browser.mjs) | It runs a page in a headless browser, for the page test and for the measurement. |
| [measure.mjs](measure.mjs) | The record of the size and of the start time. |

## Build

```sh
cd host && GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags=-s -o /path/to/ottam.wasm ./browser
```

The page also needs `wasm_exec.js` of the same Go version, from `$(go env GOROOT)/lib/wasm/`. The repository has no build and no copy of `wasm_exec.js`.

To make the example page, give the build, `wasm_exec.js` and the output file:

```sh
python3 -B host/browser/make_page.py ottam.wasm wasm_exec.js page.html
```

## Use

Load `wasm_exec.js` and then `ottam.js`. The content security policy of the page must permit `'wasm-unsafe-eval'` in `script-src`.

```js
const {start} = await ottamBrowser.load(wasmBytes);  // the bytes of ottam.wasm
const host = await start({
  activation, declaration, graph, table,             // the exact bytes of each file: a Uint8Array or a string
  decide: (input) => ({decision: 'admit'}),          // A-8
  authorize: (input) => ({decision: 'allow'}),       // U-3
  scripts: {renew: (input) => ({status: 'active', timers: [], cancel: [], notifications: []})},  // T-6
});
await host.submit({id: 'form-1', source: 'desk-app', type: 'member-form', data: {proposals: [], confirms: []}});
await host.run();
const state = await host.state();
```

`start` also takes these optional members:

- `decideGroup`: the decision on a group (A-18).
- `calculations`: an object with the member `{digest, run}` for the ID of each local calculation (M-5). `run` gives a string.
- `services`: an object with one function for the ID of each service of a `declaration/3` (Q-8). A service gets the request and gives `{status, key, reference}`, `{status, key, code}` or `{status: 'unknown'}`, or a promise of it. It is the one call that can give a promise.
- `clock`: a function that gives the milliseconds since 1970. Without it, the host uses the clock of the browser.
- `onFault(name, error)`: gets each exception of a call of the application. The record of the pass does not have it. Do not put it in a log, because its text can have data of a user.

Each method of a host gives a promise:

| Method | Result |
|---|---|
| `submit(event)` | `{status: 'queued', sequence}`, `{status: 'duplicate'}` or `{status: 'refused', refusal}` |
| `view(id)` | The values of a view of a `declaration/3` (J-4). An ID that the declaration does not have throws `Refused`. |
| `submitEdit({id, source, type, edit})` | The same as `submit`. `edit` is an edit of one view (J-5). |
| `reply()` | The parts and the card of the last reply (Z-7), or `null` when there is no current reply. Show each text as plain text. |
| `withdraw({id, field, unknownSources})` | The same as `submit`. `unknownSources` is optional (G-12). |
| `run()` | Nothing. It does each pass and each effect, until the queue is empty and no timer is due. |
| `step()` | `false` when the queue has no event |
| `tick()` | The number of timer events that went into the queue. The host starts no timer of the browser, so the page must call `tick` or `run`. |
| `state()`, `records()` | The state, and the pass records in their order |
| `replay()` | The result of the replay |
| `checkCalculations()` | The IDs of the calculations with a different value (M-9) |

`close()` gives nothing. It removes the host and its store from the program. The browser decides when it uses the memory again.

A browser can keep a page that a person left. The Back button then shows that page again with its values and its store, also on a shared computer. Thus a page that promises to end the data when the person leaves must do two things, as [example/page.html](example/page.html) does:

- On `pagehide`, call `close()` and remove the values from the page.
- On `pageshow` with `persisted`, load the page again.

## Faults

- A refusal of the core that stops an operation throws `ottamBrowser.Refused`, with `operation`, `reason`, `input`, `subject` and `result`.
- Each other fault throws `ottamBrowser.HostError`. It is not a refusal.
- A service with an exception, a rejected promise or a wrong form gives an unknown result. The host does not send the request again by itself.
- `run` and `step` wait for a service, and each other method of the same host waits for them, for example `submit` and `state`. Other hosts and the page continue. The host sets no time limit, so the service must always settle its promise, with a short limit of its own. The network call of a service is a call of the application, and its content security policy must permit it.
- Each other call of the application gets an object and gives an object, and it is synchronous. An exception, a promise or a value that is not an object is no output. The core then refuses the value, the action or the output of the script with the code of the specification. It never admits a value.
- A clock that gives no integer closes its host, because the host must not use a default time. The other hosts of the page continue.

## Tests

`make check` includes `make check-browser`. It needs Node.js and Chrome or Chromium. `OTTAM_BROWSER` can name the browser.

1. Two builds of the same source have the same bytes.
2. The command `ottam-conform` as WebAssembly passes each conformance vector.
3. The tests of the caller, in Node.js. They passed with Node.js 22.
4. The page test, in a headless browser with no network. It does a refused submission, an admitted submission, an accepted action and a refused action. Then it checks that the page made no request and that the local storage, the session storage, the cookies and the indexed databases have no entry. Two more tests use an HTTPS address that the test itself answers. After a reload and after the Back button, the page is new, and no value of the person is there. There is also no entry in Cache Storage and no service worker.

The tests of the Go host can also run as WebAssembly. They take approximately two minutes, so `make check` does not do it. All of them passed on 2027-01-01.

## Record of the size and of the start time

The limits of #14 came before this measurement: 5 MB with compression for all cores, and a start in 1 second on a phone.

This is the record of 2027-01-01, from `make browser-record BROWSER=/path/to/chromium` on one machine: a virtual server with 4 processors of an Intel Xeon at 2.1 GHz, Linux, Go 1.27.5 and headless Chrome 159. Each of the 10 runs of a row has a new browser process and a new profile. The bytes of the build are in memory before the start, so the times have no transfer.

| Item | Value |
|---|---|
| Size of the build | 7,179,280 bytes |
| Size with gzip, level 9 | 1,920,977 bytes |
| Size with brotli, level 11 | 1,372,832 bytes |

| Slowdown of the processor by the browser | Start, median | Start, maximum | First turn, median | First turn, maximum |
|---|---|---|---|---|
| None | 46 ms | 55 ms | 46 ms | 55 ms |
| 4 times | 195 ms | 245 ms | 164 ms | 221 ms |
| 6 times | 275 ms | 301 ms | 238 ms | 295 ms |

The start has the compilation of the build, the start of the Go program and the operation `start` for the library desk. The first turn has one submission with two facts and the result of its `rank` effect.

The record does not show that the limits are met:

- The slowdown is a simulation, and not a phone. The measurement on a phone is not done.
- The build has the ottam core and the vazhi core only. A core that a later part of #14 adds makes it larger.
