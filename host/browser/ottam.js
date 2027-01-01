// The JavaScript caller of the browser form of the host. It uses only web standards: WebAssembly and TextEncoder. It needs the
// class Go of wasm_exec.js, which the Go tool chain gives (README.md).
//
// A refusal of the core throws Refused, with the reason code. Each other fault throws HostError.
//
// This is a classic script. It sets globalThis.ottamBrowser, so a page or a worker can use it with no module loader.
(function () {
  'use strict';

  class HostError extends Error {}

  class Refused extends Error {
    constructor(operation, result) {
      super(operation + ' refused: ' + result.reason + ' (' + result.input + ')');
      this.operation = operation;
      this.result = result;
      this.reason = result.reason;
      this.input = result.input;
      this.subject = result.subject === undefined ? null : result.subject;
    }
  }

  // The exact bytes of a file. The declaration names each file by its digest, so an object is not a file.
  function file(name, value) {
    if (value instanceof Uint8Array) {
      return value;
    }
    if (typeof value === 'string') {
      return new TextEncoder().encode(value);
    }
    throw new TypeError(name + ' must be a Uint8Array or a string');
  }

  function callable(name, value) {
    if (typeof value !== 'function') {
      throw new TypeError(name + ' must be a function');
    }
    return value;
  }

  // One function for each call of the application. Each call gets an object and gives an object, and it is synchronous: a
  // promise is no output. A call with no output, or with an exception, gives undefined. The core then refuses the value, the
  // action or the output of the script, and onFault gets the exception.
  function caller(config, scripts, calculations, fault) {
    return function (kind, name, text) {
      try {
        const input = JSON.parse(text);
        if (kind === 'calculation') {
          const value = calculations.get(name)(input);
          if (typeof value !== 'string') {
            throw new TypeError('the calculation must give a string');
          }
          return value;
        }
        const output = kind === 'script' ? scripts.get(name)(input) : config[kind](input);
        if (output === null || typeof output !== 'object' || typeof output.then === 'function') {
          throw new TypeError('the call must give an object, and not a promise');
        }
        return JSON.stringify(output);
      } catch (error) {
        fault(name === '' ? kind : kind + ' ' + name, error);
        return undefined;
      }
    };
  }

  // One function for each call of a service. A service gives an object or a promise of an object: {status, key, reference, code},
  // each one a string. An exception, a rejected promise or a different form is no answer, and it gives undefined. The host then
  // records an unknown result. This function never throws, and its promise is never rejected.
  function serviceCaller(services, fault) {
    return async function (name, text) {
      try {
        const answer = await services.get(name)(JSON.parse(text));
        if (answer === null || typeof answer !== 'object') {
          throw new TypeError('the service must give an object');
        }
        const entries = Object.entries(answer);
        if (entries.some(([key, value]) => !['status', 'key', 'reference', 'code'].includes(key) || typeof value !== 'string')) {
          throw new TypeError('the answer can have only the strings status, key, reference and code');
        }
        return JSON.stringify(Object.fromEntries(entries));
      } catch (error) {
        fault('service ' + name, error);
        return undefined;
      }
    };
  }

  // The clock gives the milliseconds since 1970, as Date.now does. A clock with a fault gives undefined, and the program then
  // closes the host: it must not use a default time.
  function clockCaller(clock, fault) {
    return function () {
      try {
        const now = clock();
        if (!Number.isSafeInteger(now) || now < 0) {
          throw new TypeError('the clock must give the milliseconds since 1970 as an integer');
        }
        return now;
      } catch (error) {
        fault('clock', error);
        return undefined;
      }
    };
  }

  // Sends one operation to the program and reads its JSON text.
  async function send(operation, at, input) {
    let text;
    try {
      text = await globalThis.ottamCall(operation, at, input);
    } catch (fault) {
      if (fault && typeof fault.result === 'string') {
        throw new Refused(fault.operation, JSON.parse(fault.result));
      }
      throw new HostError((fault && fault.message) || 'the program did not answer');
    }
    // After a stop of the Go program, its functions give undefined.
    if (typeof text !== 'string') {
      throw new HostError('the program stopped');
    }
    return JSON.parse(text);
  }

  // The loop of one user. Its store is in memory: close, a reload of the page or the end of the worker ends the data.
  class Host {
    #at;

    constructor(at) {
      this.#at = at;
    }

    // Puts an event in the queue: an object with the members id, source, type and data. The result has the status queued,
    // duplicate or refused.
    submit(event) {
      return send('submit', this.#at, JSON.stringify(event));
    }

    // The values that a view of the declaration shows (J-4). view is the ID of the view.
    view(view) {
      return send('view', this.#at, String(view));
    }

    // Sends what a person changed in one view (J-5), as the data of an event: {id, source, type, edit}. The result is the same as
    // the result of submit. A refused edit changes nothing.
    submitEdit(edit) {
      return send('submitEdit', this.#at, JSON.stringify(edit));
    }

    // The text of the last reply (Z-7), or null when there is no current reply. Call it immediately before the page shows the reply.
    reply() {
      return send('reply', this.#at, '');
    }

    // Asks for the withdrawal of the value of a field (G-2): {id, field, unknownSources}.
    withdraw(withdrawal) {
      const {id, field, unknownSources} = withdrawal;
      return send('withdraw', this.#at, JSON.stringify({ID: id, Field: field, UnknownSources: unknownSources}));
    }

    // Does each pass and each effect until the queue is empty.
    async run() {
      await send('run', this.#at, '');
    }

    // Does one pass and its effects. It gives false when the queue has no event.
    step() {
      return send('step', this.#at, '');
    }

    // Puts the event of each due timer in the queue, and gives their number.
    tick() {
      return send('tick', this.#at, '');
    }

    state() {
      return send('state', this.#at, '');
    }

    // The pass records in the order of the passes.
    records() {
      return send('records', this.#at, '');
    }

    replay() {
      return send('replay', this.#at, '');
    }

    // The IDs of the calculations whose second result is different (M-9).
    checkCalculations() {
      return send('checkCalculations', this.#at, '');
    }

    close() {
      globalThis.ottamCall('close', this.#at, '');
    }
  }

  async function start(config) {
    const scripts = new Map(Object.entries(config.scripts || {}));
    scripts.forEach((script, id) => callable('the script ' + id, script));
    const calculations = new Map();
    const registered = Object.entries(config.calculations || {}).map(([id, item]) => {
      calculations.set(id, callable('run of the calculation ' + id, item.run));
      return {id, digest: String(item.digest)};
    });
    const services = new Map(Object.entries(config.services || {}));
    services.forEach((service, id) => callable('the service ' + id, service));
    callable('decide', config.decide);
    callable('authorize', config.authorize);
    for (const name of ['decideGroup', 'clock', 'onFault']) {
      if (config[name] !== undefined) {
        callable(name, config[name]);
      }
    }
    const {onFault} = config;
    const fault = (name, error) => {
      if (onFault !== undefined) {
        try {
          onFault(name, error);
        } catch (ignored) {
          // A fault of onFault must not stop the loop.
        }
      }
    };
    const input = {
      activation: config.activation === undefined ? undefined : file('activation', config.activation),
      declaration: file('declaration', config.declaration),
      graph: file('graph', config.graph),
      table: file('table', config.table),
      group: config.decideGroup !== undefined,
      scripts: [...scripts.keys()],
      calculations: registered,
      services: [...services.keys()],
      serve: serviceCaller(services, fault),
      clock: config.clock === undefined ? undefined : clockCaller(config.clock, fault),
      call: caller({...config}, scripts, calculations, fault),
    };
    return new Host(await send('start', 0, input));
  }

  let loaded = null;

  // Starts the program from the bytes of the build. The page gives the bytes, so the caller makes no fetch. One page starts
  // the program one time: a second call gives the same object.
  function load(wasmBytes) {
    if (loaded === null) {
      loaded = (async function () {
        if (typeof globalThis.Go !== 'function') {
          throw new HostError('the class Go of wasm_exec.js is not loaded');
        }
        const go = new globalThis.Go();
        const {instance} = await WebAssembly.instantiate(wasmBytes, go.importObject);
        go.run(instance);
        if (typeof globalThis.ottamCall !== 'function') {
          throw new HostError('the program did not start');
        }
        return {start};
      })();
      loaded.catch(() => { loaded = null; });
    }
    return loaded;
  }

  globalThis.ottamBrowser = {load, Refused, HostError};
})();
