// The tests of the browser form of the host, for Node.js. OTTAM_WASM and OTTAM_WASM_EXEC name the build and wasm_exec.js.
// The conformance vectors test the core, and the tests of the host module test the host. These tests show the JavaScript caller.
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {test} from 'node:test';
import vm from 'node:vm';

const read = (path) => readFileSync(new URL('../../' + path, import.meta.url));
for (const path of [process.env.OTTAM_WASM_EXEC, new URL('ottam.js', import.meta.url)]) {
  vm.runInThisContext(readFileSync(path, 'utf8'), {filename: String(path)});
}
const {load, Refused, HostError} = globalThis.ottamBrowser;
const wasm = readFileSync(process.env.OTTAM_WASM);
const {start} = await load(wasm);

const BEGIN = Date.UTC(2026, 11, 11, 9);
const active = () => ({status: 'active', timers: [], cancel: [], notifications: []});
const activation = (declaration, version) =>
  JSON.stringify({ottam: 'activation/1', version, declaration: 'sha256:' + createHash('sha256').update(declaration).digest('hex')});

function desk(changes) {
  const files = Object.fromEntries(['activation', 'declaration', 'graph', 'table'].map((name) => [name, read('examples/library-desk/' + name + '.json')]));
  return {...files, decide: () => ({decision: 'admit'}), authorize: () => ({decision: 'allow'}),
    scripts: {renew: active, reserve: active, collect: active}, clock: () => BEGIN, ...changes};
}

const proposal = (id, field, value) => ({id, field, value, source: 'user'});
const form = (id, proposals) => ({id, source: 'desk-app', type: 'member-form', data: {proposals, confirms: []}});
const member = (id) => form(id, [proposal('p1', 'member.card_number', 'LIB0042'), proposal('p2', 'member.branch', 'North')]);
const action = (id, step) => ({id, source: 'desk-app', type: 'desk-action', data: {step, actor: 'm1', tenant: 'desk-1'}});

async function send(host, event) {
  assert.equal((await host.submit(event)).status, 'queued');
  const before = (await host.records()).length;
  await host.run();
  return (await host.records())[before];
}

async function allEqual(host, count) {
  assert.deepEqual((await host.replay()).passes.map((pass) => pass.result), Array(count).fill('equal'));
}

test('the library desk gives the list, the action and the replay of the quickstart', async () => {
  const host = await start(desk());
  const first = await send(host, member('form-1'));
  assert.deepEqual(first.admission.map((entry) => entry.result), ['admitted', 'admitted']);
  assert.deepEqual((await host.state()).router.list.map((entry) => entry.step), ['renew-loan', 'reserve-book']);
  assert.equal((await send(host, action('act-3', 'renew-loan'))).action.result, 'accepted');
  const refused = (await send(host, action('act-4', 'collect-book'))).action;
  assert.deepEqual([refused.result, refused.code], ['refused', 'vazhi-refused']);
  await allEqual(host, 4);
  assert.equal(await host.step(), false);
});

test('a start that the core refuses throws Refused, and a wrong type throws TypeError', async () => {
  await assert.rejects(start(desk({activation: undefined})), (error) => error instanceof Refused && error.operation === 'start' && error.reason === 'activation-missing');
  await assert.rejects(start(desk({graph: read('examples/library-desk/graph.json') + ' '})), Refused);
  await assert.rejects(start(desk({declaration: {}})), TypeError);
  await assert.rejects(start(desk({decide: undefined})), TypeError);
  await assert.rejects(start(desk({scripts: {renew: 'active'}})), TypeError);
});

test('submit gives queued, duplicate and refused', async () => {
  const host = await start(desk());
  assert.deepEqual(await host.submit(member('form-1')), {status: 'queued', sequence: 1});
  assert.deepEqual(await host.submit(member('form-1')), {status: 'duplicate'});
  const refused = await host.submit({...member('form-2'), type: 'no-such-form'});
  assert.equal(refused.status, 'refused');
  assert.equal(refused.refusal.status, 'refused');
  assert.equal(typeof refused.refusal.reason, 'string');
});

