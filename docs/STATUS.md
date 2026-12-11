# Status

2026-12-11. The repository has the governance files, the project standard, the first specification, its conformance vectors, the Go core and the host for one process. It has no release.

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

[host/](../host) is the Go module of the host for one process (#11). It uses the core of the checkout and the vazhi core `v0.1.0`.

- `host.Start` does the operation `start`. If the core refuses, the loop does not start.
- `Submit` does the operation `intake` and puts an accepted event in the queue, with the time of the host and the next sequence.
- `Step` does the pass of the next event, commits the transition in one transaction and does each effect. `Tick` puts the event of each due timer in the queue. `Run` does the two until the queue has no event with no pass.
- `Replay` does the operation `replay` on each committed pass of the store.
- The store contract is the interface `Store`. `Memory` keeps the records of one user in memory. A test shows that a failed commit changes nothing in the store.

The first release has no delivery channel (T-7): the host records each delivery request in the store and gives the result `delivered`. The host has no network connection.

## Next

Issue #12: the quickstart and the library desk example.

## Not yet done

- The quickstart with the library desk example (#12).
- An application outside this repository cannot get the module of the host with `go get` before the first release, because the module uses the core of the checkout.
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
