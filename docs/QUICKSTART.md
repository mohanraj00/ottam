# Quickstart

This quickstart runs the loop of ottam for one user of a library desk, in one process, with the router of vazhi. The example calls no model, and it opens no network connection. Each name and each number in it is synthetic.

## Before you start

You need Git and Go 1.27 or later. The first run downloads one module, the vazhi core `v0.1.0`, and Go checks it against `go.sum`.

## Run the example

```sh
git clone https://github.com/mohanraj00/ottam.git
cd ottam
go run -C examples/library-desk .
```

## The output

The command writes this text. `make check` compares the output of the example with the file [expected.txt](../examples/library-desk/expected.txt), which has the same text.

```text
Library desk: four passes of the loop, then the replay of each pass.

Start: ok, version 1 of the declaration

Pass 1: the event form-1 of the type member-form
  admission: member.card_number, admitted, revision 1
  admission: member.branch, admitted, revision 1
  needs met: member-known
  effects: e1-1 (rank)
  task instances: none

Pass 2: the event result-e1-1 of the type effect-result
  ranked list: renew-loan (score 1.100000), reserve-book (score 0.900000)
  list after the list limit: renew-loan, reserve-book
  needs met: member-known
  effects: none
  task instances: none

Pass 3: the event act-3 of the type desk-action
  action: renew-loan, accepted, task instance t3-1
  needs met: member-known
  effects: none
  task instances: t3-1 (task renew, active)

Pass 4: the event act-4 of the type desk-action
  action: collect-book, refused, code vazhi-refused, vazhi reason step-not-possible
  needs met: member-known
  effects: none
  task instances: t3-1 (task renew, active)

Replay
  pass 1: equal
  pass 2: equal
  pass 3: equal
  pass 4: equal
```

## What the example does

The example is the Go module in [examples/library-desk/](../examples/library-desk). Its program, `main.go`, gives the host these parts:

- the four data files of the application: the declaration, the vazhi graph file, the vazhi table file and the activation record;
- the decision of the application for each admission (`decide`) and for each actor (`authorize`);
- one registered script for each task of the declaration;
- a store in memory and a clock.

The host does the operation `start`. Then the program sends three events, and the loop does four passes:

1. The member form is a submission with two proposals. The application admits the two values through the admission gate. The two facts meet the need `member-known`. A new revision of a fact makes one effect of the kind `rank`.
2. The host does the rank effect as a local call of the vazhi core, and it puts the result in the queue as an event. The pass keeps the ranked list of vazhi and the first steps of that list, to the list limit of the declaration. The order of the list does not change.
3. The action `renew-loan` passes the two checks: the application allows the actor, and vazhi accepts the step. The pass starts a task instance of the task `renew`.
4. The action `collect-book` is not possible, because the outcome `book-reserved` is not met. Vazhi refuses the step. The pass record has the refusal code, and no task starts.

Then the host replays each pass from the store. The replay calls no model and no part of the application. It uses the recorded output of each call, and it compares the result with the record of the pass. The result of each pass is `equal`.

## The declaration

The declaration is the contract of the application. This is the file [declaration.json](../examples/library-desk/declaration.json):

```json
{
  "ottam": "declaration/1",
  "version": "1",
  "graph": "sha256:d696f33e53f66fc6d959bcda0725212374120f08ff4070ffb2cdfe558a5407db",
  "table": "sha256:1ae524dbe817a2bf08bb46110b72e3a8afeae1f25d93788c625bec89e41431c4",
  "fact_types": [
    {"id": "member", "fields": [
      {"name": "card_number", "type": "text", "range": {"min_length": "6", "max_length": "12"},
       "sources": ["user"], "identifier": "yes"},
      {"name": "branch", "type": "choice", "range": {"values": ["North", "South", "West"]},
       "sources": ["user", "model"], "identifier": "no"}]},
    {"id": "loan", "fields": [
      {"name": "renewed_until", "type": "text", "range": {"min_length": "10", "max_length": "10"},
       "sources": ["user"], "identifier": "no"},
      {"name": "fine", "type": "decimal", "range": {"min": "0", "max": "50"},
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

- `graph` and `table` are the digests of the two vazhi files. Vazhi ranks the steps from these files.
- `fact_types` gives each field that the admission gate can admit, with its type, its range and its permitted sources.
- `needs` gives the fields that meet each outcome. The need `member-known` is met when the state has a fact for the card number and for the branch.
- `tasks` gives the script task that each step starts.
- `events` gives each event type with its kind and its listeners.
- `policies` gives the list limit.

The activation record, [activation.json](../examples/library-desk/activation.json), names the version and the digest of the declaration. The host starts the loop only when the declaration has that digest.

## Next steps

- [SPEC.md](../SPEC.md) gives the rules of each part, with clause IDs. Section 4 gives the declaration, and section 14 gives the replay.
- [conformance/README.md](../conformance/README.md) gives the vectors that each core must pass.
- [docs/STATUS.md](STATUS.md) gives the state of the project.
