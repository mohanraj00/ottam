# Conformance vectors

This folder has the conformance vectors of [SPEC.md](../SPEC.md) and their runner. An implementation of the ottam core in any language conforms when it passes each vector.

Each expected outcome comes from the specification or from a calculation by hand. No expected outcome comes from an implementation run. A digest in a vector is the SHA-256 value of the exact bytes of an input (N-6). A standard tool calculates it, and no implementation of ottam does. The value of `event_tag` in a vector comes from the module `hmac` of Python.

## Files

| Path | Content |
|---|---|
| `vectors/<topic>/<id>.json` | One vector in each file. The folder name is the topic that the vector mainly tests. |
| `fixtures/` | The files that two or more vectors use: the library desk declaration, its graph, its table and its activation record. |
| `run.py` | The runner. It starts a command for each vector and compares the result. |
| `check_set.py` | The check of the set against `SPEC.md`. It starts no implementation. |
| [`../tests/requirements.json`](../tests/requirements.json) | The requirement map: an entry for each clause that the vectors do not show in full. |
| `null.py` | The null implementation. It gives an empty result, and it must fail each vector. |

`.gitattributes` sets `-text` on this folder. Thus a change of the line ends cannot change the digest of a file.

## Fixtures

| File | Content |
|---|---|
| `desk.graph.json` | The vazhi graph file of fixture A of `SPEC.md`, with the bytes of the example in section 4. |
| `desk.table.json` | The vazhi table file of fixture A, with the bytes of the example in section 12. |
| `desk.declaration.json` | The declaration of the library desk of section 4, with the digests of the two files above. It also has the field `loan.fine` of the type `decimal`, from 0 to 50, because the example has no decimal field. The list limit is 2. |
| `desk-limit-1.declaration.json` | The same declaration with the list limit 1. |
| `desk-default.declaration.json` | The same declaration with no member `policies`. |
| `desk-listeners.declaration.json` | The same declaration with the task `reserve` as a listener of `desk-action` and of `desk-suggestion`. |
| `desk-3.declaration.json` | The declaration of the library desk in the third form. `member-known` and `book-reserved` have the proof `saved`. `loan-renewed` has the proof `confirmed` with the service `renewals`, which reads the card number. `book-collected` has the proof `confirmed` with the service `collections`, which reads the title and the fine. The view `member-card` has bindings for the card number, the branch and the title of the reservation. The view `branch-list` has the branch, with no edit. |
| `desk-3-version-2.declaration.json` | The version 2 of that declaration, with no other change. |
| `desk-3-replies.declaration.json` | The declaration `desk-3` with an event type of the kind `reply` and ten reply texts. |
| `desk-3-functions.declaration.json` | The declaration `desk-3-replies` with the reply text `hours`, four functions, two passages and two sources. The digests of the sources are the SHA-256 values of the texts `North closes at 18:00.` and `A loan is 21 days. Café guests can read here.` with no line end. |
| `desk-3-display.declaration.json` | The declaration `desk-3-functions` with the event type `desk-display` |
| `desk-3-chat.declaration.json` | The declaration `desk-3-display` with two functions that get earlier turns, `hours-chat` and `step-chat` |
| `desk-3-unknown.declaration.json` | The declaration `desk-3`, in which the branch and the title permit the answer "I do not know" and the fine has `allow_unknown` `no`. It also has the event type `title-form`, with the task `reserve` as its listener. |
| `desk-3-scale.declaration.json` | The declaration `desk-3`, in which the fine has the `scale` `2`. |
| `desk-3-items.declaration.json` | The declaration `desk-3` with the fact type `borrower`, which has three items maximum with a name and a birth year. It also has the event type `borrower-form`, with the task `reserve` as its listener. |
| `desk-3-item-needs.declaration.json` | The declaration `desk-3-items` in which the outcome `book-reserved` also needs a complete list of borrowers and a birth year of each one. |
| `desk-3-item-calculations.declaration.json` | The declaration `desk-3-item-needs` with the calculation `borrower-fee`. It reads the birth year of each borrower and needs a complete list. |
| `desk-3-item-services.declaration.json` | The declaration `desk-3-item-needs` with a list in the service `renewals`. It gets the name of each borrower and needs a complete list. |
| `desk-3-item-views.declaration.json` | The declaration `desk-3-item-needs` with two more views. `borrowers` shows one field and the list of the borrowers. `borrower-names` shows only the names, and the person cannot add or remove a borrower there. |
| `desk-3-item-context.declaration.json` | The declaration `desk-3-item-views` with the reply texts, the functions and the sources of `desk-3-chat`, and three more reply texts. Three more functions get the list of the borrowers. |
| `desk-3-item-replies.declaration.json` | The declaration `desk-3-item-context` with five more reply texts, which show the names, the birth years and the number of the borrowers. One more function names three of these texts. |
| `desk-3-item-selection.declaration.json` | The declaration `desk-3-item-context` with the field `reservation.collector`, which selects one borrower. It also has a view, a reply text and a function for this field. |
| `desk-3-agreements.declaration.json` | The declaration `desk-3-repeated` with two destinations, three agreements and an event type of the kind `agreement`. |
| `desk-3-disclosure.declaration.json` | The declaration `desk-3-item-context` with two destinations, two agreements, three functions with the route `remote`, the rules of the screen and an event type of the kind `disclosure`. |
| `desk-3-decided.declaration.json` | The declaration `desk-3`, in which `member-known` has the proof `decided` with the calculation `membership`. The calculation reads the branch and the card number. Its digest is the SHA-256 value of the text `membership 1` with no line end. |
| `desk-3-decided-version-2.declaration.json` | The version 2 of that declaration, with no other change. |
| `desk-3-repeated.declaration.json` | The declaration `desk-3`, in which `loan-renewed` has the period `repeated`, with an event type of the kind `period`. |
| `desk-no-collect.table.json` | The table of fixture A with no entry for the step `collect-book`. Vazhi refuses it. |
| `desk.activation.json` | The activation record of `desk.declaration.json`. |
| `shop.graph.json`, `shop.table.json` | The vazhi files of the toy shop: the outcomes `parcel-known` and `parcel-sent`, and the step `send-parcel`. |
| `shop.declaration.json` | A declaration of the second form for the toy shop, with the calculation `delivery-price`. The digest of the calculation is the SHA-256 value of the text `toy shop delivery price, program 1` with a line end. |
| `shop-2.declaration.json` | The version 2 of that declaration, with a different digest of `delivery-price` and with one more calculation, `delivery-days`. |

