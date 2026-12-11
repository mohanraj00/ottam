# Status

2026-12-11. The repository has the governance files, the project standard and the first specification. It has no conformance vector, no source code and no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1`, its check and its reason codes (#5);
- the activation record and the start of the host (#5, #8);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6);
- the admission gate: the proposal, the checks, the decision of the application, the revision and the receipt (#7);
- the needs, the task instances, the router call, the action check and the suggested step (#8);
- the pass record and the replay with its four results (#9).

## Next

Issue #10: the conformance vectors and their runner.

## Not yet done

- The conformance vectors and their runner (#10).
- The core and the host (#11 and #12).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
