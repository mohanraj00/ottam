# Ottam specification

Status: draft. The [constitution](CONSTITUTION.md) has authority over this specification. This specification has authority over each implementation.

This document defines the first form of the declaration (`declaration/1`), its check and the activation record. Later sections add the event, the pass, the admission gate, the router call and the replay.

## 1. Conventions

The keywords MUST, MUST NOT, SHOULD, SHOULD NOT and MAY have the meaning that RFC 2119 gives.

Each clause has an ID: a prefix, a hyphen and a number, for example `D-3`. A clause ID never changes its meaning. If a clause goes out of this specification, no other clause gets its ID.

| Prefix | Topic |
|---|---|
| `X` | Results and reason codes |
| `N` | Names, values and JSON |
| `D` | Declaration |
| `C` | Check of a declaration |
| `H` | Activation and the start of the host |

A paragraph that starts with "Example" or "Note" is not normative. The domain of each example is a library desk.

In this specification, these terms have one meaning:

- "The core" is an implementation of the pure function of ottam and of its operations.
- "The host" is the part of ottam that starts first, calls the core, commits each transition and does each effect.
- "The application" is the code of the owner that uses ottam. "The owner" is the owner of the application.
- "Vazhi" is the router. This specification uses the vazhi specification with the rule version `1`, as the vazhi release `v0.1.0` has it. A clause of that specification has the word "vazhi" before its ID, for example vazhi C-9.

## 2. Results and reason codes

**X-1.** Each result of a core operation MUST be one JSON object. Its member `status` MUST be one of the statuses that the operation defines. The status set of each operation is closed.

**X-2.** A result with the status `refused` is a refusal. A refusal MUST have exactly one reason code of X-6, in the member `reason`. A refusal MUST have the member `input`, which names the input that has the fault.

**X-3.** A refusal MUST have the member `subject` if X-6 marks its reason code with "subject". A refusal with a different reason code MUST NOT have this member. The subject MUST be an object with exactly two members: `kind` and `id`. `kind` MUST be one of `fact-type`, `field`, `outcome`, `step`, `task` and `event-type`. `id` MUST be a full match of the grammar of that kind (N-2, N-3). The core MUST NOT copy text that failed a grammar into a result.

**X-4.** A result MAY have the member `detail`, a string for a person. This text is not normative. A comparison of two results MUST ignore it. A result MUST NOT have a member that this specification does not define for it.

**X-5.** An internal fault of an implementation is not a refusal. An implementation MUST NOT give a reason code of this specification to an internal fault.

**X-6.** A refusal MUST use a reason code of this table. The check order of each operation selects the code when an input has two or more faults.

| Reason code | A refusal has this code when | Subject | Clauses |
|---|---|---|---|
| `file-too-large` | A declaration or an activation record has more than 1,048,576 bytes. | | C-2, H-3 |
| `invalid-json` | A declaration is not JSON that N-1 permits. | | N-1, C-2 |
| `unknown-format` | The top value of a declaration is not an object, or its member `ottam` is not `declaration/1`. | | D-1, C-2 |
| `unknown-part` | The top object of a declaration has a member that the first form does not define. | | D-1, D-11, C-2 |
| `invalid-shape` | A declaration has a missing member, an unknown member below the top object, a value of a wrong type, or a digest in a wrong form. | | D-1 to D-9, C-2 |
| `unknown-kind` | A field type, a source, a task kind or an event kind is not a value that the first form defines. | subject | D-4, D-5, D-7, D-8, C-2 |
| `invalid-id` | A string in the position of an ID, a field name or a field path is not a full match of its grammar. | | N-2, N-3, C-2 |
| `invalid-number` | A string in the position of a decimal or a count is not a full match of its grammar. | | N-4, N-5, C-2 |
| `list-limit-out-of-range` | The list limit is a count that is not 1, 2 or 3. | | D-9, C-2 |
| `invalid-range` | The range of a field is not valid for its type. | subject | D-4, C-2 |
| `duplicate-id` | Two entries of one list have the same ID, name or path. | subject | D-3 to D-8, C-2 |
| `too-many-items` | A declaration has more entries than a limit of C-4. | | C-4, C-2 |
| `graph-mismatch` | The member `graph` of the declaration is not the digest of the graph bytes. | | D-2, C-2 |
| `table-mismatch` | The member `table` of the declaration is not the digest of the table bytes. | | D-2, C-2 |
| `vazhi-refused` | The vazhi `check` operation refuses the graph or the table. | | C-3, C-2 |
| `unknown-outcome` | A need rule names an outcome that the graph does not declare. | subject | D-6, C-2 |
| `unknown-field` | A need rule names a field that no fact type of the declaration has. | subject | D-6, C-2 |
| `unknown-step` | A task names a step that the graph does not declare. | subject | D-7, C-2 |
| `unknown-task` | A listener names a task that the declaration does not have. | subject | D-8, C-2 |
| `missing-need-rule` | An outcome of the graph has no need rule. | subject | D-6, C-2 |
| `missing-task` | A step of the graph has no task. | subject | D-7, C-2 |
| `activation-missing` | The host has no activation record. | | H-2 |
| `invalid-activation` | An activation record is not JSON that N-1 permits, or its marker or its shape is not correct. | | H-1, H-3 |
| `declaration-mismatch` | The version or the digest of the declaration is not the version or the digest that the activation record names. | | H-3 |