These digests occur in the vectors:

| File | Digest |
|---|---|
| `desk.graph.json` | `sha256:d696f33e53f66fc6d959bcda0725212374120f08ff4070ffb2cdfe558a5407db` |
| `desk.table.json` | `sha256:1ae524dbe817a2bf08bb46110b72e3a8afeae1f25d93788c625bec89e41431c4` |
| `desk.declaration.json` | `sha256:04d4b5fa09dbeaaa0eec24dbacea95cfae86c746c5e9d86be085360e2408d927` |
| `desk-limit-1.declaration.json` | `sha256:977a7a62f5026817b550375ec33de3b1349f1314521fd9a990b70a2f2cb62c34` |
| `desk-default.declaration.json` | `sha256:6b503e8b322dbe4c4045f4f1939ffc91c6ee01ab773116a1096fb6792ca618b8` |
| `desk-listeners.declaration.json` | `sha256:3a5f06b74784ddbef4fdefc5d4308b406e1c3d7ab56be15ac1087e66b1a3c863` |
| `desk-3.declaration.json` | `sha256:ca125e0c0197d5a16b2f039e0550bfec5479b4762cfa802e5d3304e545610bcd` |
| `desk-3-version-2.declaration.json` | `sha256:d146e630d0b164054494d62ab1f5aa99586a525c15d6014eec3ddf68d1706707` |
| `desk-3-replies.declaration.json` | `sha256:1018e365e4675578c8bcfddae0c1d125eef4b7c846b5d35d9ab8f31fbca34e54` |
| `desk-3-functions.declaration.json` | `sha256:91b1b21b349e2ce44cd54f782b68d55d2f201a4ab5e402823b83e581b9d56268` |
| `desk-3-display.declaration.json` | `sha256:1de3b9eea86c9d041050043ed632c14cdd5651b0d331546539b3a0ef17009720` |
| `desk-3-chat.declaration.json` | `sha256:9338c96c2d08ec3353eddd934398e6a3b9620b8775ade08b15fc0436327053bc` |
| `desk-3-unknown.declaration.json` | `sha256:89bd92d9acf9257bfb9dc55a56d6dacb8a5f8d6aaf206b0121b352c5d3413a92` |
| `desk-3-scale.declaration.json` | `sha256:4bb42257213178915cf296cf5026d51816fb9198d10113ea40bbf35eff3b6882` |
| `desk-3-items.declaration.json` | `sha256:0baacd7fc09ca52b19a900b41e17556cdef9fc649091f011545cca1adea8bdcd` |
| `desk-3-item-needs.declaration.json` | `sha256:a5245b5e1b05a05a7b6699a47297ab19dab7a1c2ac76e7ea809dc6c0a64dd6b2` |
| `desk-3-item-calculations.declaration.json` | `sha256:aaa5695216f764046df7ba0ce37db8f99dd5c6d5b01e2ee35ae94b19510d6aef` |
| `desk-3-item-services.declaration.json` | `sha256:1f85dd5de352505efd0e11e1a3b751d6e51dfb63160f53375b26cf0f34f0e59f` |
| `desk-3-item-views.declaration.json` | `sha256:655a381d892305ba01a33d41b1ab540b843e38dbc2ccb0f1164269db5d713086` |
| `desk-3-item-context.declaration.json` | `sha256:7f3ef1e3752fad416ecc8dab4120aa125b6d63b0eaf84905018b9cf5337ce4d3` |
| `desk-3-item-replies.declaration.json` | `sha256:67c5501ea17be8f9c353b98f8febd6df240bbfe64b2b1a5a3d1e85e849c94b8d` |
| `desk-3-item-selection.declaration.json` | `sha256:a340181dab4c54c960294f3381b52546d3ba8dfebf77a9cd28089cc807e18afe` |
| `desk-3-agreements.declaration.json` | `sha256:b661bb02f0969e4728219f858bc128e3b314f183771477fca9f07bd610618652` |
| `desk-3-disclosure.declaration.json` | `sha256:2fe4e737a217f0ea0c34d165892331fada57a4db747ec81ecc276d2b548a3897` |
| `desk-3-decided.declaration.json` | `sha256:a316fa21e67f72188769ffc0e7e56dbf1906746412556289677f1088d6c380a1` |
| `desk-3-decided-version-2.declaration.json` | `sha256:e16f6f437fcfbc0146278886d9b3cdf96437c05a4ae2a21559a596ebb9d3ae0b` |
| `desk-3-repeated.declaration.json` | `sha256:4f87f05532750f384207c400aac089aed09d9df1b1a47aa7b16cdd5e20da6194` |
| `desk-no-collect.table.json` | `sha256:a9827ac7ad29cc2597ae6df1f03ee1ad4f957e7ca98ef6211bd166630be61fb6` |
| `shop.graph.json` | `sha256:4408dfb461fb5425543363a167665491905221c0e6d4264a656933e4b0222939` |
| `shop.table.json` | `sha256:d20250af61658c4adfe9b08cc1e5f10f561076a366c11de5ea05556177f6955e` |
| `shop.declaration.json` | `sha256:a924cb164f4a347667a662026aa545d5490d439540eb0abc98400affa32c2ba9` |
| `shop-2.declaration.json` | `sha256:716b0323fb10c6de63291969832c10fc3590ca07cefd370b6c3e81114b160598` |

