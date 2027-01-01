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

Each name and each number is synthetic. The example calls no model, and it opens no network connection.