test('a call of the application with a fault admits nothing, and the loop continues', async () => {
  const faults = [];
  const outputs = [() => { throw new Error('no decision'); }, () => undefined, async () => ({decision: 'admit'}), () => ({decision: 'admit'})];
  let turn = 0;
  const host = await start(desk({decide: (input) => outputs[turn](input), onFault: (name) => { faults.push(name); throw new Error('a fault of onFault'); }}));
  for (; turn < 4; turn++) {
    const [entry] = (await send(host, form('form-' + turn, [proposal('p1', 'member.branch', 'North')]))).admission;
    assert.deepEqual([entry.result, entry.code], turn < 3 ? ['refused', 'invalid-decision-output'] : ['admitted', undefined]);
  }
  assert.deepEqual(faults, ['decide', 'decide', 'decide']);
});

test('two hosts share no data, and operations at the same time do not mix', async () => {
  const [a, b] = await Promise.all([start(desk()), start(desk())]);
  const results = await Promise.all([a.submit(member('form-1')), a.submit(member('form-2')), a.run(), a.run(), b.run()]);
  assert.deepEqual(results.slice(0, 2).map((r) => r.status), ['queued', 'queued']);
  await a.run();
  assert.equal((await a.state()).facts.length, 2);
  assert.equal((await b.state()).facts.length, 0);
  assert.deepEqual(await b.records(), []);
});

test('close ends the host, and its data is not available', async () => {
  const host = await start(desk());
  await send(host, member('form-1'));
  host.close();
  for (const operation of ['state', 'records', 'run', 'replay']) {
    await assert.rejects(host[operation](), HostError);
  }
  assert.deepEqual((await (await start(desk())).state()).facts, []);
});

test('the clock gives the time of an event and makes a timer due', async () => {
  let now = BEGIN;
  const due = new Date(BEGIN + 60000).toISOString().replace('.000', '');
  const renew = (input) => ({...active(), timers: input.event.type === 'desk-action' ? [{id: 'r1', type: 'return-reminder', due}] : []});
  const host = await start(desk({clock: () => now, scripts: {renew, reserve: active, collect: active}}));
  await send(host, member('form-1'));
  await send(host, action('act-1', 'renew-loan'));
  assert.equal(await host.tick(), 0);
  now += 60000;
  assert.equal(await host.tick(), 1);
  assert.equal(await host.step(), true);
  assert.equal((await host.records()).at(-1).event.type, 'return-reminder');
  await allEqual(host, 4);
});

test('a clock with a fault closes its host and no other host', async () => {
  const other = await start(desk());
  for (const clock of [() => { throw new Error('no time'); }, () => NaN, () => undefined, () => '0']) {
    const faults = [];
    const host = await start(desk({clock, onFault: (name) => faults.push(name)}));
    await assert.rejects(host.submit(member('form-1')), HostError);
    await assert.rejects(host.state(), HostError);
    assert.deepEqual(faults, ['clock']);
  }
  await send(other, member('form-1'));
  assert.equal((await other.state()).facts.length, 2);
});

test('a calculation gives a value, and a calculation with a fault gives the status failed', async () => {
  const [declaration, graph, table] = ['shop-2.declaration', 'shop.graph', 'shop.table'].map((name) => read('conformance/fixtures/' + name + '.json'));
  const [price, days] = JSON.parse(declaration).calculations;
  let value = '12.50';
  const host = await start(desk({activation: activation(declaration, '2'), declaration, graph, table, scripts: {send: active}, calculations: {
    [price.id]: {digest: price.digest, run: () => value},
    [days.id]: {digest: days.digest, run: () => { throw new Error('no days'); }},
  }}));
  await send(host, {id: 'order-1', source: 'shop-app', type: 'order-form', data: {confirms: [], proposals: [
    proposal('p1', 'parcel.weight', '2.5'), proposal('p2', 'parcel.zone', '3')]}});
  const found = Object.fromEntries((await host.state()).calculations.map((entry) => [entry.id, [entry.status, entry.value, entry.code]]));
  assert.deepEqual(found, {[price.id]: ['current', '12.50', undefined], [days.id]: ['failed', undefined, 'calculation-failed']});
  assert.deepEqual(await host.checkCalculations(), []);
  value = '13.50';
  assert.deepEqual(await host.checkCalculations(), [price.id]);
});