## Vector

A vector is one JSON object with these members:

| Member | Value |
|---|---|
| `id` | The ID of the vector. It is equal to the file name without `.json`. |
| `clauses` | The clause IDs of `SPEC.md` that the vector tests, one or more. |
| `title` | One or more sentences that tell what the vector shows. For a calculated value, the title gives the calculation. |
| `operation` | `check`, `start`, `intake`, `pass`, `pass-2`, `pass-3`, `withdraw`, `replay`, `replay-2`, `replay-3`, `replay-4`, `view`, `reply`, `context`, `model-output`, `display`, `release`, `edit`, `screen`, `seal`, `check-seal` or `restore`. |
| One member for each input | The inputs of the operation, from the table below. |
| `expected` | The expected result, in the JSON form of the specification. |
| `pair` | The ID of the positive pair. Only in a vector with a refusal or with a code of X-7. The pair has the same operation and the status `ok`, and it does not have that code. |

The inputs of each operation have these names. The specification uses the same names in the member `input` of a refusal.

| Operation | Inputs | Clauses |
|---|---|---|
| `check` | `declaration`, `graph`, `table` | C-1 |
| `start` | `activation`, `declaration`, `graph`, `table`, `scripts`, `calculations`, `services` | H-2, H-3, H-5, H-6, Q-13 |
| `intake` | `declaration`, `graph`, `table`, `event` | E-3 |
| `view` | `declaration`, `graph`, `table`, `state`, and `view`, the bytes of the ID of a view | J-3 |
| `reply` | `declaration`, `graph`, `table`, `state`, `event` | Z-6 |
| `context` | `declaration`, `graph`, `table`, `state`, `event`, `call`, `sources` | CX-5 |
| `model-output` | `declaration`, `graph`, `table`, `state`, `event`, `call`, `output` | MT-3 |
| `display` | `declaration`, `graph`, `table`, `state`, `event` | DS-6 |
| `release` | `declaration`, `graph`, `table`, `state`, `event`, `record`, and `key`, the key of the pass | DG-10 |
| `edit` | `declaration`, `graph`, `table`, `edit` | J-6 |
| `screen` | `rules`, and `text`, the bytes of a free text | I-1 |
| `seal` | `store`, the bytes of the name, `key`, the seal key, and `content` | SL-3 |
| `check-seal` | The inputs of `seal`, and `mark` | SL-4 |
| `restore` | `cause`, the bytes of the cause, `state`, `last`, the bytes of a count, `time`, the bytes of a time, `key`, and `records`, an array of inputs | SL-12 |
| `pass` | `declaration`, `graph`, `table`, `state`, `event`, `calls` | P-4, P-8 |
| `pass-2` | The inputs of `pass`, and `key` | P-12 |
| `pass-3` | The inputs of `pass-2` | V-1 |
| `withdraw` | `declaration`, `graph`, `table`, `state`, `event`, `key`, and `records` and `queued`, each an array of inputs | G-4 |
| `replay` | `files`, `events`, `records`, each an array of inputs | Y-2 |
| `replay-2` | The inputs of `replay`, `after`, and `keys`, an array of inputs | Y-11 |
| `replay-3` | The inputs of `replay-2`, and `sourced` | V-10 |
| `replay-4` | The inputs of `replay`, `last`, and `keys`, `starts` and `start_keys`, each an array of inputs | G-9 |

