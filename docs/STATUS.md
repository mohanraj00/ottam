# Status

2026-12-11. The repository has the governance files, the project standard and the first parts of the specification. It has no conformance vector, no source code and no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1` (#5);
- the check of a declaration and its reason codes (#5);
- the activation record and the start of the host (#5);
- the event, the queue, the pass, the effect record, the timers and the notifications (#6).

## Next

Issue #7: the admission gate.

## Not yet done

- The specification of the admission gate, the router call and the replay (#7 to #9).
- The conformance vectors and their runner (#10).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
