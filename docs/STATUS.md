# Status

2027-01-01. The repository has the governance files, the project standard, the first specification, its conformance vectors, the Go core, the host for one process and the library desk example. The newest release is `v0.3.0`. The [release notes](releases/v0.3.0.md) give its content, its compatibility with the earlier releases and its limits.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1`, its check and its reason codes (#5);
- the activation record and the start of the host (#5, #8);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6);
- the admission gate: the proposal, the checks, the decision of the application, the revision and the receipt (#7);
- the needs, the task instances, the router call, the action check and the suggested step (#8);
- the pass record and the replay with its four results (#9);
- the check that the receipt of a `rank` result agrees with its list and its request (#61);
- the operations `pass-2` and `replay-2` with the keyed tag of each event (#42);
- the effects after a stop of the host and the completed effects in the state (#65, #62);
- the second form of the declaration, `declaration/2`, and the local calculations (#67);
- the operations `pass-3` and `replay-3`, which keep the sources of each item of the state and of each pass record (section 18, #14);
- the withdrawal of a value, with the start record and the operation `replay-4` (section 19, #14);
- the third form of the declaration, `declaration/3`, with the proofs `saved`, `decided` and `confirmed` of an outcome (section 21, #50). It is not released. An outcome with the proof `confirmed` can have a period that occurs again;
- the views and the bindings of `declaration/3`, with the operations `view` and `edit` (section 22, #14);
- the plan of a reply with fixed text, with the event kind `reply` and the operation `reply` (section 23, #55). It has no model;
- an optional screen for a free text, the operation `screen` (section 24, #57). It is not released;
- the context of a model call on the device, the operation `context` (section 25, #58). It is not released;
- the check of the output of a model, the operation `model-output` (section 26, #58). It is not released;
- the display of a reply, the event kind `display` and the operation `display` (section 27, #58). It is not released;
- the earlier turns of a chat for a model on the device (section 28, #58). They are not released.

## Conformance vectors

[conformance/](../conformance/README.md) has the vectors, the runner, the check of the set and the null implementation (#10). The vectors cover the declaration check, the start, the event intake, the pass, the admission gate, the needs, the router call, the action check, the suggested step, the timers, the notifications, the replay, the tag of the event, the effects after a stop, the local calculations, the groups, the sources, the withdrawal, the proof of an outcome, the plan of a reply, the screen of a text, the context of a model call and the output of a model. Each reason code has a refusal vector with a positive pair. `make check` shows that the null implementation fails each vector and that the core passes each vector.

The [requirement map](../conformance/README.md#requirement-map) has an entry for each clause that the vectors do not show in full (#81). Of 344 clauses, only vectors cite 237, 88 have a test entry, and 3 are exceptions for a later form. 28 clauses have a duty of the application, and 16 of them have no other rule.

## Core

[core/](../core) is the Go module of the core (#11). It has the operations `check`, `start`, `intake`, `screen`, `context`, `model-output`, `display`, `pass`, `pass-2`, `pass-3`, `withdraw`, `replay`, `replay-2`, `replay-3` and `replay-4`. `core.Pass` takes the application as Go code, and `core.PassJSON` takes the input `calls` of P-8. `core.StartJSON` takes the input `scripts` of H-5 as a JSON text. `core.StartRegistered` also takes the calculations of the application (H-6). The one dependency of the module is the vazhi core `v0.2.0`, and `core/router.go` is the one file that calls it.

The core has the group of changes (E-7 and A-17 to A-21, #66). The gate admits all changes of a submission or none, and a change can remove a fact. The removal of a fact is not an erasure (#14).

The person can answer "I do not know" in a group (A-23 to A-25, #56). The field must permit it. The answer is not a fact, and the need is not met. No example shows the answer.

A decimal field can declare its number of decimals (A-26, #56). The gate refuses a value in a different form, and it does not change the value. No example shows it.

A fact type can have items, for example the borrowers of one card (A-27 to A-30, #56). The person adds and removes an item in a group, and the ID of a removed item does not come back. The person can say that the list is complete, and a need can test the items (A-31, S-4). A view can show the items, and an edit can change them (J-9, J-10). The context of a model call can have the items (CX-12), and no run with a model shows how a model uses them. A local calculation can read the items, and it can need a complete list (M-11 and M-12). A service can get the items in the same way (Q-19 and Q-20). A reply text can show one value of each item and the number of the items, also in a text of a model (Z-10 and Z-11). A field can select one item, and the gate refuses the removal of a selected item (A-32 and A-33). A reply text and a context with the values of the selected item are not done. A field of an item cannot select an item. No measurement shows the size of a state with 1,024 fields of items (#53), and no example and no page of the browser host shows the items.

The core also has the sources (V-1 to V-10, #14). Each item of the state and each pass record has the set of the fields whose value reached it. A test runs two histories that have a different value in one field only. Each item with no such source is equal in the two histories.

The core has the proof of an outcome (Q-1 to Q-20, #50). The proof `decided` uses the local calculations. The example `examples/library-desk/confirm/` shows the proof `confirmed` with a lost answer and a new period. No example shows the proof `decided`. `core.StartServices` also takes the services of the application.

The core has the link between the facts and the UI (J-1 to J-8, #14). `core.View` gives the values of a declared view, and `core.Edit` changes an edit into a group for the admission gate. `Host.View` and `Host.SubmitEdit` use them. No example with components of a UI exists.

The core has the plan of a reply (Z-1 to Z-9, #55). The application sends a plan of text IDs, and the pass checks it. `core.Reply` and `Host.Reply` give the text and the card until the next event. The example `examples/library-desk/reply/` shows it. A model that selects a text and citations are not in this form.

The core has the screen of a free text (I-1 to I-12, #57). `core.Screen` finds a long number, a declared form of an identifier, an `@` and a hidden character. The disclosure gate does this screen on the message of a request (DG-9). It cannot find a name or a number in words.

The core has the first part of the context of a model call (CX-1 to CX-11, #58). `core.Context` and `Host.Context` give the exact bytes for a model on the device, from the accepted plan or from the ranked list. The example `examples/library-desk/context/` shows it with fixed text and no model.

The core has the check of the output of a model (MT-1 to MT-9, #58). `core.ModelOutput` and `Host.ModelOutput` check the slots, the question marks and the citations of a text, or a selected step, and they put the values of the facts into the text. The check finds no wrong fact. No test with a real model exists.

The core has the display of a reply (DS-1 to DS-9, #58). The application asks ottam to release a text, and the pass record says if it is the fixed text or the text of a model, with the selected fields and passages. `core.Display` and `Host.Display` give the released text. The record has no size and no digest of the context.

The core keeps the last 4 turns of the chats in the state (HT-1 to HT-9, #58). A turn is a message of the person and the released reply with its slots. A function can get 1 to 4 turns of one chat. A turn that used an earlier value of a field does not go to the model, and each withdrawal removes all turns. Ottam does not know which values the words of a message tell.

The core has the agreements of the person (AG-1 to AG-8, #125). The declaration names the destinations and the agreements, and an event gives or withdraws one. The example `examples/library-desk/disclosure/` shows an agreement and its withdrawal.

The core has the disclosure gate for one request to a remote model, also with the current message of the person (DG-1 to DG-11, #125). The gate does the screen of the message in the pass. The pass decides if the request is permitted and writes a receipt with no value. The decision opens no path: each remote route stays refused, and no operation gives the bytes of a request. After an earlier turn, a function with the use `reply` must declare that its request can tell the words of that turn. An earlier turn does not go into a request. The operation `release` tells if a decision is still current, and only the vectors and a test call it. The example `examples/library-desk/disclosure/` shows the gate, its receipts and a withdrawal.

The host can find a change of the store of a user and an old copy of the complete store (SL-1 to SL-11, #134). With `Config.Seal`, each part of the store has a tag, and the key is not in the store. The host checks the complete store when it gets the role of the writer, and each part when it reads it. The application also gives a place for the mark, which has the last numbers of the store. After a change the host stops with `store-changed`, and with an old copy it stops with `store-old`. The seal is optional. A store with content cannot get a seal now, and a person cannot confirm a restored copy now. The specification and the core have the operation `restore` for the two cases (SL-12 to SL-14), and no host uses it. `Memory` can keep the tags, and a different store needs the interface `SealStore`.

These parts of #58 are not done: the states of a field for a field that does not apply and for a value that can still come (#46), a keyed digest of the context, the model call as an effect, the remote routes with the disclosure gate (#15), and the function in the JavaScript interface of the browser host.

The module has two commands:

- `ottam-conform` reads one call of the conformance runner and writes the result.
- `ottam-check` does the operation `check` on a declaration file, a graph file and a table file.

## Host

[host/](../host) is the Go module of the host for one process (#11). In this repository, it uses the core of the checkout. Its module needs the core `v0.3.0` and the vazhi core `v0.2.0`.

- `host.Start` does the operation `start`. If the core refuses, the loop does not start.
- `Submit` does the operation `intake` and puts an accepted event in the queue, with the time of the host and the next sequence.
- `Step` does the pass of the next event, commits the transition in one transaction and does each effect. It writes `sent` before it starts the call of an effect (F-4). `Tick` puts the event of each due timer in the queue. `Run` does the two until the queue has no event with no pass.
- `CheckCalculations` runs each calculation with a current result again and compares the values (M-9). It is not a part of the replay.
- `Withdraw` puts the withdrawal of a value in the queue (G-2). In its turn, the host erases the value and each record that it reached, in one transaction (G-8).
- `Replay` checks each committed pass of the store. For a store with a withdrawal it uses `replay-4` (G-9). For the passes with sources it uses `replay-3`, for the earlier passes with a key the rules of `replay-2`, and for the passes with no key the rules of `replay` (Y-11, V-10). `Config.Earlier` gives it the files of earlier declarations (#72).
- The store contract is the interface `Store` with the role `Writer`. A store keeps records of each kind in the same way, one host at a time is the writer, and a write of `sent` does not write the state again (P-15 to P-18, section 17, #73, #78). `Memory` keeps the records of one user in memory. A test runs two hosts with one store and stops the first one at each point. The package [storetest](../host/README.md) has the contract tests, and each store can run them (#63).
- `Copy` copies a user from one store to an empty store with the interface `CopyStore`, compares each record and replays each pass from the target (section 16, #64).

After a stop, the first `Step` of the new writer gives a result to each effect that is `sent` and has no result event (F-9, #65). A `rank` call occurs again. A delivery never occurs again: its result is `unknown`. A call of a service never occurs again by itself (Q-8): its result is `unknown`, and a new action of the person uses the same key. A test stops the host at each write, before it and after it, and then stops the second process at each write.

The host has no delivery channel (T-7): the host records each delivery request in the store and gives the result `delivered`. The host has no network connection.

### Browser

[host/browser/](../host/browser/README.md) is the host for a page or a worker of a web browser (#14). One WebAssembly build has the host, the ottam core and the vazhi core, and a JavaScript caller starts it. The store is in memory only, so a reload of the page ends the data. `make check` runs each vector with the core as WebAssembly, the tests of the caller and a page in a headless browser with no network.

The build has 1.9 MB with gzip. On one server machine, the start took 46 ms in headless Chrome. The measurement on a phone is not done.

## Example

[examples/library-desk/](../examples/library-desk) is the example of the [quickstart](QUICKSTART.md) (#12). It runs four passes in one process and replays each pass. It calls no model, and it opens no network connection. Its four data files are the fixtures of the conformance vectors. `make check` runs the example and compares its output with `expected.txt`.

## Release

Each release has three tags on one commit, for example `v0.3.0`, `core/v0.3.0` and `host/v0.3.0`. The owner makes the tags. The Go tools read the version of the module in `core/` and of the module in `host/` from the tags with the folder name. The [changelog](../CHANGELOG.md) has an entry for each release.

After the tags of `v0.1.0`, of `v0.2.0` and of `v0.3.0`, a module outside this repository got `core` and `host` of that release from the public Go proxy with an empty module cache. `go mod verify` passed, and the example gave the output of `expected.txt`.

## Next

- Stage 2: an example of the link with the components of mugham, the store on a device, and the measurement of the browser host on a phone (#14).

## Not yet done

- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