`content` is a JSON object with `progress`, `ids` and `records` (SL-1). `progress` has the strings `queue`, `passes`, `effects`, `sent` and `records`. An entry of `ids` has `id`. An entry of `records` has the strings `kind`, `sequence` and `number`, and `bytes`, the base64 string of the exact bytes. For `check-seal`, the progress and each entry also have `tag`. `mark` is a JSON object with the strings `queue`, `passes` and `sent`.

A `start` vector with no member `activation` is a start with no activation record (H-2). A `start` vector with no member `calculations` is a start with no registered calculation (H-6), and one with no member `services` is a start with no registered service (Q-13). The inputs `scripts`, `calculations`, `services` and `calls` are JSON texts: the array of H-5, the array of H-6, the array of Q-13 and the array of P-8.

The codes of X-7 of a vector of `pass`, `pass-2` or `pass-3` are the codes of its expected pass record: `code` of each entry of `admission`, `code` of `action`, of `suggestion`, of `period`, of `reply`, of `display`, of `agreement` and of `disclosure`, and each entry of `codes`.

## Input

An input gives the exact bytes of a file, a state, an event or a JSON text. It is an object with exactly one of these forms:

| Form | Bytes |
|---|---|
| `file` | The bytes of a file in this folder. The path is relative. The member `sha256` gives the SHA-256 value of the file, and the runner checks it. |
| `text` | The UTF-8 bytes of the string. |
| `base64` | The bytes that the base64 string gives. This form is for bytes that are not valid UTF-8. |
| `json` | The UTF-8 bytes of a JSON text of the value, with no white space and with the members in the order of the vector. Use this form only when the result does not depend on the exact bytes. |
| `parts` | The UTF-8 bytes of the parts, one after the other. A part is a string or a repeat object. |

A repeat object has the members `repeat`, `count` and `separator`. The count is a number from 0 to 9999. It gives the string of `repeat` for each index from 1 to `count`, with the separator between two items. In each item, the character `#` becomes the index as 4 digits, for example `0001`.

The forms `file`, `text` and `parts` can have the member `pad_to`. The runner then adds space bytes after the input until it has that number of bytes.

## Command

