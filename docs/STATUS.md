# Status

2026-12-12. The repository has the governance files, the project standard, the first specification, its conformance vectors, the Go core, the host for one process and the library desk example. The first release is `v0.1.0`. The [release notes](releases/v0.1.0.md) give its content, its stability statement and its limits.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1`, its check and its reason codes (#5);
- the activation record and the start of the host (#5, #8);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6);
- the admission gate: the proposal, the checks, the decision of the application, the revision and the receipt (#7);
- the needs, the task instances, the router call, the action check and the suggested step (#8);
- the pass record and the replay with its four results (#9).

## Conformance vectors

[conformance/](../conformance/README.md) has the vectors, the runner, the check of the set and the null implementation (#10). The vectors cover the declaration check, the start, the event intake, the pass, the admission gate, the needs, the router call, the action check, the suggested step, the timers, the notifications and the replay. Each reason code has a refusal vector with a positive pair. `make check` shows that the null implementation fails each vector and that the core passes each vector.

## Core

[core/](../core) is the Go module of the core (#11). It has the operations `check`, `start`, `intake`, `pass` and `replay`. `core.Pass` takes the application as Go code, and `core.PassJSON` takes the input `calls` of P-8. The one dependency of the module is the vazhi core `v0.1.0`, and `core/router.go` is the one file that calls it.

The module has two commands:

- `ottam-conform` reads one call of the conformance runner and writes the result.
- `ottam-check` does the operation `check` on a declaration file, a graph file and a table file.

## Host

[host/](../host) is the Go module of the host for one process (#11). In this repository, it uses the core of the checkout. Its module needs the core `v0.1.0` and the vazhi core `v0.1.0`.

- `host.Start` does the operation `start`. If the core refuses, the loop does not start.
- `Submit` does the operation `intake` and puts an accepted event in the queue, with the time of the host and the next sequence.
- `Step` does the pass of the next event, commits the transition in one transaction and does each effect. `Tick` puts the event of each due timer in the queue. `Run` does the two until the queue has no event with no pass.
- `Replay` does the operation `replay` on each committed pass of the store.
- The store contract is the interface `Store`. `Memory` keeps the records of one user in memory. A test shows that a failed commit changes nothing in the store.

The first release has no delivery channel (T-7): the host records each delivery request in the store and gives the result `delivered`. The host has no network connection.

## Example

[examples/library-desk/](../examples/library-desk) is the example of the [quickstart](QUICKSTART.md) (#12). It runs four passes in one process and replays each pass. It calls no model, and it opens no network connection. Its four data files are the fixtures of the conformance vectors. `make check` runs the example and compares its output with `expected.txt`.

## Release

The release `v0.1.0` has three tags on one commit: `v0.1.0`, `core/v0.1.0` and `host/v0.1.0`. The owner makes each tag. The Go tools read the version of the module in `core/` and of the module in `host/` from the tags with the folder name.

## Next

- The rules of the four cases that the specification does not give: #31, #32, #33 and #34. The core uses the recommended rule of #31, #32 and #34. It does not use the recommended rule of #33: the command `ottam-conform` gives no result for that case.
- Stage 2: the store on a device, the link and the browser host (#14).

## Not yet done

- No test gets the two modules from the public Go proxy. That test is possible only after the tags `core/v0.1.0` and `host/v0.1.0`. Before the release, a module outside this repository got the two modules from a local Go proxy folder, and the example gave the output of `expected.txt`.
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