## 3. Names, values and JSON

**N-1.** Each JSON input of ottam MUST follow the JSON rules of vazhi F-1, F-2 and F-4: strict JSON in UTF-8, no object with one member name two times, and a nesting depth of 8 maximum. Each value in a declaration and in an activation record MUST be a string, an array or an object. A JSON number, `true`, `false` and `null` fail the shape check.

**N-2.** An ID MUST be a full match of the ID grammar of vazhi N-4: `[a-z0-9]+(-[a-z0-9]+)*`, with 64 bytes maximum. The IDs of fact types, outcomes, steps, tasks and event types, and the version of a declaration, use this grammar. Byte order is the order of vazhi N-6.

**N-3.** A field name MUST be a full match of `[a-z0-9]+(_[a-z0-9]+)*`, with 64 bytes maximum. A field path names one field of one fact type: the ID of the fact type, the character `.` and the field name. Example: `member.card_number`.

**N-4.** A decimal MUST be a full match of the decimal grammar of vazhi N-2.

**N-5.** A count MUST be a full match of `0|[1-9][0-9]{0,8}`. Its value is a whole number.

**N-6.** A digest MUST be the string `sha256:` and the SHA-256 value of the exact bytes of a file, as 64 lowercase hex digits. This is the digest of vazhi D-6. The core MUST NOT change the bytes to a canonical form before it calculates a digest.

## 4. Declaration

**D-1.** A declaration is one JSON file. Its top object MUST have these members: `ottam`, `version`, `graph`, `table`, `fact_types`, `needs`, `tasks` and `events`. It MAY have the member `policies`. `ottam` is the marker, the string `declaration/1`. A member of the top object that this list does not have is a part that the first form does not define (D-11).

**D-2.** `version` is an ID (N-2) that the owner gives to the declaration. The digest of the declaration is the digest of its bytes (N-6). `graph` and `table` MUST be the digests of the vazhi graph file and of the vazhi probability table file that the declaration uses. The vazhi specification owns the format of those two files. The declaration names them only by their digests.

**D-3.** `fact_types` MUST be an array of fact types. A fact type MUST be an object with exactly two members: `id`, an ID, and `fields`, an array of 1 or more fields. Two fact types MUST NOT have the same ID. Two fields of one fact type MUST NOT have the same name.

**D-4.** A field MUST be an object with exactly these members: `name`, a field name (N-3), `type`, `range`, `sources` and `identifier`. `type` MUST be one of the types of this table, and `range` MUST be an object with exactly the members of its row.

| Type | Value of a fact | Members of `range` | Range is valid when |
|---|---|---|---|
| `text` | A string | `min_length` and `max_length`, counts | `min_length` is not larger than `max_length`, and `max_length` is from 1 to 65,536 |
| `decimal` | A decimal (N-4) | `min` and `max`, decimals | `min` is not larger than `max` |
| `choice` | One string of the list `values` | `values`, an array of strings | The array has 1 to 256 strings, each string has 1 to 256 bytes, and no string is in the array two times |

The length of a text value is the number of its bytes in UTF-8.

**D-5.** `sources` MUST be an array of 1 or 2 strings. Each string MUST be `user` or `model`, and a string MUST NOT be in the array two times. The array names each source from which the admission gate accepts a proposal for the field. `identifier` MUST be `yes` or `no`. The value `yes` marks the field as a direct identifier of a person, for example a name, an email address or a government number.