The runner starts the command one time for each vector. It does not use a shell. The command reads one JSON object from the standard input. That object has the member `operation` and one member for each input of the vector. Each input is a base64 string of its exact bytes. The inputs `files`, `events`, `records` and `keys` are arrays of these strings, in the order of the vector. The command takes no file path.

The command writes the result of the operation as one JSON object to the standard output, and it ends with the exit code 0.

A vector passes when the result is equal to `expected` as a JSON value. The runner ignores a member `detail` that is a string (X-4) in the result and in each object that is the value of a member `vazhi`, which is a result of vazhi. A vector fails when the results are different, when the output is not one strict JSON value, when the exit code is not 0, or when the command does not end in the time limit.

## Run

```sh
python3 -B conformance/run.py --command "<command of the implementation>"
```

The runner writes one JSON object: `command`, `total`, `passed` (the IDs of the vectors that passed) and `failed`. Each entry of `failed` has the `id`, a `reason` and, if the command gave a JSON object, the `actual` result. The option `--out` writes this object to a file. The option `--jobs` gives the number of vectors that run at the same time. It does not change the result.

| Exit code | Meaning |
|---|---|
| 0 | Each vector passed. |
| 1 | One vector or more failed. |
| 2 | The set or the command line has a fault. No result is valid. |

`make check-conformance` runs the tests of the runner, the check of the set with `--complete` and the runner against the null implementation. The null implementation must fail each vector. It also runs the tests of the core and of the host. Then it runs the runner against the command `ottam-conform` of the core, in `core/cmd/`. The core must pass each vector. `make check` includes `make check-conformance`.

## Check of the set

```sh
python3 -B conformance/check_set.py --complete
```

The check reads each vector and `SPEC.md`. It fails for these faults:

- A vector that does not have the members above, or an input that does not give bytes.
- A vector with no clause ID.
- A clause ID, a reason code of X-6 or a code of X-7 that `SPEC.md` does not define.
- A refusal vector or a vector with a code of X-7 that has no valid positive pair.
- An entry of the requirement map with a clause ID that `SPEC.md` does not define, with a missing member, or with a test that does not exist.
- With `--complete`: a clause with no vector and no entry in the requirement map, a reason code of X-6 with no refusal vector, or a code of X-7 with no vector.

The report gives the number of clauses, of those that only vectors cite, of those with a test entry, of exceptions and of duties. An entry with two forms counts in each of them. The report also gives the number of entries with only a `duty`.

## Add or change a vector

1. Change `SPEC.md` first, if the behavior changes.
2. Write the vector by hand. Write each calculation in the title.
3. For a refusal and for a code of X-7, name the positive pair.
4. If one call cannot show a clause in full, add an entry to the requirement map.
5. Run `make check`.

Do not write an expected result from the output of an implementation. If an implementation and a vector differ, find the cause in `SPEC.md`.

## Requirement map

A vector tests one call of an operation. One call cannot show some clauses in full, for example a duty of the host, of a store or of the application. The file [tests/requirements.json](../tests/requirements.json) has an entry for each of these clauses. The entry replaces the citations of the vectors for that clause. An entry has one or more of three forms:

| Members | Meaning |
|---|---|
| `tests` and `fault` | `tests` names one or more tests that observe the clause. `fault` names one wrong behavior and the assertion that then fails. |
| `reason` and `issue` | An exception: no test of this repository can observe the clause. `issue` names the issue that has the work or the decision. |
| `duty` | A part of the clause that another party must do, for example the application. `party` names the party. `text` is the exact sentence of the clause that gives the duty. `reason` tells why ottam cannot observe it. |

Do not use `duty` for a rule that ottam must obey. If the clause also has such a rule, the entry also needs one of the two other forms.

A test has a `tier` and a `test`. For the tier `vector`, `test` is the ID of a vector. For the tier `unit`, `test` is `<file>::<function>`, with the path from the root of the repository. The contract tests of a store are not functions with the name `Test`. An entry for one of them names `TestMemory` and `TestPlantedFaults`, and its `fault` names the contract test.

The check proves that each clause has a test, an exception or a duty, and that each test exists. It does not prove that the test observes the clause. For each new or changed entry, read `fault` and find the assertion in the test. If the assertion cannot fail for that fault, the entry is wrong. For each new or changed `duty`, read the full clause. The check does not find a rule for ottam that the entry does not name.
