# Host

This folder has the Go module of the host for one process. [browser/](browser/README.md) has the same host for a web browser. The host takes the events of one user, calls the core, commits each transition and does each effect. [SPEC.md](../SPEC.md) gives the rules, and the [quickstart](../docs/QUICKSTART.md) shows a complete example.

## Keys of the passes

The host makes a key of 32 random bytes for each new pass and gives it to `Commit` as a record of the kind `key` (P-13). `Read` gives it only for a call that names this kind. Do not put a key in a log or in an export of the records.

A store of the release `v0.1.0` has passes with no key. For these passes, the store has no record of the kind `key`, and the replay uses the earlier rules.

## A stop of the host

The first `Step` with a new role of the writer gives a result to each effect that is `sent` and has no result event (F-9):

- For a `rank` effect, the host does the local call again. The result has the same bytes.
- For a `deliver` effect, the host does not repeat the delivery, because it cannot know if the delivery occurred. The script of the task gets the result `{"delivery": "unknown"}`, and the pass record has the code `delivery-unknown`.

An application that wants a second try must ask for it in the script: a new notification makes a new effect with a new ID. Then a person can get the same text two times. Do this only if a second copy does no harm, or if the receiver can find a copy. For that purpose, put a value in `body` that names the reminder, for example the ID of the loan and its date, and let the receiver ignore a second one. If a second copy can do harm, show the person that the state of the notification is not known.

## Local calculations

A declaration of the second form can name local calculations, for example a delivery price (section 15 of the specification). Give the implementation of each one in `Config.Calculations`, with the same digest as the declaration. The digest names the program and its fixed data. If you change the program, change the digest and activate a new declaration.

The member `calculations` of the state gives each result. Follow these rules when you show one:

- Show a value as current only when `status` is `current` and `declaration` is the digest of the activated declaration.
- If `status` is `waiting`, no result exists for the present inputs. The earlier value is not in the state.
- If `status` is `failed`, `code` gives the reason. With the code `calculation-input-missing`, `field` names the input that the person must give.
- With the code `calculation-list-not-complete`, `list` names the list that the person must confirm. Show the items, and ask if the list is complete.
- If `marks` names a field, the last value that the person offered for it was refused. The result belongs to the earlier admitted value.

A calculation can read the items of a fact type with its member `lists` (M-11 and M-12). The request then has `lists` with the items of each type, and `inputs` has the path of each value, for example `borrower.b1.birth_year`. These rules are for your application:

- Declare `"complete": "yes"` for a total, and for each other result that is wrong when an item is not there.
- Do not read a meaning in the order of the items or in the ID of an item.

After the activation of a new declaration, the first pass starts each calculation again. If no event waits, submit an event, for example a submission with no proposal.

`CheckCalculations` runs each calculation with a current result again and names each one with a different value. A replay does not call a calculation.

## Services that prove an outcome

A declaration of the third form says which proof each outcome needs (section 21 of the specification). For the proof `confirmed`, give each service in `Config.Services`. The host calls it after an accepted action for the step, and its answer is a `host.Answer` with the status `confirmed`, `refused` or `unknown`.

- The request has a `key`. For one key, do the work one time maximum, and give the same answer again for a later request with that key.
- If the service has more than one user, use the key together with its own name of the store of that user. A key is unique only in one store.
- End each wait with a time limit. The loop of the user waits for the call.
- Put no value of a user in `Reference` or in `Code`.
- A service with the member `lists` gets the items of a fact type (Q-19 and Q-20). The request then has `lists` with the items of each type, and `inputs` has the path of each value, for example `borrower.b1.name`. Do not read a meaning in the order of the items.
- Declare `"complete": "yes"` for each work that is wrong when an item is not there. With the code `service-list-not-complete`, show the items, and ask if the list is complete.
- The proof stays when the person changes the items later. If the work must then occur again, use the period `repeated`.
- Send no data of a user through a network connection. The disclosure gate has no request of a service.

The member `proofs` of the state gives the status. With `waiting`, the person cannot repeat the action. With `uncertain`, tell the person that the result is not known. The host sends nothing again by itself. If the person does the action again, the request has the same key. A script that keeps its task `active` after the result blocks that action, so end the task.

