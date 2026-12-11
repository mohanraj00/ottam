# Status

2026-12-11. The repository has the governance files, the project standard, the first specification, its conformance vectors and the Go core. It has no host and no release.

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

## Next

Issue #11, second part: the host for one process and the store in memory.

## Not yet done

- The host and the store (#11), and the quickstart with the library desk example (#12).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
