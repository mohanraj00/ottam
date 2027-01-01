# Library desk

This example runs the loop of ottam for one user of a library desk, in one process. [docs/QUICKSTART.md](../../docs/QUICKSTART.md) gives the command, the output and a description of each pass.

```sh
go run .
```

| File | Content |
|---|---|
| `declaration.json` | The declaration of the application |
| `graph.json`, `table.json` | The vazhi graph file and the vazhi table file |
| `activation.json` | The activation record of version 1 of the declaration |
| `main.go` | The program: the decisions of the application, the registered scripts and the three events |
| `expected.txt` | The expected output. It comes from the specification, by hand, and not from a run of the example. |

The four data files are exact copies of the `desk` fixtures in `conformance/fixtures/`, and `make check` compares them. `make check` also runs the example and compares its output with `expected.txt`.

## Replies with fixed text

The folder `reply/` has a second program, with the third form of the declaration. It shows a reply with a card, a request for one field, and a plan that is stale because the member changed a value. Run it from this folder:

```sh
go run ./reply
```

`reply/declaration.json` is an exact copy of the fixture `desk-3-replies.declaration.json`. The third form is not released.

## Work that a service confirms

The folder `confirm/` has a third program, also with the third form of the declaration. The outcomes `loan-renewed` and `book-collected` have the proof `confirmed`. The program shows these rules:

- The member writes that the book is renewed. The status is `reported`, and the step stays in the list.
- The service does the renewal and gives a reference. The outcome is proved, and the step leaves the list.
- The answer of the second service is lost. The status is `uncertain`, and the host sends nothing again. The member presses the step again. The request has the same key, so the service does not do the work a second time.
- The member has a new loan. The application starts a new period, and the next request has a new key.

```sh
go run ./confirm
```

`confirm/declaration.json` is an exact copy of the fixture `desk-3-repeated.declaration.json`. The two services are synthetic and operate in the process of the example. `confirm/expected.txt` comes from the specification, by hand.

## The context and the output of a model call

The folder `context/` has a fourth program, also with the third form of the declaration. It shows the exact bytes that a model on the device would get for a reply. The program calls no model, and it shows the fixed text of the same plan. It then checks two fixed outputs that take the place of a model: one has a slot for the branch, and one has the value and is refused. It asks ottam to release the good output, and the pass record then names the function. For the next message of the member, the context has the earlier turn, with the slot and not the branch. It also shows three refusals of a context: a function that does not declare a text of the plan, a function with a remote model, and a plan that is not current.

```sh
go run ./context
```

`context/declaration.json` is an exact copy of the fixture `desk-3-chat.declaration.json`. `context/expected.txt` comes from the specification, by hand.

Each name and each number is synthetic. The example calls no model, and it opens no network connection.
