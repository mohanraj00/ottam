# Changelog

Each release has an entry. The newest entry is first.

## Unreleased

- New form of the declaration, `declaration/3`, with the proof of each outcome (section 21, #50).
  - Each need rule has the member `proof`. With `saved`, the admitted facts meet the outcome, as before. With `confirmed`, only the answer of a service of the application meets it. A statement of the person gives the status `reported`, and the step stays in the list.
  - With `decided`, a local calculation of the application gives the decision `met` or `not-met` for the current facts. A change of an input opens the outcome in the same pass, until the new decision is there. A new activation also opens it. New codes of a refusal: `unknown-calculation` and `decision-not-possible`.
  - The proof `confirmed` can have the period `repeated`, for an outcome that occurs again, for example a new loan. The new event kind `period` names the outcome and the key of its current proof. It opens the outcome, and the next request has a new key. It cannot end a wait or remove the key of a request with an unknown result. The pass record has the new member `period`. New codes of a pass record: `period-not-possible` and `period-not-current`.
  - An accepted action for a step with the proof `confirmed` makes one effect of the new kind `service`. During the wait, a second action gets the new code `proof-pending`, and the step is not in the ranked list. The host never sends a request again by itself. After a lost answer, a new action of the person uses the same key.
  - New member `Config.Services` of the host with the types `host.Service` and `host.Answer`. New functions `core.StartServices`, `core.StartServicesJSON` and `core.IsID`. New codes of a refusal: `unknown-service`, `invalid-services` and `service-missing`.
  - Only `pass-3` accepts the form. The state can have the new member `proofs`, and `v0.3.0` refuses such a state. A declaration of an earlier form gives the same results as before.
  - The host checks a stored state with a `pending` effect before it starts a call (F-5). A state that is not valid, or a service effect that does not agree with the declaration, stops the loop with `invalid-state`. New function `core.CheckPending`.
- The form `declaration/3` also has the member `views`: the link between the facts and the UI (section 22, #14). The member is mandatory, and it can be an empty array.
  - A view has bindings. A binding names one field and says if the person can edit it in that view.
  - The new operation `view` gives the values of a view from the state: the fact with its revision, and the open proposals of a model. It gives no value of a field that the view does not have.
  - The new operation `edit` changes an edit of a person into a group of changes for the admission gate. It refuses a field with no binding and a field that the person cannot edit there. The gate decides, as for each other group. An edit has 1,048,576 bytes maximum, as an event has.
  - New functions `core.View` and `core.Edit`, and new methods `Host.View` and `Host.SubmitEdit`. New codes of a refusal: `edit-not-possible`, `unknown-view`, `invalid-edit`, `unknown-binding` and `binding-read-only`.
- The form `declaration/3` can have the member `replies`: the fixed texts of a reply (section 23, #55). No model writes or selects a text.
  - A reply text has words and slots. Ottam fills a slot with the value of a fact, and a text that tells a saved or changed value must have a slot.
  - The new event kind `reply` gives the plan of one reply: the IDs of its texts, and one card maximum with a step of the ranked list. The pass checks the plan. It has one question maximum, and the pass record has the new member `reply`.
  - The new operation `reply` gives the text and the card of the last reply, and only until the next event.
  - New function `core.Reply` and new method `Host.Reply`. New codes of a refusal: `ask-not-possible` and `no-reply`. New codes of a pass record: `stale-reply`, `unknown-text`, `invalid-reply-plan`, `missing-reply-value`, `score-not-positive`, `field-known` and `reply-too-long`.
- The example `examples/library-desk/reply/` shows three replies with fixed text.
- The example `examples/library-desk/confirm/` shows a renewal and a collection that a service confirms, a lost answer and a new period (#50).
- The new operation `screen` finds some written forms in a free text before a function or a remote call gets it (section 24, #57). An application can use it or its own screen.
  - It finds a long number, a declared form of an identifier, an `@` and a hidden character. With the mode `refuse`, one finding refuses the text. With the mode `remove`, the type of each finding replaces it.
  - The application gives the limit of the digits, the permitted numbers and the forms. There is no default.
  - It has no model, and it cannot find the name of a person or a number in words. A refusal has no part of the text.
  - New function `core.Screen` and new member `Result.Text`. New codes of a refusal: `invalid-screen-rules`, `invalid-screen-text`, `screen-text-too-large`, `text-has-identifier`, `text-has-address`, `text-has-number` and `text-has-hidden-character`.
- The new operation `context` makes the exact bytes of one model call on the device (section 25, #58). It calls no model.
  - The form `declaration/3` can have the members `functions`, `passages` and `passage_sources`. A function names the reply texts that it can write, and for each one the fields and the passages that the model needs. A function can also select one step of the ranked list.
  - The context has six parts in a fixed order. It has only what the accepted plan needs: no score, no other step and no field that the function does not name.
  - A field has one of four states: `admitted` with its value, `awaiting-decision` when a model offered a value and the person did not confirm it, `does-not-know`, and `not-answered`. The offered value does not go to the model.
  - Each part has a limit. Above a limit, the operation refuses the context and names the part. It makes no part shorter.
  - The check of a declaration refuses a function with the route `remote` that names a direct identifier. The operation gives no context to such a function, because the disclosure gate is for a later form.
  - New function `core.Context`, new method `Host.Context` and new member `Result.Part`. New codes of a refusal: `unknown-reply-text`, `unknown-source`, `unknown-passage`, `slot-not-declared`, `remote-identifier`, `invalid-context-call`, `invalid-context-sources`, `unknown-function`, `context-disclosure`, `context-stopped`, `context-undeclared`, `context-stale`, `context-step`, `context-passage`, `context-part-too-large` and `context-too-large`.
- The new operation `model-output` checks the output of a model before a person sees it (section 26, #58). It calls no model.
  - The model returns one text for each part of the plan, with slots such as `[member.branch]` and the IDs of the passages that it cites. The core puts the values of the facts into the slots.
  - The operation refuses an output for an earlier state, a missing or different part, a slot that the reply text does not have, a missing slot, a question mark that the kind does not permit, and a wrong or missing citation. The application then shows the fixed text.
  - For a function that selects, the step must be in the current list.
  - It finds a wrong form and not a wrong fact.
  - New function `core.ModelOutput` and new method `Host.ModelOutput`. New codes of a refusal: `invalid-output-call`, `output-stale`, `invalid-output`, `output-parts`, `output-slot`, `output-question`, `output-citation`, `output-too-large` and `output-step`.
- The new event kind `display` of `declaration/3` asks ottam to release one reply (section 27, #58). An application does not have to use it.
  - The pass checks the plan and the output of the model again. Its record has the new member `display`: the fixed text or the text of a model, the function, the selected fields and passages, and the citations. It has no text and no value. A replay does the checks again with no model.
  - The sources of a text of a model are `all`, so each withdrawal erases it. A display that waits at a withdrawal, or that is for an earlier state, loses its text.
  - The new operation `display` gives the released text until the next event. New function `core.Display` and new method `Host.Display`. New code of a refusal: `no-display`. New code of a pass record: `nothing-to-show`.
  - `v0.3.0` cannot read a store with such a record.
- A function of `declaration/3` can get 1 to 4 earlier turns of a chat with its new member `turns` (section 28, #58). Without the member, the context has no earlier turn.
  - The data of a `display` has the new members `chat` and `message`. An accepted display with a message adds one turn to the state, and the state keeps the last 4 turns of all chats. The new member of the state is `turns`.
  - A turn has the message and the reply with its slots. It has no value that the core put in. A turn that used an earlier revision of a fact does not go to the model.
  - Each withdrawal removes all turns and erases their events. With a turn in the state, the sources of a `reply` and of a `display` are `all`.
  - The call of `context` has the member `chat` for such a function. New code of a pass record: `chat-missing`. The record of a display has the sequences of the selected turns.
  - `v0.3.0` cannot read a state with a turn.
- A person can answer "I do not know" (A-23 to A-25, #56). The answer has no value and is not a fact.
  - A field of `declaration/3` permits the answer with its new member `allow_unknown`. A change of a group gives it with the new member `unknown`, in place of `value` or `remove`. Only the person can give it.
  - The state keeps the answer in its new member `unknown_answers`, with its revision and its event. It replaces the fact of the field, and the need is not met. It also ends an open proposal for the field.
  - A change with `remove` takes the answer back. Then the field has no answer.
  - The input of a script has `unknown_answers` when there is one. The result of `view` has the new member `answer`, the entry of `admission` has it also, and the context of a model call has the state `does-not-know`.
  - New code of a receipt: `unknown-not-permitted`. `v0.3.0` cannot read a state with such an answer.
- A decimal field of `declaration/3` can declare its number of decimals with the new member `scale`, from `0` to `6` (A-26, #56). The gate refuses a value in a different form with the new code `wrong-scale`. It does not round a value, and it does not add or remove a digit. A field with no `scale` takes each decimal, as before.
- A fact type of `declaration/3` can have items, for example the borrowers of one card (A-27 to A-30, #56). Its new member `max_items` gives the number of the items, from 1 to 64.
  - The application gives each item an ID that does not change. The path of a field of an item has three parts: the fact type, the item and the field. Each field counts `max_items` times for the limit of 1,024 fields.
  - A change of a group adds or removes an item, with the members `item` and `add` or `remove`. Only the person can do this. One group can add an item and give its first values.
  - A removal takes each fact, each answer and each open proposal of the item out of the state. The ID does not come back. The state has the new members `items` and `removed_items`, with 1,024 IDs of one type maximum.
  - The inputs of `decide-group` and of a script have `items` when there is one. The input of `decide` has only the facts of the same item. A withdrawal of one value keeps the item.
  - New codes of a receipt: `unknown-item-type`, `unknown-item`, `item-removed`, `item-exists` and `item-limit`. `v0.3.0` cannot read a state with an item.
  - A reply text of the declaration cannot use a field of an item in this form.
- A local calculation can read the items of a fact type (M-11 and M-12, #56).
  - A calculation has the new optional member `lists`. A list names a fact type, the fields that the calculation reads, and `complete`. With `complete` `yes`, the calculation runs only when the person confirmed the list. There is no default.
  - The request of the calculation and its entry in the state have the member `lists` with the items. `inputs` has the value of each item with its path.
  - The calculation runs again when an item comes or goes, and when the confirmation changes. An item with no value stops it.
  - The new record code `calculation-list-not-complete` names a list with no confirmation.
  - `CalculationRequest` of the core takes the lists as more arguments. A call with no list gives the same bytes as before.
- The disclosure gate decides if one request to a remote model is permitted (section 30, #125). It is the second part of the gate. Nothing is sent, and `context`, `model-output` and a display refuse a function with the route `remote` as before.
  - A function with the route `remote` has three new mandatory members: `destination`, `agreements` and `derived`. Each declaration with such a function needs them.
  - The new event kind `disclosure` asks for one request. The gate needs a valid agreement with the present text and the present destinations.
  - A request can tell a field without its value, for example with a step of the list. The gate finds these fields with the sets of section 18. It refuses a request with a field that is not in `fields`, in `lists` or in `derived`.
  - The pass record has the new member `disclosure`, the receipt of the decision. It has no value and no text.
  - New codes of a refusal: `unknown-agreement` and `destination-not-agreed`. New codes of a pass record: `stale-disclosure`, `function-not-remote`, `agreement-missing` and `disclosure-undeclared`.
- The specification has the seal of a store (SL-1 to SL-11, #134). The operation `seal` makes a tag for each part of a store with a key that is not in the store. The operation `check-seal` finds a part that someone changed, added, removed or moved, and an old copy of the complete store.
  - The host uses them with the new `Config.Seal` (SL-7 to SL-11). It stops with `store-changed` or `store-old` before a pass and before a call. The seal is optional, and a host with no seal operates as before.
  - A seal needs a place for the mark, the new interface `MarkPlace`. The host keeps the last numbers of the store there after each write, and it finds an old copy of the complete store with them. A store with content and no mark gives `ErrNoMark`. `MemoryMark` is a place in memory, and `storetest.RunMark` has the contract tests.
  - The core has the new function `CheckMark` and the new method `Mark.Before`.
  - A store keeps the tags with the new optional interface `SealStore`, and `Memory` has it. `storetest.RunSeal` has the contract tests. `Contents` has the new member `Tags`, and a copy keeps the tags.
  - New codes: `invalid-seal-input`, `store-changed` and `store-old`.
- The specification has the operation `restore` (SL-12 to SL-14, #134). It makes the record from which a user continues after the restore of an old copy, or after the first seal of a store. The facts stay, each agreement ends, and no effect occurs again as a new one. No host uses it in this form.
  - The start record has the new form `start/2`. `withdraw`, `replay-4` and `check-seal` accept it.
  - New code: `invalid-restore-input`.
- The new example `examples/library-desk/disclosure/` shows the disclosure gate (#125). It shows a request with no agreement, an accepted request with its receipt, a message with a number, and the withdrawal of the agreement and of a value. It is the last part of the gate. The example sends nothing.
- The new operation `release` tells if the decision about a request is still current (DG-10, #125). Each later event ends the decision. The receipt in the record must be complete, and it must agree with the event and the declaration. It is the fourth part of the gate, and nothing is sent. Only the vectors and a test call it.
  - New codes: `no-disclosure`, `invalid-release-record`, `record-mismatch` and `disclosure-refused`.
  - DG-11 has the duties of the later part that sends a request: the check immediately before the sending, a new random key for each request, and a notice about a store in memory.
- The disclosure gate also decides about a request with the current message of a person (DG-9, #125). It is the third part of the gate, and nothing is sent.
  - `declaration/3` can have the member `screen`, the rules of the screen. The gate does the screen in the pass and refuses a message with a finding. It never changes a message.
  - An event of the kind `disclosure` has the new mandatory member `message`.
  - After an earlier turn, the choice of a reply can tell something of its words. A remote function must declare this with `derived_turns`, and the receipt names the turns.
  - The receipt has no part of a message. New codes of a pass record: `screen-missing`, `message-not-normal` and `turns-undeclared`.
- The form `declaration/3` can name the destinations of data and the agreements of the person (section 29, #125). It is the first part of the disclosure gate. Nothing is sent, and a function with the route `remote` stays refused.
  - The new member `destinations` names each place outside the store with its party and its retention in days. The new member `agreements` names each use that needs the agreement of the person, for the store or for one chat.
  - The new event kind `agreement` gives or withdraws one agreement. The event has the digest of the text that the person read. An earlier text gets the code `agreement-text-changed`. The person can withdraw an agreement that the present declaration does not have.
  - The state has the new member `agreements`, with the terms to which the person agreed and the time. The pass record has the new member `agreement`. The withdrawal of a value changes no agreement, but it can erase the record and the event of an agreement.
  - New code of a refusal: `unknown-destination`. New codes of a pass record: `unknown-agreement`, `agreement-chat`, `agreement-text-changed`, `agreement-limit` and `agreement-not-given`.
- A field can select one item of a fact type, for example the borrower who collects the books (A-32 and A-33, #56).
  - The new field type `item` of `declaration/3` has the range `{"type": "borrower"}`. The value of a fact is the address of the item, for example `borrower.b2`. Only a fact type with no `max_items` can have such a field.
  - The gate refuses a value with the codes `item-removed` and `unknown-item`. Thus an edit from an older page does not select a different item. One group can add an item and select it.
  - The new record code `item-selected` refuses the removal of an item that a field selects. The person can change the selection in the same group. The gate does not change the selection itself.
  - The removal of an item ends each open proposal that offers the item.
  - The context of a model call has the state of the field and not the address. A reply text with the field in a slot is refused with the new code `slot-not-possible`.
- A reply text can show the items of a fact type (Z-10 and Z-11, #56).
  - An entry of a reply text can have the new member `items` or `count` in place of `field`. `items` gives the value of one field of each item, with the texts `between` and `last` of the declaration. `count` gives the number of the items.
  - Each of the two has `complete`. With `yes`, a plan passes only when the person confirmed the list. There is no default.
  - The new record code `reply-list-empty` refuses a plan that shows the values of an empty list. The new record code `reply-list-not-complete` refuses a plan that needs a confirmed list. An item with no value gives `missing-reply-value`.
  - A function that names such a text has the type and the field in `lists`. The slots in the text of a model are, for example, `[borrower.name]` and `[#borrower]`, and the core puts the values there.
  - An earlier turn has the slots and not the values, and it has the revision of each value.
- A service can get the items of a fact type (Q-19 and Q-20, #56).
  - A service has the new optional member `lists`, with the form of the lists of a calculation. With `complete` `yes`, an action makes a request only when the person confirmed the list. There is no default.
  - The request has the member `lists` with the items, and `inputs` has the value of each item with its path. A request for a service with no lists has the same bytes as before.
  - The new record code `service-list-not-complete` tells that the person did not confirm a list. An item with no value gives `service-input-missing`, as each other field.
  - A later change of the items does not change a proof.
- The context of a model call can have the items of a fact type (CX-12, #56).
  - A text of a function, and a function that selects a step, have the new optional member `lists`. A list names a fact type and the fields that the model needs. It can have no field.
  - The part `fields` has one entry for each list after the entries of the fields: the type, `complete` or `not-complete`, and the fields of each item. It has no ID of an item.
  - A list counts as the number of its field names for the limit of 16 fields, and not as the number of the items. The limit of 2,048 bytes does not change. Above it, the context is refused.
  - The member `display` of a pass record has `lists` when the model got one, and an earlier turn has the revisions of the items.
- A view can show the items of a fact type (J-9 and J-10, #56).
  - A view has the new optional member `lists`. A list names a fact type and the fields of each item that the view shows. It says if the person can add and remove an item and confirm the list there, and which fields the person can edit.
  - The result of `view` has `lists` for such a view: each item with its bindings, and `complete`. A view with no `lists` gives the same result as before.
  - An edit can add or remove an item, change a field of an item, confirm a list and take the confirmation back. The codes `unknown-binding` and `binding-read-only` can have a subject of the kind `fact-type`.
- The person can say that a list of items is complete, and a need can use items (A-31 and S-4, #56).
  - A change of a group confirms a list, with the members `list`, `complete` and `items`. `items` has each item that the person saw. If the state has a different list, the receipt gives `stale-edit`. Each added or removed item takes the confirmation away. The person can also take it back.
  - A need rule has the new optional member `items`, with 1 to 16 tests. The kinds are `count`, `all`, `any` and `list-complete`. A test `all` with no item is true only when the person confirmed the list.
  - The state and the inputs of `decide-group` and of a script have the new member `complete_lists` when there is one. New codes: `list-not-complete` in a receipt and `unknown-item-type` in a refusal of a declaration. `v0.3.0` cannot read a state with a confirmed list.
- The example `examples/library-desk/context/` shows the context of a reply next to its fixed text, the check of two outputs, two displays and a second message with the earlier turn.
- The list of the subjects after C-2 had a wrong kind for the checks 23 and 24 and no line for the checks 25 and 26. The text now agrees with the vectors, and no result changes.
- The set has 2,343 conformance vectors. 73 of them show the proof of an outcome, 33 show the proof `decided`, 25 show a new period, 49 show the link, 81 show the plan of a reply, 75 show the screen of a text, 128 show the context of a model call, 93 show the output of a model, 55 show the display of a reply, 72 show the earlier turns of a chat, 58 show the answer "I do not know", 48 show the number of decimals, 112 show the items, 97 show the needs that use items, 64 show the items in a view, 47 show the items in the context of a model call, 83 show the items in a calculation, 49 show the items in a service, 87 show the items in a reply text, 65 show the selection of an item, 110 show the agreements, 149 show the disclosure gate, 60 show the release of a decision, 101 show the seal of a store, and 56 show the restore of a store. The vector `check-unknown-format-marker` now has the marker `declaration/4`, because `declaration/3` is a form.
- Two new vectors show that `pass` refuses an event with an old sequence (P-5), and that the `rank` effect comes before the effects of a script (U-7). The core has no change for them (#81).
- New folder `host/browser`: the host, the ottam core and the vazhi core as one WebAssembly build for a page or a worker, with a JavaScript caller and an example page. Its store is in memory only. [host/browser/README.md](host/browser/README.md) gives the use and a first record of the size and of the start time. The specification, the core and the Go interface of the host have no change (#14). Its `start` takes the services of a `declaration/3`, and a service can give a promise (#50). The example page removes its content and its host when the person leaves, because the Back button of a browser can show a page again with its data (#14).
- `make check` also needs Node.js and Chrome or Chromium. `conformance/run.py` has the new option `--jobs` (#14).

## v0.3.0

Release v0.3.0 is the third release. The formats and the API are not stable before 1.0. The [release notes](docs/releases/v0.3.0.md) give the content, the compatibility with the earlier releases and the limits of the release. Read their first section before an update: there is no way back, and the first withdrawal in a store of an earlier release can erase each value of a person.

- The module of the host needs the core `v0.3.0`. The vazhi core stays `v0.2.0`.
- Change of the interface `host.Store`: each store of an application needs new code. [host/README.md](host/README.md#move-a-store-of-v020) has the steps for the data (#73, #78).
  - A store keeps records with a kind, a sequence, a number and bytes (P-17). A later release can add a kind with no change of a store. `Read` and `Get` replace `State`, `Queued`, `Passes` and `Keys`.
  - `Commit` erases records and writes records in one transaction (P-18).
  - The store keeps the number of the effects that are `sent` beside the state (P-15). A write of `sent` does not write the state again (F-12 to F-14).
- One writer for each store (section 17). `Store.Acquire` gives the role, and each write of the loop checks it. A second host gets `ErrWriterBusy`, and a host that lost the role gets `ErrWriterLost` and stops its loop. `Host.Release` returns the role. `Submit` needs no role (#73).
- Change of the interfaces `host.Store`, `host.Writer` and `host.CopyStore`: each method takes a `context.Context` first. `host.Start`, `host.Passes`, `host.Copy` and each method of `Host` that uses the store also take it. The core and the calls of the application do not get it. P-19 has the rules. `Enqueue` can call `make` more than once. `storetest` has five new contract tests and the new option `FailAcquire` (#16).
- New function `host.Passes`. It gives the committed passes of a store. The methods `Memory.Effects` and `Memory.Deliveries` are removed: use `Read`.
- New operation `host.Copy`. It copies one user from a store to an empty store, compares each record and replays each pass from the target (section 16). A target with an incomplete copy has a mark, and no host starts with it (#64).
- New optional interface `host.CopyStore` for a store that can take part in a copy. `Memory` has it, and `storetest.RunCopy` has its contract tests (#64).
- A submission can have a group of changes (E-7). The gate admits all changes or none, and the application decides one time on the complete group (A-17 to A-20). Each change has the revision that the person saw, and a different revision gives the code `stale-edit`. Only `pass-2` accepts a group (#66).
- A change of a group can remove a fact (A-21). The state then has the new member `removed` with the next revision of the field, and `v0.2.0` refuses such a state. A removal is not an erasure: the events and the records keep the earlier value (#66).
- New member `Config.DecideGroup` of the host and new interface `core.GroupDecider`. If the application gives no such function, the gate refuses each group (#66).
- New operation `pass-3` (section 18). The new state has the marker `state/2` and the member `sources`: for each item, the set of the fields whose value reached it. The record has the marker `record/3` and the member `from`. The host uses `pass-3` for each new pass, and `v0.2.0` refuses such a state (#14).
  - A set has the names of fields and no value. It shows what a call received, and not what it used.
  - A state of an earlier release has no sources. The first `pass-3` gives each of its items the set `all`: the sources are not known.
  - An event ID or a timer ID must not have a value of a user in it (E-1, T-1, V-11).
- New operation `host.Withdraw` (section 19). It erases each value of a field, and each record and each item that the value reached, in one transaction (#14).
  - Facts that were made from the value also go. In a store of an earlier release, the sources are not known, so a withdrawal of one value erases each value of that state. The host refuses such a withdrawal with the new reason code `sources-unknown` and changes nothing (G-2). The application shows the person what goes (G-12), and then it asks again with `UnknownSources: "erase"`.
  - The store gets a start record. `Host.Replay` continues from it with the new operation `replay-4`, and it gives the new results `erased`, `state-erased` and `start` (G-10).
  - `host.Passes` does not give an erased pass. `host.Copy` accepts a store after a withdrawal (G-11).
  - The ID of an event from the application must not start with `withdraw-` (E-3).
  - `Host.Release` erases the results of calls that the store did not take. The next host does the search of F-9.
- New operation `replay-3` (V-10). `Host.Replay` uses it for a store with a `record/3`, and its result then has the member `sourced` (#14).
- The file `tests/requirements.json` names the test, the exception or the duty of another party for each clause that the vectors do not show in full. `make check-conformance` checks it and runs the conformance tests (#81).
- `pass-3` removes ended entries from the state, so the state of a user does not grow with them (#71).
  - A task instance that completed or terminated leaves the state at the end of its pass (K-7). The pass record names it one time more.
  - A new proposal of the model for a field ends the earlier open proposal of that field (A-22). A confirmation of the earlier one gets `unknown-proposal`.
- The set has 469 conformance vectors.

## v0.2.0

Release v0.2.0 is the second release. The formats and the API are not stable before 1.0. The [release notes](docs/releases/v0.2.0.md) give the content, the compatibility with v0.1.0 and the limits of the release.

- The core uses the vazhi core `v0.2.0`. That release writes receipts with the marker `receipt/2`, and it accepts a receipt with the marker `receipt/1`. No conformance vector changed for it.
- The module of the host needs the core `v0.2.0`.

- **Change of behavior:** no listener gets the event of a refused suggestion (P-10, U-6). In `v0.1.0`, each listener got it. No listener gets the event of a refused action, as in `v0.1.0` (#31). If a store has a pass of `v0.1.0` with a refused suggestion and a listener, the replay of that pass gives `different`.
- `start` refuses an input `scripts` that is not an array of strings with the new reason code `invalid-scripts` (H-5). The function `core.StartJSON` takes `scripts` as a JSON text (#33).
- The specification gives two rules that the core of `v0.1.0` has already: `pass` refuses a submission with two proposals or two confirmations that A-3 does not permit (P-5), and a time does not have the second `60` (N-7) (#32, #34).
- **Change of behavior:** the pass discards a `rank` result with `invalid-result` when its receipt does not agree with its list or with the request of its effect (R-9). A replay of such a pass gives `different` with the part `ranked-list` (Y-5). The result of the vazhi core always agrees, so a store that only the host wrote gives the same replay (#61).
- The host writes `sent` before it starts a `rank` call, as F-4 says. In `v0.1.0`, the call came first (#60).
- New operation `pass-2` with a key for each pass (P-12 to P-14). Its record has the marker `record/2` and the member `event_tag`, a keyed tag of the exact event bytes (L-4, L-5). The host uses it for each new pass and makes the key (#42).
- New operation `replay-2` (Y-11 to Y-13). It finds each change of an event, for example a changed value of a model proposal. A store with passes of `v0.1.0` continues: the replay gives them the rules of `replay` (#42).
- The specification says what the result `equal` proves (Y-10) (#42).
- **Change of the store contract:** `Transition` has the member `Key`, and `Store` has the new method `Keys`. A store must write the key in the transaction of `Commit` and must keep it apart from the records (P-13). `Host.Replay` gives the member `after` in its result when the store has a key (#42).
- After a stop, the host gives a result to each effect that is `sent` and has no result (F-9). It does a `rank` call again. It never repeats a delivery: the result is `unknown`, the pass record has the new code `delivery-unknown`, and the script of the task gets the event (T-8). An effect of a different declaration gets no call (F-10). If the earlier declaration is active again, the pass makes a new `rank` effect and has the new code `no-call` (F-11) (#65).
- `pass-2` removes each completed effect from the state, apart from the last `rank` effect (F-8). Thus the list of the effects does not grow with the revisions of a fact. The first pass after an update from `v0.1.0` removes the earlier completed effects. The form `state/1` does not change (#62).
- `pass-2` removes a notification also when its delivery result is discarded, and it removes such a notification of an earlier `pass` (T-9) (#65).
- New second form of the declaration, `declaration/2`, with local calculations (section 15). The host runs a calculation after a pass that changes one of its inputs, as an effect of the kind `calculate`. The state says if a result is current, and the record has the inputs by their revisions. An earlier result goes out in the transition that changes an input. A missing input gives the code `calculation-input-missing` and no value. A replay calls no calculation (#67).
- The state of a calculation names each input whose last value from the user was refused (M-7) (#67).
- `start` takes the registered calculations (H-6), and `Host.CheckCalculations` runs each current calculation again and compares the values (M-9) (#67).
- New public package `host/storetest` with the contract tests of a store. Each store can run them (#63).
- `Config.Earlier` gives `Host.Replay` the files of earlier declarations, so a store with a change of its declaration can replay each pass (#72).
- A declaration has a limit for the text that its calculations read: the sum of `max_length` is 1,048,576 maximum (C-4) (#67).
- The set has 281 conformance vectors. The operations `check`, `start` and `intake` accept `declaration/1` with no change.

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
