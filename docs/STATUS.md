# Status

2026-12-11. The repository has the governance files, the project standard, the first specification and the conformance vectors of all parts except the replay. It has no source code and no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1`, its check and its reason codes (#5);
- the activation record and the start of the host (#5, #8);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6);
- the admission gate: the proposal, the checks, the decision of the application, the revision and the receipt (#7);
- the needs, the task instances, the router call, the action check and the suggested step (#8);
- the pass record and the replay with its four results (#9).

## Conformance vectors

[conformance/](../conformance/README.md) has the vectors, the runner, the check of the set and the null implementation (#10). The vectors cover the declaration check, the start, the event intake, the pass, the admission gate, the needs, the router call, the action check, the suggested step, the timers and the notifications. `make check` shows that the null implementation fails each vector.

## Next

Issue #10: the vectors of the replay. They wait for two decisions of the owner: the state of an effect between two passes of a replay, and the input names of `replay`.

## Not yet done

- The vectors of the replay (#10).
- The core and the host (#11 and #12).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
