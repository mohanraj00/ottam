# Changelog

Each release has an entry. The newest entry is first.

## Unreleased

- The governance files and the project standard.
- The specification, a draft in `SPEC.md`: the declaration, its check, the start, the events, the pass, the effects, the admission gate, the router call, the pass record and the replay.
- The conformance vectors, their runner and the null implementation.
- The Go core in `core/`, with the operations `check`, `start`, `intake`, `pass` and `replay`. It passes each conformance vector. Its one dependency is the vazhi core `v0.1.0`.
- The commands `ottam-conform` and `ottam-check`.
- The host for one process in `host/`, with the store contract and a store in memory.
- The quickstart in `docs/QUICKSTART.md` and the library desk example in `examples/library-desk/`.