**D-6.** `needs` MUST be an array of need rules. A need rule MUST be an object with exactly two members: `outcome`, the ID of an outcome of the graph, and `fields`, an array of 1 or more field paths. Each outcome of the graph MUST have exactly one need rule. A field path MUST NOT be in one rule two times. The rule says which fields must be admitted for the outcome to be met.

**D-7.** `tasks` MUST be an array of tasks. A task MUST be an object with exactly three members: `id`, an ID, `kind`, and `step`, the ID of a step of the graph. The first form has one kind, `script`: the application registers an implementation for the task, with the ID of the task as its name. Each step of the graph MUST have exactly one task. Two tasks MUST NOT have the same ID.

**D-8.** `events` MUST be an array of event types. An event type MUST be an object with exactly three members: `type`, an ID, `kind`, and `listeners`, an array of task IDs. The array MAY be empty. Two event types MUST NOT have the same `type`, and a task ID MUST NOT be in one `listeners` array two times. The first form has these kinds:

| Kind | An event of this kind is |
|---|---|
| `submission` | A submission of the user, with proposals for facts |
| `action` | An action for a step |
| `suggestion` | A suggested step ID, for example from a model |
| `timer` | A timer that is due |

A listener is a task that reads each event of the type.

**D-9.** `policies` MUST be an object. It MAY have the member `list_limit`, a count from 1 to 3. It MUST NOT have another member. The list limit is the number of first steps of the ranked list that ottam keeps (constitution, principle 9). If the declaration has no member `policies`, or `policies` has no member `list_limit`, the list limit is 3. This value is the default of principle 9 of the constitution. The check reports the list limit in its result (C-5).

**D-10.** A declaration MUST be in the limits of C-4.

**D-11.** The first form has only the parts of D-1. These parts are for a later form, and the first form refuses each one as an unknown part, with the code `unknown-part`:

- the views and the bindings of the link between the facts and the UI;
- the functions, the models, the prompts and the disclosure gate;
- the policies of notifications and of telemetry.

These values are also for a later form, and the first form refuses each one with the code `unknown-kind`: the sub flow task, and the sources `document` and `import`. The applicability rule that puts an outcome in the vazhi set `ruled_out` is also for a later form. The approval workflow of a declaration and an adapter for a store with approval and activation are not a part of the declaration.

Example: the vazhi graph file of the library desk. This graph is fixture A of this specification.

```json
{
  "vazhi": "graph/1",
  "outcomes": [
    {"id": "member-known"},
    {"id": "loan-renewed", "worth": "3", "needs": [{"all_of": ["member-known"]}]},
    {"id": "book-reserved", "worth": "2", "needs": [{"all_of": ["member-known"]}]},
    {"id": "book-collected", "worth": "4", "needs": [{"all_of": ["book-reserved"]}]}
  ],
  "steps": [
    {"id": "renew-loan", "meets": "loan-renewed", "cost": "0.1", "requires": ["member-known"]},
    {"id": "reserve-book", "meets": "book-reserved", "cost": "0.1", "requires": ["member-known"]},
    {"id": "collect-book", "meets": "book-collected", "cost": "0.1", "requires": ["book-reserved"]}
  ]
}
```

Example: the declaration of the library desk. Each digest is a placeholder, not a calculated value.

```json
{
  "ottam": "declaration/1",
  "version": "1",
  "graph": "sha256:<64 lowercase hex digits>",
  "table": "sha256:<64 lowercase hex digits>",
  "fact_types": [
    {"id": "member", "fields": [
      {"name": "card_number", "type": "text", "range": {"min_length": "6", "max_length": "12"},
       "sources": ["user"], "identifier": "yes"},
      {"name": "branch", "type": "choice", "range": {"values": ["North", "South", "West"]},
       "sources": ["user", "model"], "identifier": "no"}]},
    {"id": "loan", "fields": [
      {"name": "renewed_until", "type": "text", "range": {"min_length": "10", "max_length": "10"},
       "sources": ["user"], "identifier": "no"}]},
    {"id": "reservation", "fields": [
      {"name": "title", "type": "text", "range": {"min_length": "1", "max_length": "200"},
       "sources": ["user"], "identifier": "no"},
      {"name": "collected", "type": "choice", "range": {"values": ["yes"]},
       "sources": ["user"], "identifier": "no"}]}
  ],
  "needs": [
    {"outcome": "member-known", "fields": ["member.card_number", "member.branch"]},
    {"outcome": "loan-renewed", "fields": ["loan.renewed_until"]},
    {"outcome": "book-reserved", "fields": ["reservation.title"]},
    {"outcome": "book-collected", "fields": ["reservation.collected"]}
  ],
  "tasks": [
    {"id": "renew", "kind": "script", "step": "renew-loan"},
    {"id": "reserve", "kind": "script", "step": "reserve-book"},
    {"id": "collect", "kind": "script", "step": "collect-book"}
  ],
  "events": [
    {"type": "member-form", "kind": "submission", "listeners": []},
    {"type": "desk-action", "kind": "action", "listeners": []},
    {"type": "desk-suggestion", "kind": "suggestion", "listeners": []},
    {"type": "return-reminder", "kind": "timer", "listeners": ["renew"]}
  ],
  "policies": {"list_limit": "2"}
}
```

