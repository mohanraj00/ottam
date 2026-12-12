# Changelog

Each release has an entry. The newest entry is first.

## Unreleased

## v0.1.0

Release v0.1.0 is the first release. The formats and the API are not stable before 1.0. The [release notes](docs/releases/v0.1.0.md) give the content, the stability statement and the limits of the release.

- The governance files and the project standard.
- The specification, a draft in `SPEC.md`: the declaration, its check, the start, the events, the pass, the effects, the admission gate, the router call, the pass record and the replay (#5 to #9, #29).
- The conformance vectors, their runner and the null implementation (#10). The set has 155 vectors.
- The Go core in `core/`, with the operations `check`, `start`, `intake`, `pass` and `replay` (#11). It passes each conformance vector. Its one dependency is the vazhi core `v0.1.0`.
- The commands `ottam-conform` and `ottam-check` (#11).
- The host for one process in `host/`, with the store contract and a store in memory (#11).
- The quickstart in `docs/QUICKSTART.md` and the library desk example in `examples/library-desk/` (#12).
- The module of the host needs the core `v0.1.0`. Thus an application outside this repository can get the host after the tags `core/v0.1.0` and `host/v0.1.0` (#38).
- The security boundary of the released code in `SECURITY.md` (#38).