test('a group needs decideGroup', async () => {
  const declaration = read('conformance/fixtures/desk-family.declaration.json');
  const files = {declaration, activation: activation(declaration, JSON.parse(declaration).version)};
  const group = {id: 'form-1', source: 'desk-app', type: 'member-form', data: {checks: [], group: [
    {...proposal('p1', 'membership.kind', 'family'), expected_revision: '0'}, {...proposal('p2', 'membership.persons', '2'), expected_revision: '0'}]}};
  for (const [changes, result] of [[{}, 'refused'], [{decideGroup: () => ({decision: 'admit'})}, 'admitted']]) {
    const record = await send(await start(desk({...files, ...changes})), group);
    assert.deepEqual(record.admission.map((entry) => entry.result), [result, result]);
  }
});

test('a withdrawal erases the value from the state and from the records', async () => {
  const host = await start(desk());
  await send(host, member('form-1'));
  // A fact of a different type: no call gave the card number to it (section 18).
  await send(host, form('form-2', [proposal('p1', 'reservation.title', 'Birds')]));
  assert.ok(JSON.stringify([await host.state(), await host.records()]).includes('LIB0042'));
  assert.equal((await host.withdraw({id: 'w1', field: 'member.card_number'})).status, 'queued');
  await host.run();
  const text = JSON.stringify([await host.state(), await host.records()]);
  assert.ok(!text.includes('LIB0042'));
  assert.deepEqual((await host.state()).facts.map((fact) => [fact.field, fact.value]), [['reservation.title', 'Birds']]);
  await assert.rejects(host.withdraw({id: 'w2', field: 'no such field'}), HostError);
});

test('a text with each kind of character keeps its value', async () => {
  const host = await start(desk());
  const title = 'நூல் 📚 "a\\b" </script>';
  await send(host, form('form-1', [proposal('p1', 'reservation.title', title)]));
  assert.equal((await host.state()).facts[0].value, title);
});

test('load starts the program one time', async () => {
  assert.equal(load(wasm), load(wasm));
});

// The library desk with a service. Each expected status comes from Q-5 and Q-8.
function serviceDesk(renewals, changes) {
  const declaration = read('conformance/fixtures/desk-3.declaration.json');
  const unused = () => { throw new Error('not used'); };
  return desk({declaration, activation: activation(declaration, '1'), services: {renewals, collections: unused},
    scripts: {renew: (input) => ({...active(), status: input.event.type === 'effect-result' ? 'completed' : 'active'}), reserve: active, collect: active}, ...changes});
}

const proof = async (host) => (await host.state()).proofs.map((entry) => [entry.status, entry.key, entry.reference]);

test('a service answers later, and an event that comes during the wait goes into the queue after the answer', async () => {
  let settle;
  const requests = [];
  const host = await start(serviceDesk((request) => { requests.push(request); return new Promise((done) => { settle = done; }); }));
  await send(host, member('form-1'));
  await host.submit(action('act-3', 'renew-loan'));
  const running = host.run();
  while (settle === undefined) {
    await new Promise((next) => setTimeout(next, 1));
  }
  const later = host.submit(form('form-4', [proposal('p1', 'member.branch', 'South')]));
  assert.deepEqual([requests[0].service, requests[0].inputs.map((entry) => entry.value)], ['renewals', ['LIB0042']]);
  settle({status: 'confirmed', key: requests[0].key, reference: 'r-204'});
  await running;
  assert.equal((await later).status, 'queued');
  await host.run();
  assert.equal((await host.state()).facts[0].value, 'South');
  assert.deepEqual(await proof(host), [['proved', 'e3-1', 'r-204']]);
  assert.equal(requests.length, 1);
  const records = await host.records();
  await allEqual(host, records.length);
});

