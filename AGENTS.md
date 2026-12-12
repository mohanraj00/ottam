# Agent workflow

Read [CONSTITUTION.md](CONSTITUTION.md), this file, then [docs/STATUS.md](docs/STATUS.md). GitHub issues own current work.

## Shared harness setup

Codex reads this entry point. `CLAUDE.md` and `GEMINI.md` import the constitution and this file, for Claude Code and agy (Antigravity). Shared skills live in `.agents/skills/`. `.claude/skills` is a relative link to that folder. If your harness does not find a skill, read its `SKILL.md` directly. Edit shared instructions only at their owning path.

For spec, vector or core work, read [.agents/skills/spec-workflow/SKILL.md](.agents/skills/spec-workflow/SKILL.md).

## Layout

The repository has the specification, a draft in `SPEC.md`, the conformance vectors with their runner, the Go core, the host and one example. The first release is `v0.1.0`. This is the layout. The folder `docs/contracts/` is planned:

- `SPEC.md` and `docs/contracts/`: the normative specification, with clause IDs.
- `conformance/`: the JSON vectors, their runner, the check of the set and the null implementation. [conformance/README.md](conformance/README.md) gives the vector format.
- `core/`: the Go module of the core. The core is a pure function from a state and an event to a transition. `core/router.go` is the one file that calls vazhi. `core/cmd/` has the commands `ottam-conform` and `ottam-check`.
- `host/`: the Go module of the host for one process. It commits each transition and does each effect. `host/store.go` has the store contract and the store in memory.
- `examples/`: neutral synthetic examples. `examples/library-desk/` is the example of [docs/QUICKSTART.md](docs/QUICKSTART.md). `make check` compares its output with `expected.txt`.
- `tests/`: the tests that the vectors cannot express.
- `tools/`: the project check and the Claude review tool.
- `docs/`: the status, the quickstart, the review rules and the release notes in `docs/releases/`.

Do not add a model call, a network call, a clock, a store or a random value to the core. The core does not rank steps. Vazhi ranks them.

## Work

1. Start from a GitHub issue with a workflow and completion criteria.
2. Inspect the working tree. Keep unrelated edits.
3. Use a task branch and a PR. The branch prefix names the harness: `claude/`, `codex/` or `agy/`.
4. Change the spec before the code. Cite clause IDs in vectors, code and PRs.
5. Write the expected outcome of a vector before you run an implementation against it.

After each change, run:

```sh
make check
```

Keep scratch work and raw runs outside the checkout and outside synced folders, for example iCloud.

## Review

A harness does not review its own change. Ask the other harness for a review in a PR comment on GitHub: Claude Code writes `@codex review`. Codex and agy write `@claude review this PR. Use the Review guidelines in AGENTS.md.` If that reviewer is not available, run the shared agy fallback, `gates/cross_review.py` of `mohanraj00/.github` at the gate pin. A security-relevant change also needs a security review. [docs/REVIEW.md](docs/REVIEW.md) owns the request rules, the fallback, fork PR acceptance and the CI scope.

## Review guidelines

Flag these as high priority in a PR review:

- A model call, a network call, a clock or a random value in the core.
- A change of the order of the ranked list from vazhi, or more steps to a model than the list limit of the declaration.
- A fact that a model admits, or information about a user that becomes a fact outside the admission gate.
- A network connection with data of a user that does not pass the disclosure gate, or a field that a function did not declare.
- A direct identifier in a request to a remote model, or text of a user that goes to a remote model before the screen.
- Data of a user in a log, in telemetry or in a store of shared knowledge.
- A capture with no receipt, or a replay that calls a model, sends a notification or does an external action.
- A loop run from a declaration that is not activated.
- A default in place of a missing value, or a refusal that changes into a result.
- A vector whose expected outcome came from an implementation run.
- A refusal vector with no positive pair.
- A dependency in the core that principle 14 of the constitution does not permit.
- A name of a real product, brand, customer or person in the spec, the vectors or the examples.
- Private material, credentials or generated binaries.
- A removed failure case.

End a code review with one line. If `.github/gates.json` or the shared categories of the gates mark a changed path as security-relevant, write `Security review: needed`, with the reason. If not, write `Security review: not needed`. A security review does not end with this line.

## Records and publication

The governance block of the [constitution](CONSTITUTION.md#governance) owns the approval rule for each tag, release, package publication and outreach. An engineering task does not approve a promotion or a change to a different repository. Report security concerns as [SECURITY.md](SECURITY.md) says.

## Writing

Docs, issues, commits and comments use ASD-STE100 Simplified Technical English. Normative clauses use RFC 2119 keywords. Do not use em dashes or filler words.