## Show facts and take edits

A declaration of the third form says which fields each view shows and which of them the person can edit there (section 22 of the specification).

- `Host.View` gives the values of a view. Fill each component from this result, and not from `State`. A binding with no `value` has no admitted value: show it as not given. An entry of `proposals` is not a fact: show that the person did not confirm it.
- `Host.SubmitEdit` takes what the person changed, with the `revision` that the view had when the person started. It makes one group for the admission gate, so all changes of one edit are admitted or none. The application needs `Config.DecideGroup`.
- The status `queued` is not a saved value. Show an edit as saved only when the pass record gives `admitted`.
- With `stale-edit`, the value changed after the person saw it. Keep the text of the person, show the new value, and let the person send the edit again with the new revision.
- To confirm a proposal, send a submission with `confirms`. Use the `event` and the `proposal` of the view.
- After a withdrawal, remove the earlier results of `View` and the drafts of that field from each page.

## Show a reply

A declaration of the third form can have reply texts (section 23 of the specification). No model is necessary.

1. Read `State` and make a plan from it: the IDs of the texts, and one card if the reply offers a step of the list.
2. Send the plan with `Submit`, as an event of a type with the kind `reply`. `after` is the `sequence` of the state that you read.
3. After `Run`, call `Reply` immediately before the page shows the reply. Show the parts and the card together, as plain text.

A text can show the items of a fact type (Z-10), for example the names of the borrowers. Declare a different text for an empty list, because a plan with an empty list is refused with `reply-list-empty`. If the text needs a confirmed list, the plan gets `reply-list-not-complete` until the person confirms the list.

If the second result of `Reply` is false, show nothing new. The member `reply` of the pass record gives the code. With `stale-reply`, read the state again and make a new plan. Each later event also ends a reply, for example a new message or a withdrawal.

## Give a model its context and check its output

A declaration of the third form can have functions (section 25 of the specification). A function is one kind of model call. This form is for a model on the device of the person, and the host calls no model.

1. Send a plan, as for a reply.
2. Call `Context` with the function, the current message and the text of each source that the plan needs. Screen the message first.
3. Give `Data` of the result to the model with no change. Do not write it in a log, because it has values of the person.

With `no-reply`, something changed after the plan: make a new plan. With `context-part-too-large`, the member `Part` names the part. Each refusal leaves the fixed text of `Reply` possible. A function with the route `remote` gets no context.

Then check the output of the model (section 26 of the specification):

1. Call `ModelOutput` with the function, the `sequence` of the result of `Context` and the bytes that the model returned. Do this immediately before the page shows the text.
2. With the status `ok`, show the parts and the card of the result together, as plain text.
3. With a refusal, show the fixed text of `Reply`. Do not show a part of the output, and do not call the model again for that plan.

To keep a record of the text that you show, use a display (section 27 of the specification):

1. Send an event of a type with the kind `display`. `after` is the `sequence` of the result of `Reply` or of `ModelOutput`. For the text of a model, add the function and its output.
2. After `Run`, call `Display`, and show its result immediately. If the second result is false, show nothing and make a new plan.

The store keeps the output of the model in that event. Each withdrawal erases it.

To give a model the earlier turns of a chat, declare `turns` in the function (section 28). Give `Context` the member `chat` in the call. Put the same `chat` and the screened message of the person in the display. Ottam then keeps the turn in the state.

The check finds a wrong form and not a wrong fact. Keep a text that must be exact out of each function.

## A new declaration

A pass record names the digest of its declaration. If a store has passes of an earlier declaration, give the files of that declaration in `Config.Earlier`. Only `Replay` reads them. Without these files, the replay gives `inputs-unavailable` for each such pass and for each later pass. Thus keep the files of each declaration that you activated.

## Write a store

A store keeps the records of one user. It has the methods of the interface `Store` in [store.go](store.go), and `Acquire` gives a `Writer`. The store `Memory` keeps the records only in memory.

Section 8 of the specification has the rules of the records (P-15 to P-18). These are the important ones:

- A record has a kind, a sequence, a number and bytes. Keep each kind in the same way, also a kind that you do not know. A table with the columns `user`, `kind`, `sequence`, `number` and `bytes` is sufficient. Then a later release with a new kind needs no change of your store.
- Do not read or change the bytes. Order the records by the two numbers, not by a text.
- `Commit` erases records and writes records in one transaction. Keep no earlier version of an erased record.
- Keep the numbers of `Progress` and the event IDs in their own place. An erase does not change them. Do not count the events to get the next sequence.

### The role of the writer

A store gives the role of the writer to one host at a time (section 17 of the specification). Only that host can commit a pass, write `sent`, or put a timer event or a result event in the queue. `Host.Submit` needs no role, so each process can take the event of a person.

- The host takes the role at its first `Step` or `Tick`. If a different host has the role, the error is `ErrWriterBusy`. Try again later.
- `Host.Release` returns the role. A server with many users can call it when `Run` ends, so that it keeps no role for a user with an empty queue. The next `Step` takes the role again.
- After `ErrWriterLost`, the host does no more passes. Start a new host for the user.
- Your store decides when a role is free after a stop. A lock of the operating system or of a database connection ends with the process. For an end time, use the clock of the database, and extend the time in the background while the process operates.
- Check the role in the transaction of each write. A check before the transaction is not sufficient.

The role cannot stop a call that the earlier host started. A `rank` call or a calculation can occur two times with the same request. A delivery can get the result `unknown`, although it occurred.

### The end of a wait

Each method of the store takes a `context.Context`, and so does each method of the host that uses the store (P-19). Use it for a time limit or for a request that ended. A store with a network connection gives the context to its driver.

| When the context ends | What is in the store | What to do |
|---|---|---|
| Before a call | Nothing changed | Call again with a new context |
| During a call | The full change or nothing of it. The error does not tell which one. | Call again with a new context. For `Submit` and `Withdraw`, use the same ID: `duplicate` tells that the store has it. |
| During a call of your application | The host keeps the result | Call `Step` or `Run` again. The host puts the result in the queue and does not repeat the call. |

- An ended context does not stop the loop permanently. The same host continues with a new context, because it reads the store again in each `Step`.
- `Run` and `Step` do not stop a script, a decision or a calculation in the middle. These calls get no context.
- If a context ended, `Release` needs a new one. If not, the store keeps the role until it ends by itself. If a context ends during `Release`, call it again. If the second call gives `ErrWriterLost`, the role is free. Start a new `Host` to continue.
- After a write of `sent` with an unknown result, a delivery gets the result `unknown`, as after a stop of the process (F-9).

If you write a store, obey these rules also:

- If a call waits for a lock, a connection or a different transaction, end this wait with the context. A check before the wait is not sufficient.
- Do not bind the role to the context of `Acquire`. For example, do not keep a transaction that this context ends.
- If `Acquire` gives an error, end the role that the store possibly gave.
- Do not give `ErrWriterLost` for an ended context. The host does not continue after that error.
- Give an error for which `errors.Is` finds the error of the context.

### Move a store of `v0.2.0`

The interface `Store` changed after `v0.2.0`. These steps move the data. No byte of a record changes.

1. Stop each host and each process that calls `Submit`.
2. Write each event, pass record, key, effect record and delivery request as a record with its kind, sequence and number. The table of P-17 gives the references. The ID of an effect has its sequence and its number (F-3). A delivery request belongs to the effect of the kind `deliver` that has the same request.
3. Write the state as the record of the kind `state` with the sequence of the last pass.
4. Set `Queue` to the number of the events, `Passes` to the number of the pass records, and `Effects` to the number of the effect records of the last pass.
5. Set `Sent` to the number of these effects whose state is not `pending` in the state record.
6. Run `storetest` for the store, and then `Host.Replay` for each user.

### An erase

`Commit` can erase records, and `storetest` checks it. The host uses it for the state of the earlier commit, and for the withdrawal of a value (G-8).

A contract test shows only that the store does not give the bytes any more. A database can keep them for some time in free pages, in its transaction log, in a replica or in a backup. Write in the documents of your store where this occurs and for how long.

### The contract tests

The package [storetest](storetest/storetest.go) has the contract tests of a store. It is the check for a new store. Run the tests before an application uses the store, and run them again after each change of the store:

```go
package deskstore

import (
	"testing"

	"github.com/mohanraj00/ottam/host"
	"github.com/mohanraj00/ottam/host/storetest"
)

func TestContract(t *testing.T) {
	storetest.Run(t, storetest.Options{
		New:    func(t testing.TB) host.Store { return newDeskStore(t) },
		Reopen: func(t testing.TB, s host.Store) host.Store { return openAgain(t, s) },
		Second: func(t testing.TB, s host.Store) host.Store { return openSecond(t, s) },
		Revoke: func(t testing.TB, s host.Store) { endRole(t, s) },
	})
}
```

Only `New` is necessary. Each other member of `Options` shows one more part of the contract:

| Member | Tests that need it |
|---|---|
| `Reopen` | The store gives the same bytes after a stop and a new start, and the role of the writer is free. |
| `Second` | Two processes with one store have one writer, and each one can add an event. |
| `Revoke` | A writer that lost its role changes nothing. |
| `NewTwo` | Two users in one database stay apart. |
| `FailAcquire` | An `Acquire` that gives an error leaves no role. |
| `FailCommit` | A fault during `Commit` leaves the complete earlier content. |
| `FailWriteSent` | A fault during `WriteSent` leaves the earlier number and no delivery request. |

If a member is nil, `Run` skips its tests, and the output names the member. A skipped test shows nothing about the store. For a store that keeps its data after a stop, give `Reopen`, `Revoke`, `FailAcquire`, `FailCommit` and `FailWriteSent`. For a store that two processes can open, also give `Second`.

A store that keeps the tags of a seal also has the interface `SealStore` (SL-8). It is optional. `storetest.RunSeal` has its contract tests:

```go
storetest.RunSeal(t, storetest.SealOptions{New: newSealStore, Reopen: reopenSealStore})
```

- Keep one tag and one number for the progress, a tag in each row of a record and a tag in each row of an ID.
- In the transaction of each write, read the numbers and the tag of the progress, call `Progress` of the tagger, and write the result. If it gives an error, end the transaction with no change and return that error.
- Do not check a tag in the store. The host does it, and only the host has the key.

## Find a change or an old copy of the store