test('a service with a fault gives an unknown result, and the next action uses the same key', async () => {
  const faults = [
    () => { throw new Error('no connection'); }, async () => { throw new Error('no connection'); }, () => undefined,
    (request) => ({status: 'confirmed', key: request.key, reference: 204}), (request) => ({status: 'confirmed', key: request.key, reference: 'r-204', note: 'n'}),
  ];
  for (const fault of faults) {
    const [names, keys] = [[], []];
    let answer = fault;
    const host = await start(serviceDesk((request) => { keys.push(request.key); return answer(request); }, {onFault: (name) => names.push(name)}));
    await send(host, member('form-1'));
    await send(host, action('act-3', 'renew-loan'));
    assert.deepEqual(await proof(host), [['uncertain', 'e3-1', undefined]]);
    assert.deepEqual(names, ['service renewals']);
    answer = (request) => ({status: 'confirmed', key: request.key, reference: 'r-204'});
    await send(host, action('act-9', 'renew-loan'));
    assert.deepEqual([await proof(host), keys], [[['proved', 'e3-1', 'r-204']], ['e3-1', 'e3-1']]);
  }
});

test('a service that is not registered refuses the start, and a service must be a function', async () => {
  const config = serviceDesk(() => ({status: 'unknown'}));
  await assert.rejects(start({...config, services: {renewals: config.services.renewals}}), (error) => error instanceof Refused && error.reason === 'service-missing');
  await assert.rejects(start({...config, services: {...config.services, renewals: 'r'}}), TypeError);
});

test('a view gives its values, and an edit goes through the gate', async () => {
  const host = await start(serviceDesk(() => ({status: 'unknown'}), {decideGroup: () => ({decision: 'admit'})}));
  await send(host, member('form-1'));
  const branch = async () => {
    const {value, revision} = (await host.view('member-card')).bindings.find((entry) => entry.field === 'member.branch');
    return [value, revision];
  };
  const edit = (id, field, expected, view = 'member-card') => ({id, source: 'desk-app', type: 'member-form',
    edit: {view, changes: [{field, expected_revision: expected, value: 'South'}], checks: []}});
  assert.deepEqual(await branch(), ['North', '1']);
  assert.equal((await host.submitEdit(edit('edit-1', 'member.branch', '1'))).status, 'queued');
  await host.run();
  assert.deepEqual(await branch(), ['South', '2']);
  // The page had the revision 1, so the gate refuses the edit.
  assert.equal((await host.submitEdit(edit('edit-2', 'member.branch', '1'))).status, 'queued');
  await host.run();
  assert.deepEqual(await branch(), ['South', '2']);
  const before = (await host.state()).sequence;
  for (const [field, view, reason] of [['member.branch', 'no-view', 'unknown-view'], ['member.name', 'member-card', 'unknown-binding']]) {
    const refused = await host.submitEdit(edit('edit-3', field, '2', view));
    assert.deepEqual([refused.status, refused.refusal.reason], ['refused', reason]);
  }
  assert.equal((await host.submitEdit({id: 'edit-4', source: 'desk-app', type: 'member-form'})).refusal.reason, 'invalid-edit');
  await host.run();
  assert.equal((await host.state()).sequence, before);
  await assert.rejects(host.view('no-view'), (error) => error instanceof Refused && error.operation === 'view' && error.reason === 'unknown-view');
});

test('a reply gives its text until the next event', async () => {
  const declaration = read('conformance/fixtures/desk-3-replies.declaration.json');
  const host = await start(serviceDesk(() => ({status: 'unknown'}), {declaration, activation: activation(declaration, '1')}));
  const plan = (id, after) => ({id, source: 'desk-app', type: 'desk-reply', data: {after, parts: ['branch-changed'], card: ['title-reason']}});
  assert.equal(await host.reply(), null);
  await send(host, member('form-1'));
  assert.equal(await host.reply(), null);
  await send(host, plan('reply-3', (await host.state()).sequence));
  const reply = await host.reply();
  assert.deepEqual(reply.parts.map((part) => part.text), ['I changed the branch to North.']);
  assert.deepEqual([reply.card.step, reply.card.ask], ['reserve-book', ['reservation.title']]);
  await send(host, form('form-4', [proposal('p1', 'member.branch', 'South')]));
  assert.equal(await host.reply(), null);
  const stale = await send(host, plan('reply-5', '2'));
  assert.equal(stale.reply.code, 'stale-reply');
  assert.equal(await host.reply(), null);
  await allEqual(host, (await host.records()).length);
});