The field `member.card_number` is a direct identifier. The field `member.branch` accepts a proposal from the user and from a model. The outcome `member-known` has no step, so no task does it. The member gives the facts of its need rule in a submission.

## 5. Check of a declaration

**C-1.** The operation `check` takes the bytes of a declaration, the bytes of a vazhi graph file and the bytes of a vazhi table file. It is a pure function of these inputs. It MUST NOT read a clock, a random source, the environment or a file.

**C-2.** The core MUST do the checks of this table in this order. The first check that fails gives the one reason code of the refusal. The core MUST do each check on the full input before it starts the next check.

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The declaration has 1,048,576 bytes maximum. | `declaration` | `file-too-large` |
| 2 | The declaration is JSON that N-1 permits. | `declaration` | `invalid-json` |
| 3 | The top value is an object, and its member `ottam` is the string `declaration/1`. | `declaration` | `unknown-format` |
| 4 | Each member of the top object is a part of D-1. | `declaration` | `unknown-part` |
| 5 | The shape is correct (D-1 to D-9). These faults fail this check: a missing member, an unknown member below the top object, a value of a wrong type, an empty `fields` array (D-3, D-6), a `sources` array with 0 entries or with more than 2 entries, a source that is in `sources` two times, and a digest that is not in the form of N-6. The count of `values` is a part of the range check. | `declaration` | `invalid-shape` |
| 6 | Each string in the position of an ID, a field name or a field path is a full match of its grammar (N-2, N-3). | `declaration` | `invalid-id` |
| 7 | Each `type`, each entry of `sources`, each task `kind` and each event `kind` is a value that the first form defines (D-4, D-5, D-7, D-8). | `declaration` | `unknown-kind` |
| 8 | Each string in the position of a decimal or a count is a full match of its grammar (N-4, N-5). | `declaration` | `invalid-number` |
| 9 | The list limit is 1, 2 or 3 (D-9). | `declaration` | `list-limit-out-of-range` |
| 10 | The range of each field is valid for its type (D-4). | `declaration` | `invalid-range` |
| 11 | No list has an ID, a name or a path two times (D-3, D-6, D-7, D-8). | `declaration` | `duplicate-id` |
| 12 | The declaration is in the limits of C-4. | `declaration` | `too-many-items` |
| 13 | `graph` is the digest of the graph bytes. | `graph` | `graph-mismatch` |
| 14 | `table` is the digest of the table bytes. | `table` | `table-mismatch` |
| 15 | The vazhi `check` operation accepts the graph and the table (C-3). | `graph` or `table` | `vazhi-refused` |
| 16 | The graph declares the outcome of each need rule. | `declaration` | `unknown-outcome` |
| 17 | A fact type of the declaration has each field of each need rule. | `declaration` | `unknown-field` |
| 18 | The graph declares the step of each task. | `declaration` | `unknown-step` |
| 19 | The declaration has each task that a listener names. | `declaration` | `unknown-task` |
| 20 | Each outcome of the graph has a need rule. | `declaration` | `missing-need-rule` |
| 21 | Each step of the graph has a task. | `declaration` | `missing-task` |

The grammar check (check 6) comes before each check with a subject, so each subject is a full match of its grammar (X-3). The subject of each check with a subject (X-6) is as follows:

- Check 7: the field with the fault (kind `field`), the task (kind `task`) or the event type (kind `event-type`).
- Check 10: the field, with the kind `field`.
- Check 11: the ID that occurs two times. Its kind is `fact-type` for two fact types, `field` for two fields of one fact type or for one path two times in a rule, `outcome` for two need rules of one outcome, `task` for two tasks with one ID or for one listener two times, `step` for two tasks of one step, and `event-type` for two event types.
- Check 16: the unknown outcome ID, with the kind `outcome`.
- Check 17: the unknown field path, with the kind `field`.
- Check 18: the unknown step ID, with the kind `step`.
- Check 19: the unknown task ID, with the kind `task`.
- Check 20: the outcome with no need rule, with the kind `outcome`.
- Check 21: the step with no task, with the kind `step`.

**C-3.** For check 15, the core MUST call the vazhi `check` operation with the graph bytes and the table bytes (vazhi C-5). If vazhi refuses, the refusal of ottam MUST have the input of the vazhi refusal, `graph` or `table`, and the member `vazhi`, which is the full result of vazhi. The core MUST NOT change that result.

**C-4.** A declaration MUST be in these limits:

| Limit | Maximum |
|---|---|
| Size of a declaration | 1,048,576 bytes |
| Fact types | 256 |
| Fields in a fact type | 64 |
| Fields in a declaration | 1024 |
| Need rules | 1024 |
| Fields in a need rule | 64 |
| Tasks | 1024 |
| Event types | 256 |
| Listeners of an event type | 64 |

**C-5.** If each check passes, the result MUST be `ok` with these members and no other: `status`, `version`, the version of the declaration, `digest`, the digest of the declaration, `list_limit`, the list limit as a count (D-9), and `warnings`, the array `warnings` of the result of vazhi `check`, with no change.

**C-6.** One check can fail for two or more IDs, names or paths. Then the subject MUST be the smallest in byte order. If one check reads two or more kinds, the kinds have the order of the list after C-2, and the subject has the first kind that fails.

**C-7.** The check reads each value. It MUST NOT use a default in place of a missing member. The list limit of D-9 is the one default of the first form, and the constitution gives it.

Example: `check` on the declaration of section 4, with fixture A and a table that vazhi accepts. Each check passes.

```json
{"status": "ok", "version": "1", "digest": "sha256:<64 lowercase hex digits>", "list_limit": "2", "warnings": []}
```

Example: the same declaration, in which the need rule of `member-known` names the field `member.shelf`. The fact type `member` has no field `shelf`.

```json
{"status": "refused", "reason": "unknown-field", "input": "declaration", "subject": {"kind": "field", "id": "member.shelf"}}
```

Example: the same declaration with `"policies": {"list_limit": "4"}` is refused with `list-limit-out-of-range`. With `"list_limit": "three"`, it is refused with `invalid-number`, because check 8 comes first. With one more top member `"views": []`, it is refused with `unknown-part`.

Example: the same declaration with no task for the step `collect-book` is refused with `missing-task`, and the subject is the step `collect-book`.

## 6. Activation and the start of the host

**H-1.** An activation record is one JSON file. Its top object MUST have exactly three members: `ottam`, the marker `activation/1`, `version`, the version of a declaration, and `declaration`, the digest of that declaration (N-6). The record says that the declaration with this version and this digest is activated.

**H-2.** The loop runs only from an activated declaration (constitution, principle 8). In the first release, the host reads the activation record from a file. If the host has no activation record, it MUST NOT start the loop, and the start is refused with `activation-missing`.

**H-3.** The operation `start` takes the bytes of an activation record, a declaration, a graph file and a table file. The core MUST do the checks of this table in this order. If a check fails, the host MUST NOT start the loop.

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The record has 1,048,576 bytes maximum. | `activation` | `file-too-large` |
| 2 | The record is JSON that N-1 permits, its marker is `activation/1`, its shape is H-1, `version` is an ID and `declaration` is a digest in the form of N-6. | `activation` | `invalid-activation` |
| 3 | `declaration` of the record is the digest of the declaration bytes. | `declaration` | `declaration-mismatch` |
| 4 | The checks of C-2 pass. | The input of C-2 | The codes of C-2 |
| 5 | The version of the declaration is `version` of the record. | `declaration` | `declaration-mismatch` |

If each check passes, the result MUST be `ok` with these members and no other: `status`, `version` and `digest`, the version and the digest of the activated declaration.

**H-4.** An adapter for a store with approval and activation, for example entelos, is for a later form. It gives the host the same record. The record of the first release does not say who approved the declaration.

Example: a record names the digest of version `1` of the library desk declaration. The owner changes one space byte of the declaration and does not make a new record. The digest is different, and the start is refused with `declaration-mismatch`. The loop does not start.