A person or a program that can write to the database can change a record, for example an agreement of the person. A restored backup can have an agreement that the person withdrew. With a seal, the host finds the two (SL-7 to SL-11, #134):

```go
host.Config{
	Store: store, // It must have the interface SealStore. Memory has it.
	Seal:  &host.Seal{Store: storeName, Key: key, Mark: place},
}
```

1. For each new user, make a key of 32 bytes with a cryptographic random source, and a random name for the store. Keep the two outside the database and outside its backups. Do not write the key to a log.
2. Make a `MarkPlace` for the store. It keeps three numbers, for example in the key store of the platform or in a different database. It is outside the database of the store and outside its backups. Each process that opens the store uses the same place.
3. Give the same three values at each start. With no seal, a host refuses a store that has one (`ErrSealed`). If the store has content and the place has no mark, the host gives `ErrNoMark`.
4. If the error is a `*host.Refusal` with the operation `check-seal` and the reason `store-changed` or `store-old`, stop the work with this store. The host does no pass and no call, and it repairs nothing. Call `Release`, and examine who wrote to the database or restored it.

The host reads the mark before each operation on the store, and it keeps the new mark after each write. A pass with no effect has two writes: the event and the commit. An effect adds two: `sent` and its result. Thus use a fast place. An error of the place is an error of the operation, also when the store has the write. Send the event again: the status is then `duplicate`.

`storetest.RunMark` has the contract tests of a place. `host.MemoryMark` is a place in memory, for a test or for a store in memory:

```go
storetest.RunMark(t, storetest.MarkOptions{New: newPlace, Reopen: reopenPlace})
```

The host checks the complete store each time that it gets the role of the writer, and then each part that it reads. In one measurement with `Memory`, the complete check of a store with 4,000 passes and 15 MB needed 0.1 seconds. Your database adds the time to read the store.

These limits apply now:

- A host that stops with `store-old` cannot continue with the restored copy. A later part lets the person confirm the restore.
- A place that goes back together with the store, for example in one backup, does not show an old copy.
- A store that has content and no seal cannot get one. The host refuses it with `store-changed`.
- A person who has the key, or who controls the process, can make correct tags.

## Tasks and proposals that leave the state

`State` gives only the entries that are open. The pass records keep the history, and `host.Passes` gives them.

- A task instance leaves the state at the end of the pass in which its script gives `completed` or `terminated` (K-7). The pass record of that pass has its last status.
- An open proposal of a model leaves the state when the person confirms it, or when the model proposes a value for the same field again (A-22). Show the proposals of `State`, and not a list that the application keeps. A confirmation of a proposal that ended gets `unknown-proposal`. Then show the newer proposal, and ask the person again.
- A value that the person gives does not end an open proposal for the same field.
- A decimal field of a `declaration/3` can have `scale`, its number of decimals (A-26). Then give each value in that form, for example `12.50` and not `12.5`. The gate refuses a different form with `wrong-scale` and does not change the value. If your application puts a text of the person or of a model into that form, show the person the value that you send.

## Change facts together

A submission can have a group of changes (E-7 and A-17 to A-20 of the specification). The gate admits all changes of the group or none. Use a group when one change is correct only with a different change, for example a membership type and the number of its persons.

- Give each change the revision that the person saw, in `expected_revision`. If the fact has a newer revision at the pass, the gate refuses the group with `stale-edit`. Give the fields that the person only read in `checks`.
- Give the decision in `Config.DecideGroup`. Its input has the facts before the group and the facts after it.
- A change with `remove` takes a fact out of the state. This is not an erase: the events and the records keep the earlier value. Do not tell the person that the value is erased.
- A change with `unknown` is the answer "I do not know" (A-23 to A-25). The field needs `allow_unknown` with the value `yes` in a `declaration/3`. Offer this answer in the form, and do not store a text such as `unknown` as a value. The need stays not met. Your application decides if it asks again, and when.
- The answer also ends an open proposal for the field. To take the answer back, send a change with `remove`.
- If the gate refuses the group, keep the text of the person in the form, show the present facts, and let the person decide. Do not send the edit again with a newer revision without the person.
- The other form of a submission, with `proposals` and `confirms`, has no expected revision. An edit in that form can replace a newer value.

## Keep a list of items

A fact type of a `declaration/3` can have items, with `max_items` (A-27 to A-30). Use it when a person gives the same facts for more than one thing, for example for each borrower of one card.

```json
{"group": [
   {"id": "p1", "item": "borrower.b7k2", "source": "user", "add": "yes"},
   {"id": "p2", "field": "borrower.b7k2.birth_year", "source": "user", "expected_revision": "0", "value": "1990"}],
 "checks": []}
```

- Give each item a new random ID. Do not use a position in the list, a name or a different value of the person.
- Keep the ID in your page, and send each change with it. Then a page that is older cannot change a different item. A change of a removed item gets `item-removed`: show the present list, and let the person decide.
- A removed ID does not come back. If the person adds the same thing again, give it a new ID. One type can have 1,024 IDs, active and removed together.
- To remove an item only when its values did not change, put its fields into `checks`.
- A removal is not an erase. To erase the values of an item, call `Withdraw` for each of its fields, for example `borrower.b7k2.birth_year`. This is also possible after the removal. The ID stays in the store.
- `State` has the items in `items` and the removed IDs in `removed_items`.

The number of the items does not tell that the list is complete. Ask the person, and then send a confirmation (A-31):

```json
{"id": "p3", "list": "borrower", "source": "user", "complete": "yes", "items": ["borrower.b7k2"]}
```

- Put into `items` each item that your page showed to the person. If the list is different now, the receipt gives `stale-edit`: show the present list and ask again.
- Each added or removed item takes the confirmation away. Show the question again then. Do not confirm the list for the person, also when they removed the last item.
- To take the confirmation back, send `"remove": "yes"` in place of `complete` and `items`.
- A need rule can test the items with its member `items` (S-4): a number of items, a value in each item or in one item, and a complete list. An empty list meets the test `all` only after the confirmation. If the person must have one item or more, add a test `count`.

A field can select one item, for example the borrower who collects the books (A-32). Declare the field with the type `item` and the range `{"type": "borrower"}`, in a fact type with no `max_items`. Send the address as the value:

```json
{"id": "p4", "field": "reservation.collector", "source": "user", "expected_revision": "0", "value": "borrower.b7k2"}
```

- Send the address of the item that the person selected on the page. Do not find it from a position in a newer list. After `item-removed`, show the present list and ask again.
- Show the selection with a value of the item, for example the name, and not with the ID.
- The removal of a selected item gets `item-selected`. Tell the person that the item is selected. They can select a different item or take the selection back in the same group.
- Put `user` into `sources` of the field. Without it, the person cannot change the selection in a group, and the item stays until a different offer is confirmed or the field is withdrawn.

A view can show the items with its member `lists` (J-9). `Host.View` then gives each item with its bindings, and `complete`. `Host.SubmitEdit` takes the same changes as the example above, with no `id` and no `source`:

```json
{"view": "borrowers", "changes": [
   {"item": "borrower.b7k2", "add": "yes"},
   {"field": "borrower.b7k2.birth_year", "expected_revision": "0", "value": "1990"},
   {"list": "borrower", "complete": "yes", "items": ["borrower.b7k2"]}], "checks": []}
```

- The items are in the byte order of their IDs. This is not the order in which the person added them. If your page needs that order, keep it in the page, or sort the items by a value.
- An empty list with `complete` `no` is a question that has no answer yet. Do not show it as "none".

A model can get the items with the member `lists` of a text of a function (CX-12). The model gets each item with the fields that the text needs, and it gets no ID. These rules are for your application:

- Name only the fields that the model needs. If the list of a person is too long for the limit, `Context` gives `context-part-too-large`, and the page shows the fixed text.
- A model writes a value of an item in its own words, and ottam does not check it. Show the exact values in a view.

## Keep the agreements of the person

Some uses of data need the agreement of the person. The declaration names each destination and each agreement (section 29 of `SPEC.md`), and the store keeps what the person agreed to. This form sends nothing. The disclosure gate reads the agreements.

Send an event of the kind `agreement` after the person pressed the button for this agreement:

```json
{"id": "agree-1", "source": "desk-app", "type": "desk-agreement",
 "data": {"agreement": "cloud-chat", "chat": ["chat-1"], "text": "sha256:<64 lowercase hex digits>"}}
```

- Show the text, and send the digest of exactly that text. After `agreement-text-changed`, show the present text and ask again.
- Put the party and the retention of each destination into the text. Ottam cannot examine what a destination keeps.
- Do not make the event from the words of a message or from the output of a model.
- Give the person a button that withdraws the agreement: `{"agreement": "cloud-chat", "chat": ["chat-1"], "withdraw": "yes"}`. The data that went out does not come back. The text must say this before the person agrees.
- The entry in the state is the receipt that stays. The withdrawal of a value can erase the event and the pass record of an agreement, because the record also tells the needs that are met.
- Withdraw the agreement of a chat when the chat ends. The state has 256 agreements maximum.
- Get the agreement to process data before you start the host. It has no event, because the store does not exist at that time.

## Ask if a request to a remote model is permitted

The disclosure gate decides about one request to a remote model (section 30 of `SPEC.md`), and the pass record keeps the decision. This form sends nothing. An accepted request is not a permission to send it. The operation `core.Release` tells if the decision is still current, and each later event ends it (DG-10). The host has no method for it, because no part sends a request.

Declare the destination, the agreements and the fields that a request can tell without their value:

```json
{"id": "cloud-step", "use": "select", "route": "remote", "destination": "cloud-model", "agreements": ["cloud-chat"],
 "derived": ["member.card_number"], "instructions": "Select one step.", "limits": {}, "fields": ["member.branch"]}
```

Then send an event of the kind `disclosure`. `after` is the sequence of the present state:

```json
{"id": "ask-7", "source": "desk-app", "type": "desk-disclosure",
 "data": {"after": "6", "function": "cloud-step", "parts": [], "card": [], "chat": ["chat-1"], "message": ["Can I renew a book in 2027?"]}}
```

- After `agreement-missing`, show the present text of the agreement in `subject` and ask the person.
- After `disclosure-undeclared`, the field in `subject` can reach the request, and the function does not declare it. Read why it does. Then add it to `derived` only when the remote model can find out something about this field, or change the function.
- A fact has each field that your decision function got with it. Thus one fact of an early form can put its field into many requests.
- Put the plan into `parts` and `card` for a function with the use `reply`.
- For a message, declare `screen` with the rules of `core.Screen`. Do the screen with these rules first, show a changed text to the person, and put the text of the result into `message`. The gate does the screen again and refuses a text with a finding.
- After `turns-undeclared`, the person has earlier turns, and your choice of a reply can tell something of them. Declare `"derived_turns": "yes"` only when the text of the agreement tells the person about this.

## Withdraw a value

A person can take back a value that they gave. `Host.Withdraw` puts the withdrawal of one field in the queue. In its turn, the host erases each value of the field, each fact that was made from it, and each event and record that it reached (section 19). Check the person before this call. Do not call it from a script or for a model.

```go
status, err := h.Withdraw(ctx, host.Withdrawal{ID: "w-2026-12-20-1", Field: "member.branch"})
```

The ID is yours, with 55 bytes maximum. A second call with the same ID gives `duplicate`. The withdrawal is complete after its `Step`: `State` does not have the fact then. If the person gives the field again, it is a new value with the next revision.

- Do not put a value of a user in an ID that you give, for example the ID of an event, of a proposal, of an item or of a timer (V-11). Ottam keeps the ID of an event after an erase, and it cannot find such a value.
- `Replay` gives `erased` for an erased pass and `state-erased` for a pass with no state before it. It checks the store again from the withdrawal, with the result `start`.
- `Commit` of your store can get many records to erase in one transaction. The number of the passes of the user is the limit.

An application that offers a withdrawal must tell the person its limits before the withdrawal (V-11, G-12). You can use this text:

> When you delete an answer, we also delete what we made from it, for example other answers that used it. Some things stay:
>
> - An answer in which you wrote the same information again. Delete that answer too.
> - A step that you selected from a list. Your selection stays, also if the deleted answer changed the list.
> - A message or a request that we sent before.
> - Copies in our backups, until we delete them after [the time of your backups].
> - A note that you once gave an answer to this question, with no answer in it.

### A store of an earlier release

A value from `v0.1.0` or `v0.2.0` has no known sources (V-4). Ottam cannot know if the withdrawn value reached it, so a withdrawal of one value erases each of them. Nothing can restore them. A value that the person gives later has known sources only if no earlier fact is in the same fact type.

If a withdrawal erases a value of a different field only for this reason, the host refuses it. `Status` is `refused`, `Refusal.Reason` is `sources-unknown`, and the store does not change. Then do these steps:

1. Tell the person that the withdrawal did not occur, and show them which answers go. `State` gives the facts and the open proposals.
2. Let the person decide.
3. If the person accepts, call `Withdraw` again with the same ID and with `UnknownSources: "erase"`.

Do not send `UnknownSources` in each call. It then protects no person. You can add this text:

> We changed our records after you gave some of your answers. We cannot see which of them used this answer. If you delete it, we also delete all these earlier answers: [the list]. You can give them again.

Do not call `Withdraw` while a host of an earlier release can run for the same user (G-2). That host cannot do a withdrawal.

## Copy a user to a different store

`Copy` copies each record of one user from a source store to a new empty store. It compares each record byte for byte, and it replays each pass from the target. The two stores must have the interface `CopyStore`, and `Memory` has it. `storetest.RunCopy` has the contract tests for a store that you write.

1. Stop the host of the user, or call its `Release`. While a host has the role of the writer of one of the two stores, `Copy` refuses with `store-busy`. If an event arrives during the copy, `Copy` refuses with `source-changed`.
2. Call `Copy` with the files of each declaration of the store. `Copy` needs no seal key. It copies the tags of a seal as they are, so keep the name and the key for the target.
3. If the error is nil, start the host with the target. If not, continue with the source. For a second try, use a new empty store.
4. Erase the source when you do not need it. `Copy` does not erase it.

CAUTION: Do not run a host with each of the two stores at one time. The two stores then become different, and ottam cannot merge them.

`Copy` does no effect. An effect with no result keeps its state, and the host does the rules of a stop when it starts with the target. `Copy` calls no part of the application. The result has only the number of the records of each kind, so it can go to a log.
