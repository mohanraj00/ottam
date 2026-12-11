# Status

2026-12-11. The repository has the governance files, the project standard, the first specification and its conformance vectors. It has no source code and no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1`, its check and its reason codes (#5);
- the activation record and the start of the host (#5, #8);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6);
- the admission gate: the proposal, the checks, the decision of the application, the revision and the receipt (#7);
- the needs, the task instances, the router call, the action check and the suggested step (#8);
- the pass record and the replay with its four results (#9).

## Conformance vectors

[conformance/](../conformance/README.md) has the vectors, the runner, the check of the set and the null implementation (#10). The vectors cover the declaration check, the start, the event intake, the pass, the admission gate, the needs, the router call, the action check, the suggested step, the timers, the notifications and the replay. Each reason code has a refusal vector with a positive pair. `make check` shows that the null implementation fails each vector.

## Next

Issue #11: the Go core. It must pass each vector.

## Not yet done

- The core and the host (#11 and #12).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
