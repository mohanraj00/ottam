# ottam

Ottam is an application runner for nondeterministic applications. The owner of an application declares its parts, and ottam runs its loop. The name is the Tamil word for "run" or "flow".

Status: the first specification is a draft in [SPEC.md](SPEC.md). The newest release is `v0.3.0`: the Go core, a host for one process, the contract tests of a store and one example. The formats and the API are not stable before 1.0. See the [release notes](docs/releases/v0.3.0.md) and [docs/STATUS.md](docs/STATUS.md). To run the example, read [docs/QUICKSTART.md](docs/QUICKSTART.md).

## The problem

A deterministic application has its control flow in code. That code decides the next step, and it gives the same result each time.

An application with a language model in each turn has no such code. A response of a user can give facts, start a task or change the next step. You cannot replay that turn, test it with an exact check, or know which data of a user left the application.

## The idea

The owner of an application writes one versioned declaration: the outcomes, the fact types, the functions, the views and the tunable values. A person accepts each version before its activation. Ottam runs the loop of each user from the activated version:

- One event is one pass of the loop. The core is a pure function: it takes a state and an event, and it returns the changes, the receipts and a list of effects. The host commits each transition and does the effects.
- Information about a user becomes a fact only through the admission gate. A model can only propose. The application decides the admission of each fact.
- Each network connection that carries data of a user passes the disclosure gate. A function declares each field that it sends, and the gate refuses a field that is not declared.
- Vazhi ranks the next steps. Ottam gives a model only the first steps of the ranked list, and it does not change their order.
- A component of the UI shows a fact only through a declared binding.
- Each event that captures information about a user has a receipt. A replay of a pass checks the state and the ranked list, and it calls no model.

For example, a library desk declares the outcome "the member has a library card". The member answers a question in a chat. The answer proposes a fact. The application admits it through the admission gate, and vazhi ranks the next step.

## What it is not

- It is not a model runtime or an agent framework.
- It is not a general workflow engine or a rule engine.
- It is not a UI kit or a database engine.
- It is not an identity provider or a payment service.
- It does not rank steps, decide the admission of a fact, decide an approval or write a response.

## What the repository has

- A specification with clause IDs.
- Conformance vectors in JSON. Each expected outcome comes from the specification or from a calculation by hand.
- A Go core that uses only the standard library and the vazhi core.
- A host for one process, with a store in memory and the contract tests for each other store.
- The same host for a web browser, as WebAssembly, with a store in memory only.

## Documents

- [CONSTITUTION.md](CONSTITUTION.md): the purpose, the boundaries and the principles.
- [SPEC.md](SPEC.md): the specification, a draft.
- [docs/QUICKSTART.md](docs/QUICKSTART.md): the library desk example in one process.
- [docs/releases/v0.3.0.md](docs/releases/v0.3.0.md): the release notes of the newest release.
- [AGENTS.md](AGENTS.md): the workflow and the review guidelines.
- [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
