# Status

2026-12-11. The repository has the governance files, the project standard and the first part of the specification. It has no conformance vector, no source code and no release.

## Specification

[SPEC.md](../SPEC.md) is a draft. It has these parts:

- the declaration in its first form, `declaration/1` (#5);
- the check of a declaration and its reason codes (#5);
- the activation record and the start of the host (#5).

## Next

Issue #6: the event, the queue and the pass.

## Not yet done

- The specification of the event, the queue, the pass, the admission gate, the router call and the replay (#6 to #9).
- The conformance vectors and their runner (#10).
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
