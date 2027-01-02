# Ottam specification

Status: draft. The [constitution](CONSTITUTION.md) has authority over this specification. This specification has authority over each implementation.

This document defines the three forms of the declaration (`declaration/1`, `declaration/2` and `declaration/3`), their check, the activation record, the event, the queue, the pass, the effects, the timers, the notifications, the admission gate, the needs, the tasks, the router call, the action check, the pass record, the replay, the local calculations, the proof of an outcome, an optional screen for a free text, the context of a model call, the check of its output, the display of a reply and the earlier turns of a chat.

## 1. Conventions

The keywords MUST, MUST NOT, SHOULD, SHOULD NOT and MAY have the meaning that RFC 2119 gives.

Each clause has an ID: a prefix of one or two letters, a hyphen and a number, for example `D-3`. A clause ID never changes its meaning. If a clause goes out of this specification, no other clause gets its ID.

| Prefix | Topic |
|---|---|
| `X` | Results and reason codes |
| `N` | Names, values and JSON |
| `D` | Declaration |
| `C` | Check of a declaration |
| `H` | Activation and the start of the host |
| `E` | Events |
| `P` | Queue and pass |
| `F` | Effects |
| `T` | Timers and notifications |
| `A` | Admission gate |
| `S` | Needs |
| `K` | Tasks |
| `R` | Router call |
| `U` | Action and suggested step |
| `L` | Pass record |
| `Y` | Replay |
| `M` | Local calculations |
| `B` | Copy of a user |
| `W` | Writer of a store |
| `V` | Sources of a value |
| `G` | Withdrawal of a value |
| `O` | Local observation of the host |
| `Q` | Proof of an outcome |
| `J` | Link between the facts and the UI |
| `Z` | Plan of a reply |
| `I` | Screen of a free text |
| `CX` | Context of a model call |
| `MT` | Output of a model |
| `DS` | Display of a reply |
| `HT` | Earlier turns of a chat |

A paragraph that starts with "Example" or "Note" is not normative. The domain of each example is a library desk.

In this specification, these terms have one meaning:

- "The core" is an implementation of the pure function of ottam and of its operations.
- "The host" is the part of ottam that starts first, calls the core, commits each transition and does each effect.
- "The application" is the code of the owner that uses ottam. "The owner" is the owner of the application.
- "Vazhi" is the router. This specification uses the vazhi specification as the vazhi release `v0.2.0` has it. That release writes the rule version `2`, and it reads a receipt with the rule version `1` or `2`. A clause of that specification has the word "vazhi" before its ID, for example vazhi C-9.

## 2. Results and reason codes

**X-1.** Each result of a core operation MUST be one JSON object. Its member `status` MUST be one of the statuses that the operation defines. The status set of each operation is closed.

**X-2.** A result with the status `refused` is a refusal. A refusal MUST have exactly one reason code of X-6, in the member `reason`. A refusal MUST have the member `input`, which names the input that has the fault.

**X-3.** A refusal MUST have the member `subject` if X-6 marks its reason code with "subject". A refusal with a different reason code MUST NOT have this member. The subject MUST be an object with exactly two members: `kind` and `id`. `kind` MUST be one of `fact-type`, `field`, `outcome`, `step`, `task`, `event-type`, `calculation`, `service`, `view`, `text`, `function`, `passage`, `source`, `destination` and `agreement`. `id` MUST be a full match of the grammar of that kind (N-2, N-3). For the kind `field`, `id` is the field path (N-3), because a field name alone does not name one field. The core MUST NOT copy text that failed a grammar into a result.

**X-4.** A result MAY have the member `detail`, a string for a person. This text is not normative. A comparison of two results MUST ignore it. A result MUST NOT have a member that this specification does not define for it. A refusal with the code `context-part-too-large` MUST have the member `part` (CX-4).

**X-5.** An internal fault of an implementation is not a refusal. An implementation MUST NOT give a reason code of this specification to an internal fault.

**X-6.** A refusal MUST use a reason code of this table. The check order of each operation selects the code when an input has two or more faults.

| Reason code | A refusal has this code when | Subject | Clauses |
|---|---|---|---|
| `file-too-large` | A declaration, an activation record, an event, an edit, the rules of a screen, a call for a context or its sources, a call for the output of a model or that output have more than 1,048,576 bytes. | | C-2, H-3, E-3, J-6, I-1, CX-5, MT-3 |
| `invalid-json` | A declaration is not JSON that N-1 permits. | | N-1, C-2 |
| `unknown-format` | The top value of a declaration is not an object, or its member `ottam` is not `declaration/1`, `declaration/2` or `declaration/3`. The operation `pass` also refuses `declaration/2` with this code, and `pass` and `pass-2` refuse `declaration/3` with it. | | D-1, C-2, M-1, Q-1 |
| `unknown-part` | The top object of a declaration has a member that its form does not define. | | D-1, D-11, C-2 |
| `invalid-shape` | A declaration has a missing member, an unknown member below the top object, a value of a wrong type, or a digest in a wrong form. | | D-1 to D-9, M-1, Q-2, Q-3, J-1, Z-1, Z-2, CX-1 to CX-3, C-2 |
| `unknown-kind` | A field type, a source, a task kind or an event kind is not a value that the form of the declaration defines, or the type `item` is in a position that D-4 or M-1 does not permit, or a proof has a kind or a period that Q-2 does not define, or a reply text has a kind that Z-1 does not define. | subject | D-4, D-5, D-7, D-8, M-1, Q-2, Z-1, C-2 |
| `invalid-id` | A string in the position of an ID, a field name or a field path is not a full match of its grammar. | | N-2, N-3, C-2 |
| `invalid-number` | A string in the position of a decimal or a count is not a full match of its grammar. | | N-4, N-5, C-2 |
| `list-limit-out-of-range` | The list limit is a count that is not 1, 2 or 3. | | D-9, C-2 |
| `invalid-range` | The range of a field or of the result of a calculation is not valid for its type, `max_items` of a fact type is not from 1 to 64, the limits of a test of a need do not agree, or `start` of a passage is not smaller than `end`. | subject | D-4, A-26, A-27, S-4, M-1, CX-3, C-2 |
| `duplicate-id` | Two entries of one list have the same ID, name or path. | subject | D-3 to D-8, M-1, Q-3, J-1, Z-1, CX-1 to CX-3, C-2 |
| `too-many-items` | A declaration is above a limit of C-4. | | C-4, C-2 |
| `graph-mismatch` | The member `graph` of the declaration is not the digest of the graph bytes. | | D-2, C-2 |
| `table-mismatch` | The member `table` of the declaration is not the digest of the table bytes. | | D-2, C-2 |
| `vazhi-refused` | The vazhi `check` operation refuses the graph or the table. | | C-3, C-2 |
| `unknown-outcome` | A need rule names an outcome that the graph does not declare. | subject | D-6, C-2 |
| `unknown-field` | A need rule, a calculation, a service, a binding, a reply text or a function names a field that no fact type of the declaration has, or a field of a type with items, or a test of a need or a list of a view, of a function, of a calculation or of a service, or a slot of a reply text names a field that no type with items has. | subject | D-6, A-27, S-4, J-9, M-1, M-11, Q-3, Q-19, J-1, Z-2, Z-10, CX-2, C-2 |
| `unknown-step` | A task or a reply text names a step that the graph does not declare. | subject | D-7, Z-2, C-2 |
| `unknown-task` | A listener names a task that the declaration does not have. | subject | D-8, C-2 |
| `missing-need-rule` | An outcome of the graph has no need rule. | subject | D-6, C-2 |
| `missing-task` | A step of the graph has no task. | subject | D-7, C-2 |
| `unknown-service` | A proof names a service that the declaration does not have. | subject | Q-2, C-2 |
| `unknown-calculation` | A proof names a calculation that the declaration does not have. | subject | Q-14, C-2 |
| `decision-not-possible` | A proof names a calculation whose result is not a choice between `met` and `not-met`. | subject | Q-14, C-2 |
| `edit-not-possible` | A binding permits an edit of a field that does not permit the source `user`. | subject | J-1, J-9, C-2 |
| `ask-not-possible` | A reply text asks for a field that its step does not need. | subject | Z-2, C-2 |
| `unknown-reply-text` | A function names a reply text that the declaration does not have. | subject | CX-2, C-2 |
| `unknown-source` | A passage names a source that the declaration does not have. | subject | CX-3, C-2 |
| `unknown-passage` | A function names a passage that the declaration does not have. | subject | CX-2, C-2 |
| `slot-not-declared` | A function names a reply text and does not name a field or a list of a slot, or the field of `ask`, of that text. | subject | CX-2, C-2 |
| `remote-identifier` | A function with the route `remote` names a field that is a direct identifier. | subject | D-5, CX-2, C-2 |
| `unknown-item-type` | A test of a need, a list of a function, of a calculation or of a service, or the range of a field names a fact type that the declaration does not have as a type with items. | subject | S-4, CX-12, M-11, Q-19, D-4, C-2 |
| `slot-not-possible` | A reply text has a slot with a field of the type `item`. | subject | Z-2, A-32, C-2 |
| `unknown-destination` | An agreement or a function names a destination that the declaration does not have. | subject | AG-2, DG-1, C-2 |
| `unknown-agreement` | A function names an agreement that the declaration does not have. | subject | DG-1, C-2 |
| `destination-not-agreed` | No agreement of a function names the destination of that function. | subject | DG-1, C-2 |
| `activation-missing` | The host has no activation record. | | H-2 |
| `invalid-activation` | An activation record is not JSON that N-1 permits, or its marker or its shape is not correct. | | H-1, H-3 |
| `declaration-mismatch` | The version or the digest of the declaration is not the version or the digest that the activation record names, or the pass record in `release`. | | H-3, DG-10 |
| `invalid-event` | An event does not have the shape of E-1 and of its kind (E-6), or a submission has two proposals or two confirmations that A-3 does not permit. | | E-3, P-5, A-3, Z-6, CX-5, MT-3, DS-6, DG-10 |
| `unknown-event-type` | The declaration does not name the type of an event from the application. | | E-3 |
| `invalid-scripts` | In the JSON form of `start`, the input `scripts` is not JSON that N-1 permits, or its top value is not an array of strings. | | H-5 |
| `script-missing` | The application did not register a script for a task of the declaration. | subject | H-5 |
| `invalid-calculations` | In the JSON form of `start`, the input `calculations` does not have the shape of H-6. | | H-6 |
| `calculation-missing` | The application did not register a calculation of the declaration. | subject | H-6 |
| `calculation-mismatch` | The digest of a registered calculation is not the digest in the declaration. | subject | H-6 |
| `invalid-services` | In the JSON form of `start`, the input `services` is not JSON that N-1 permits, or its top value is not an array of strings. | | Q-13 |
| `service-missing` | The application did not register a service of the declaration. | subject | Q-13 |
| `reserved-event-id` | The ID of an event from the application starts with `timer-`, `result-` or `withdraw-`. | | E-3, E-5 |
| `host-event-type` | An event from the application has a type of the kind `timer`. | | E-3 |
| `invalid-state` | The state of a user does not have the shape of P-6. | | P-5, J-3, Z-6, CX-5, MT-3, DS-6, DG-10 |
| `out-of-order` | The sequence of an event is not the sequence of the state plus 1. In the operations `reply`, `context`, `model-output`, `display` and `release`, it is not the sequence of the state. | | P-5, Z-6, CX-5, MT-3, DS-6, DG-10 |
| `invalid-calls` | In the JSON form of `pass`, `pass-2` or `pass-3`, the input `calls` does not have the shape of P-8, a call has no entry, an entry gives as `output` a value that the core refuses, or an entry has no call. | | P-5, P-8 |
| `invalid-replay-input` | An event of a replay does not have the envelope of E-1, or the events are not in the order `1`, `2`, `3` and so on of their sequences with no gap, or the events and the pass records do not match one to one by `id`, `type` and `sequence`, or a pass record does not have the shape of L-1. In `replay-2` and `replay-3`, also: `after` is not a count or is larger than the number of the events, a pass record does not have the form of its position, or the keys do not match the passes of the range. In `replay-3`, also: `sourced` is not a count of V-10. In `replay-4`, the checks of G-9 replace these checks. | | Y-2, Y-11, V-10, G-9 |
| `invalid-key` | The key of `pass-2`, `pass-3`, `withdraw`, `release`, `seal` or `check-seal` does not have 32 bytes. | | P-12, G-4, DG-10, SL-3, SL-4 |
| `invalid-withdrawal-input` | In `withdraw`, the records do not agree with the sequences of the store, or a later event of the queue is not in its order. | | G-4 |
| `sources-unknown` | A withdrawal erases a value of a different field only because the sources of that value are not known, and the event does not accept this. | | G-4 |
| `legacy-record` | A pass record in the range of `replay-2` or `replay-3` has the marker `record/1`. | | Y-11 |
| `empty-replay` | The range of `replay-2` or `replay-3` has no pass. | | Y-11 |
| `unknown-view` | The declaration does not have the view. | | J-3, J-6 |
| `invalid-edit` | The input `edit` does not have the shape of J-5. | | J-6 |
| `unknown-binding` | An edit names a field that has no binding in its view, or an item or a list of a type that has no list there. | subject | J-6 |
| `binding-read-only` | An edit changes a field whose binding does not permit an edit, or an item or the confirmation of a list that does not permit it. | subject | J-6 |
| `no-reply` | The last event of the state is not a reply, or its plan does not pass the checks of Z-4. | | Z-6, CX-5, MT-3 |
| `invalid-screen-rules` | The input `rules` does not have the shape of I-2. | | I-1 |
| `invalid-screen-text` | A text for the screen is not valid UTF-8. | | I-1 |
| `screen-text-too-large` | A text for the screen has more than 65,536 bytes. | | I-1 |
| `text-has-identifier` | The screen found a declared form of an identifier. | | I-9, I-10 |
| `text-has-address` | The screen found an `@`. | | I-9, I-10 |
| `text-has-number` | The screen found a number that the rules do not permit. | | I-9, I-10 |
| `text-has-hidden-character` | The screen found a hidden character. | | I-9, I-10 |
| `invalid-context-call` | The input `call` does not have the shape of CX-5. | | CX-5 |
| `invalid-context-sources` | The input `sources` does not have the shape of CX-5. | | CX-5 |
| `unknown-function` | The declaration does not have the function of the call. | | CX-5, MT-3 |
| `context-disclosure` | The function has the route `remote`, and this form sends no request. | | CX-5, MT-3 |
| `context-stopped` | The plan has no part, so the model has nothing to write. | | CX-5, MT-3 |
| `context-undeclared` | The plan has a reply text that the function does not declare. | subject | CX-5, MT-3 |
| `context-stale` | The ranked list is not current. | | CX-5, MT-3 |
| `context-step` | The state has no step for the function to select. | | CX-5, MT-3 |
| `context-passage` | The sources of the call are not exactly the sources that the context needs, a source does not have its digest, or a range is not a range of complete characters of its source. | | CX-5 |
| `context-part-too-large` | A part of the context is above its limit. | | CX-4, CX-5 |
| `context-too-large` | The context is above its limit. | | CX-4, CX-5 |
| `invalid-output-call` | The input `call` does not have the shape of MT-3. | | MT-3 |
| `output-stale` | The state changed after the core made the context of the call. | | MT-3 |
| `invalid-output` | The output of a model is not JSON that N-1 permits, or it does not have the shape of MT-1 or MT-2. | | MT-3 |
| `output-parts` | The output does not have exactly the parts of the plan in their order. | | MT-3 |
| `output-slot` | A text of a model has a bracket that is not a part of a slot of its reply text, or a slot of the reply text is missing. | subject | MT-3, MT-4 |
| `output-question` | A text of a model has a question mark that its kind does not permit. | subject | MT-3, MT-5 |
| `output-citation` | A text of a model cites a passage that its part does not have, cites a passage two times, or cites no passage when its part has one. | subject | MT-3, MT-6 |
| `output-too-large` | The texts of a model, with the values and the card, are above the limit. | | MT-3 |
| `output-step` | A model selected a step that is not in the list. | | MT-3 |
| `no-display` | The last event of the state is not a display, or it does not pass the checks of DS-3. | | DS-6 |
| `no-disclosure` | The last event of the state is not a disclosure. | | DG-10 |
| `invalid-release-record` | The input `record` is not a pass record of `pass-3`, or its member `disclosure` does not have the form of DG-6. | | DG-10 |
| `record-mismatch` | The input `record` is not the record of the event, or its receipt does not agree with the event or the declaration. | | DG-10 |
| `disclosure-refused` | The gate refused the request of the event. | | DG-10 |
| `invalid-seal-input` | The name of the store, the mark or the content does not have its form. | | SL-3, SL-4 |
| `store-changed` | The content of a store does not agree with its tags, or a part is missing or is there two times. | | SL-4, SL-5 |
| `store-old` | The content of a store is from before the mark. | | SL-4 |
| `invalid-restore-input` | The cause, the records, the largest sequence or the time of a restore is not correct. | | SL-12 |

The rows `file-too-large`, `invalid-json` and `invalid-id` also apply to an event (E-3).

**X-7.** A pass record uses a code of this table for a result that the pass discards or for an output of a call that the pass refuses. These codes are not refusals of an operation.

| Code | The pass record has this code when | Clauses |
|---|---|---|
| `unknown-effect` | A result event names an effect that the state does not have. | F-7 |
| `effect-not-sent` | A result event names an effect that is not `sent`. | F-7 |
| `declaration-changed` | The effect of a result event has the digest of a different declaration. | F-7 |
| `invalid-result` | The result of an effect does not have the shape of its kind, or the receipt of a `rank` result does not agree with its list or with the request of the effect, or the value of a calculation is not in the range of its result. | F-7, T-5, R-9, M-6 |
| `no-call` | The host did no call for the effect, because a different declaration was active. The declaration of the effect is active again. | F-11 |
| `delivery-unknown` | The host stopped after it wrote `sent` for a `deliver` effect, and it does not know the result of the delivery. | T-8, F-9 |
| `unknown-timer` | A timer event names a timer that the state does not have, or a timer with a different `set`. | T-3 |
| `invalid-script-output` | The output of a script call does not have the shape of T-6. | T-6 |
| `unknown-field` | A proposal or a group names a field that no fact type of the declaration has. | A-5, A-9, A-17, A-27 |
| `unknown-item-type` | A change of an item or of a list names a fact type that the declaration does not have as a type with items. | A-29, A-31 |
| `unknown-item` | The item was not added. | A-5, A-9, A-29, A-32 |
| `item-removed` | The person removed the item before, or the same group removes it. Its ID does not come back. | A-5, A-9, A-29, A-32 |
| `item-selected` | A group removes an item that a field selects. | A-17, A-32 |
| `item-exists` | A change adds an item that the state has. | A-29 |
| `item-limit` | The state would have more items of the type than `max_items`, or more than 1,024 item IDs of the type. | A-29 |
| `wrong-type` | A value does not have the form of the type of its field. | A-5 |
| `wrong-scale` | A decimal does not have the number of decimals that its field declares. | A-5, A-26 |
| `out-of-range` | A value is not in the range of its field. | A-5, A-6 |
| `source-not-permitted` | The source of a proposal is not in `sources` of its field. | A-5 |
| `refused-by-application` | The decision of the application is `refuse`. | A-5, A-8, A-9, A-18 |
| `invalid-decision-output` | The output of a `decide` call does not have the shape of A-8, or the output of a `decide-group` call does not have the shape of A-18. | A-8, A-9, A-18 |
| `stale-edit` | The expected revision of a field is not its revision before the pass, or the person confirmed a list that is not the present list. | A-17, A-31, L-6 |
| `list-not-complete` | A change takes back the confirmation of a list, and the list has no confirmation. | A-31 |
| `group-refused` | A different part of the group is the cause of its refusal. | A-19 |
| `fact-missing` | A change removes the fact of a field that has no fact and no unknown answer. | A-17 |
| `unknown-not-permitted` | The person says that they do not know the value, and the field does not permit that answer. | A-17, A-24 |
| `unknown-proposal` | A confirmation names a proposal that is not open in the state before the pass. | A-9 |
| `task-not-active` | The result of a `deliver` effect is for a task instance that is not `active`. | K-6 |
| `superseded` | The result of a `rank` effect is not the result of the last `rank` effect of the state, or the result of a `calculate` effect is not the result that the calculation waits for. | R-5, M-6 |
| `calculation-input-missing` | The state has no fact for a field that a calculation reads. | M-4, M-12 |
| `calculation-list-not-complete` | The person did not confirm a list that a calculation needs as a complete list. | M-12 |
| `calculation-failed` | The application reported that a calculation gave no value. | M-6 |
| `actor-refused` | The decision of the application on an action is `deny`. | U-2, U-3 |
| `invalid-authorize-output` | The output of an `authorize` call does not have the shape of U-3. | U-3 |
| `vazhi-refused` | The vazhi `act` or `suggest` operation refuses. | U-2, U-6 |
| `task-active` | The task of the step of an action or of a card has an `active` instance. | U-2, Z-4, DS-3 |
| `proof-pending` | The outcome of the step of an action waits for the result of a service. | Q-6 |
| `service-input-missing` | The state has no fact for a field that the service of an action reads. | Q-6, Q-20 |
| `service-list-not-complete` | The person did not confirm a list that the service of an action needs as a complete list. | Q-20 |
| `proof-mismatch` | The result of a service names a different request key. | Q-9 |
| `service-refused` | The service reported that it did not do the work. | Q-9 |
| `period-not-possible` | The event of a new period names an outcome with no proof that occurs again. | Q-18 |
| `period-not-current` | The event of a new period does not name the current proof of its outcome. | Q-18 |
| `service-unknown` | It is not known if the service did the work. | Q-9 |
| `stale-suggestion` | A suggestion names a `rank` effect that is not the effect of the member `router` of the state, or a newer `rank` effect exists. | U-6 |
| `not-in-list` | A suggested step or the step of a card is not in the list after the list limit. | U-6, Z-4, DS-3 |
| `stale-reply` | The state changed after the application made the plan of a reply, or the list of its card waits for a newer one. | Z-4, DS-3 |
| `unknown-text` | A plan names a reply text that the declaration does not have. | Z-4, DS-3 |
| `invalid-reply-plan` | The texts of a plan do not go together. | Z-4, DS-3 |
| `missing-reply-value` | The state has no fact for a slot of a plan. | Z-4, DS-3 |
| `reply-list-empty` | A slot of a plan shows the values of the items of a type, and the state has no item of that type. | Z-4, Z-10, DS-3 |
| `reply-list-not-complete` | A slot of a plan needs a complete list, and the person did not confirm that list. | Z-4, Z-10, DS-3 |
| `score-not-positive` | The score of the step of a card is 0 or less. | Z-4, DS-3 |
| `field-known` | A card asks for a field that has a fact. | Z-4, DS-3 |
| `reply-too-long` | The texts of a reply, with their values, are above the limit. | Z-4, DS-3 |
| `nothing-to-show` | A display has no part and no card, or it names a function and has no part. | DS-3 |
| `chat-missing` | A display names a function with `turns` and has no chat. | DS-3 |
| `unknown-function` | A display names a function that the declaration does not have for the use `reply`. | DS-3 |
| `context-disclosure` | A display names a function with the route `remote`. | DS-3 |
| `context-undeclared` | A display has a reply text that its function does not declare. | DS-3 |
| `output-parts` | The output in a display does not have exactly the parts of the plan in their order. | MT-3, DS-3 |
| `output-slot` | A text in a display has a wrong or a missing slot. | MT-3, DS-3 |
| `output-question` | A text in a display has a question mark that its kind does not permit. | MT-3, DS-3 |
| `output-citation` | A text in a display has a wrong or a missing citation. | MT-3, DS-3 |
| `output-too-large` | The texts of a display, with the values and the card, are above the limit. | MT-3, DS-3 |
| `unknown-agreement` | A person gives an agreement that the declaration does not have. | AG-4 |
| `agreement-chat` | An agreement for one chat has no chat, or a different agreement has one. | AG-4 |
| `agreement-text-changed` | The person read a text that is not the text of the agreement in the declaration. | AG-4 |
| `agreement-limit` | The state would have more than 256 agreements. | AG-4 |
| `agreement-not-given` | A person withdraws an agreement that the state does not have. | AG-4 |
| `stale-disclosure` | The application made the request from an earlier state. | DG-3 |
| `unknown-function` | A request names a function that the declaration does not have. | DG-3 |
| `function-not-remote` | A request names a function with the route `device`. | DG-3 |
| `agreement-chat` | A request has no chat, and its function needs an agreement for one chat, or it has a chat that no agreement needs. | DG-3 |
| `agreement-missing` | The state has no agreement with the present terms for a request. | DG-3 |
| `screen-missing` | A request has a message, and the declaration has no rules for the screen. | DG-3 |
| `text-has-identifier` | The message of a request has a declared form of an identifier. | DG-3, I-9 |
| `text-has-address` | The message of a request has an email address or a different text with an `@`. | DG-3, I-9 |
| `text-has-number` | The message of a request has a long number. | DG-3, I-9 |
| `text-has-hidden-character` | The message of a request has a hidden character. | DG-3, I-9 |
| `message-not-normal` | The message of a request is not the normal text of the screen. | DG-3 |
| `invalid-reply-plan` | A request of a function with the use `select` has a plan. | DG-3 |
| `context-stopped` | A request of a function with the use `reply` has no part. | DG-3 |
| `context-undeclared` | A request has a reply text that its function does not declare. | DG-3 |
| `context-stale` | A newer call of the router is not complete, so the list is not current. | DG-3 |
| `context-step` | The list has no step. | DG-3 |
| `turns-undeclared` | A request can tell words of earlier turns, and its function does not declare this. | DG-3 |
| `disclosure-undeclared` | A request can tell a field that its function does not declare. | DG-3 |

## 3. Names, values and JSON

**N-1.** Each JSON input of ottam MUST follow the JSON rules of vazhi F-1, F-2 and F-4: strict JSON in UTF-8, no object with one member name two times, and a nesting depth of 8 maximum. Each value in a declaration, an activation record, an event, a state and a pass record MUST be a string, an array or an object. A JSON number, `true`, `false` and `null` fail the shape check.

**N-2.** An ID MUST be a full match of the ID grammar of vazhi N-4: `[a-z0-9]+(-[a-z0-9]+)*`, with 64 bytes maximum. The IDs of fact types, outcomes, steps, tasks and event types, and the version of a declaration, use this grammar. Byte order is the order of vazhi N-6.

**N-3.** A field name MUST be a full match of `[a-z0-9]+(_[a-z0-9]+)*`, with 64 bytes maximum. A field path names one field of one fact type: the ID of the fact type, the character `.` and the field name. Example: `member.card_number`. For a field of an item, A-27 adds the form with three parts, for example `borrower.b1.birth_year`. A clause that permits this form says so.

**N-4.** A decimal MUST be a full match of the decimal grammar of vazhi N-2.

**N-5.** A count MUST be a full match of `0|[1-9][0-9]{0,8}`. Its value is a whole number.

**N-6.** A digest MUST be the string `sha256:` and the SHA-256 value of the exact bytes of a file, as 64 lowercase hex digits. This is the digest of vazhi D-6. The core MUST NOT change the bytes to a canonical form before it calculates a digest.

**N-7.** A time MUST be a full match of `[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z`, and it MUST be a valid time in UTC by RFC 3339, with a second from `00` to `59`. Thus the byte order of two times is their order in time. RFC 3339 also permits the second `60` for a leap second. A time of this specification MUST NOT have it, because the core has no table of the dates of the leap seconds.

## 4. Declaration

**D-1.** A declaration is one JSON file. Its top object MUST have these members: `ottam`, `version`, `graph`, `table`, `fact_types`, `needs`, `tasks` and `events`. It MAY have the member `policies`. `ottam` is the marker, the string `declaration/1` for the first form or `declaration/2` for the second form. The second form has the parts of the first form, and it MUST also have the member `calculations` (M-1). Q-1 gives the third form, `declaration/3`. A member of the top object that the form does not have is a part that the form does not define (D-11).

**D-2.** `version` is an ID (N-2) that the owner gives to the declaration. The digest of the declaration is the digest of its bytes (N-6). `graph` and `table` MUST be the digests of the vazhi graph file and of the vazhi probability table file that the declaration uses. The vazhi specification owns the format of those two files. The declaration names them only by their digests.

**D-3.** `fact_types` MUST be an array of fact types. A fact type MUST be an object with exactly two members: `id`, an ID, and `fields`, an array of 1 or more fields. In the third form, it MAY also have the member `max_items` (A-27). Two fact types MUST NOT have the same ID. Two fields of one fact type MUST NOT have the same name.

**D-4.** A field MUST be an object with exactly these members: `name`, a field name (N-3), `type`, `range`, `sources` and `identifier`. `type` MUST be one of the types of this table, and `range` MUST be an object with exactly the members of its row.

| Type | Value of a fact | Members of `range` | Range is valid when |
|---|---|---|---|
| `text` | A string | `min_length` and `max_length`, counts | `min_length` is not larger than `max_length`, and `max_length` is from 1 to 65,536 |
| `decimal` | A decimal (N-4) | `min` and `max`, decimals | `min` is not larger than `max` |
| `choice` | One string of the list `values` | `values`, an array of strings | The array has 1 to 256 strings, each string has 1 to 256 bytes, and no string is in the array two times |
| `item`, only in the third form and only in a fact type with no `max_items` | The address of an item (A-27), for example `borrower.b1` | `type`, the ID of a fact type | The declaration has the fact type as a type with items (C-2, check 32) |

A-32 gives the rules of the type `item`. The length of a text value is the number of its bytes in UTF-8. In the third form, a field MAY also have the member `allow_unknown` (A-24), and a field of the type `decimal` MAY have the member `scale` (A-26).

**D-5.** `sources` MUST be an array of 1 or 2 strings. Each string MUST be `user` or `model`, and a string MUST NOT be in the array two times. The array names each source from which the admission gate accepts a proposal for the field. `identifier` MUST be `yes` or `no`. The value `yes` marks the field as a direct identifier of a person, for example a name, an email address or a government number.

**D-6.** `needs` MUST be an array of need rules. A need rule MUST be an object with exactly two members: `outcome`, the ID of an outcome of the graph, and `fields`, an array of 1 or more field paths. Each outcome of the graph MUST have exactly one need rule. A field path MUST NOT be in one rule two times. The rule says which fields must be admitted for the outcome to be met. In the third form, a need rule also has the member `proof`, and Q-2 gives its rules. It MAY also have the member `items` (S-4).

**D-7.** `tasks` MUST be an array of tasks. A task MUST be an object with exactly three members: `id`, an ID, `kind`, and `step`, the ID of a step of the graph. The first form has one kind, `script`: the application registers an implementation for the task, with the ID of the task as its name. Each step of the graph MUST have exactly one task. Two tasks MUST NOT have the same ID.

**D-8.** `events` MUST be an array of event types. An event type MUST be an object with exactly three members: `type`, an ID, `kind`, and `listeners`, an array of task IDs. The array MAY be empty. Two event types MUST NOT have the same `type`, and a task ID MUST NOT be in one `listeners` array two times. The first form has these kinds:

| Kind | An event of this kind is |
|---|---|
| `submission` | A submission of the user, with proposals for facts |
| `action` | An action for a step |
| `suggestion` | A suggested step ID, for example from a model |
| `timer` | A timer that is due |
| `reply` | The plan of one reply. Only in the third form (Z-3). |
| `display` | The display of one reply. Only in the third form (DS-1). |
| `period` | The start of a new period for an outcome. Only in the third form (Q-17). |
| `agreement` | An agreement that the person gives or withdraws. Only in the third form (AG-3). |
| `disclosure` | The question if one request to a remote model is permitted. Only in the third form (DG-2). |

A listener is a task that reads each event of the type.

**D-9.** `policies` MUST be an object. It MAY have the member `list_limit`, a count from 1 to 3. It MUST NOT have another member. The list limit is the number of first steps of the ranked list that ottam keeps (constitution, principle 9). If the declaration has no member `policies`, or `policies` has no member `list_limit`, the list limit is 3. This value is the default of principle 9 of the constitution. The check reports the list limit in its result (C-5).

**D-10.** A declaration MUST be in the limits of C-4.

**D-11.** The first form has only the parts of D-1. These parts are for a later form, and the first form refuses each one as an unknown part, with the code `unknown-part`:

- the call of a model and the sending of a request;
- the policies of notifications and of telemetry.

The second form and the third form refuse the same parts. The first form also refuses the member `calculations`. The first form and the second form also refuse the members `services`, `views`, `replies`, `functions`, `passages`, `passage_sources`, `destinations`, `agreements` and `screen`, and the event kinds `reply`, `display`, `period`, `agreement` and `disclosure` with the code `unknown-kind`.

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
| 3 | The top value is an object, and its member `ottam` is the string `declaration/1`, `declaration/2` or `declaration/3`. | `declaration` | `unknown-format` |
| 4 | Each member of the top object is a part of D-1 for its form. | `declaration` | `unknown-part` |
| 5 | The shape is correct (D-1 to D-9, A-24, A-26, A-27, M-1, Q-2, S-4, Q-3, J-1, J-9, Z-1, Z-2, Z-10, CX-1 to CX-3, CX-12, M-11, Q-19, AG-1, AG-2, DG-1, DG-9). These faults fail this check: a missing member, an unknown member below the top object, a value of a wrong type, an empty `fields` array (D-3, D-6, M-1), but not in a calculation or a service with `lists` (M-11, Q-19), an empty `bindings` array in a view with no `lists` (J-1), an empty `lists` array or an empty `fields` array of a list of a view (J-9), an empty `lists` array of a function (CX-12), of a calculation (M-11) or of a service (Q-19), an empty `agreements` array of a function (DG-1), a `sources` array with 0 entries or with more than 2 entries, a source that is in `sources` two times, an event type with the type `effect-result` (E-2), and a digest that is not in the form of N-6. The count of `values` is a part of the range check. | `declaration` | `invalid-shape` |
| 6 | Each string in the position of an ID, a field name or a field path is a full match of its grammar (N-2, N-3). | `declaration` | `invalid-id` |
| 7 | Each `type`, each entry of `sources`, each task `kind` and each event `kind` is a value that the form of the declaration defines (D-4, D-5, D-7, D-8, M-1). Each proof has a kind and a period of Q-2, each test of a need has a kind of S-4, and each reply text has a kind of Z-1. | `declaration` | `unknown-kind` |
| 8 | Each string in the position of a decimal or a count is a full match of its grammar (N-4, N-5). | `declaration` | `invalid-number` |
| 9 | The list limit is 1, 2 or 3 (D-9). | `declaration` | `list-limit-out-of-range` |
| 10 | The range of each field and of the result of each calculation is valid for its type (D-4, M-1), the limits of a field with `scale` agree with it (A-26), `max_items` is from 1 to 64 (A-27), the limits of each test `count` agree (S-4), and `start` of each passage is smaller than `end` (CX-3). | `declaration` | `invalid-range` |
| 11 | No list has an ID, a name or a path two times (D-3, D-6, D-7, D-8, M-1, S-4, Q-3, J-1, J-9, Z-1, Z-10, CX-1 to CX-3, CX-12, M-11, Q-19, AG-1, AG-2, DG-1). | `declaration` | `duplicate-id` |
| 12 | The declaration is in the limits of C-4. | `declaration` | `too-many-items` |
| 13 | `graph` is the digest of the graph bytes. | `graph` | `graph-mismatch` |
| 14 | `table` is the digest of the table bytes. | `table` | `table-mismatch` |
| 15 | The vazhi `check` operation accepts the graph and the table (C-3). | `graph` or `table` | `vazhi-refused` |
| 16 | The graph declares the outcome of each need rule. | `declaration` | `unknown-outcome` |
| 17 | A fact type with no `max_items` has each field of each need rule, of each calculation, of each service, of each binding, of each reply text and of each function. A fact type with `max_items` has each field of each test of a need (S-4), of each list of a view (J-9), of each list of a function (CX-12), of each list of a calculation (M-11), of each list of a service (Q-19) and of each slot with `items` (Z-10). A fact type of each of the two kinds has each field of `derived` of a function (DG-1). | `declaration` | `unknown-field` |
| 18 | The graph declares the step of each task and of each reply text. | `declaration` | `unknown-step` |
| 19 | The declaration has each task that a listener names. | `declaration` | `unknown-task` |
| 20 | Each outcome of the graph has a need rule. | `declaration` | `missing-need-rule` |
| 21 | Each step of the graph has a task. | `declaration` | `missing-task` |
| 22 | The declaration has the service of each proof of the kind `confirmed` (Q-2). | `declaration` | `unknown-service` |
| 23 | The declaration has the calculation of each proof of the kind `decided` (Q-14). | `declaration` | `unknown-calculation` |
| 24 | The result of each of these calculations is a choice between `met` and `not-met` (Q-14). | `declaration` | `decision-not-possible` |
| 25 | Each field whose binding permits an edit permits the source `user` (J-1, J-9). | `declaration` | `edit-not-possible` |
| 26 | Each field that a reply text asks for is a field that its step needs (Z-2). | `declaration` | `ask-not-possible` |
| 27 | The declaration has each reply text that a function names (CX-2). | `declaration` | `unknown-reply-text` |
| 28 | The declaration has the source of each passage (CX-3). | `declaration` | `unknown-source` |
| 29 | The declaration has each passage that a function names (CX-2). | `declaration` | `unknown-passage` |
| 30 | For each reply text of a function, `fields` has the field of each slot with `field` and the field of `ask`, and `lists` has the type and the field of each slot with `items` and the type of each slot with `count` (CX-2). | `declaration` | `slot-not-declared` |
| 31 | A function with the route `remote` names no field with `identifier` `yes` (CX-2, CX-12). | `declaration` | `remote-identifier` |
| 32 | The declaration has the type with items of each test of a need (S-4), of each list of a function (CX-12), of each list of a calculation (M-11), of each list of a service (Q-19), of each slot with `items` or `count` (Z-10) and of the range of each field of the type `item` (D-4). | `declaration` | `unknown-item-type` |
| 33 | The field of each slot with `field` of a reply text does not have the type `item` (Z-2, A-32). | `declaration` | `slot-not-possible` |
| 34 | The declaration has each destination that an agreement or a function names (AG-2, DG-1). | `declaration` | `unknown-destination` |
| 35 | The declaration has each agreement that a function names (DG-1). | `declaration` | `unknown-agreement` |
| 36 | For each function with the route `remote`, one of its agreements names its destination (DG-1). | `declaration` | `destination-not-agreed` |

The grammar check (check 6) comes before each check with a subject, so each subject is a full match of its grammar (X-3). The subject of each check with a subject (X-6) is as follows:

- Check 7: the field with the fault (kind `field`), the task (kind `task`), the event type (kind `event-type`), the calculation (kind `calculation`), the outcome of the need rule (kind `outcome`) or the reply text (kind `text`).
- Check 10: the field, with the kind `field`, the calculation, with the kind `calculation`, the passage, with the kind `passage`, the fact type, with the kind `fact-type`, or the outcome of the need rule, with the kind `outcome`.
- Check 11: the ID that occurs two times. Its kind is `fact-type` for two fact types, for two lists of one type in a view, in a function, in a calculation or in a service, or for two slots with `count` of one type in a reply text, `field` for two fields of one fact type, for one path two times in a rule, in a test of a need, in a calculation, in a service or in a view, or for two slots with `items` of one field in a reply text, `outcome` for two need rules of one outcome, `task` for two tasks with one ID or for one listener two times, `step` for two tasks of one step, `event-type` for two event types, `calculation` for two calculations with one ID, `service` for two services with one ID, `view` for two views with one ID, `text` for two reply texts with one ID or for one text two times in a function, `function` for two functions with one ID, `passage` for two passages with one ID or for one passage two times in a text of a function, `source` for two sources with one ID, `destination` for two destinations with one ID or for one destination two times in an agreement, and `agreement` for two agreements with one ID or for one agreement two times in a function. The kind is also `field` for one path two times in one array `fields` or `derived` of a function.
- Check 16: the unknown outcome ID, with the kind `outcome`.
- Check 17: the unknown field path, with the kind `field`.
- Check 18: the unknown step ID, with the kind `step`.
- Check 19: the unknown task ID, with the kind `task`.
- Check 20: the outcome with no need rule, with the kind `outcome`.
- Check 21: the step with no task, with the kind `step`.
- Check 22: the unknown service ID, with the kind `service`.
- Check 23: the unknown calculation ID, with the kind `calculation`.
- Check 24: the calculation, with the kind `calculation`.
- Check 25: the field path, with the kind `field`.
- Check 26: the reply text, with the kind `text`.
- Check 27: the unknown ID of a reply text, with the kind `text`.
- Check 28: the unknown source ID, with the kind `source`.
- Check 29: the unknown passage ID, with the kind `passage`.
- Check 30: the field path, with the kind `field`. If each field is there and a type of a slot with `count` is not, the ID of the type, with the kind `fact-type`.
- Check 31: the field path, with the kind `field`.
- Check 32: the ID of the type, with the kind `fact-type`.
- Check 33: the field path, with the kind `field`.
- Check 34: the unknown ID of a destination, with the kind `destination`.
- Check 35: the unknown ID of an agreement, with the kind `agreement`.
- Check 36: the ID of the function, with the kind `function`.

For a test of a need, for a list of a view, of a function, of a calculation or of a service, and for a slot with `items`, the field path is the ID of the type, the character `.` and the field name.

**C-3.** For check 15, the core MUST call the vazhi `check` operation with the graph bytes and the table bytes (vazhi C-5). If vazhi refuses, the refusal of ottam MUST have the input of the vazhi refusal, `graph` or `table`, and the member `vazhi`, which is the full result of vazhi. The core MUST NOT change that result.

**C-4.** A declaration MUST be in these limits:

| Limit | Maximum |
|---|---|
| Size of a declaration | 1,048,576 bytes |
| Fact types | 256 |
| Fields in a fact type | 64 |
| Fields in a declaration. Each field of a type with items counts `max_items` times (A-27). | 1024 |
| Need rules | 1024 |
| Fields in a need rule | 64 |
| Tests in a need rule (S-4) | 16 |
| Tasks | 1024 |
| Event types | 256 |
| Listeners of an event type | 64 |
| Calculations | 64 |
| Fields that a calculation reads, with its lists (M-11) | 64 |
| Services | 64 |
| Fields that a service reads, with its lists (Q-19) | 64 |
| Views | 256 |
| Reply texts | 1024 |
| Entries of `text` in a reply text | 32 |
| Sum of the bytes of `words`, `between` and `last` in a reply text (Z-2, Z-10) | 2,048 |
| Functions | 64 |
| Reply texts of a function | 256 |
| Fields of a reply text of a function, and `fields` of a function that selects, each one with its lists (CX-12) | 16 |
| Passages of a reply text of a function | 3 |
| Passages | 1024 |
| Sources of passages | 256 |
| Destinations | 64 |
| Agreements | 64 |
| The part `instructions` and the part `declaration` of a function, and each value of `limits` | The ceiling of CX-4 |
| Sum of `max_length` of the text fields that the calculations and the services read | 1,048,576 |

For the sum, a field counts one time for each calculation and for each service that reads it. A field of a list of a calculation (M-11) or of a service (Q-19) counts `max_items` times. Each request of a `calculate` effect has a copy of the values that it needs (M-4), so this limit also bounds the size of a transition. The same is true for a `service` effect (Q-7). A path that no fact type has does not count. It fails check 17.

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

**H-2.** The loop runs only from an activated declaration (constitution, principle 8). In the first release, the host reads the activation record from a file. If the host has no activation record, it MUST NOT start the loop, and the start is refused with `activation-missing`. In the JSON form of `start`, a start with no activation record has no input `activation`. The core MUST give this refusal, with the input `activation`, before the checks of H-3.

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

## 7. Events

**E-1.** An event is one input to the loop of one user. Each event MUST have an envelope with these members: `id`, an ID, `source`, an ID that names the sender, `type`, the type of the event, `time`, a time (N-7), `sequence`, a count, and `data`, an object. The members `id`, `source`, `type` and `data` come from the sender. The sender MUST NOT put a value of a user in `id` (V-11). The host adds `time` and `sequence` when it puts the event in the queue (P-2).

**E-2.** Each event has one kind. The kind of an event with a declared type is the kind of that type (D-8). The type `effect-result` is the one type that the declaration does not name, and its kind is `result`. A declaration MUST NOT have an event type `effect-result`, and the shape check of C-2 (check 5) refuses it. The withdrawal event of G-2 has no pass and no kind of this table. These inputs are events:

| Kind | Sender | Members of `data` | Clauses |
|---|---|---|---|
| `submission` | The application, for a submission of the user | `proposals` and `confirms`, or `group` and `checks` | E-6, E-7 |
| `action` | The application, for an action for a step | `step`, `actor` and `tenant` | E-6 |
| `suggestion` | The application, for a suggested step ID | `rank` and `suggested` | E-6 |
| `reply` | The application, for the plan of one reply | `after`, `parts` and `card` | E-6, Z-3 |
| `display` | The application, for the display of one reply | `after`, `parts`, `card`, `function`, `output`, `chat` and `message` | E-6, DS-1 |
| `period` | The application, for a new period of an outcome | `outcome` and `proof` | E-6, Q-17 |
| `agreement` | The application, for an agreement that the person gives or withdraws | `agreement`, `chat`, and `text` or `withdraw` | E-6, AG-3 |
| `disclosure` | The application, before one request to a remote model | `after`, `function`, `parts`, `card` and `chat` | E-6, DG-2 |
| `timer` | The host, for a due timer | `timer` and `set` | E-6, T-3 |
| `result` | The host, for the result of an effect | `effect` and `result` | E-6, F-6 |

**E-3.** An event from the application MUST pass the operation `intake` before it goes into the queue. `intake` takes the bytes of the activated declaration, of its graph file and of its table file, and the bytes of the event, with no `time` and no `sequence`. The core MUST do the checks of C-2 on the declaration, the graph and the table first, and then these checks in this order:

| Order | Check | Reason code |
|---|---|---|
| 1 | The event has 1,048,576 bytes maximum. | `file-too-large` |
| 2 | The event is JSON that N-1 permits. | `invalid-json` |
| 3 | The event is an object with exactly the members `id`, `source`, `type` and `data`. `id`, `source` and `type` are strings, and `data` is an object. | `invalid-event` |
| 4 | `id`, `source` and `type` are IDs (N-2). | `invalid-id` |
| 5 | `id` does not start with `timer-`, `result-` or `withdraw-`. Only the host makes an event ID with these prefixes (E-5). | `reserved-event-id` |
| 6 | The declaration names the type. | `unknown-event-type` |
| 7 | The kind of the type is `submission`, `action`, `suggestion`, `reply`, `display`, `period`, `agreement` or `disclosure`. Only the host makes an event of the kind `timer` or `result`. | `host-event-type` |
| 8 | `data` has the shape of its kind (E-6). | `invalid-event` |

A refusal of `intake` has the input of C-2 for a check of C-2, and the input `event` for each other check. If each check passes, the result MUST be `ok` with these members and no other: `status` and `kind`, the kind of the event.

**E-4.** An event that `intake` refuses MUST NOT go into the queue, and no pass occurs for it. The host gives the refusal to the sender as the status of the event.

**E-5.** The host MUST NOT put an event in the queue when the store of the user already has an event with the same `id`. The status of that event is `duplicate`, and nothing changes. The host gives each event that it makes an ID by a fixed rule. A timer event has the ID `timer-`, the ID of the timer, `-` and `set` of the timer (T-1). A result event has the ID `result-` and the ID of the effect (F-6). A withdrawal event has the ID `withdraw-` and an ID of the application (G-2). The limits of T-1, N-5 and F-3 keep each of these IDs in 64 bytes. Thus a second result of one effect is a duplicate.

**E-6.** `data` MUST have exactly the members of its kind, with these values:

| Kind | Members of `data` |
|---|---|
| `submission` | `proposals`, an array of objects, each with exactly the members `id`, an ID, `field`, a field path (N-3, A-27), `value`, a string, and `source`, a string. `confirms`, an array of objects, each with exactly the members `event` and `proposal`, each an ID. Each array can be empty. E-7 gives the second form. |
| `action` | `step`, `actor` and `tenant`, each an ID |
| `suggestion` | `rank`, an ID, and `suggested`, an array with 0 or 1 ID |
| `reply` | `after`, a count, `parts`, an array of 0 to 8 IDs, and `card`, an array with 0 or 1 ID |
| `display` | The members of `reply`, and `function`, an array with 0 or 1 ID, and `output`, an array with 0 or 1 object in the shape of MT-1. The two arrays have the same number of entries. `chat` is an array with 0 or 1 ID, and `message` is an array with 0 or 1 string of 1 to 4,096 bytes. With a message, `chat` has an ID. |
| `period` | `outcome` and `proof`, each an ID |
| `agreement` | `agreement`, an ID, `chat`, an array with 0 or 1 ID, and one of these two members: `text`, a digest in the form of N-6, or `withdraw`, the string `yes` |
| `disclosure` | The members of `reply`, and `function`, an ID, `chat`, an array with 0 or 1 ID, and `message`, an array with 0 or 1 string of 1 to 4,096 bytes. With a message, `chat` has an ID. |
| `timer` | `timer`, the ID of the timer, and `set`, a count: `set` of the timer (T-1) |
| `result` | `effect`, an ID, and `result`, an object |

**E-7.** A submission can have the group form. Then `data` MUST have exactly the members `group` and `checks`:

- `group` is an array of 1 to 1,024 changes. A change is an object with exactly the members `id`, an ID, `field`, a field path, `source`, the string `user`, `expected_revision`, a count, and one of these three members: `value`, a string, `remove`, the string `yes`, or `unknown`, the string `yes`. `unknown` says that the person does not know the value (A-23). A change can also add or remove an item, with the members of A-28, or confirm a list, with the members of A-31.
- `checks` is an array of 0 to 1,024 objects, each with exactly the members `field`, a field path, and `expected_revision`, a count. A field path of a group can have the form of A-27. `checks` names the fields that the person read for the edit and did not change.

Two changes MUST NOT have the same `id`, and a path MUST NOT occur two times in the two arrays together. Two changes MUST NOT add or remove the same item, two changes MUST NOT have the same list, and a group that removes an item MUST NOT have a change of a field of that item. If one of these rules is not true, `intake` refuses the event with `invalid-event` (E-3, check 8). The operation `pass` does not have this form and refuses it with `invalid-event` (P-5, check 3). A confirmation and a proposal of a model are only for the other form. A group with one change is an edit of one field from a known revision.

Section 11 gives the meaning of the members of a submission. Section 12 gives the meaning of the members of an action and of a suggestion.

Example: a member of the library desk sends a form. The application sends this event. The host adds the time `2026-12-11T09:00:00Z` and the sequence `1`, and the status of the event is `queued`.

```json
{"id": "form-1", "source": "desk-app", "type": "member-form",
 "data": {"proposals": [{"id": "p1", "field": "member.card_number", "value": "LIB0042", "source": "user"}], "confirms": []}}
```

An event with the type `fine-paid` is refused with `unknown-event-type`, because the declaration does not name it. An event with the type `return-reminder` from the application is refused with `host-event-type`.

## 8. Queue and pass

**P-1.** Each store of a user MUST have exactly one queue. The queue holds the events of that user in the order of their `sequence`.

**P-2.** When the host puts an event in the queue, it MUST add `time`, the time of the host at that moment, and `sequence`, the sequence of the last event of the queue plus 1. The first event of a store has the sequence `1`.

**P-3.** One pass takes one event. The host MUST start the pass of an event only after it committed the transition of the event before it.

**P-4.** The operation `pass` is the pure function of the core. It takes these inputs:

- the bytes of the activated declaration, of the graph file and of the table file;
- the state of the user before the pass (P-6);
- the event, with its full envelope;
- the application, through the calls of P-8.

The operation MUST NOT read a clock, a random source, the environment, a file or a network. The time of a pass is the `time` of its event. The first form uses no random value. A later form that needs one MUST add it as a field of the event, and the host supplies it.

**P-5.** The core MUST do these checks before the pass changes anything. If a check fails, the result is a refusal, and the host MUST NOT commit a transition for the event.

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The codes of C-2 |
| 2 | The state has the shape of P-6. | `state` | `invalid-state` |
| 3 | The event has the shape of E-1 and the shape of its kind (E-6), and a submission has no two proposals and no two confirmations that A-3 does not permit. | `event` | `invalid-event` |
| 4 | `sequence` of the event is `sequence` of the state plus 1. | `event` | `out-of-order` |
| 5 | Only in the JSON form of `pass`: the input `calls` has the shape of P-8. | `calls` | `invalid-calls` |

A refusal of `pass` is a fault of the host, of the store or of the input `calls` (P-8), not a result of the event. The host MUST stop the loop of that user and report the refusal.

**P-6.** The state of a user is a JSON object with the marker `ottam`, the string `state/1`. V-2 gives the marker and the one more member of a state after a `pass-3`. It MUST have the members of this table, except where the table says that a member is not always present. Each array MAY be empty. The entries of each array MUST be in the byte order of their IDs, except where the table gives a different order.

| Member | Value | Clauses |
|---|---|---|
| `sequence` | The sequence of the last event that has a committed pass, a count. It is `0` before the first pass. | P-2 |
| `timers` | The timers that are set | T-1 |
| `notifications` | The notifications that a task asked for | T-4 |
| `effects` | The effect records | F-2 |
| `facts` | The current fact of each field that has one, in the byte order of the paths | A-11 |
| `proposals` | The open proposals, in the byte order of their event IDs, then of their proposal IDs | A-13 |
| `tasks` | The task instances | K-1 |
| `router` | The last vazhi state, receipt and list. Only after the first `rank` result that vazhi accepted. | R-6, R-8 |
| `calculations` | The state of each calculation. Only after a `pass-2` with a declaration of the second form. | M-3 |
| `removed` | The revision of each field whose fact a group removed. Only when there is one. | A-21 |
| `unknown_answers` | Each field for which the last answer of the person is "I do not know", in the byte order of the paths. Only when there is one. Only in a `state/2`. | A-25 |
| `items` | The items that the person added and did not remove, in the byte order of their addresses. Only when there is one. Only in a `state/2`. | A-30 |
| `removed_items` | The address of each item that the person removed, in byte order. Only when there is one. Only in a `state/2`. | A-30 |
| `complete_lists` | Each list that the person confirmed as complete, in the byte order of the types. Only when there is one. Only in a `state/2`. | A-31 |
| `proofs` | The proof entries, in the byte order of the outcomes, then of the services. Only when there is one. Only in a `state/2`. | Q-5 |
| `turns` | The last turns of the chats, in the order of their sequences. Only when there is one. Only in a `state/2`. | HT-3 |
| `agreements` | The agreements that the person gave and did not withdraw, in the byte order of the agreements, then of the chats. Only when there is one. Only in a `state/2`. | AG-5 |

Later sections add members to this table.

**P-7.** If each check of P-5 passes and the input `calls` has no fault of P-8, the result of `pass` MUST be `ok` with these members and no other: `status`, `state`, the state of the user after the pass, `effects`, the effect records that the pass made, in the order in which it made them, and `record`, the pass record (P-11). The `sequence` of the new state is the `sequence` of the event. These three members are the transition of the pass.

**P-8.** The core calls the application only through the calls of this specification. Each call MUST be a pure function of its input: it reads no clock, no random source, no file and no network, and it changes nothing. The output of a call is bytes. The core reads them as JSON with the rules of N-1 and checks the shape of the call. The pass record keeps the input and the output of each call in the order of the calls (P-11). If the core accepted the output, the record has it as the member `output`, a JSON value. If the core refused the output, the record has the member `output_bytes` in place of `output`: the exact output bytes in base64 with padding (RFC 4648, section 4). Thus each output has a record that N-1 permits. In the JSON form of `pass`, the input `calls` is a JSON text that N-1 permits. Its top value is an array in the order of the calls, and the core uses entry n for call n. Each entry is an object with exactly one member: `output`, the output as a JSON value, or `output_bytes`, a string that gives the output bytes in base64 with padding. This is the shape of `calls` (P-5, check 5). The member `output_bytes` permits an output that is not valid. An entry with `output` is permitted only for an output that the core accepts. An output that the core refuses MUST come as `output_bytes`, because a JSON value has no exact bytes for the record. The core refuses an output when the output gets the code `invalid-decision-output`, `invalid-authorize-output` or `invalid-script-output` (X-7). After check 5 of P-5, the operation `pass` MUST refuse with `invalid-calls` and the input `calls` for each of these faults: a call has no entry, the entry of a call gives as `output` a value that the core refuses, or an entry has no call. Each one is a fault of the input, not a result of the pass, and the pass gives no transition.

**P-9.** The host MUST commit one transition in one transaction of the store: the new state, the effect records and the pass record. If the transaction fails, nothing of the transition is in the store, and the host does the pass again from the same state.

**P-10.** A pass gives the event to each listener of its type, in the order of the array `listeners` (D-8), with the script call of T-6. The pass MUST NOT give the event of a refused action, of a refused suggestion, of a refused reply, of a refused display, of a refused agreement, of a refused disclosure or of a refused group to a listener (U-2, U-6, Z-5, DS-4, AG-4, DG-5, A-19). A pass for a `deliver` result gives the event to the task instance of the effect record (T-5, K-6). K-5 says which task instance gets the event.

**P-11.** Each pass has one pass record. Section 13 gives its members (L-1).

**P-12.** The operation `pass-2` takes the inputs of `pass` (P-4) and the input `key`, the key of the pass. It MUST do the checks of P-5 first. Then it MUST check that `key` has exactly 32 bytes. If it does not, the operation MUST refuse with `invalid-key` and the input `key`. After these checks, `pass-2` MUST do the pass by the rules of `pass`, with the differences that a clause gives for `pass-2`. The key is an input of the tag of L-5 only. The input of an application call, the state, an effect record and the pass record MUST NOT have it.

**P-13.** The host MUST do each new pass with `pass-3` (V-1), also the first new pass of a store with passes of `pass` or `pass-2`. For each new pass, it MUST make the key from 32 bytes of a cryptographic random source. The core MUST NOT make a key. The transaction of P-9 MUST also write the key with the sequence of the pass. The store of the user MUST keep the keys apart from the events and the pass records: a read of the events or of the pass records MUST NOT give a key. If a key is lost, the host MUST NOT make a new key for a committed pass. A lost key stops no later pass.

**P-14.** The store MUST keep the exact bytes of each event that the host puts in the queue, with its `time` and its `sequence`. The host MUST give these bytes to the pass and to the replay.

**P-15.** Beside the records of a user, the store MUST keep these numbers: the sequence of the last event of the queue, the sequence of the last commit, the number of the effects of that commit, and the number of these effects for which the host wrote `sent`. Each number is 0 in a new store. One read MUST give the numbers together with the state of the last commit. When the host writes `sent`, the store MUST NOT change a byte of the state.

**P-16.** The transaction of P-9 MUST also set the numbers of P-15 for the last commit, with 0 effects that are `sent`. The store MUST refuse a commit in each of these cases, and the refusal MUST change nothing:

- The queue gave no event the sequence of the transition.
- The sequence is not the sequence of the last commit plus 1.
- An effect of the last commit has no `sent`.

**P-17.** The store MUST keep the content of a user as records. A record has a reference and bytes. The reference has a kind, a sequence and a number, and it has no data of the user. The store MUST keep the exact bytes. It MUST NOT need the meaning of the bytes or of the kind. Thus it MUST accept a kind that is not in this table. The host writes these kinds:

| Kind | Sequence | Number | Bytes |
|---|---|---|---|
| `event` | The sequence of the event | 1 | The event (P-14) |
| `pass` | The sequence of the event of the pass | 1 | The pass record (P-11) |
| `key` | The sequence of the event of the pass | 1 | The key of the pass (P-13) |
| `state` | The sequence of the last commit | 1 | The state after that commit (P-6) |
| `effect` | The sequence of the event of the pass | The number of the effect (F-3) | The effect record as the pass wrote it (F-2) |
| `delivery` | The sequence of the event of the pass | The number of the effect | The delivery request (T-7) |
| `start` | The sequence of the event of the withdrawal | 1 | The start record (G-7) |

A read of records MUST name the kinds that it needs, and the store MUST NOT give a record of a different kind. Thus a read of the events or of the pass records gives no key (P-13).

**P-18.** A commit has a list of the references that the store erases and a list of the records that the store writes. In the transaction of P-9, the store MUST erase first and then write. The store MUST refuse a commit that erases a reference which the store does not have. It MUST also refuse a commit that writes a reference which the store has at that point. After an erase, no operation of the store gives the bytes of that record, and the store MUST remove them from each place that it controls, for example an index, a cache or an earlier version of the record. An erase MUST NOT change a number of P-15, and it MUST NOT permit a second event with the ID of an erased event (E-5). At each commit, the host erases the `state` record of the commit before it.

Note: P-18 is about the store that the host uses. A database can keep erased bytes for some time in free pages, in its transaction log, in a replica or in a backup. The author of a store must say where this occurs and for how long. Section 19 gives the erase of a value. The removal of A-21 is not an erase.

Example: the first event of a user. The state before the pass:

```json
{"ottam": "state/1", "sequence": "0", "timers": [], "notifications": [], "effects": [], "facts": [], "proposals": [], "tasks": []}
```

The event has the sequence `1`. The `sequence` of the state after the pass is `1`. An event with the sequence `2` for this state is refused with `out-of-order`.

**P-19.** A caller can end its wait for the store, for example with a time limit. This end belongs to one call. It is not data of the loop, and the core does not get it. If a call waits in the store, for example for a different transaction, the store MUST end the call when the wait of its caller ends. These rules apply to each operation of the store:

1. If the wait ended before the call, the store MUST give an error, and the call changes nothing.
2. If the wait ends during the call, the store has the full transaction or nothing of it. The error does not tell which one. The host MUST read the store again before it does the next pass, effect or withdrawal. The application sends an event or a withdrawal again with the same ID, and `duplicate` tells that the store has it (E-5).
3. The end of a wait is not a loss of the role. The store MUST NOT give `writer-lost` for this reason, and a role MUST NOT end with the wait of the request that gave it. If a request for the role gives an error, the store MUST end a role that it possibly gave.
4. The end of a wait does not stop a call that the host started (F-4). The host MUST keep the result of that call and put it in the queue before the next pass, while it has the role (G-8).

## 9. Effects

**F-1.** An effect is a call that the host does after it commits a transition. The first form has the kinds `rank` and `deliver`. The kind `calculate` is only for `pass-2` with a declaration of the second form, and the kind `service` is only for `pass-3` with a declaration of the third form:

| Kind | Call | Clauses |
|---|---|---|
| `rank` | A call of the vazhi `rank` operation | R-2 to R-6 |
| `deliver` | The delivery of a notification | T-4 |
| `calculate` | A local calculation of the application | M-4 to M-6 |
| `service` | A call of a service of the application that gives the proof of an outcome | Q-6 to Q-9 |

A model call, a function call and a server check are kinds of a later form.

**F-2.** The pass MUST write one effect record for each effect. An effect record MUST be an object with these members: `id`, `kind`, `request`, the full request of the call, an object, `declaration`, the digest of the declaration of the pass, `state`, the state of the effect, and `event`, the ID of the event of the pass. A record of the kind `deliver` also has the member `task`, the ID of the task instance (K-1) that asked for the notification. A record of the kind `service` also has the member `task`, the ID of the task instance that the action started (Q-6). A record with the state `failed` also has the member `reason`, a code of X-7.

**F-3.** The ID of an effect MUST be `e`, the sequence of the event of the pass, `-` and the number of the effect in the pass, from 1. Example: the second effect of the pass of the event with the sequence 7 has the ID `e7-2`. Thus the ID is stable, and a repeat of the pass gives the same IDs.

**F-4.** An effect has four states: `pending`, `sent`, `done` and `failed`. The pass writes a new effect record with the state `pending`. The host writes `sent` before it starts the call. The pass of the result event writes `done` or `failed`.

| From | To | Who | When |
|---|---|---|---|
| (none) | `pending` | The pass | The pass makes the effect. |
| `pending` | `sent` | The host | The host starts the call. |
| `sent` | `done` | The pass of the result | Each check of F-7 passes. |
| `sent` | `failed` | The pass of the result | A check of F-7, R-9 or R-5 fails, or the result is `unknown` (T-8). |

**F-5.** After the host commits a transition, it MUST do each `pending` effect of the transition in the order of `effects` (P-7). The host MUST write `sent` for each `pending` effect of a transition before it starts the pass of the next event. Thus the state before a pass has no `pending` effect, and a replay can calculate that state (Y-3). F-9 gives the rules after a stop of the host. If a state that the host reads from the store has a `pending` effect, the host MUST check the state before it starts a call. The state MUST have the shape of P-6. Each `pending` effect of the kind `service` with the digest of the activated declaration MUST agree with that declaration: the need rule of its outcome names its service and its period, and its inputs have exactly the fields of the service. For a service with lists, `lists` and `inputs` MUST agree with the lists of the service as Q-20 says. If a check fails, the reason code is `invalid-state`, the host does no call, and it stops the loop as P-5 tells. These checks do not find a changed store in which each part agrees, so the application MUST protect the store. The repeat rules after a call that gave an error are for a later form. They come with the first effect that leaves the process.

**F-6.** The result of an effect returns as an event of the kind `result`. The host makes it: the ID is `result-` and the ID of the effect, the source is `host`, the type is `effect-result`, and `data` has the members `effect` and `result`. The queue accepts one result for each effect (E-5). A later copy changes nothing.

**F-7.** The pass of a result event MUST do these checks in this order. If a check fails, the pass discards the result: it applies no value of the result, and the pass record has its code. For the checks 3 and 4, the effect also becomes `failed`, with the code as its `reason`.

| Order | Check | Code |
|---|---|---|
| 1 | The state has an effect record with the ID in `effect`. | `unknown-effect` |
| 2 | The effect is `sent`. | `effect-not-sent` |
| 3 | The `declaration` of the effect record is the digest of the declaration of the pass. | `declaration-changed` |
| 4 | `result` has the shape of the result of its kind (T-5, R-4). | `invalid-result` |

If each check passes, the effect becomes `done`, and the pass applies the result by the rule of its kind. For the kind `deliver`, the pass gives the event to the task of the effect record (T-5).

**F-8.** At the end of each `pass-2`, after each other change of the pass, the core MUST remove each effect record with the state `done` or `failed` from the state, with one exception: it MUST keep the effect record of the kind `rank` with the largest sequence of its event (F-3), in each state. The checks of R-5 and U-6 read that record. Thus the state has the effects that wait for a result and one more effect record maximum, and this list does not grow with the revisions of a fact. F-8 removes no task instance and no proposal. The operation `pass` removes no effect record. A withdrawal can erase the effect record of an effect that stays in the state (G-8). A state from the operation `pass` can have more effect records with the state `done` or `failed`, and the next `pass-2` removes them by this rule. The store keeps each removed effect record as its pass wrote it (P-9), and it keeps the result event and the pass record. For a second result of a removed effect, the pass gives `unknown-effect`. For a second result of the kept `rank` effect, the pass gives `effect-not-sent`. The queue refuses such an event before a pass (E-5).

**F-9.** Before its first pass after a start, the host MUST find each effect of the state that is `sent` and has no result event in the store. The host cannot know if the call of that effect started or completed. It MUST do this for each such effect, in the order of the sequences and then of the numbers of the IDs (F-3), as values:

| Kind | Rule |
|---|---|
| `rank`, `calculate` | The host does the call again, with the same request. The call is local and pure (R-4, M-5), so the result has the same bytes. |
| `deliver` | The host MUST NOT do the call again. It puts the result event with the result `{"delivery": "unknown"}` in the queue (T-8). |
| `service` | The host MUST NOT do the call again. Q-8 gives the result. |

An effect with the state `pending` has no started call, so the host does it by the rule of F-5. A host can apply the table also to an effect whose result event is already in the queue: the call is pure or does not occur, and the queue does not accept the second result (E-5). If the host stops again before a result event is in the queue, the next start applies the same rule. The queue accepts one result for each effect (E-5), so a late result and the result of this clause cannot both apply. The host MUST also apply this clause before the next pass after a write to the store gave an error, because the store can have the change. If the host has the result of a call and only the write of its result event gave an error, the host MUST put that result in the queue first.

**F-10.** The host MUST NOT start or repeat the call of an effect whose `declaration` is not the digest of the activated declaration. If the effect is `pending`, the host writes `sent` and records no delivery request. For each such effect that has no result event in the store, the host MUST put a result event in the queue. For the kind `deliver`, the result is `{"delivery": "unknown"}`, because an earlier process possibly started the call. For the kind `service`, Q-8 gives the result. For each other kind, the result is `{"call": "none"}`. The pass discards the result with `declaration-changed` (F-7, check 3).

**F-11.** The earlier declaration can be active again at the pass of a result of F-10. Then check 3 of F-7 does not fail, and the pass MUST NOT lose the work of the effect. The result `{"delivery": "unknown"}` follows T-8. In `pass-2`, the object `{"call": "none"}` is a result with the correct shape for each kind apart from `deliver` and `service` (F-7, check 4). After the checks of F-7 and of R-5, the effect becomes `failed` with the code `no-call` as its `reason`, and `codes` of the pass record gets that code. For the kind `rank`, the pass MUST then make one new `rank` effect by R-2 from the facts of the state. For the kind `calculate`, M-4 selects the calculation again. The new effect has the digest of the activated declaration, so the host does its call. The operation `pass` discards `{"call": "none"}` with `invalid-result`.

**F-12.** A write of `sent` MUST name the sequence of the last commit and the number of the effect in its pass (F-3). That number MUST be the number of the effects that are `sent` plus 1, and it MUST NOT be more than the number of the effects of that commit (P-15). In one transaction, the store MUST add 1 to the number of the effects that are `sent` and write the record of the delivery request, if the effect has one (T-7). The store MUST refuse each other write of `sent`, and the refusal MUST change nothing.

**F-13.** The host MUST make the state of a user from the `state` record and the numbers of P-15. For each effect of the last commit that is `sent` by these numbers, it puts `sent` in place of `pending`. It MUST change no other value. The pass, the search of F-9 and a read by the application MUST get this state. If the store does not have the `state` record of the last commit, or the state does not have each of these effects, the host MUST NOT do a pass.

**F-14.** The host MUST make one write of `sent` for each effect. It MUST NOT write `sent` for an effect before the call of the earlier effect ended. Thus a stop of the host leaves one effect maximum whose call possibly started.

Example: the library desk makes the reminder `n1` with the effect `e5-1`. The host writes `sent`, and then its process stops. After the start, the store has no event `result-e5-1`. The host does not send the reminder again. It puts `{"effect": "e5-1", "result": {"delivery": "unknown"}}` in the queue. The effect becomes `failed` with the reason `delivery-unknown`, and the script of the task `renew` gets the event. The script can ask for a new notification, or the application can show that the state of the reminder is not known.

Example: at the library desk, the pass of the event with the sequence 1 admits a fact and makes the effect `e1-1` of the kind `rank`. The host commits the transition, writes `sent`, calls vazhi and puts the event `result-e1-1` in the queue with the sequence 2. If the owner activates version `2` of the declaration before the pass of that event, the check 3 fails. The result is discarded with `declaration-changed`, and `e1-1` becomes `failed`.

## 10. Timers and notifications

**T-1.** A timer is data in the state. A timer MUST be an object with exactly four members: `id`, an ID of 32 bytes maximum, `type`, the type of an event of the kind `timer`, `due`, a time (N-7), and `set`, the sequence of the event of the pass that set it. Two timers of one user MUST NOT have the same ID. A script MUST NOT put a value of a user in the ID (V-11).

**T-2.** A task sets a timer or cancels a timer with the output of its script call (T-6). A timer with the ID of a timer that is set replaces it.

**T-3.** When the time of the host is equal to `due` or later, the host MUST put an event of the timer in the queue: its type is the `type` of the timer, its source is `host`, and `data` has the members `timer`, the ID of the timer, and `set`, the `set` of the timer. The pass of that event MUST check that the state has a timer with that ID and that `set`. If the check passes, the pass removes the timer from the state and gives the event to the listeners of its type. If the check fails, the pass discards the event with the code `unknown-timer`, and the state of the timers does not change. Thus the event of a cancelled timer, or of a timer that a later pass replaced, has no effect.

**T-4.** A notification is data in the state. A task asks for a notification with the output of its script call. A notification MUST be an object with exactly three members: `id`, an ID, `task`, the ID of the task instance that asked for it, and `body`, an object of strings for the delivery. The pass writes the notification and an effect of the kind `deliver`, whose request has the members `notification`, the ID, and `body`. The pass of the result of that effect removes the notification from the state.

**T-5.** The result of a `deliver` effect MUST be an object with exactly one member, `delivery`: `delivered` or `failed`. T-8 gives one more value for `pass-2`. The pass of the result gives the event to the task of the effect record. That task can set the next timer.

**T-6.** The script call gives an event to a task instance (K-4). Its input is an object with exactly four members: `task`, the ID of the task, `instance`, the task instance (K-1), `facts`, the facts of the state (A-11), and `event`, the event. When the state has the member `unknown_answers`, the input also has that member with the same value (A-25). The same is true for the members `items` (A-30) and `complete_lists` (A-31). Its output MUST be an object with exactly four members. `status` is `active`, `completed` or `terminated` (K-3). The other three are arrays that can be empty: `timers`, the timers to set, each an object with exactly the members `id`, `type` and `due` of T-1, `cancel`, the IDs of timers to cancel, and `notifications`, each an object with exactly the members `id` and `body`. The pass adds `set` to each timer. The core MUST check the output: each value has its shape, the ID of each timer has 32 bytes maximum, the type of each timer is a type of the kind `timer`, no ID is two times in one array, no timer ID is in `timers` and in `cancel`, and no notification has the ID of a notification of the state. If a check fails, the output has no effect, and the pass record has the code `invalid-script-output` for that call.

**T-7.** The first release has no delivery channel. The host of the example records each delivery request and returns the result `delivered`.

**T-8.** In `pass-2`, the result of a `deliver` effect can also be the object `{"delivery": "unknown"}`: the host stopped after it wrote `sent`, and it does not know if the delivery occurred (F-9). For this result, the effect becomes `failed` with the code `delivery-unknown` as its `reason`, and `codes` of the pass record gets that code. The pass removes the notification, and then it gives the event to the task of the effect record by K-6, as for each other result. A new delivery is a new notification that the script asks for. The operation `pass` discards this result with `invalid-result`.

**T-9.** In `pass-2`, the pass of the result of a `deliver` effect MUST remove the notification from the state also when check 3 or check 4 of F-7 fails. The task gets no event then. At the start of each `pass-2`, before each other change of the pass, the core MUST also remove each notification that no `deliver` effect with the state `pending` or `sent` names. An earlier pass of the operation `pass` can leave such a notification. Thus no notification stays in the state with no effect that waits for a result, and a script can use its ID again.

Example: the task `renew` reads the event of the timer `return-reminder`. Its script asks for the notification `n1` with the body `{"text": "Your loan ends in 3 days."}`. The pass writes `n1` and the effect `e5-1` of the kind `deliver`. The result `{"delivery": "delivered"}` returns as the event `result-e5-1`. The pass of that event gives it to `renew`, and the script sets the timer `return-reminder` again, with a new `due`.

## 11. Admission gate

**A-1.** A proposal is an offer of a value for one field of a user. Only the admission gate makes a fact from a proposal (constitution, principle 2). The application decides the admission. Ottam does not decide it, and a model never admits a fact.

**A-2.** A proposal is an entry of `proposals` of a submission (E-6). `field` names the field, `value` is the offered value, and `source` names its source. The source of the first form is `user`, for a value that the user supplies, or `model`, for a value that a model proposes. A document and an import are sources of a later form.

**A-3.** A confirmation is an entry of `confirms` of a submission (E-6). `event` is the ID of an earlier event, and `proposal` is the ID of a proposal of that event. In one submission, two proposals MUST NOT have the same `id` or the same `field`, and two confirmations MUST NOT be equal. If one of these rules is not true, `intake` refuses the event with `invalid-event` (E-3, check 8), and `pass` refuses it with the same code (P-5, check 3).

**A-4.** The gate MUST check each proposal of a submission separately, in the order of the array `proposals`. Then it MUST check each confirmation, in the order of the array `confirms`. A refusal of one proposal does not change the result of another proposal of the same submission.

**A-5.** For each proposal, the gate MUST do these checks in this order. The first check that fails gives the result `refused` and its code.

| Order | Check | Code |
|---|---|---|
| 1 | A fact type of the declaration has the field. Then, for a field of an item, the state has the item (A-29). | `unknown-field`, `unknown-item` or `item-removed` |
| 2 | The value has the form of the type of the field: a decimal (N-4) for the type `decimal`. For the type `item`, the value is an address of A-27. Each string has the form of the types `text` and `choice`. Then a decimal has the number of decimals that the field declares (A-26). | `wrong-type` or `wrong-scale` |
| 3 | The value is in the range of the field (A-6). Then, for the type `item`, the state has the item (A-32). | `out-of-range`, `item-removed` or `unknown-item` |
| 4 | The source is in `sources` of the field. | `source-not-permitted` |
| 5 | Only for the source `user`: the decision of the application (A-8) is `admit`. | `refused-by-application` |

**A-6.** A text value is in the range when its length (D-4) is from `min_length` to `max_length`. A decimal value is in the range when its value is from `min` to `max`. A choice value is in the range when it is equal, byte for byte, to one string of `values`. The address of an item is in the range when its fact type is `type` of the range. The two limits are a part of each range.

**A-7.** A proposal with the source `model` that passes the checks 1 to 4 MUST get the result `proposed`. The gate does not ask the application, and no fact changes. The proposal stays open in the state until the user confirms it (A-9). Information about a user is admitted only when the user supplies it.

**A-8.** The decision of the application is the call `decide`. Its input is an object with these members: `field`, `value` and `source`, from the proposal, `event`, the ID of the event, and `facts`, the facts of the fact type of the field (A-11) at the time of the call. For a field of an item, `facts` has only the facts of that item. These facts include the results of the earlier proposals and confirmations of the same submission (A-4). Its output MUST be the object `{"decision": "admit"}`, or an object with exactly two members: `decision`, the string `refuse`, and `code`, an ID that the application selects. If the output has a different shape, the proposal gets the result `refused` with the code `invalid-decision-output`. The gate MUST NOT change a value to make it valid.

**A-9.** A confirmation is the answer of the user to an open proposal of a model. For each confirmation, the gate MUST do these checks in this order:

| Order | Check | Code |
|---|---|---|
| 1 | The state before the pass has an open proposal with the event ID and the proposal ID of the confirmation. Thus a confirmation cannot name a proposal of its own event. | `unknown-proposal` |
| 2 | The checks 1 to 4 of A-5 pass for that proposal, with the current declaration. | The codes of A-5 |
| 3 | The decision of the application (A-8) for that proposal is `admit`. The input has the source `model` and the ID of the event of the confirmation. | `refused-by-application`, `invalid-decision-output` |

The proposal closes when check 1 passes, also when a later check fails. If each check passes, the value is admitted with the source `model` and the member `confirmed`, the ID of the event of the confirmation.

**A-10.** Each result is closed: `admitted`, `proposed` or `refused`. A refused proposal and a refused confirmation change no fact. The earlier revision of the field stays as it is.

**A-11.** An admitted fact is the current value of one field. It MUST be an object with these members: `field`, the field path, `value`, `revision`, a count, `source`, `user` or `model`, and `event`, the ID of the event that gave the value. For a fact from a confirmation, `event` is the event of the proposal, and the fact also has the member `confirmed`, the ID of the event of the confirmation (A-9). The state has the current fact of each field that has one, in the member `facts`, in the byte order of the paths.

**A-12.** The first admitted value of a field has the revision `1`. Two values are equal when their bytes are equal. An admitted value that is not equal to the current value of the field is a new revision: the revision of the current value plus 1. An admitted value that is equal to the current value makes no new revision and does not change the fact, and the result has the current revision.

**A-13.** The state has the open proposals in the member `proposals`, in the byte order of their event IDs, then of their proposal IDs. An open proposal MUST be an object with these members: `event`, `id`, `field`, `value` and `source`.

**A-14.** One submission has one receipt, also when it gives several facts (constitution, principle 7). The receipt is the pass record of the event (P-11). It has the member `admission`, an array with one entry for each proposal and each confirmation, in the order of A-4. An entry MUST have these members: `event` and `proposal`, the IDs of the proposal, and `result`. It also has `field`, except for the code `unknown-proposal`. An entry with the result `admitted` also has `revision`. The entry of a change that adds or removes an item has `item`, the address of the item, in place of `field`, and no `revision`. The entry of a change of a list (A-31) has `list` in place of `field`, and no `revision`. An entry with the result `refused` also has `code`. With the code `refused-by-application`, the entry also has `application_code`, the code of the application.

**A-15.** The pass of a submission MUST do the admission first. Then it gives the event to the listeners of its type (P-10).

**A-16.** Section 22 gives the link between a fact and a component of the UI. Section 24 gives an optional screen for the text of a chat. These parts are for a later form: the admission of facts from a document, and the link between the screen and a request to a model.

**A-17.** A submission of the group form (E-7) has one group of changes. The gate MUST admit all changes of the group or none. The rules of A-4 and A-9 for separate proposals and for confirmations are only for the other form. For a group, the gate MUST do these checks in this order. It MUST do each check for each change and, for the checks 1 and 2, for each entry of `checks`. If a check fails one time or more, the gate does not do the next check, and it refuses the group.

| Order | Check | Code |
|---|---|---|
| 1 | The declaration has the field. Then the checks of A-29 pass for each item. The declaration has the type of each list (A-31). | `unknown-field`, or a code of A-29 |
| 2 | `expected_revision` is the revision of the field before the pass. For a confirmation of a list: `items` is the list after the group (A-31). | `stale-edit` |
| 3 | For a change with `value`: the value has the form of the type of the field and its number of decimals, it is in the range, and `user` is in `sources` of the field (A-5, checks 2 to 4). For a change with `remove`: `user` is in `sources` of the field, and the field has a fact or an unknown answer (A-25). For a change with `unknown`: `user` is in `sources` of the field, and then the field permits the answer (A-24). For a change of a list with `remove`: the list has a confirmation (A-31). For a change that removes an item: no field selects the item after the group (A-32). | The code of A-5, `fact-missing`, `unknown-not-permitted`, `list-not-complete` or `item-selected` |
| 4 | The application admits the group (A-18). | `refused-by-application` or `invalid-decision-output` |

The revision of a field is the revision of its fact, its revision in the member `removed` of the state (A-21), or its revision in the member `unknown_answers` (A-25). It is `0` for a field that has none of these. The gate MUST compare the revisions in the pass of the event, because an earlier event of the queue can change a fact. The host MUST NOT change an expected revision. Thus the second of two edits from the same revision gets `stale-edit`, also when the two values are equal.

**A-18.** The decision of the application on a group is one call, `decide-group`. Its input is an object with these members: `event`, the ID of the event, `group`, the array of E-7, `before`, the facts before the pass of the fields that the group changes and of the items that it removes, and `facts`, each fact of the state that the group makes (A-20). When that state has the member `items` (A-30) or `complete_lists` (A-31), the input also has this member with its value. The two arrays have the objects of A-11 in the byte order of the paths. The output MUST be the object `{"decision": "admit"}`, or an object with exactly two members: `decision`, the string `refuse`, and `failures`, an array of 1 or more objects, each with exactly two members: `id`, the ID of a change of the group, and `code`, an ID that the application selects. Two entries of `failures` MUST NOT have the same `id`. The application names each change that is a cause of its refusal. If the output has a different shape, each change gets the code `invalid-decision-output`. An application with no such call gives an empty output, and the core MUST NOT use the call `decide` in its place.

**A-19.** If the gate refuses a group, no fact and no revision changes, the pass makes no `rank` effect, and it MUST NOT give the event to a listener. The receipt (A-14) has one entry of `admission` for each change, in the order of `group`, with the members `event`, `proposal`, the ID of the change, `field`, `item` or `list` (A-14), `result` with the value `refused`, and `code`:

- a change that failed a check of A-17 has the code of that check;
- a change that the application named in `failures` has the code `refused-by-application`, and `application_code` has the code of the application;
- each other change has the code `group-refused`: a different part of the group is the cause.

**A-20.** If each check passes, the pass writes each change to the facts by A-12, and each entry of `admission` has the result `admitted` and the revision. For the rank effect (R-2), the listeners (P-10) and the calculations (M-4), the group is one admission: they read the facts after the last change.

**A-21.** A change with `remove` takes the fact of its field out of the member `facts`. The state MUST then have the field in the member `removed`: an array of objects, each with exactly the members `field` and `revision`, in the byte order of the paths. `revision` is the revision of the fact plus 1, thus `2` or more, and the entry of `admission` has the same revision. The next admitted value of the field, also from a submission of the other form, has the revision in `removed` plus 1, and it takes the field out of `removed`. Thus a value never comes back with an earlier revision, and an edit from a page that shows the removed value gets `stale-edit`. A state with no such field MUST NOT have the member `removed`. A field MUST NOT be in `facts` and in `removed`. The operation `pass` does not have this member and refuses the state with `invalid-state`.

A removal says that the value does not apply now. It is not a withdrawal (G-1) and MUST NOT be shown to a person as an erase: the events, the records and the calls keep the earlier value, and a replay of an earlier pass does not change. The rules for a field with no fact apply after the removal: a need can become not met (S-2), and a calculation can have a missing input (M-4). An open proposal for the field stays open.

**A-22.** An open proposal ends when the model offers a value for the same field again. At the end of the admission of a submission in `pass-3`, after the confirmations, the core MUST look at each proposal of this submission that got the result `proposed`. It MUST remove each open proposal of the same field from an earlier event. These rules apply:

- A refused proposal removes nothing. A proposal of the user removes nothing.
- A confirmation in the same submission can name an earlier proposal of the field, because A-9 reads the state before the pass.
- A later confirmation of a removed proposal gets `unknown-proposal`, as for a closed proposal (A-9). The application then shows the newer proposal.

A submission has one proposal for each field maximum (A-3). Thus the state has one open proposal for each field maximum, apart from the proposals of an earlier release. These stay until the model offers a value for the field again. The event and its receipt keep each removed proposal. The operations `pass` and `pass-2` do not do this rule.

**A-23.** "I do not know" is an answer of the person with no value. It is not a fact, and it is not a missing answer. Only a change of a group with the member `unknown` gives it (E-7), so only the person can give it, from a revision that they saw. A model and a confirmation cannot give it. These rules apply after the answer, because the field has no fact:

- A need with the field in its rule is not met (S-1).
- A calculation, a service and a call of the application get no value for the field. The core MUST NOT use a default.
- The answer never puts an outcome into `ruled_out`.

The application decides if it asks for the value again, and when. An application MUST NOT store this answer as a value, for example as the text `unknown`, in a field that permits the answer.

**A-24.** In the third form, a field (D-4) MAY have the member `allow_unknown`, the string `yes` or `no`. Each other value is a wrong shape (`invalid-shape`). Only the value `yes` permits the answer of A-23. For a field with `no` or with no such member, the gate MUST refuse the change with `unknown-not-permitted` (A-17, check 3). A field of the first form or of the second form does not have this member.

**A-25.** When the gate admits a change with `unknown`, the pass MUST do these steps:

1. If the field has no unknown answer, take its fact out of `facts` or its entry out of `removed`, and write an entry in the member `unknown_answers` of the state. An entry MUST be an object with exactly the members `field`, `revision`, the revision of the field plus 1, and `event`, the ID of the event. If the field has an unknown answer already, its entry does not change, and the answer makes no new revision.
2. Remove each open proposal of the field, also when the entry does not change. The answer is also the decision of the person on that offer. A later confirmation of it gets `unknown-proposal` (A-9).

The entry of `admission` has the result `admitted`, the revision of the field, and one more member, `answer`, the string `unknown`. An entry for a different change does not have this member.

The next admitted value of the field, also from a confirmation, takes the entry out of `unknown_answers` and has the next revision. A change with `remove` also takes the entry out, and it writes the next revision in `removed` (A-21). The person then took the answer back, and the field has no answer.

The entries of `unknown_answers` are in the byte order of the paths, with the revision `1` or more. A state with no such entry MUST NOT have the member. A field MUST NOT be in two of the members `facts`, `removed` and `unknown_answers`. In each other case, the state is refused with `invalid-state`. The operations `pass` and `pass-2` do not have this member and refuse the state with the same code.

Example: the field `member.branch` of the library desk has `allow_unknown` `yes`, and the fact `North` has the revision `1`. The member says "I do not know which branch is mine now". The application sends this change in the event `form-2`:

```json
{"id": "p1", "field": "member.branch", "source": "user", "expected_revision": "1", "unknown": "yes"}
```

The fact goes out of the state. The state has `"unknown_answers": [{"field": "member.branch", "revision": "2", "event": "form-2"}]`, and the receipt has the entry:

```json
{"event": "form-2", "proposal": "p1", "field": "member.branch", "result": "admitted", "revision": "2", "answer": "unknown"}
```

If the member later selects `North` again, the fact has the revision `3`.

**A-26.** Two decimals with the same value can have different bytes, for example `12.5` and `12.50`. For A-12 they are two different values. In the third form, a field of the type `decimal` MAY have the member `scale`, one string of `0`, `1`, `2`, `3`, `4`, `5` and `6`. It is the number of decimals of each value of the field. These rules apply:

- A different value of `scale` is a wrong shape (`invalid-shape`). A field of a different type, a field of the first form or of the second form and the result of a calculation do not have this member.
- The value of `min` and the value of `max` MUST each be a whole multiple of the smallest step of that number of decimals. For the scale `2`, the step is `0.01`. If this is not true, the range is not valid (`invalid-range`). The form of the two limits is free: `50` is a correct limit for the scale `2`.
- The gate MUST refuse a value whose number of digits after the decimal point is not `scale`, with the code `wrong-scale`. A value with no decimal point has `0` of these digits. The gate does this after the check of the grammar and before the check of the range (A-5). It is a part of check 2 of A-5, so it is also a part of A-9 and A-17.
- The gate MUST NOT round a value, add a digit or remove a digit. The application gives each value in the correct form, also a value that a model found.
- A field with no `scale` takes each decimal (N-4), as before.

The gate checks only a value that comes in. A fact that the gate admitted with an earlier declaration keeps its value and its revision. An open proposal of an earlier declaration gets the check when the person confirms it (A-9).

Example: the field `loan.fine` of the library desk has the range from `0` to `50` and the `scale` `2`. The gate refuses `12.5`, `12` and `12.500` with `wrong-scale`. It refuses `60` with `wrong-scale` also, and `60.00` with `out-of-range`. It admits `12.50`. If the person sends `12.50` again, the fact keeps its revision.

**A-27.** A person can give the same facts for more than one thing, for example for each borrower of one library card. In the third form, a fact type (D-3) MAY have the member `max_items`, a count from 1 to 64. Then it is a type with items, and the state can have that number of its items. These rules apply:

- The application gives each item an ID (N-2) that does not change. The ID MUST NOT have a value of the person (V-11) and MUST NOT be a position in a list: after a removal, a position names a different item.
- The address of an item is the ID of the fact type, the character `.` and the ID of the item, for example `borrower.b1`.
- The path of a field of an item is the address, the character `.` and the field name, for example `borrower.b1.birth_year`. Each clause about a field path of an event, of a state, of a set (V-3), of a record or of a withdrawal (G-2) also permits this form. A field of a type with items has no other path. The gate refuses each other path with `unknown-field`, also `borrower.birth_year`, and also a path with three parts for a type with no items.
- In a declaration, a field path has two parts (N-3). The member `fields` of a need rule, a calculation, a service, a binding, a reply text and a function cannot name a field of a type with items, and check 17 of C-2 refuses it. A need rule uses items with the tests of S-4, a view uses them with the lists of J-9, a function uses them with the lists of CX-12, a calculation uses them with the lists of M-11, a service uses them with the lists of Q-19, and a reply text uses them with the slots of Z-10. The other uses of items are for a later form.
- Each field of the type counts `max_items` times for the number of the fields in a declaration (C-4).

An item cannot have items. A fact type of the first form or of the second form does not have the member `max_items`.

**A-28.** A change of a group (E-7) can add or remove an item. Then it MUST be an object with exactly the members `id`, an ID, `item`, the address of the item, `source`, the string `user`, and one of these two members: `add`, the string `yes`, or `remove`, the string `yes`. It has no `expected_revision`, because an item is added one time and removed one time. Thus only the person can add or remove an item. A model can offer a value for a field of an item that the state has (A-7).

One group can add an item and give its first values. Each of these fields has the expected revision `0`. One group can also remove an item and add a different one. If the person must see the newest values of an item before they remove it, the application puts the fields of the item into `checks`.

The operations `pass` and `pass-2` have no items. They refuse an event with such a change, or with a path of three parts, with `invalid-event`.

**A-29.** For a group, these checks are a part of check 1 of A-17. The gate does them for each change and for each entry of `checks`. The first row that applies gives the code:

| Order | Applies to | Code when |
|---|---|---|
| 1 | A change with `item` | `unknown-item-type`: the declaration has no type with items with this ID. |
| 2 | Each item, also the item of a field path | `item-removed`: `removed_items` of the state has the item. |
| 3 | A change with `add` | `item-exists`: `items` of the state has the item. |
| 4 | A change with `remove`, and a field path | `unknown-item`: `items` of the state does not have the item, and, for a field path, the group does not add it. |
| 5 | A change with `add` | `item-limit`: after all changes of the group, the state would have more items of the type than `max_items`, or `items` and `removed_items` together would have more than 1,024 items of the type. |

For a proposal of the other form and for a confirmation, the rows 2 and 4 are a part of check 1 of A-5. An add and a removal need no value of the field, so `sources` of a field does not apply to them.

**A-30.** When the gate admits a group, the pass MUST do these steps for its items before it writes the values:

1. For each item that the group removes: take its entry out of `items`, and write its address in `removed_items`. Take each fact, each entry of `removed`, each entry of `unknown_answers` and each open proposal of a field of this item out of the state. Also take out each open proposal that offers this item for a field of the type `item` (A-32). These fields get no new entry in `removed`, because the item cannot come back.
2. For each item that the group adds: write an entry in `items`. An entry MUST be an object with exactly the members `item`, the address, and `event`, the ID of the event.
3. For each type of an item that the group adds or removes: take the confirmation of its list out of `complete_lists` (A-31).

The entries of `items` and of `removed_items` are in the byte order of the addresses. A state with no entry MUST NOT have the member. An item MUST NOT be in the two members. Each path with three parts in `facts`, `proposals`, `removed` and `unknown_answers` MUST have its item in `items`. In each other case, the state is refused with `invalid-state`. The operations `pass` and `pass-2` do not have the two members and refuse the state with the same code.

An address stays in `removed_items` for the life of the store. Thus an edit from an old page cannot change a different item. An item has no value of the person, so it has no set (V-2), and it adds nothing to a set of section 18. A withdrawal (G-1) names one field of an item, also of a removed item. It changes no entry of `items` or of `removed_items`: the item stays with no value for that field. A removal is not a withdrawal: the events and the records keep the earlier values (A-21).

An item that an earlier declaration permitted stays in the state. If the present declaration has a smaller `max_items`, the gate refuses only a change with `add`.

Example: the library desk keeps the name and the birth year of each borrower of one card. The state has `"items": [{"item": "borrower.b1", "event": "form-1"}, {"item": "borrower.b2", "event": "form-1"}]`. The member removes the first borrower:

```json
{"group": [{"id": "p1", "item": "borrower.b1", "source": "user", "remove": "yes"}], "checks": []}
```

The state then has `"items": [{"item": "borrower.b2", "event": "form-1"}]` and `"removed_items": ["borrower.b1"]`, and the receipt has the entry:

```json
{"event": "form-2", "proposal": "p1", "item": "borrower.b1", "result": "admitted"}
```

A page that is older shows two borrowers. The member corrects the birth year of the second one on that page, and the change goes to `borrower.b2.birth_year`. A correction of the first one gets `item-removed`.

**A-31.** The number of the items does not tell that the list is complete. Only the person can say this. A change of a group (E-7) can confirm a list. Then it MUST be an object with exactly the members `id`, an ID, `list`, the ID of the fact type, `source`, the string `user`, `complete`, the string `yes`, and `items`, an array of 0 to 64 addresses of items of this type, with no address two times. The order of `items` has no meaning. The application MUST put into `items` each item that the person saw, and no other. These rules apply:

- The declaration has the fact type as a type with items. If not, the gate refuses the change with `unknown-item-type` (A-17, check 1).
- `items` has exactly the items of this type that the state has after the group adds and removes items. If not, the gate refuses the change with `stale-edit` (A-17, check 2). Thus an old page cannot confirm a list with an item that the person did not see.
- If each check of A-17 passes, the pass writes an entry in the member `complete_lists` of the state, after the steps of A-30. An entry MUST be an object with exactly the members `type`, the ID of the fact type, and `event`, the ID of the event. If the list has an entry after these steps, the entry does not change.
- Each later change that adds or removes an item of the type takes the entry out (A-30). The person then confirms the list again. A change of a value of an item does not take the entry out.

The person can take the confirmation back. Then the change MUST be an object with exactly the members `id`, `list`, `source` and `remove`, the string `yes`. It takes the entry out. If the state before the pass has no entry, the gate refuses the change with `list-not-complete` (A-17, check 3). If the same group also adds or removes an item of the type, the change has the same result.

An empty list can have a confirmation: the person says that there is no item. A model and a script cannot confirm a list. The application MUST NOT confirm a list for the person.

The entries of `complete_lists` are in the byte order of the types, with no type two times. A state with no entry MUST NOT have the member. In each other case, the state is refused with `invalid-state`. The operations `pass` and `pass-2` do not have the member and refuse the state with the same code. They refuse an event with a change of a list with `invalid-event`. An entry has no value of the person, so it has no set (V-2), and a withdrawal (G-5) does not change it.

Example: the member of the library desk adds the last borrower and says that the list is complete.

```json
{"group": [
   {"id": "p1", "item": "borrower.b3", "source": "user", "add": "yes"},
   {"id": "p2", "list": "borrower", "source": "user", "complete": "yes", "items": ["borrower.b2", "borrower.b3"]}],
 "checks": []}
```

The receipt has the entry `{"event": "form-3", "proposal": "p2", "list": "borrower", "result": "admitted"}`, and the state has `"complete_lists": [{"type": "borrower", "event": "form-3"}]`.

**A-32.** A field can select one item, for example the borrower who collects the books. It has the type `item` (D-4), and its `range` names the fact type with items. Its value is the address of the item, for example `borrower.b2`. The value has an ID and no position, so it always names the item that the person selected. These rules apply:

- After the checks of the form and of the range (A-5), the gate MUST check the item of the value. The code is `item-removed` if `removed_items` has the item, and `unknown-item` in each other case in which `items` does not have it. For a proposal and for a confirmation, the gate uses the state at that time. For a change of a group, it uses the state after the group. Thus one group can add an item and select it, and a group that removes an item cannot select it.
- A field selects an item when it is a field of the type `item` in the present declaration and the value of its fact is the address of that item. A group MUST NOT remove an item that a field selects after the group. Then the change that removes the item gets the code `item-selected` (A-17, check 3), and the gate refuses the group. The gate does not take the selection away, because that is an answer of the person. In one group, the person can remove the item and select a different item, remove the selection (A-21), or say that they do not know (A-24).
- An open proposal of a model is not an answer of the person. It does not stop the removal of the item, and A-30 takes the proposal out of the state.
- A withdrawal (G-1) of the field takes the selection away as for each other field. It does not change the item. A withdrawal of a field of the item does not change the selection.
- The core does not check the item of a fact when it reads a state, because an earlier declaration possibly had a different type for the field.

A view (J-4), a calculation, a service and a script get the address as the value. The context of a model call MUST NOT have it, by the rule of CX-12. There, the entry of a selected field of this type has the state `admitted` and no value: the model knows only that the person selected an item. A reply text cannot have the field in a slot (Z-2). A reply text and a context with the values of the selected item are for a later form.

Example: the field `loan.collector` has the type `item` and the range `{"type": "borrower"}`. The card has the borrowers `b1` and `b2`. On one page, the member removes `b2` and adds `b3`. A second page is older and shows `b1` and `b2`. The member selects the second borrower there, and the page sends this change:

```json
{"id": "p1", "field": "loan.collector", "source": "user", "expected_revision": "0", "value": "borrower.b2"}
```

The gate refuses it with `item-removed`, and `b3` does not become the collector. If the member selects `b3` on a new page and then removes only this borrower, the removal gets `item-selected`.

**A-33.** These are duties of the application for a field of the type `item`:

- It MUST send the address of the item that the person saw and selected. It MUST NOT find the address from a position in a newer list.
- It MUST show the selection with a value of the item, for example the name from a list of a view (J-10), and not with the ID.
- After `item-selected`, it MUST tell the person that a field selects the item. The person then decides on the selection.

If `sources` of the field does not have `user`, the person cannot remove or change the selection in a group. They then need a confirmation of a different proposal, or a withdrawal, before they can remove the item.

Example: a library desk keeps the membership type of a person and the number of the persons. The two facts have the revision `3` and `1`. The person changes the type to `single` and the number to `1` in one edit:

```json
{"group": [
   {"id": "p1", "field": "member.kind", "source": "user", "expected_revision": "3", "value": "single"},
   {"id": "p2", "field": "member.persons", "source": "user", "expected_revision": "1", "value": "1"}],
 "checks": [{"field": "member.branch", "expected_revision": "2"}]}
```

If the desk refuses the number, the type does not change, and its entry has the code `group-refused`. If the person sends the same edit from a second page after that, the type has the revision `4`, and the entry of the type has the code `stale-edit`.

Example: the library desk declaration of section 4. A member selects the branch `North`. The proposal `{"id": "p1", "field": "member.branch", "value": "North", "source": "user"}` passes the checks 1 to 4. The application decides `admit`. The fact `member.branch` gets the value `North` with the revision `1`. The receipt has the entry:

```json
{"event": "form-1", "proposal": "p1", "field": "member.branch", "result": "admitted", "revision": "1"}
```

Example: the application reads a chat message with a model, and the model proposes the branch `South`. The application sends it in a submission as `{"id": "p1", "field": "member.branch", "value": "South", "source": "model"}`, in the event `chat-3`. The result is `proposed`, and no fact changes. The member later confirms it with `{"event": "chat-3", "proposal": "p1"}`. The application decides `admit`, and `member.branch` gets the value `South` with the revision `2`.

Example: a submission has the branch `Moon` and the card number `LIB0042`, each with the source `user`. The branch gets the result `refused` with the code `out-of-range`, and the revision of `member.branch` does not change. The card number is admitted, because each proposal has its own result (A-4).

## 12. Needs, tasks, the router call and the action check

### Needs

**S-1.** The status of a need is `met` or `not-met`. A need is the outcome of a need rule (D-6). A need is `met` when the state has an admitted fact for each field of its rule and each test of its rule is true (S-4). In each other case, it is `not-met`. For a need with the proof `confirmed`, Q-4 replaces this rule, and for a need with the proof `decided`, Q-14 replaces it. A need has no partial status. A task holds partial progress.

**S-2.** The core MUST calculate the status of each need from the facts of the state, in each pass that reads it. It MUST NOT keep a status from an earlier pass. A proof entry (Q-5) and a calculation entry (M-3) are not a status: the core reads them, and it calculates the status again.

**S-3.** The vazhi state of a user is the object of vazhi S-1. Its member `met` MUST be the outcomes of the needs with the status `met`, in byte order. Its member `ruled_out` MUST be an empty array in the first form. Only admitted facts, the items and the confirmations of A-30 and A-31, the proof entries of Q-5 and the decisions of Q-14 change the vazhi state.

**S-4.** In the third form, a need rule MAY have the member `items`: an array of 1 to 16 tests of the items of a fact type (A-27). Only a rule with the proof `saved` or `confirmed` can have it (Q-2). Then `fields` of the rule can be an empty array. A test MUST be an object with `type`, the ID of a fact type with items, `kind`, and the other members of its row:

| Kind | Other members | The test is true when |
|---|---|---|
| `count` | `min` and `max`, counts | The number of the items of the type is from `min` to `max`. |
| `all` | `fields`, an array of 1 or more field names | The state has an admitted fact for each of these fields of each item of the type. With no item, the test is true only when the list has a confirmation (A-31). |
| `any` | `fields`, an array of 1 or more field names | One item or more has an admitted fact for each of these fields. |
| `list-complete` | None | The list has a confirmation (A-31). |

These rules apply:

- `min` MUST NOT be larger than `max`, and `max` MUST NOT be larger than `max_items` of the type. If not, the code is `invalid-range`. A type that the declaration does not have is a part of check 32 of C-2.
- A missing member and a member of a different row are a wrong shape (`invalid-shape`). A different `kind` is refused with `unknown-kind`, with the outcome as its subject. For an unknown kind, the shape check reads only that `type` and `kind` are strings.
- A `count` never tells that the list is complete. A rule that needs a complete list has the test `list-complete`.
- An answer "I do not know" (A-23) is not a fact, so an item with this answer does not have the field.

The router gets only the outcome. It gets no item, no ID of an item and no number of items.

Example: the outcome `book-reserved` needs a title, a complete list and a birth year of each borrower:

```json
{"outcome": "book-reserved", "fields": ["reservation.title"],
 "items": [{"type": "borrower", "kind": "list-complete"}, {"type": "borrower", "kind": "all", "fields": ["birth_year"]}],
 "proof": {"kind": "saved", "period": "once"}}
```

A member with no borrowers meets the two tests when they say that the list is complete. If a card needs one borrower or more, the rule also has `{"type": "borrower", "kind": "count", "min": "1", "max": "3"}`.

### Tasks

**K-1.** A task does one step of the graph (D-7). A run of a task for one user is a task instance. The state has the task instances in the member `tasks`, in the byte order of their IDs. A task instance MUST be an object with exactly four members: `id`, `task`, the ID of the task, `status`, and `event`, the ID of the event that started it.

**K-2.** The ID of a task instance MUST be `t`, the sequence of the event of the pass that started it, `-` and the number of the instance in the pass, from 1.

**K-3.** A task instance has three states. Many task instances of a user can be `active` at the same time, but one task has one `active` instance maximum.

| From | To | When |
|---|---|---|
| (none) | `active` | An accepted action for the step of the task (U-2), or an event that the pass gives to the task as a listener (P-10) when the task has no `active` instance (K-5) |
| `active` | `completed` | The script call of the instance gives the status `completed`. |
| `active` | `terminated` | The script call of the instance gives the status `terminated`. |

`completed` and `terminated` are final. A later start of the same task makes a new instance.

**K-4.** The first form has the script task. The application registers an implementation for each task of the declaration, with the ID of the task as its name. The implementation is the script call of T-6. The member `status` of its output gives the next state of the task instance (K-3). If the output is not valid (T-6), the status of the instance does not change.

**K-5.** When a pass gives an event to a listener (P-10), it uses the `active` instance of that task. If the task has no `active` instance, the pass starts one, and then it makes the call. Thus an event can start other tasks.

**K-6.** A pass gives the result of a `deliver` effect to the task instance of the effect record. If that instance is not `active`, or it is not in the state (K-7, G-5), the pass makes no call, and the pass record has the code `task-not-active`.

**K-7.** At the end of each `pass-3`, after each other change of the pass, the core MUST remove each task instance with the status `completed` or `terminated` from the state. The pass record MUST name these instances one time more: its member `tasks` has each instance that the state had directly before this removal (L-1), and `from` has the set of each one (V-9). Thus the state has only `active` instances, one for each task maximum (K-3), and it does not grow with the number of the completed tasks. The records of the passes keep the history. A script gets only its own instance (T-6), so no script loses an input. An ID of an instance does not occur again, because it has the sequence of its event (K-2). The operations `pass` and `pass-2` remove no instance. After an earlier release, the first `pass-3` removes each completed instance of the state.

### Router call

**R-1.** Ottam uses these operations of the vazhi core: `check` (C-3), `rank`, `act` and `suggest`. The replay also uses `replay` (Y-5). The vazhi specification defines each one. A `rank` request of ottam has no member `focus` (U-9).

**R-2.** A pass that admits a new revision of one fact or more (A-12), that removes a fact (A-21), that admits a new unknown answer (A-25, step 1), that adds or removes an item (A-30), or that changes `complete_lists` (A-31), MUST make one effect of the kind `rank`, after the admission. Its request MUST be an object with exactly three members: `graph` and `table`, the digests of the declaration, and `request`, the vazhi `rank` request. That request MUST have exactly two members: `state`, the vazhi state of S-3 after the admission, and `policy`.

**R-3.** `policy` MUST be `listed` when the list limit is 2 or 3, and `best` when the list limit is 1. Thus vazhi accepts a suggestion of each step that ottam keeps (U-4).

**R-4.** The host does the `rank` effect as a local call of the vazhi core, with the graph bytes and the table bytes of the two digests. The result of vazhi is `result` of the result event, with no change. For check 4 of F-7, the result of a `rank` effect MUST be an object whose member `status` is `ok` or `refused`. A result with the status `ok` MUST have the members `list` and `receipt` (vazhi R-11). A result with the status `refused` MUST have the member `reason` (vazhi X-3).

**R-5.** The pass of the result of a `rank` effect MUST also do this check, after the checks of F-7 and of R-9: no effect of the kind `rank` in the state has a larger sequence of its event (F-3). The order of the sequences is the order of their values, not the byte order of the IDs. If the check fails, the result is discarded with the code `superseded`, and the effect becomes `failed`. Thus the result of an older call does not replace a newer one.

**R-6.** If vazhi accepted the request, the pass MUST write the member `router` of the state, an object with exactly four members: `effect`, the ID of the effect, `state`, the vazhi state of the request, `receipt`, the pending receipt of the vazhi result, and `list`, the list after the list limit (R-7). The new values replace the earlier ones in the same transaction. If vazhi refused the request, the pass does not change the member `router`, and the pass record keeps the vazhi reason code in `vazhi_reason` (P-11).

**R-7.** The list after the list limit is the first entries of the `list` of the vazhi result, up to the list limit of the declaration. Ottam MUST NOT change the order of the list, and MUST NOT add, remove or change an entry in another way.

**R-8.** Before the first `rank` result that vazhi accepts, the state has no member `router`.

**R-9.** The pass of the result of a `rank` effect with the status `ok` MUST check, after the checks of F-7 and before the check of R-5, that `receipt` agrees with the request of the effect (R-2) and with `list`. The receipt agrees when each of these conditions is true:

- `receipt` has no member `suggested`: it is a pending receipt (vazhi D-3);
- `graph` and `table` of `receipt` are equal to `graph` and `table` of the request of the effect;
- `state` and `policy` of `receipt` are equal to `state` and `policy` of the vazhi `rank` request in that request;
- `list` of `receipt` is equal to `list` of the result.

Two values are equal when they are equal as JSON values. If the receipt does not agree, the result is discarded with the code `invalid-result`, and the effect becomes `failed`. This check does not calculate the list again. The vazhi `replay` operation does that in a replay (Y-5).

### Action for a step

**U-1.** `data` of an event of the kind `action` MUST have exactly three members, each an ID: `step`, the step of the action, `actor`, the person who does the action, and `tenant`, the tenant of the user.

**U-2.** An action has an effect only after these checks, in this order. If a check fails, the action has no effect, no listener gets the event (P-10), and the pass record has the refusal and its code.

| Order | Check | Code |
|---|---|---|
| 1 | The decision of the application on the actor and the tenant (U-3) is `allow`. | `actor-refused` |
| 2 | The vazhi `act` operation accepts the step, with the graph bytes, the table bytes and a request with the vazhi state of S-3 and the step. | `vazhi-refused` |
| 3 | The task of the step has no `active` instance. | `task-active` |

For a declaration of the third form, Q-6 gives two more checks between the checks 2 and 3. If each check passes, the action is accepted. The pass starts an instance of the task of the step (K-3) and gives the event to it. Then it gives the event to the listeners of the type of the event (P-10), except to that task, which has the event already.

**U-3.** The decision of the application on an action is the call `authorize`. Its input is an object with the members `event`, the ID of the event, `step`, `actor` and `tenant`. Its output MUST be the object `{"decision": "allow"}`, or an object with exactly two members: `decision`, the string `deny`, and `code`, an ID that the application selects. With the output `deny`, the refusal has the code `actor-refused` and `application_code`, the code of the application. If the output has a different shape, the action is refused with the code `invalid-authorize-output`.

**U-4.** With the code `vazhi-refused`, the pass record has the full result of vazhi, with no change (U-8).

### Suggested step

**U-5.** `data` of an event of the kind `suggestion` MUST have exactly two members: `rank`, the ID of a `rank` effect, and `suggested`, an array with 0 or 1 step ID. An empty array is the suggestion "no step". The first release takes the suggested step ID as an input. A model call is for a later form.

**U-6.** The pass of a suggestion MUST do these checks in this order. If a check fails, the turn has no step, no listener gets the event (P-10), and the pass record has the refusal and its code.

| Order | Check | Code |
|---|---|---|
| 1 | The state has the member `router`, its `effect` is `rank` of the event, and no effect of the kind `rank` in the state has a larger sequence of its event than that effect (R-5). Thus a suggestion fails while a newer `rank` effect waits for its result. | `stale-suggestion` |
| 2 | Only with a step ID: the step is in `list` of `router`, the list after the list limit. | `not-in-list` |
| 3 | The vazhi `suggest` operation accepts the suggestion, with the graph bytes, the table bytes and a request with `receipt` of `router` and `suggested` of the event. | `vazhi-refused` |

If the list is empty, the one valid suggestion has no step ID (vazhi U-10). If each check passes, the suggestion is accepted, and `receipt` of `router` becomes the completed receipt of the vazhi result. Then the pass gives the event to the listeners of its type (P-10). A suggested step is not a task. A task starts only from an accepted action (U-2) or from a listener (K-5).

**U-7.** A pass of a submission makes its effects in this order: the `rank` effect of R-2, then the effects of the script calls in the order of the calls. A pass of another kind makes the effects of its script calls in the order of the calls. The effects of M-4 come after all these effects.

**U-8.** The member `action` of a pass record MUST be an object with these members: `step`, and `result`, `accepted` or `refused`. An accepted action also has `instance`, the ID of the task instance that it started. A refused action also has `code`. With the code `actor-refused`, it also has `application_code`. With the code `vazhi-refused`, it also has `vazhi`, the full result of vazhi. The member `suggestion` has the same form, with `suggested` in place of `step` and no member `instance`.

**U-9.** The focus of a user from a confirmed intent, promoted outcomes and the sub flow task are for a later form.

### Start of the host

**H-5.** The operation `start` also takes `scripts`, the array of the names of the scripts that the application registered. In the JSON form of `start`, `scripts` is a JSON text that N-1 permits, and its top value is an array of strings. After the checks of H-3, the core MUST check this shape. If `scripts` does not have it, the start is refused with `invalid-scripts`, with the input `scripts`. Then the core MUST check that `scripts` has the ID of each task of the declaration. If one is absent, the start is refused with `script-missing`, with the input `scripts` and a subject of the kind `task`: the smallest absent task ID in byte order. After each of these refusals, the host MUST NOT start the loop.

**H-6.** The operation `start` also takes `calculations`, the calculations that the application registered. In the JSON form of `start`, it is a JSON text that N-1 permits. Its top value is an array of objects, each with exactly the members `id`, an ID, and `digest`, a digest in the form of N-6, and no ID is in it two times. A start with no input `calculations` has an empty array. After the checks of H-5, the core MUST do these checks in this order. Each refusal has the input `calculations`, and the subject of the checks 2 and 3 is the smallest failing ID in byte order, with the kind `calculation`. After a refusal, the host MUST NOT start the loop.

| Order | Check | Reason code |
|---|---|---|
| 1 | `calculations` has the shape of this clause. | `invalid-calculations` |
| 2 | `calculations` has the ID of each calculation of the declaration. | `calculation-missing` |
| 3 | The digest of each registered calculation is its digest in the declaration. | `calculation-mismatch` |

Example: the table file of fixture A.

```json
{
  "vazhi": "table/1",
  "outcomes": [
    {"id": "member-known", "probability": "0.5"},
    {"id": "loan-renewed", "probability": "0.5"},
    {"id": "book-reserved", "probability": "0.5"},
    {"id": "book-collected", "probability": "0.5"}
  ],
  "steps": [
    {"id": "renew-loan", "success": "0.8"},
    {"id": "reserve-book", "success": "0.5"},
    {"id": "collect-book", "success": "0.9"}
  ]
}
```

Example: the member gives a card number and a branch, and the gate admits the two facts. The need `member-known` is met, and the vazhi state is `{"met": ["member-known"], "ruled_out": []}`. The list limit is 2, so the `rank` request has the policy `listed`. By vazhi R-3, `collect-book` is not possible, because `book-reserved` is not met. The calculation by hand:

- P(`loan-renewed`) = 0.5, P(`book-reserved`) = 0.5 and P(`book-collected`) = 0.5 × 0.5 = 0.25. EW = 3 × 0.5 + 2 × 0.5 + 4 × 0.25 = 3.5.
- With `loan-renewed` met, EW = 3 + 1 + 1 = 5. The gain is 1.5. The score of `renew-loan` is 0.8 × 1.5 - 0.1 = 1.1.
- With `book-reserved` met, P(`book-collected`) = 0.5, and EW = 1.5 + 2 + 2 = 5.5. The gain is 2. The score of `reserve-book` is 0.5 × 2 - 0.1 = 0.9.

```json
[{"step": "renew-loan", "meets": "loan-renewed", "score": "1.100000"},
 {"step": "reserve-book", "meets": "book-reserved", "score": "0.900000"}]
```

The list after the list limit has the same two entries. The member selects `renew-loan`. The application allows the actor, vazhi `act` accepts the step, and the task `renew` has no `active` instance. The action is accepted, and an instance of `renew` starts.

Example: in a second case, the member asks for `collect-book`. The vazhi `act` operation refuses the step with `step-not-possible`, because `book-reserved` is not met. The action is refused with the code `vazhi-refused`, and no task starts.

Example: with the list limit 1, the list after the limit has only `renew-loan`, and the policy is `best`. A suggestion of `reserve-book` is refused with `not-in-list`, and the turn has no step. If the event type `desk-suggestion` names the task `renew` as a listener, the script of `renew` does not get this event.

## 13. Pass record

**L-1.** Each pass has one record. The record of a submission is its receipt (A-14). A pass record MUST be a JSON object with the marker `ottam` and the members of this table. The marker of a record of `pass` is the string `record/1`. L-4 gives the marker and the one more member of a record of `pass-2`. A pass record MUST NOT have another member.

| Member | Value | Present |
|---|---|---|
| `event` | An object with exactly three members: `id`, `type` and `sequence`, of the event of the pass. The store keeps the full event. | Always |
| `declaration` | An object with exactly two members: `version` and `digest`, of the declaration of the pass | Always |
| `reads` | The inputs that the pass read: an array with one object for each fact of the state before the pass, with exactly two members, `field` and `revision`, in the byte order of the paths | Always |
| `router` | The `effect` of the member `router` of the state before the pass | Only when that state has the member `router` |
| `calls` | An array with one object for each call of the application, in the order of the calls (P-8), with exactly three members: `call`, the name of the call (`decide`, `decide-group`, `authorize` or the task ID of a script), `input`, and `output` or `output_bytes` (P-8) | Always |
| `admission` | The entries of A-14 | Only for an event of the kind `submission` |
| `action` | The result of the action check (U-8) | Only for an event of the kind `action` |
| `suggestion` | The result of the suggestion check (U-8) | Only for an event of the kind `suggestion` |
| `result` | The member `effect` of the data of the result event (E-6), also when F-7 discards the result | Only for an event of the kind `result` |
| `ranked` | An object with exactly two members: `list`, the list of the vazhi result, and `limited`, the list after the list limit (R-7) | Only for a pass of a `rank` result that vazhi accepted |
| `vazhi_reason` | The reason code of a vazhi refusal of a `rank` request | Only for a pass of a `rank` result that vazhi refused |
| `effects` | An array with one object for each effect record that the pass made, in their order, with exactly two members: `id` and `kind` | Always |
| `tasks` | The task instances after the pass: an array with one object for each instance of the state (K-1), before the removal of K-7, with exactly three members, `id`, `task` and `status`, in the byte order of the IDs | Always |
| `router_after` | The `effect` of the member `router` of the state after the pass | Only when that state has the member `router` |
| `facts` | The facts after the pass: an array with one object for each fact, with exactly two members, `field` and `revision`, in the byte order of the paths | Always |
| `needs` | An array of the outcomes of the needs with the status `met` after the pass, in byte order (S-1) | Always |
| `codes` | The codes of X-7 of the pass that are not in `admission`, `action` or `suggestion`, in their order. Examples are `declaration-changed`, `unknown-timer` and `invalid-script-output`. | Always. The array can be empty. |

**L-2.** The record names its event by the members of `event`. The member `event` MUST NOT have a second copy of the data of the event. The store keeps each event with its data, also the recorded result of an effect in a result event (F-6). The record of a result event names that result by the ID of its effect in `result`. The inputs of the calls in `calls` are a different matter: L-3 permits them, and the replay compares them (Y-3).

**L-3.** The members `reads` and `facts` MUST NOT have a value of a fact. They name each fact by its field and its revision. The value is in the event that gave it. The member `calls` can have values of a user, because the calls are inputs of the pass. A pass record MUST NOT have a digest with no key over a value of a user, because a reader can calculate the digest of each value of a small set. L-5 gives the one keyed digest of a pass record. The member `effects` does not have the request of an effect, because a request can have a value of a user. Thus the replay does not compare the requests of the effects in the first form.

**L-4.** The record of `pass-2` MUST have the marker `record/2`, the members of L-1 by the same conditions, and the member `event_tag` (L-5). When the state after the pass has the member `calculations`, the record MUST also have the member `calculations` (M-8), after `codes` in the order of L-1.

**L-6.** If the check 1 or 2 of A-17 fails for an entry of `checks`, a `record/2` MUST have the member `check_failures`: an array with one object for each such entry, in the order of `checks`, with exactly the members `field` and `code`. In each other case the record MUST NOT have it. Row 8 of Y-4 compares it. An entry of `checks` gets no entry in `admission`, because the submission does not offer a value for that field.

**L-5.** `event_tag` MUST be the string `hmac-sha256:` and the HMAC-SHA-256 value (RFC 2104) of the exact bytes of the event (P-14), with the key of the pass, as 64 lowercase hex digits. The core MUST NOT change the bytes of the event before the calculation. Thus a change of white space is a change of the event. With no key, a reader of the record cannot find a value of the event from the tag.

## 14. Replay

**Y-1.** A replay checks the passes of one user from the store. A test tool or an owner of an application starts it. A replay MUST read only the store and the files of the declarations, the graphs and the tables. It MUST NOT call a model, a function, a server or the application. It MUST NOT send a notification again and MUST NOT do an effect again.

**Y-2.** The operation `replay` takes three inputs, `files`, `events` and `records`:

- `files`: the files of each declaration that a pass record names (L-1), and of each graph and table that such a declaration names by its digest (D-2), as a set of byte inputs;
- `events`: the events of the store that have a committed pass, in the order of their `sequence`, from the sequence `1`;
- `records`: the pass record of each event.

The result events in this list are the recorded results of the effects. Each event MUST have exactly one pass record, and the member `event` of that record MUST have the `id`, the `type` and the `sequence` of the event. If an event does not have the envelope of E-1, or the events are not in the order `1`, `2`, `3` and so on of their sequences with no gap (N-5), or the events and the pass records do not match one to one, or a pass record does not have the shape of L-1, `replay` MUST refuse with `invalid-replay-input`. The replay MUST do these checks in this order: the envelope and the order of the events, with the input `events`, then the shape of each pass record, with the input `records`, then the match of the events and the pass records, with the input `records`. The shape is the marker, each member with the mark "Always" in the column "Present" of L-1, no member that L-1 does not name, and the form of each value. The conditions "Only ..." of that column are not a part of the shape: the parts `ranked-list`, `limited-list` and `record` of Y-4 compare them. An empty list of events and an empty list of pass records give the result `ok` with an empty array `passes`. An empty list of events with a pass record does not match one to one.

**Y-3.** The replay MUST start from the state of P-6 with the sequence `0` and no other entry. For each event, in the order of the sequence, the replay MUST first apply Y-8: if it has no state before the pass, it does not find the files and does not run `pass`. Otherwise it MUST find the files of the pass, in this order. It finds the declaration by the `digest` of the record (N-6). Then it reads the members `graph` and `table` of that declaration (D-2), and it finds the graph and the table by these digests. If a file is not in the inputs, or the declaration is not a JSON object with these two members in the form of a digest, the pass has the result `inputs-unavailable` (Y-6), and the replay does not run `pass`. Otherwise it MUST run the operation `pass` again with the declaration that the record names, and with the graph and the table that this declaration names. For each call of the application, the replay MUST first compare the call with the entry of `calls` of the record at the same position. If no entry has that position, or the entry has a different name or a different input, the replay stops the pass. Otherwise it MUST use the `output` or the `output_bytes` of that entry in place of a new call (P-8). If the entry gives as `output` a value that the core refuses, the operation `pass` refuses with `invalid-calls` (P-8), and Y-4 gives the part `pass`. The other faults of P-8 do not apply to a replay: the part `call-stopped` is the result for a call with no entry, and the part `call-count` is the result for an entry with no call (Y-4). If the files do not pass the check of C-2, the operation `pass` refuses with the code of that check, and Y-4 gives the part `pass`. The state after a pass, with `sent` in place of `pending` for each effect (F-5), is the state before the next pass.

**Y-4.** For each pass, the replay MUST compare these parts of the new record with the stored record, in this order:

| Order | Part | Equal when |
|---|---|---|
| 1 | `call-stopped` | The replay did not stop the pass (Y-3). |
| 2 | `pass` | The operation `pass` does not refuse. |
| 3 | `call-count` | The new pass makes the same number of calls as the stored record. |
| 4 | `facts` | The two arrays `facts` are equal. |
| 5 | `needs` | The two arrays `needs` are equal. |
| 6 | `ranked-list` | The two members `list` of `ranked` are equal, and the vazhi `replay` operation of Y-5 accepts. Or each record has no member `ranked`. |
| 7 | `limited-list` | The two members `limited` of `ranked` are equal, or each record has no member `ranked`. |
| 8 | `record` | Each other member of L-1 is equal in the two records, or is not present in each record. Examples are `admission`, `action`, `suggestion`, `vazhi_reason`, `effects`, `tasks`, `router_after` and `codes`. |

Two values are equal when they are equal as JSON values. The first part that is not equal gives the result `different`.

**Y-5.** The replay calls the vazhi `replay` operation only for the part `ranked-list` (Y-4, row 6), only when each record has the member `ranked`, and only after the two lists are equal. Thus a part before `ranked-list` that is not equal stops the comparison first, and a list that is not equal needs no call. The call has the graph bytes and the table bytes of the declaration of the pass, and the pending receipt of the recorded result. F-7 gives the effect the state `failed` with `declaration-changed` when the declaration changed after the effect, and then the record has no `ranked`. Thus the declaration of the pass is also the declaration of the effect. If vazhi refuses, the part `ranked-list` is not equal. A recorded result whose receipt does not agree with its list or with its request (R-9) gives a new record with no member `ranked`. Thus a stored record with that member is not equal in the part `ranked-list`, and the replay does not call vazhi. The vazhi core is a part of the core (constitution, principle 14), so this call is not a call outside the core. The result of Y-5 MUST NOT change the state that the new pass calculated (Y-8).

**Y-6.** A replay of one pass MUST have exactly one of four results. The first row that applies MUST give the result.

| Order | Result | The result applies when |
|---|---|---|
| 1 | `erased` | A withdrawal removed a value that the pass used. |
| 2 | `inputs-unavailable` | The replay cannot read a pinned input of the pass from the store or from the files: the declaration that the record names, or the graph or the table that this declaration names. The result also applies when the replay has no state before the pass (Y-8). |
| 3 | `different` | A part of Y-4 is not equal. |
| 4 | `equal` | Each part of Y-4 is equal. |

The withdrawal of a fact is for a later form. Thus no replay of the first form gives `erased`. This specification defines the result now, so that its place in the order does not change.

**Y-7.** The result of `replay` MUST be `ok` with these members and no other: `status` and `passes`, an array with one object for each event, in the order of the sequence. Each object MUST have the members `sequence`, the sequence of the event as a count (N-5), and `result`. An object with the result `different` also has `part`, the name of the first part that is not equal (Y-4). With the part `call-stopped`, it also has `position`, the position from 1 of the call of the new pass that stopped the pass, as a count (N-5). With the part `record`, it also has `member`, the name of the first member of L-1, in the order of the table, that is not equal. With the part `pass`, it also has `code`, the reason code of the refusal of `pass`. With the part `ranked-list`, it also has `vazhi_reason`, the reason code of vazhi, when the two lists are equal and vazhi refused (Y-5).

**Y-8.** If the replay stopped a pass (Y-3), or the operation `pass` refused, or the result of the pass is `inputs-unavailable`, the replay has no state after that pass. Then each later pass MUST have the result `inputs-unavailable`, except a pass to which row 1 of Y-6 applies. After each other pass, the replay MUST continue with the state that its own pass calculated, also when the result is `different`.

**Y-9.** A replay of a pass with a model call is for a later form.

**Y-10.** The result `equal` proves only this: from the events and from the recorded outputs of the calls, the core makes each part that Y-4 compares again, and each part is equal. It does not prove that an event, the state in the store or the request of an effect is equal to the original. For example, the value of a model proposal, the `time` of an event or the `source` of an event can change, and the replay gives `equal`, when no part of Y-4 has it. For a pass in the range of `replay-2`, `equal` also proves that the event has the bytes of the event of the pass, for a reader who trusts the key. No result proves that a store is original when a person replaced the events, the records and the keys together.

**Y-11.** The operation `replay-2` takes the inputs `files`, `events` and `records` of Y-2 and two more inputs:

- `after`, a count (N-5): the sequence of the last pass before the range. The range is each later pass to the end of `events`.
- `keys`: the key of each pass of the range (P-13), in the order of the sequence.

The operation MUST do these checks in this order. The first check that fails gives the refusal.

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The envelope and the order of the events are correct (Y-2). | `events` | `invalid-replay-input` |
| 2 | `after` is a count that is not larger than the number of the events. | `after` | `invalid-replay-input` |
| 3 | Each pass record is a JSON object that N-1 permits, with a member `event` in the form of L-1. | `records` | `invalid-replay-input` |
| 4 | No pass record with a sequence larger than `after` has the marker `record/1`. | `records` | `legacy-record` |
| 5 | Each pass record with a sequence larger than `after` has the shape of L-4, with `event_tag` in the form of L-5. Each other pass record has the shape of L-1 with the marker `record/1`. | `records` | `invalid-replay-input` |
| 6 | The events and the pass records match one to one (Y-2). | `records` | `invalid-replay-input` |
| 7 | The range has one pass or more. | `events` | `empty-replay` |
| 8 | `keys` has one key for each pass of the range, and each key has 32 bytes. | `keys` | `invalid-replay-input` |

The host gives as `after` the sequence before the first key of the store. If the store has no key, the host uses `replay`. If the store has a `record/3`, the host uses `replay-3` (V-10). If it has a start record, the host uses `replay-4` (G-9). Thus a store with passes of `pass` and later passes of `pass-2` has a replay of each pass.

**Y-12.** `replay-2` MUST start from the state of Y-3 and MUST replay each pass from the sequence `1`. For a pass with a sequence that is not larger than `after`, it MUST use the rules of `replay`, with the operation `pass`. For a pass of the range, it MUST use the same rules with the operation `pass-2` and the key of the pass, and it MUST do one more comparison. This comparison comes after the search of the files (Y-3) and before `pass-2`: the tag of the supplied event with the key (L-5) is equal to `event_tag` of the record. If the two tags are not equal, the result of the pass MUST be `different` with the part `event`, the replay MUST NOT run the pass, and it has no state after that pass (Y-8). The time of the comparison of the tags MUST NOT depend on the position of the first byte that is different.

**Y-13.** The result of `replay-2` MUST be `ok` with these members and no other: `status`, `after` and `passes`. `passes` has the form of Y-7 for each event, also for the events before the range. An object with the part `event` has no other member than `sequence`, `result` and `part`.

Example: the library desk example has four passes:

1. a submission with a card number and a branch, which makes the effect `e1-1` of the kind `rank`;
2. the result of `e1-1`, with the list of section 12;
3. an action for `renew-loan`, which vazhi accepts;
4. an action for `collect-book`, which vazhi refuses with `step-not-possible`.

A replay of each pass gives `equal`. A test then changes the score of `renew-loan` in the recorded result of `e1-1`, in the list and in the receipt, in a copy of the store. The new record of pass 2 has a different `list`, so the replay of that pass gives `different` with the part `ranked-list`. The replay of the other passes gives `equal`.

```json
{"status": "ok", "passes": [
  {"sequence": "1", "result": "equal"},
  {"sequence": "2", "result": "different", "part": "ranked-list"},
  {"sequence": "3", "result": "equal"},
  {"sequence": "4", "result": "equal"}]}
```

Example: a second test changes the score only in the list of the recorded result, and it makes the same change in the two lists of the stored record of pass 2. The receipt has the original score, so it does not agree with the list (R-9). The new pass 2 discards the result, and the state gets no member `router`. The replay of pass 2 gives `different` with the part `ranked-list`. The replay of the passes 3 and 4 gives `different` with the part `record` and the member `router`, because each stored record has `router` and the new record does not.

Example: the files do not have the table whose digest the declaration of pass 2 names. The replay of pass 2 and of each later pass gives `inputs-unavailable` (Y-8).

Example: the member of the library desk writes a chat message, and a model proposes the branch `South`. The proposal is open, so the receipt has the result `proposed` and no value. A test changes `South` to `West` in a copy of the event. The operation `replay` gives `equal`, because no part of Y-4 has the value (Y-10). The operation `replay-2` finds a different tag, and it gives `different` with the part `event`. The result does not have the value of the proposal.

## 15. Local calculations

A local calculation is deterministic code of the application that uses the facts of a user, for example a price, a due date or a score. Ottam runs it as an effect. Ottam checks the form of its result and does not interpret the result.

**M-1.** The member `calculations` of the second form MUST be an array of calculations. It can be empty. A calculation MUST be an object with exactly four members: `id`, an ID, `digest`, `fields`, an array of 1 or more field paths, and `result`, an object with exactly the members `type` and `range` of D-4. `type` MUST NOT be `item`. `digest` names the implementation: the program of the calculation and its fixed data. It has the form of N-6. The application selects the bytes that the digest names. Ottam cannot check that the registered code has that digest. A change of the implementation is a change of the digest, and thus a new declaration. Two calculations MUST NOT have the same ID, and a path MUST NOT be in one array `fields` two times. The operations `pass` and `replay` have no calculations: `pass` MUST refuse a declaration of the second form with `unknown-format` (C-2, check 3).

**M-2.** A calculation reads only the admitted facts of its `fields`. Its result MUST NOT become a fact, meet a need, change the vazhi state or start a task. There is one exception: the result of a calculation that a proof of the kind `decided` names can meet the need of that proof (Q-14).

**M-3.** The state has the member `calculations` after each `pass-2` with a declaration of the second form: one entry for each calculation of that declaration, in the byte order of the IDs. After a `pass-2` with a declaration of the first form, the state MUST NOT have it. An entry MUST be an object with these members, and no other:

| Member | Value | Present |
|---|---|---|
| `id` | The ID of the calculation | Always |
| `declaration` | The digest of the declaration of the pass that selected the calculation (M-4) | Always |
| `status` | `waiting`, `current` or `failed` | Always |
| `inputs` | One object for each field that had a fact at that pass, with exactly the members `field` and `revision`, in the byte order of the paths | Always |
| `marks` | The marks of M-7 | Always. The array can be empty. |
| `effect` | The ID of the `calculate` effect | Only with the status `waiting` or `current` |
| `value` | The result, a string | Only with the status `current` |
| `code` | `calculation-input-missing`, `calculation-list-not-complete`, `calculation-failed` or `invalid-result` | Only with the status `failed` |
| `field` | The field with no fact | Only with the code `calculation-input-missing` |
| `lists` | The items that the calculation reads (M-12) | Only for a calculation with lists (M-11) |
| `list` | The ID of the fact type of the list that is not complete | Only with the code `calculation-list-not-complete` |

A result is current only when `status` is `current` and `declaration` is the digest of the activated declaration. After the activation of a new declaration, a reader MUST NOT use an earlier result as a current result, also before the first pass with the new declaration.

**M-4.** At the end of each `pass-2` with a declaration of the second form, after each other effect of the pass and before F-8, the core MUST look at each calculation, in the byte order of the IDs. It MUST select a calculation when one of these conditions is true:

- the state has no entry for it;
- `declaration` of its entry is not the digest of the declaration of the pass;
- the fields and the revisions of `inputs` of its entry are not the fields and the revisions of the current facts;
- the event of the pass is the result `{"call": "none"}` of the effect for which its entry waits (F-11).

The entry of a selected calculation is replaced in the same transition, so an earlier value goes out of the state with the change of its input. If a field of the calculation has no fact, the new entry has the status `failed` with the code `calculation-input-missing`, `field` is the smallest path with no fact in byte order, and `codes` of the pass record gets that code. The pass makes no effect for it, and it MUST NOT use a default for the missing value. In each other case, the new entry has the status `waiting`, and the pass makes one effect of the kind `calculate`. The request of the effect MUST be an object with exactly three members: `calculation`, the ID, `digest`, the digest of the calculation, and `inputs`, an array with one object for each field, with exactly the members `field`, `revision` and `value`, in the byte order of the paths.

**M-5.** The host does the `calculate` effect as a call of the registered calculation with the request as its input, by the rules of F-4, F-5, F-9 and F-10. The calculation MUST be a pure function of the request: it reads no clock, no random source, no file and no network, it calls no model, and it changes nothing. The same request MUST give the same bytes. The host puts the result event with the object `{"value": "<the value>"}` in the queue. If the application reports that it has no value, or the value is not UTF-8, the result is the object `{"error": "calculation-failed"}`. The host MUST NOT put a text of an error of the application in the event.

**M-6.** For check 4 of F-7, the result of a `calculate` effect MUST be one of the two objects of M-5 or the object of F-11, and `value` MUST have the type of the result of the calculation and be in its range (A-6). After the checks of F-7, the pass MUST check that the entry of the calculation has the status `waiting` and that its `effect` is the ID of the effect. If this check fails, the result is discarded with the code `superseded`, the effect becomes `failed`, and the entry does not change. Thus a late result never replaces the state of a newer input. If each check passes and the result has `value`, the effect becomes `done`, and the entry gets the status `current` and the value. If the result has `error`, the effect becomes `failed` with the code `calculation-failed`, `codes` gets the code, and the entry gets the status `failed` with that code. If check 4 of F-7 fails and the entry waits for this effect, the entry gets the status `failed` with the code `invalid-result`. The core does not start a failed calculation again before M-4 selects it.

**M-7.** A mark says that the last value that the user offered for an input was refused. Thus an application can show that a current result does not belong to the value that the person sees in a form. A mark MUST be an object with exactly three members: `field`, `event`, the ID of the submission, and `code`, the code of the refusal in the receipt (A-14). `marks` of an entry has one mark maximum for each field of the calculation, in the byte order of the paths. In each `pass-2` of a submission, the core MUST read the results of the admission in the order of A-4:

- a refused proposal with the source `user` for a field of the calculation gives the mark of that field, in place of an earlier mark;
- an admitted value for the field removes the mark, also when the value makes no new revision (A-12).

A proposal with the source `model`, a refused confirmation and a proposal for a field that the calculation does not read change no mark. A mark does not change the status of a result. When M-4 replaces an entry, the new entry keeps the marks of the fields that the calculation reads.

**M-10.** Each entry of `admission` of a group (A-19, A-20) is a result for M-7. Thus each change of a refused group gives the mark of its field, also with the code `group-refused`: the person sees a value that is not admitted. An entry of `checks` gives no mark.

**M-11.** A calculation can read the items of a fact type (A-27), for example to give a fee for each borrower of a card. In the third form, a calculation MAY have the member `lists`: an array of 1 or more lists. A list MUST be an object with exactly three members: `type`, the ID of a fact type with items, `fields`, an array of field names, and `complete`, the string `yes` or `no`:

- `yes`: the calculation runs only when the person confirmed that the list is complete (A-31). Use it for each result that is wrong when an item is not there, for example a total.
- `no`: the calculation also runs with a list that has no confirmation. The request tells which of the two it is.

There is no default for `complete`. `fields` of a list can be empty: then the calculation reads only which items there are. `fields` of a calculation with lists can also be empty. Two lists of one calculation MUST NOT have the same type, and a field name MUST NOT be in one list two times. For the limit of 64 fields in C-4, a list counts as the number of its field names, and a list with no field name counts as 1.

**M-12.** A calculation with lists also reads the fact of each field of each list for each item of the type that the state has. These rules add to M-3, M-4 and M-7:

- Each of these facts is an input. It has its path of A-27, for example `borrower.b1.birth_year`, in `inputs` of the entry and of the request, in the byte order of all the paths. `inputs` can be empty.
- The entry and the request have one more member, `lists`: an array with one object for each list of the calculation, in the byte order of the types. Each object has exactly the members `type`, `complete`, with the value `yes` when the state has the confirmation of the list (A-31) and `no` in each other case, and `items`, the addresses of all items of the type in the state, in byte order.
- M-4 also selects the calculation when `lists` of its entry is not this array for the state. Thus an item with no value, a removal and a confirmation start the calculation again.
- If an input has no fact, M-4 gives `calculation-input-missing`, as for each other field. An item with an unknown answer also has no fact. A calculation that can run with no value for a field does not name that field.
- If each input has a fact, and a list with `complete` `yes` has no confirmation, the new entry has the status `failed` with the code `calculation-list-not-complete`. `list` is the smallest of these types in byte order, `codes` of the pass record gets the code, and the pass makes no effect for the calculation.
- A mark of a field of an item stays only as long as the state has the item. A change of a group that adds or removes an item, or that confirms a list, has no field and gives no mark.

An entry or a `calculate` request is in the correct form only when each path of an item in it has its item in `lists`. The operations `pass` and `pass-2`, and a `record/2`, do not have the member `lists` of an entry or of a request.

The calculation MUST NOT use the order of the items or the text of an ID as a value of the person: the two tell nothing (A-27). An ID is there only to put the values of one item together.

Example: a library takes a fee of `2.00` for each borrower who was born before 2010. The calculation has `"fields": []` and `"lists": [{"type": "borrower", "fields": ["birth_year"], "complete": "yes"}]`. The card has the two borrowers `b1` and `b2`, born in 1990 and 2015, and the person confirmed the list. The request has these members:

```json
"inputs": [{"field": "borrower.b1.birth_year", "revision": "1", "value": "1990"},
           {"field": "borrower.b2.birth_year", "revision": "1", "value": "2015"}],
"lists": [{"type": "borrower", "complete": "yes", "items": ["borrower.b1", "borrower.b2"]}]
```

The result is `2.00`. The person adds the borrower `b3` with no birth year. That change also takes back the confirmation of the list. The value goes out of the state, and the entry has the code `calculation-input-missing` with the field `borrower.b3.birth_year`. After the person gives the year, the entry has the code `calculation-list-not-complete` with the list `borrower`, until the person confirms the list again.

**M-8.** The member `calculations` of a `record/2` MUST have the entries of the state after the pass, without the member `value`. The value stays in the result event, and the inputs stay in the effect record, so the record has no second copy (L-2, L-3). The values of the inputs and of the result are data of the user. The host MUST NOT write them to a log or to telemetry.

**M-9.** A replay MUST NOT call a calculation (Y-1). It uses the recorded result in the result event, and `event_tag` protects those bytes (Y-12). `replay-2` compares the member `calculations` as a part of row 8 of Y-4. A separate check can run a calculation again: it gives the request of a current result to the registered calculation with the same digest, and it compares the bytes of the value. That check is not a part of the replay, and it MUST NOT change the store.

Example: a toy shop calculates the delivery price from the weight and the postal zone. The declaration has this calculation:

```json
{"id": "delivery-price", "digest": "sha256:<64 lowercase hex digits>",
 "fields": ["parcel.weight", "parcel.zone"],
 "result": {"type": "decimal", "range": {"min": "0", "max": "500"}}}
```

The weight is `2` and the zone is `4`. The calculation gives `6.00`, and the entry is current:

```json
{"id": "delivery-price", "declaration": "sha256:<64 lowercase hex digits>", "status": "current",
 "inputs": [{"field": "parcel.weight", "revision": "1"}, {"field": "parcel.zone", "revision": "1"}],
 "marks": [], "effect": "e1-2", "value": "6.00"}
```

The person changes the zone to `5`. The pass of that submission removes the value `6.00` and makes the effect `e3-2`. The entry has the status `waiting` until the result `7.00` returns.

Example: the person types the zone `44`, and the gate refuses it with `out-of-range`. The fact stays `4`, and the result `6.00` stays current. The entry gets the mark `{"field": "parcel.zone", "event": "form-3", "code": "out-of-range"}`. When the person sends `4` again, the gate admits it with no new revision, and the mark goes out.

## 16. Copy of a user

An application can move a user from one store to a different store, for example after a change of the database. This section gives one operation of the host for that copy. The core has no part in it, apart from the replay.

**B-1.** The operation `copy` copies each record of one user from a source store to an empty target store, compares the two, and replays each pass from the target. It MUST NOT change a record of the source. It MUST NOT start a loop, do a pass, call the application, do an effect or make a key. The application MUST make sure that only one store of a user has a loop at one time, and that no host runs with the target before the copy is complete. The operation does not erase the source. It does not merge two stores, and it does not change the version of a declaration.

**B-2.** The copy MUST have each record of the user (P-17) with its reference and its exact bytes, also a record of a kind that the operation does not know. It MUST have the ID of each event with the sequence of that event, also of an event with no pass and of an event with an erased record. It MUST have the numbers of P-15. An effect that is not complete stays in its state, and F-9 and F-10 apply when a host starts with the target. The role of the writer (W-1) is not a part of the copy.

**B-3.** The host MUST read the content of B-2 from the source in one consistent read. At the end of the copy, the source MUST tell if a part of that content changed after that read. From this check until the target is complete, the source MUST NOT accept a change.

**B-4.** Before the first record, the target MUST write a mark that says that the copy is not complete, in the same transaction that finds the target empty. While the target has the mark, it MUST refuse each other operation of a store, also a request for the role of the writer, and a host MUST NOT start with it. This also applies after a stop of the process. The last write of the copy removes the mark. An application cannot use a target with the mark again: a second copy needs a new empty store.

**B-5.** The operation MUST do these steps in this order. The first check that fails gives the refusal, with the reason code of the table:

| Order | Step and check | Reason code |
|---|---|---|
| 1 | The source does not have the mark of B-4. | `copy-incomplete` |
| 1 | The source gives the role of its writer to the operation (W-1). | `store-busy` |
| 1 | The target passes the same two checks. | The same codes |
| 2 | The host reads the source (B-3). The sequence of the last event of its queue is not 0. | `source-empty` |
| 3 | The source has an ID and an event for each sequence of its queue, a pass record for each commit (G-11 gives the exceptions after a withdrawal), and the state of the last commit. The `sequence` of that state is the sequence of the last commit. The queue has an event for each commit, and the number of the effects that are `sent` is not more than the number of the effects. | `source-invalid` |
| 4 | The target has no part of B-2. Then the target writes the mark and the content. | `target-not-empty` |
| 5 | The host reads the content from the target. Each part of B-2 is the same as in the source. | `copy-different` |
| 6 | The host replays each pass with the events, the records and the keys that it read from the target (Y-11, V-10, G-9). The replay does not refuse. | `replay-refused` |
| 7 | Each pass has the result `equal`, or a result that G-11 permits. | `replay-not-equal` |
| 8 | No part of the source changed after step 2 (B-3). Then the target removes the mark. | `source-changed` |

The operation keeps the two roles until it ends, and then it returns them. If a role ended before that, the operation gives an error, and the application MUST NOT use the target. A copy of a store to itself gets `store-busy`, because the operation has the role of that store. A refusal of the steps 1 to 4 MUST NOT change the target. After a refusal of a later step, the target keeps the mark. An error of a store is an error of the operation and not a refusal. The replay needs the files of each declaration of the store (Y-2). If a file is not there, a pass gives `inputs-unavailable`, and step 7 refuses.

**B-6.** The result of a complete copy MUST have only the number of the records of each kind. The result, a refusal and an error of this operation MUST NOT have the content of a record, an ID of an event, a key or a digest of the content. A person who has a digest of a small state can test a guess of that state.

Example: a library desk moves a member to a new database. The source has 4 events, 3 pass records, 3 keys, 2 effect records, 1 delivery request and a state. The host reads the same records from the target, each of the 3 passes gives `equal`, and the target becomes complete. The application then starts the host with the target and erases the source.

## 17. Writer of a store

Two hosts can open one store at the same time, for example during an update of a server. This section permits only one of them to write for the loop. The store gives the role of the writer to that host. The core has no part in it.

**W-1.** A store of a user MUST have one writer maximum at each moment. This also applies to hosts in different processes that use the same store. While the role has a holder, the store MUST refuse a request for the role, and the request MUST NOT end the role of the holder. The store decides when a role ends, for example with a lock of the operating system, or with an end time and the clock of the store. If the holder stops, its role MUST end. The host gives the store no sign of life. Thus a store that uses an end time MUST extend it while the process of the holder operates.

**W-2.** The host MUST have the role before it does a pass, writes `sent`, or puts a timer event or a result event in the queue. The host can return the role. After it gets the role, also for a second time, it MUST do the search of F-9 before its first pass.

**W-3.** The store MUST check the role in the transaction of each commit, each write of `sent`, each event of the host and each return of the role. This check MUST come before each other check, apart from the mark of B-4. If the host does not have the role, the store MUST refuse with `writer-lost`, and the refusal MUST change nothing. A role that ended MUST NOT become valid again, also when no different host has it.

**W-4.** After a refusal with `writer-lost`, the host MUST NOT start an effect, do a pass or put a result in the queue. It MUST NOT request the role again. A host that starts after that can request it.

**W-5.** An event of the application that passes E-3 needs no role. The store MUST accept it while a host has the role and while no host has it. The events of the application and of the host MUST use the same queue, the same sequence and the same check of the ID (E-5).

**W-6.** The role stops each write of an earlier writer. It does not stop a call that the earlier writer started. Thus, after a change of the writer, a `rank` call or a `calculate` call can occur two times with the same request. A `deliver` effect can get the result `unknown`, although the earlier writer knows the result. A form with a delivery channel needs a check at the receiver of the delivery.

Example: a server of the library desk starts a new process before the old process stops. The old host has the role, and it wrote `sent` for the effect `e3-1`. The old process loses its connection, and the store ends the role. The new host gets the role, finds that `e3-1` has no result event, and puts the result `unknown` in the queue. The old host then sends its result event. The store refuses it with `writer-lost`, and the old host stops its loop. An event that a member sends to the old process still goes into the queue.

## 18. Sources of a value

**V-1.** The operation `pass-3` takes the inputs of `pass-2` (P-12). It does the pass by the rules of `pass-2`, and it also keeps the sources of each item. The sources of an item are a set of field paths: each field whose value reached the item, direct or indirect. A set can also have a field that was only named, for example the field of a refused offer or of a removal. A set has no value. A later form uses the sets to find what the withdrawal of a field erases.

Each clause of this specification that gives a rule for `pass-2`, for `record/2` or for `replay-2` gives the same rule for `pass-3`, for `record/3` and for `replay-3`, apart from the differences of this section. The operations `pass` and `pass-2` keep no sources, and their results do not change.

**V-2.** The state after a `pass-3` MUST have the marker `state/2`, the members of P-6 by the same conditions, and one more member, `sources`. `sources` MUST be an object with these members and no other:

| Member | Value | Present |
|---|---|---|
| `fields` | The table: an array of field paths (V-8) | Always |
| `facts`, `proposals`, `tasks`, `timers`, `notifications`, `effects` | An array with one set for each entry of the member of the state with that name, in the same order | Always |
| `removed`, `unknown_answers` | An array with one set for each entry of the member of the state with that name, in the same order | Only when the state has that member |
| `calculations` | An array with one object for each entry of `calculations`, in the same order, with exactly two members: `result`, a set, and `marks`, an array with one set for each mark of the entry, in the same order | Only when the state has `calculations` |
| `router` | A set | Only when the state has `router` |

The other members of a state have no value of a field, so they have no set. Examples are `items`, `removed_items`, `complete_lists` and `agreements` (A-30, A-31, AG-7).

**V-3.** A set MUST be a string in one of these two forms:

- A bitmap over the table `fields`: one lowercase hex digit for each 4 paths, and one more digit when 1, 2 or 3 paths remain. For the path number `i`, from 0, the digit number is `i / 4` without its remainder, from 0. The bit has the value 8, 4, 2 or 1 for the remainder 0, 1, 2 or 3. Each bit that has no path MUST be 0. With an empty table, the bitmap is the empty string.
- The string `all`: the sources are not known. Such a set has each field, also a field that is not in the table.

A set that has each path of the table and is not `all` MUST be a bitmap. The union of two sets is `all` when one of them is `all`. The union of no set is the empty set.

Example: the table has five paths. The set of the first path and the fifth path is `88`, and the set of the second path is `40`.

**V-4.** For the check 2 of P-5, `pass-3` accepts a state of these two forms:

- `state/1`, with the checks of `pass-2`. Before each other change and before it finds a source, the core MUST give the set `all` to each position of V-2. The other members of the state do not change. The state before the first pass (P-6) has no entry, so it gets no set.
- `state/2`, with the checks of `pass-2` for the members of P-6, and with the shape of V-2, V-3 and V-8. A path of the table can be absent in the declaration, because an earlier declaration possibly had it.

The set of each fact, of each open proposal and of each entry of `unknown_answers` has its own field, or it is `all`. In each other case, the core MUST refuse the state with `invalid-state`. The operations `pass` and `pass-2` refuse a `state/2` with the same code.

**V-5.** The core MUST find the set of the event from the state before the pass changes anything (after V-4), and it MUST keep that set for the complete pass:

| Kind of the event | Set |
|---|---|
| `submission` | The field of each proposal and of each change of a group that has a field, and the set of each open proposal that a confirmation names. For a group that removes an item, also the set of each fact that selects this item (A-32): the code `item-selected` tells the value of that fact. A confirmation with no such proposal adds nothing. An entry of `checks` adds nothing, because the event has no value of it. |
| `action` | The empty set. The step is a new input of the person. |
| `suggestion` | The set of `router` when its `effect` is `rank` of the event. If not, the set of the effect record with the ID in `rank`. If the state has neither, `all`. |
| `reply` | The union of each set in `sources` of the state. The application can read the full state before it makes the plan, and the ID of a text can tell a value. If the state has `turns`, the set is `all` (HT-7). |
| `display` | With an output or a message: `all`, because ottam does not know which fields the words tell. With neither: the set of `reply`. |
| `period` | The set of the entry of `proofs` with the outcome and the key of the event. If the state has no such entry, `all`. |
| `agreement` | The empty set. The agreement is a new input of the person, and it has no value of a field (AG-7). |
| `disclosure` | With a message: `all`, because ottam does not know which fields the words tell. If not, with a part or a card: the set of `reply`. With none of them: the set of the request (DG-4) when the declaration has the function with the route `remote` and the use `select`. In each other case, the empty set. |
| `timer` | The set of the timer with the ID and the `set` of the event (T-3). If the state has no such timer, `all`. |
| `result` | The set of the effect record with the ID in `effect`. If the state has no such effect record, `all`. |

**V-6.** The set of a call of the application MUST be the union of these sets, as they are at the time of the call:

| Call | Union |
|---|---|
| `decide` | The field of the offer; for a confirmation, the set of the open proposal before A-9 closes it; the set of each fact in `facts` of the input |
| `decide-group` | The field of each change; the set of each fact in `before`, also of an item that the group removes; the set of each fact in `facts` that the group does not change. A fact with an equal offer is a fact that the group does not change. A field of `checks` adds the set of its fact in this way, if it has one. |
| `authorize` | The set of the event |
| A script call | The set of the event; the set of the task instance before the call; the set of each fact in `facts` of the input, and of each entry in `unknown_answers` of the input |

A refused output does not change the set of its call. No call adds a set to a different call.

**V-7.** A pass MUST give this set to each item that it makes or replaces:

| Item | Set |
|---|---|
| A new revision of a fact, a new entry of `removed`, a new entry of `unknown_answers` | The set of the call that admitted it |
| An open proposal | The field of the proposal |
| An outcome of a need that is `met` | The union of the sets of the facts of its rule (D-6), and of each fact of a field that a test `all` or `any` names (S-4) |
| A `rank` effect of R-2 | The union of the sets of the outcomes in `met` of its request, and of the sets of each new revision, each new entry of `removed` and each new entry of `unknown_answers` of the pass |
| A `rank` effect of F-11 | The union of the sets of the outcomes in `met` of its request, and of the set of the effect that it replaces |
| `router` | The set of its `rank` effect, when R-6 writes it |
| A new task instance, before its first script call | The empty set |
| A task instance after a script call | The union of its set before the call and the set of that call, also after a refused output |
| A timer, a notification and its `deliver` effect | The set of the script call that asked for it |
| A `calculate` effect | The union of the sets of the facts in its request |
| `result` of a calculation entry that M-4 makes | The set of its `calculate` effect. For an entry with `calculation-input-missing` or `calculation-list-not-complete`, the empty set. |
| A mark | The set of the call that refused the offer. If the gate refused it before a call, the field of the offer, or for a group the field of each change. |

An item that does not change keeps its set. A fact with an equal offer, an effect with a new `state`, a `router` with a completed receipt and a calculation entry with a new `status` are examples. When an item leaves the state, its set leaves with it. This does not change a set of the event, of a call or of a new effect.

**V-8.** After each other change of the pass, also after F-8 and K-7, the core MUST make the table again. `fields` MUST have each path that is in one bitmap or more of the new state, in byte order, and no other path. A set `all` adds no path. The core MUST write each bitmap over this table.

**V-9.** The record of a `pass-3` MUST have the marker `record/3`, the members of a `record/2` by the same conditions, and the member `from`. `from` MUST be the string `all` or an array of field paths in byte order with no path two times. It is the union of these sets:

- the set of the event;
- the set of each call;
- the set of each outcome in `needs`;
- the set of each task instance in `tasks`, also of an instance that K-7 removes;
- the set `result` and the set of each mark of each entry in `calculations`.

The other members add nothing: `reads`, `facts` and `check_failures` have only names and revisions of fields, and `router` and `router_after` have only the ID of an effect. A withdrawal does not need the set of a new effect here, because V-7 makes it from the sets of this list. The vazhi `act` operation gets the outcomes in `needs` (S-3), so a refusal of vazhi also needs no more. For the part `record` of Y-4 and for Y-7, the order of the members after `codes` is `calculations`, `check_failures`, `from`. `event_tag` is not in this comparison (Y-12).

**V-10.** The operation `replay-3` takes the inputs of `replay-2` (Y-11) and one more input, `sourced`, a count: the sequence of the last pass before the first `record/3`. The checks are the checks of Y-11, with these differences:

- Check 2 also gives `invalid-replay-input` for the input `sourced` when `sourced` is not a count, is smaller than `after`, or is not smaller than the number of the events.
- In check 5, each record with a sequence larger than `sourced` has the marker `record/3`, and each other record of the range has the marker `record/2`.

The replay MUST do each pass with a sequence larger than `sourced` with `pass-3`, by the rules of Y-12 for the range. It does each earlier pass as `replay-2` does. The first `pass-3` gets the state of the pass before it, and V-4 converts that state. The result has the members of Y-13 and the member `sourced` after `after`. The host uses `replay-3` when the store has a `record/3`. If a key of such a pass is not in the store, the host MUST NOT use a smaller range.

**V-11.** The sources show what a call received, and not what it used. They do not show that the core compared an ID with an ID of the state, for example the ID of a new notification (T-6). They do not show each way of a value. An application that offers a withdrawal MUST tell the person these limits before the withdrawal:

- If the person or the application wrote the value also in a different field, that field stays.
- If the person selected a step from a list, the selection is a new input of the person. It stays, also when the withdrawn value changed that list.

The application MUST NOT put a value of a user in an ID that it gives, for example the ID of an event (E-1), of a proposal, of an item (A-27) or of a timer (T-1). The store keeps the ID of an erased event (P-18), and the ID of a timer is a part of the ID of its event (E-5). Ottam cannot find such a value.

Example: `desk.branch` and `desk.shelf` have one fact type, and `fee.fine` has a different one. No need is met. The first submission offers the branch `North` and the fine `4`. No fact exists, so each `decide` call gets no fact. The second submission offers the shelf `7`, and its `decide` call gets the branch. The table is `["desk.branch", "desk.shelf", "fee.fine"]`:

| Item | Set | Bitmap |
|---|---|---|
| The fact `desk.branch` | `desk.branch` | `8` |
| The fact `desk.shelf` | `desk.branch`, `desk.shelf` | `c` |
| The fact `fee.fine` | `fee.fine` | `2` |

`from` of the first pass is `["desk.branch", "fee.fine"]`, and `from` of the second pass is `["desk.branch", "desk.shelf"]`. A withdrawal of the branch erases the branch and the shelf. The fact `fee.fine` stays.

## 19. Withdrawal of a value

A person can take back a value that they gave. This section gives the operation that erases the value and each record that the value reached. It uses the sources of section 18.

**G-1.** A withdrawal names one field. It erases each value of that field in the store of the user, and each record and each item of the state that has the field in its sources. A set `all` has each field. A removal of A-21 is not a withdrawal.

**G-2.** Only the application asks for a withdrawal, after it checked the person. A script and a model MUST NOT ask for it. The application gives the host an ID of 55 bytes maximum and a field path. The host MUST put this event in the queue, with the rules of P-2 and E-5. It needs no role (W-5):

| Member | Value |
|---|---|
| `id` | `withdraw-` and the ID that the application gave |
| `source` | `host` |
| `type` | `withdrawal` |
| `data` | An object with the member `field`, the field path. It can also have the member `unknown_sources` with the value `erase`. It has no other member. |

The set `all` of a value from an earlier release does not say that the withdrawn value reached it. The withdrawal of one field can thus erase each value of the person. The member `unknown_sources` says that the application accepts this for the withdrawal. Before the host puts the event in the queue, it MUST do the checks 2 and 8 of G-4 with the present state. If the check 8 fails, the host MUST give the application the refusal `sources-unknown`, and it MUST NOT put the event in the queue. The store then keeps each record, and the application can ask again with the same ID and with `unknown_sources`. A pass of `pass-3` gives no fact, no open proposal and no unknown answer the set `all` if none of them has it before the pass (V-5, V-7). Thus the check 8 also passes in the turn of the event. The application MUST NOT ask for a withdrawal while a host of an earlier release can do a pass of that user: that host cannot do the withdrawal, and it writes values with no sources.

A field that the declaration does not name is permitted, because the store can have a value from an earlier declaration. An event is a withdrawal event only if each value of this table is correct. No kind of E-6 has a `data` of this form. Thus the operation `pass` and its later forms refuse a withdrawal event with `invalid-event`, also when the declaration has an event type with the name `withdrawal`. If the status is `duplicate`, the store had an event with that ID before, and the application MUST use a different ID for a new withdrawal.

**G-3.** The withdrawal takes its place in the queue. When it is the next event, the host MUST first do each step that it does before a pass (F-5, F-9, F-10, F-13), and then the operation `withdraw` in place of the pass. Thus each earlier event has its pass before it, and each effect of an earlier pass has its call. An event that the application puts in the queue later is a new submission: it can give a value of the field again.

**G-4.** The operation `withdraw` takes these inputs: `declaration`, `graph`, `table`, `state` and `event` of `pass-3`, `records`, an array of each pass record and each start record of the store, in the order of their sequences, `queued`, an array of each event of the queue after the withdrawal event, in the order of the sequences, and `key`, a new key of 32 bytes (P-13). N-1 applies to each record and to each event separately. The operation MUST do these checks in this order. The first check that fails gives the refusal:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The codes of C-2 |
| 2 | V-4 accepts the state. | `state` | `invalid-state` |
| 3 | The event is a withdrawal event (G-2). | `event` | `invalid-event` |
| 4 | `sequence` of the event is `sequence` of the state plus 1. | `event` | `out-of-order` |
| 5 | Each record is an object with a marker `record/1`, `record/2`, `record/3` or `start/1`, and with `event` in the form of L-1, or it is a `start/2` (SL-13). A `record/3` has `from` in the form of V-9. A `start/1` has the form of G-7. Each sequence from 1 to the sequence of the state occurs one time: in a record, or in `erased` of the last start record. No other sequence occurs. | `records` | `invalid-withdrawal-input` |
| 6 | Each event of `queued` has the envelope of E-1, and the sequences follow the sequence of the withdrawal event with no gap. | `queued` | `invalid-withdrawal-input` |
| 7 | `key` has exactly 32 bytes. | `key` | `invalid-key` |
| 8 | `data` of the event has `unknown_sources`, or each fact, each open proposal and each unknown answer with the set `all`, after the conversion of V-4, is of the field of the withdrawal. | `event` | `sources-unknown` |

The check 8 reads only facts, open proposals and unknown answers, because only they have a value or an answer that a person gave. The set `all` of a different item, for example of a task, does not cause this refusal, and G-5 removes that item. A refusal of the operation changes nothing in the store. In the turn of the event, a refusal is a fault of the host or of the store. The host MUST stop the loop of that user, as P-5 says for a pass. The operation makes no call of the application. It cannot find a `from` or a set that a different program changed in the store.

**G-5.** The operation MUST convert the state by V-4 and then make the new state, a `state/2`, with these changes in this order. An item is affected if its set has the field of the withdrawal or is `all`.

1. Find each affected fact, each affected unknown answer, each affected entry of `removed`, and the entry of `removed` for the field of the withdrawal, if there is one. For each of these fields, take the fact out of `facts` and the entry out of `unknown_answers`, and write one entry in `removed` with the earlier revision plus 1 and the empty set. A field with the revision `0` gets no entry.
2. Remove each affected proposal, task instance, timer, notification and effect record, in each state of the effect. Remove `router` if it is affected. Remove the member `turns` (HT-7).
3. Remove each affected calculation result and each affected mark. A result and a mark have separate sets, so a mark can stay when the result goes.
4. Make one effect of the kind `rank` (R-2) with the facts that stay. Its set is the union of the sets of the outcomes in `met` of its request.
5. Do the rules of M-3 and M-4 for the facts that stay. An entry with no result is an entry that the state does not have (M-4), and the new entry keeps the marks that stay (M-7). The code `calculation-input-missing` goes only into the entry, because there is no pass record.
6. Do F-8 and K-7, set `sequence` to the sequence of the event, and make the table again (V-8).

Each other item stays with its value, its revision and its set. An effect that stays keeps its state, and its result comes later. The `event`, the `task` and the `effect` of an item can name a record or an instance that is not there now. They are only IDs, and no operation reads that record. After these changes, no set of the state has the field, and no set is `all`.

**G-6.** The operation MUST find the sequences that the store erases: the sequence of the withdrawal event, the sequence of each affected pass record, and the sequence of each affected start record. A `record/3` is affected if its `from` has the field or is `all`. A `record/1` and a `record/2` have no `from`, so each of them is affected. A start record is affected if `fields` of `sources` of its state has the field. A `start/2` is also affected if its state has a set `all` (SL-13).

The operation MUST also replace each affected event of `queued`. The form of `data` gives the kind of the event (E-6). An event of the kind `result`, `suggestion`, `period` or `timer` is affected if its set of V-5, from the state before G-5, has the field or is `all`. An event of the kind `reply`, `display` or `disclosure` is always affected: the application made its plan from a state before the withdrawal. The other kinds have no value from the state, so they stay. The new event keeps `id` and `sequence`:

| Kind | New values |
|---|---|
| `suggestion` | `suggested` is an empty array. The other members stay. |
| `reply` | `parts` and `card` are empty arrays. The other members stay. |
| `disclosure` | `parts`, `card` and `message` are empty arrays. The other members stay. |
| `display` | `parts`, `card`, `function`, `output`, `chat` and `message` are empty arrays. The other members stay. |
| `period` | `proof` is `e0-1`. The other members stay. No entry has that key (F-3), so its pass gives `period-not-current`. |
| `result`, `timer` | `source` is `host`, `type` is `effect-result`, `time` is the time of the withdrawal event, and `data` is `{"effect": "e0-1", "result": {"call": "none"}}`. No effect has that ID (F-3), so its pass gives `unknown-effect`. |

By V-5, the later pass of such an event can have the set `all`. Then a later withdrawal of any field erases it, and this changes no other item.

**G-7.** The operation MUST make one start record. It is the receipt of the withdrawal, and a replay continues from it. It MUST be an object with exactly these members:

| Member | Value |
|---|---|
| `ottam` | The string `start/1` |
| `event` | `id`, `type` and `sequence` of the withdrawal event, in the form of L-1. `id` starts with `withdraw-`, and `type` is `withdrawal`. |
| `erased` | Each sequence before the withdrawal that has no event and no start record after the transaction. It is an array of objects with exactly the members `first` and `last`, each a count, for the first and the last sequence of a part with no gap. The parts are in order, and each part is as long as possible. |
| `state` | The complete state of G-5. V-4 accepts it as a `state/2`, its `sequence` is the sequence of the event, and it has no set `all`. |
| `tag` | `hmac-sha256:` and the HMAC-SHA-256 of the canonical text of the record with no top member `tag`, with the key of the withdrawal, in the form of L-5 |

The canonical text of a JSON value is UTF-8 with no space between the parts and no byte before or after the value. The members of each object are in the byte order of their names, and an array keeps its order. A string has only these escapes: `\"`, `\\`, and `\u00` with two lowercase hex digits for each character before the space. Each other character is written directly, with no normalization.

The start record MUST NOT have a member that names the field of the withdrawal, and it MUST NOT have a value of an affected item or a digest of one. The state can have the path in `removed`, because the revision of the field must not come back (A-21).

**G-8.** The result of `withdraw` MUST be `ok` with these members and no other: `status`, `effects`, the effect records that the operation made, in the order in which it made them, `start`, the start record, `erase`, an array of the sequences of G-6 as counts, in order, and `queued`, an array of the new events of G-6, in the order of their sequences. The host MUST do all of this in one transaction of the store (P-9, P-18):

- It erases each record of the kinds `event`, `pass`, `key`, `effect`, `delivery` and `start` that the store has with a sequence of `erase`. This includes the effect record of an effect that is not affected, because the store has no set for it.
- It erases each event that `queued` replaces, and it writes the new event with the same sequence.
- It erases the state of the commit before, if there is one. It writes `state` of the start record as the new state, the new effect records, the start record, and the key of the withdrawal as a record of the kind `key`.

After an error of the transaction, the host MUST read the sequence of the last commit again. If the store does not have the withdrawal, the host does it again from a new read with a new key. After the transaction, the host MUST NOT put a result in the queue for an effect that is not in the state. A host MUST NOT keep a result of a call after it returned or lost the role of the writer. It MUST NOT keep a copy of a record after the operation that read the record. The store keeps the ID of each erased event, so a second copy of it gets `duplicate` (E-5).

The application can put a suggestion in the queue during the withdrawal or after it, and that suggestion can name a list that the withdrawal erased. For each suggestion that is the next event, the host MUST look for its `rank` in `router` and in the effects of the state. If the state has no such effect, the host MUST give the pass the new event of G-6, and it writes that event in place of the earlier one in the transaction of the pass. The host MUST do the same for each reply, each display and each disclosure that is the next event and whose `after` is not the sequence of the state. Its plan is stale, and it can tell a value that a withdrawal erased.

**G-9.** The host MUST use the operation `replay-4` for a store that has a start record. Each pass record of such a store is a `record/3` (G-6). The operation takes these inputs: `files` of Y-2, `last`, the sequence of the last commit (P-15), `events`, each event of the store that has a pass, `records`, the pass records, `keys`, the key of each pass, `starts`, the start records, and `start_keys`, the key of each start record. Each array is in the order of the sequences. The operation MUST do these checks in this order, and each one gives the reason code `invalid-replay-input`:

| Order | Check | Input |
|---|---|---|
| 1 | `last` is a count that is not 0. | `last` |
| 2 | Each event has the envelope of E-1, and the sequences increase. | `events` |
| 3 | Each pass record has the shape of V-9 with the marker `record/3`. The events and the pass records match one to one (Y-2). | `records` |
| 4 | `keys` has one key for each pass record, and each key has 32 bytes. | `keys` |
| 5 | There is one start record or more. Each one has the form of G-7, and the sequences increase. | `starts` |
| 6 | `start_keys` has one key for each start record, and each key has 32 bytes. | `start_keys` |
| 7 | The tag of each start record is correct for its key. | `starts` |
| 8 | Each sequence from 1 to `last` occurs one time: in an event, in a start record, or in `erased` of the last start record. No other sequence occurs. Each sequence in `erased` of an earlier start record is also in `erased` of the last one. | `starts` |

The host MUST take `last` and the records from one read. A missing record gives a refusal, and the host MUST NOT use a smaller range or a different replay.

**G-10.** `replay-4` MUST start from the state of Y-3 and MUST give one result for each sequence from 1 to `last`. After each result, the replay has a state, or the state is erased, or the state is lost:

| Sequence | Result | After it |
|---|---|---|
| In `erased` of the last start record | `erased` | The state is erased. If it was lost before, it stays lost. |
| Of a start record | `start` | The state of the start record, with `sent` for each `pending` effect (F-5) |
| Of an event whose tag is not `event_tag` of its record (Y-12) | `different` with the part `event` | The state is lost. |
| Of each other event, when the state is erased | `state-erased` | The state is erased. |
| Of each other event, when the state is lost | `inputs-unavailable` | The state is lost. |
| Of each other event | The result of Y-12 with the operation `pass-3` | The state of Y-8, or lost |

The first row that applies gives the result. Thus the replay checks the tag of each event, also when it cannot run the pass. It MUST NOT give `equal` for a pass that it did not run. The result MUST be `ok` with exactly the members `status` and `passes`, and `passes` has the form of Y-7 with one object for each sequence.

The result `start` proves only that the start record has its tag. The inputs of the withdrawal are erased, so the replay does not calculate that state again. Y-10 gives the limits of `equal`.

**G-11.** A copy of a user (section 16) MUST accept a store with a start record. In step 3 of B-5, a sequence in `erased` of the last start record and the sequence of a start record have no event and no pass record. In step 6, the replay is `replay-4`. In step 7, the results `equal`, `erased`, `state-erased` and `start` pass.

**G-12.** The erase applies to the store that the host uses. An application that offers a withdrawal MUST tell the person these limits before the withdrawal, and also the limits of V-11:

- Facts that were made from the value also go.
- If the host refused the withdrawal with `sources-unknown`, each value from the earlier release goes, also if it has no relation to the withdrawn value. The person gives these values again if they are necessary.
- Work that ottam accepted before the withdrawal can still occur before it. A delivery or a request that left does not come back.
- A copy in a different store, a replica, a backup or the log of a database stays until its owner erases it.
- The store keeps the ID of each event and the name of the field. These show that an event occurred and that the field had a value.

The application MUST NOT say that each copy of the value is erased. It MUST NOT send `unknown_sources` before the person saw what goes and accepted it.

Example: a member of the library desk gives the branch `North` and the fine `4` in one form. The two fields have different fact types, and no outcome uses the fine. Event 1 has the two values, and its pass makes the effect `e1-1` of the kind `rank`. Its set has the two fields, because R-2 adds each new revision. Event 2 withdraws the branch, and the result of `e1-1` waits as event 3. The pass record of 1 has the branch in `from`, so the store erases the sequences 1 and 2. The fact of the branch goes, and `removed` has the branch with the revision `2`. The fine stays with the revision `1`. The effect `e1-1` goes, the operation makes the effect `e2-1`, and event 3 becomes a result with no value. Event 4 is the result of `e2-1`, and event 5 changes the fine to `5`. The replay gives `erased` for 1, `start` for 2, and `equal` for 3, 4 and 5.

## 20. Local observation of the host

**O-1.** A host MAY keep local diagnostics at the place of its store. The observer MUST use a clock with a monotonic measure of elapsed time. It MUST NOT use the time of an event as the start or end of this measure. A report has the version `1`, an ordered list of entries, and a count `discarded` of entries that the observer lost or removed since its start. Each entry has exactly three integer members: `stage`, `result` and `elapsed_ns`. There MUST NOT be a value, text, an ID, a hash, an absolute time, an error message or a destination in an entry. No part of the report is an input of the core, a receipt, a record of an effect or a proof of delivery. The observer of this section has no send operation.

| Stage | Code | Part that the host measures |
|---|---:|---|
| Queue | 1 | Intake and the write of an event |
| Admission | 2 | The admission gate, or one decision of the application at that gate if the host measures only that call |
| Commit | 3 | The transaction of the store for a pass or withdrawal |
| Rank | 4 | The call of vazhi |
| Calculation | 5 | The call of a local calculation |
| Effect | 6 | The attempt to do an effect, including its result or lack of a result |
| Replay | 7 | The replay of the records |
| Render | 8 | The call that applies a declared UI binding |
| Recovery | 9 | The search and recovery of an outstanding effect |

**O-2.** For each measured attempt the observer MUST first have the result `outstanding`. At the end of the attempt it MUST replace this result with exactly one terminal result, with the elapsed time since the start of the attempt. A second end of the same attempt MUST change nothing. It MUST use only the codes in this table. A successful write of `sent` alone gives no successful delivery result (F-4, F-9, T-7).

| Result | Code | Meaning |
|---|---:|---|
| Outstanding | 1 | The observer has no terminal result yet |
| OK | 2 | The named operation gave its successful result |
| Refused | 3 | The gate or operation refused its input |
| Timeout | 4 | The wait ended at its time limit |
| Aborted | 5 | The operation stopped or was cancelled before completion |
| Failed | 6 | The operation gave a known failure |
| Unknown | 7 | The outcome of the operation is uncertain |
| Recovered | 8 | Recovery of a prior attempt completed |
| Duplicate | 9 | The queue already had this event (E-5) |

The result of recovery of an effect can be `unknown`, also when the recovery operation succeeds. A replay with a difference or with unavailable inputs does not give an OK comparison. An observer MUST NOT change a refusal to OK, or use the result of a new attempt to complete an earlier outstanding attempt.

**O-3.** The observer MUST have a finite entry limit and a finite retention interval, set before use. Before each valid read or write of the report, it MUST remove each entry whose age since the start is at least that interval, also if it is outstanding. When the limit is reached it MUST remove the oldest entry before it adds the next one. The count of discarded entries MUST include these losses and saturate at its largest value. An end of an attempt whose entry is gone MUST change no entry. The report MUST show only entries within the interval. The report gives the age so far for an outstanding attempt. A report with discarded entries is incomplete. The observer is local to one process, and its entries and count end with that process. After a stop, the store and F-9, and not an earlier observation, give the host the evidence for recovery. If the observer has no report from the earlier process, the host cannot report its latency or its terminal result from that report.

**O-4.** The observer MUST be optional. The host MUST continue the same operation when the observer is disabled, is closed, has no space for an entry or loses an attempt. The observer MUST NOT call application code, make a write to the user store, do an effect, change the time of an event, or change a pass, its receipt or its replay. A closed observer MUST discard its report and MUST take no new entries. The host MUST make no extra effect call in order to make an observation. The use of the report for aggregate counts is a separate contract of stage 3 (#90).

Note: A host must document which of the stages and which part of each stage it measures. A local fixture can measure the host interface and the application calls without a browser or a model route. The first host records a local delivery request (T-7). Its result gives no evidence of actual delivery to a receiver.

## 21. Proof of an outcome

An admitted fact is a statement of the person. It proves that the person gave a value. It does not prove that a service did some work. In this section, the owner declares which proof each outcome needs. This section has the proofs `saved`, `decided` and `confirmed`. With the proof `confirmed`, an outcome can occur again, for example a new loan.

**Q-1.** The third form of the declaration has the marker `declaration/3`. It has the parts of the second form, and it MUST also have the members `services` (Q-3) and `views` (J-1). It MAY have the members `replies` (Z-1), `functions`, `passages` and `passage_sources` (CX-1), `destinations` (AG-1), `agreements` (AG-2) and `screen` (DG-9). Each rule of this specification for a declaration of the second form is also a rule for the third form, apart from the differences of this section and of the sections 22, 23, 25 and 29. Only `pass-3` and the operations that use its rules do a pass with the third form: `pass` and `pass-2` MUST refuse it with `unknown-format` (C-2, check 3). The results for the first form and for the second form do not change.

**Q-2.** In the third form, a need rule MUST be an object with exactly three members: `outcome`, `fields` and `proof`. It MAY also have the member `items` (S-4). `proof` MUST be an object with the members of the row of its `kind`, and no other:

| Kind | Members | The outcome is met when | `fields` of the rule |
|---|---|---|---|
| `saved` | `kind`, `period` | The state has an admitted fact for each field of the rule, and each test is true (S-1). | 1 or more, or 0 or more with `items` |
| `decided` | `kind`, `period`, `calculation` | A calculation of the application gave the decision `met` for the current facts (Q-14). | None, and no member `items`. The calculation has its own fields. |
| `confirmed` | `kind`, `period`, `service` | A service confirmed the work (Q-4). | 0 or more. They are the statement of the person. |

`period` MUST be the string `once` or, only with the proof `confirmed`, the string `repeated`. With `once`, one proof is sufficient for all time. With `repeated`, one proof is sufficient until the application starts a new period (Q-17). `service` MUST be the ID of a service of Q-3, and `calculation` MUST be the ID of a calculation of M-1. There is no default: a rule with no proof and a proof with no period are refused with `invalid-shape`. A different `kind` or `period` is refused with `unknown-kind`. For an unknown kind, the shape check reads only that `kind` and `period` are strings.

**Q-3.** `services` MUST be an array of services. It can be empty. A service MUST be an object with exactly two members: `id`, an ID, and `fields`, an array of 1 or more field paths: the facts that the service gets. A service that gets items also has the member `lists` (Q-19). Two services MUST NOT have the same ID, and a path MUST NOT be in one array `fields` two times.

**Q-4.** An outcome with the proof `confirmed` has one of these statuses. The first row that applies gives the status. The entry of an outcome is the entry of Q-5 with the ID of the outcome and with the service of its rule.

| Order | Status | The status applies when |
|---|---|---|
| 1 | `proved` | The entry of the outcome has the status `proved`. |
| 2 | `waiting` | The entry of the outcome has the status `waiting`: a request has no result. |
| 3 | `uncertain` | The entry of the outcome has the status `uncertain`: the wait ended, and it is not known if the service did the work. |
| 4 | `reported` | The rule has one field or one test (S-4) or more, the state has an admitted fact for each field, and each test is true. |
| 5 | `open` | In each other case. |

The need is `met` only with the status `proved`. A statement of the person, a text of a model, a confirmation of A-9 and the end of a task MUST NOT make it `met`. A later change or removal of a fact does not change a proof, because the service did the work. A withdrawal can remove it (Q-12).

**Q-5.** An entry of the member `proofs` of the state MUST be an object with these members, and no other:

| Member | Value | Present |
|---|---|---|
| `outcome`, `service` | The ID of the outcome and the ID of the service. Two entries MUST NOT have the same pair. | Always |
| `status` | `waiting`, `uncertain` or `proved` | Always |
| `key` | The request key (Q-7), an ID in the form of F-3 | Always |
| `effect` | The ID of the last `service` effect for this entry | Always |
| `declaration` | The digest of the declaration of the pass that made that effect | Always |
| `reference` | The reference that the service gave, an ID | Only with the status `proved` |

Each entry with the status `waiting` has one `service` effect with the state `pending` or `sent`, and each such effect has one such entry. The two have the same outcome, service, key, effect ID and declaration. A state for which this is not true does not have the shape of P-6, and the core MUST refuse it with `invalid-state`. Only a `state/2` can have an effect of the kind `service`, the member `proofs` or the member `unavailable` of Q-10.

An entry stays in the state after a change of the declaration, also when the new declaration has no such outcome or service. Then it has no effect. If a later declaration has the two again, the entry applies again. Thus a change of the declaration loses no key and no proof. The application possibly does not accept a proof of an earlier declaration. Then it gives the service a new ID.

**Q-6.** For an action for a step, `rule` is the need rule of the outcome that the step meets in the graph. If `rule` has the proof `confirmed`, the pass MUST do these checks after the check 2 of U-2 and before its check 3:

| Order | Check | Code |
|---|---|---|
| 1 | The status of the outcome is not `waiting`. | `proof-pending` |
| 2 | The state has a fact for each field of the service. | `service-input-missing` |
| 3 | The person confirmed each list that the service needs as a complete list (Q-20). | `service-list-not-complete` |

If the action is accepted, the pass MUST make one effect of the kind `service`, after the start of the instance and before its script call. Its member `task` is the ID of that instance. The entry of the outcome gets the status `waiting`, the ID of the effect and the digest of the declaration. No other event makes such an effect. Thus a script, a timer, a model and the end of a wait never send a request: each one needs an accepted action of a person.

**Q-7.** The request of a `service` effect MUST be an object with exactly five members, and with the member `lists` for a service with lists (Q-20): `service` and `outcome`, the two IDs, `period`, the period of the proof, `key`, the request key, and `inputs`, an array with one object for each field of the service, with exactly the members `field`, `revision` and `value`, in the byte order of the paths. If the entry of the outcome has the status `uncertain`, the key MUST be the key of that entry. In each other case, the key is the ID of the effect. Thus the service can find that two requests ask for the same work. The inputs of the two requests can be different, because a fact can change between them. The key, and not the inputs, tells the service that the work is the same.

**Q-8.** The host does a `service` effect as a call of the registered service with the request as its input. It writes `sent` first (F-4). The result MUST be one of these objects:

| Result | Meaning |
|---|---|
| `{"service": "confirmed", "key": K, "reference": R}` | The service did the work of the request with the key `K`, now or earlier. `R` is its reference, an ID. |
| `{"service": "refused", "key": K, "code": C}` | The service did not do the work of the request with the key `K`, and it will not do it later. `C` is an ID that the service selects. |
| `{"service": "unknown"}` | It is not known if the service did the work. |

If the service gives no answer, an error or an answer that does not have the form of a row, the host MUST put the result `{"service": "unknown"}` in the queue. The host does not compare the key: that is a check of the pass (Q-9). It MUST NOT put a text of an error in the event. In the cases of F-9 and F-10, the host MUST NOT do the call, and the result is `{"service": "unknown"}`. The object `{"call": "none"}` is not a result of this kind.

These are duties of the application:

- For one key, a service MUST do the work one time maximum, and it MUST give the same answer to each later request with that key.
- A key is different only from the other keys of one user. A service for more than one user MUST use the key together with its own name of the store of that user.
- A service MUST end its wait for an answer with a time limit, because the loop of the user waits for the call.
- The service MUST NOT put a value of a user in a reference or in a code.

A service of this form operates on the same machine as the host. It MUST NOT send data of a user through a network connection, because the disclosure gate of this form has no request of a service (section 30).

**Q-9.** For check 4 of F-7, the result of a `service` effect MUST be an object of Q-8. After the checks of F-7, the pass MUST check that `key` of a `confirmed` or a `refused` result is the key of the request. Then it applies the row of the result:

| Result | Effect | Entry of the outcome | Event for the task |
|---|---|---|---|
| The check 3 or 4 of F-7 fails | `failed`, with the code of F-7 | `uncertain` | No |
| The key is different | `failed` with `proof-mismatch` | `uncertain` | No |
| `confirmed` | `done` | `proved`, with the reference | Yes |
| `refused` | `failed` with `service-refused` | The pass removes the entry. | Yes |
| `unknown` | `failed` with `service-unknown` | `uncertain` | Yes |

`codes` of the pass record gets the code of a failed effect. For "Yes", the pass gives the event to the task of the effect record by K-6, after the change of the entry. For "No", if that instance is `active`, its status becomes `terminated` with no script call. Thus the person can do the action again. A script that keeps its instance `active` after the result blocks a new action for the step (U-2), until the script ends the instance. The status that a script gives changes no entry.

The state has the entry with the status `waiting` for each `service` effect that is `sent`, because only the result of that effect and a withdrawal change it. A second copy of a result changes nothing (E-5, F-7).

**Q-19.** A service can get the items of a fact type (A-27), for example to register each borrower of a card. A service MAY have the member `lists`, an array of 1 or more lists with the form and the rules of M-11. `complete` tells when an action can send the request:

- `yes`: only when the person confirmed that the list is complete (A-31). Use it for each work that is wrong when an item is not there.
- `no`: also with a list that has no confirmation. The request tells which of the two it is.

There is no default for `complete`. `fields` of a service with lists can be empty. For the limit of 64 fields in C-4, a list counts as M-11 says.

**Q-20.** A service with lists also gets the fact of each field of each list for each item of the type that the state has. These rules add to Q-6 and Q-7:

- Check 2 of Q-6 also needs each of these facts. An item with an unknown answer has no fact, so the action is refused with `service-input-missing`. A service that can do its work with no value for a field does not name that field.
- Check 3 of Q-6 applies to each list with `complete` `yes`. A service with no such list passes it.
- Each of these facts is in `inputs` of the request with its path of A-27, in the byte order of all the paths. `inputs` can be empty.
- The request has one more member, `lists`, with the form of M-12. It is the last member.

A `service` request is in the correct form only when each path of an item in it has its item in `lists`. For F-5, the request agrees with the service when `lists` has the types of the service, each list with `complete` `yes` in the service has `yes` in the request, and the paths of `inputs` are the fields of the service and each field of each list for each item in `lists`.

A later change of the items does not change a proof (Q-4): the service did the work for the items in the request. An owner whose proof must end with such a change uses the period `repeated`, and the application gives the event of Q-17. A second request with the key of the first one can have different items (Q-7). The service does the work one time maximum for the key (Q-8), so its answer can be about the items of the first request.

The service MUST NOT use the order of the items as a value of the person, because it tells nothing (A-27). The ID of an item stays the same for the life of the store, and no other item of that store gets it. Thus a service can use it to name its own record of the item, together with its name of the store of that user.

Example: the library desk has the service `renewals` with `"fields": ["member.card_number"]` and `"lists": [{"type": "borrower", "fields": ["name"], "complete": "yes"}]`. The card has the borrower `b1`, and the person did not confirm the list. The action for the step `renew-loan` is refused with `service-list-not-complete`, and the application asks if the list is complete. After the confirmation, the request has these members:

```json
"inputs": [{"field": "borrower.b1.name", "revision": "1", "value": "Ada"},
           {"field": "member.card_number", "revision": "1", "value": "LIB0042"}],
"lists": [{"type": "borrower", "complete": "yes", "items": ["borrower.b1"]}]
```

**Q-10.** A pass that changes an entry of `proofs` MUST make one effect of the kind `rank` (R-2), after the effects of its script calls and before the effects of M-4. In a pass with a declaration of the third form, a vazhi `rank` request MUST also have the member `unavailable` when the list of this rule is not empty: the ID of each step that meets an outcome with the status `waiting`, in byte order. Thus the ranked list has no step that Q-6 refuses for that reason. With the status `uncertain`, the step is in the request as each other step. For R-9, `unavailable` of the receipt MUST be equal to this member, or be an empty array when the request does not have it.

**Q-11.** The record of a pass with a declaration of the third form MUST have the member `proofs`: an array with one object for each need rule with the proof `confirmed` or `decided`, in the byte order of the outcomes. It gives the values after the pass. For the proof `decided`, an object MUST have exactly the members `outcome`, `calculation` and `status` (Q-14). For the proof `confirmed`, it MUST have the members `outcome` and `status` (Q-4). With the status `proved`, `waiting` or `uncertain`, it also has the other members of the entry (Q-5). No other record has this member. Its place in the order of Y-7 is directly after `calculations`. An outcome with the proof `saved` needs no object: `needs` names it, and `facts` has the revisions.

**Q-12.** The sources of section 18 have these additions:

- `sources` of the state has the member `proofs`, an array with one set for each entry of `proofs`, in the same order, only when the state has `proofs`.
- The set of a `service` effect is the union of the sets of the facts in its request and, when Q-7 uses the key of an entry, of the set of that entry. The entry gets the set of the effect.
- The set of an outcome that is met by the proof `confirmed` is the set of its entry.
- The set of a `rank` effect also has the set of each entry that gives a step to `unavailable`, and the set of the event in the pass of the result of a `service` effect.
- `from` of the record also has the set of each entry that the member `proofs` of the record shows.
- In step 2 of G-5, the withdrawal also removes each affected entry of `proofs`. The `rank` effect of step 4 obeys Q-10.

A withdrawal of a value that a service got thus removes the proof and the key. The service keeps its work and its own records. After that, a new action gets a new key, and the service can do the work a second time. An application that offers a withdrawal MUST tell the person this limit before the withdrawal, together with the limits of G-12.

**Q-13.** The operation `start` also takes `services`, the array of the names of the services that the application registered. In the JSON form of `start`, it is a JSON text that N-1 permits, and its top value is an array of strings. A start with no input `services` has an empty array. After the checks of H-6, the core MUST check this shape. If `services` does not have it, the start is refused with `invalid-services`. Then `services` MUST have the ID of each service of the declaration. If one is absent, the start is refused with `service-missing` and a subject of the kind `service`: the smallest absent ID in byte order. Each refusal has the input `services`. After a refusal, the host MUST NOT start the loop.

**Q-14.** A proof of the kind `decided` names a calculation of M-1. That calculation MUST have a result of the type `choice`, and its `range` MUST have exactly the two values `met` and `not-met`, in one of the two orders. The need rule MUST have an empty array `fields`, because the calculation names what it reads. Two rules can name the same calculation. An outcome with this proof has the status `proved` when its calculation entry obeys each of these conditions, and the status `open` in each other case:

- `status` is `current`, and `value` is `met`;
- `declaration` is the digest of the declaration of the pass;
- the fields and the revisions of `inputs` are the fields and the revisions of the current facts of the calculation;
- for a calculation with lists, `lists` is the array of M-12 for the state.

The need is `met` only with the status `proved`. Thus a change or a removal of an input opens the outcome in the same pass, before the new decision is there. A missing fact, a failed calculation and a calculation that waits never meet the need. A new activation opens the outcome until the calculation gives its decision again. A proposal, a mark of M-7 and a statement of the person do not change the status.

The decision says that the facts are sufficient for the outcome. It does not say that a service did some work: for that, the owner uses the proof `confirmed`. An action for a step of an outcome with the proof `decided` makes no effect of the kind `service`, and its step is not in `unavailable` of Q-10.

**Q-15.** A calculation that a proof of the kind `decided` names is a decision calculation. A pass MUST make one effect of the kind `rank` (R-2), after its script calls and before the effects of M-4, when it has not made one and one of these conditions is true:

- The pass gave the entry of a decision calculation the status `current` or `failed` (M-6).
- M-4 selects a decision calculation in the pass. For this condition, the core looks at the selection of M-4 before it makes the `rank` effect.

Thus each decision gives a new ranked list, also when it does not change `met`. The presence of the effect then tells nothing about the decision. A result that M-6 discards makes no such effect.

**Q-16.** The sources of section 18 have these additions for the proof `decided`:

- The set of an outcome with this proof is the set `result` of its calculation entry. A rule of section 18 that takes the sets of the outcomes that are met MUST also take this set when the outcome is not met, because the absence of the outcome tells the decision.
- The set of the `rank` effect of Q-15 also has the set of the event.
- The set of a `service` effect also has the set `result` of the entry of each decision calculation, because vazhi accepted the action with these decisions. The entry of `proofs` gets the set of the effect (Q-12).

A withdrawal of a value that the calculation read removes the decision (G-5), so the outcome is open in the new state. The `rank` effect of the withdrawal does not have it in `met`. The withdrawal also removes each entry of `proofs` that has this value in its set. The limit at the end of Q-12 applies.

**Q-17.** An event of the kind `period` starts a new period for one outcome. The third form adds this kind to D-8. The members of `data` are `outcome`, the ID of the outcome, and `proof`, the key of its current proof (Q-5). The application decides when a period ends: ottam reads no date and no calendar. The key tells which work the period had. Thus two loans of one person are different, because each one has its own key. A second copy of the event, or a late event, names a proof that is not there, so it cannot end the new period.

**Q-18.** The pass of an event of the kind `period` MUST do these checks in this order:

| Order | Check | Code |
|---|---|---|
| 1 | The declaration has a rule with this outcome, with the proof `confirmed` and with the period `repeated`. | `period-not-possible` |
| 2 | The entry of the outcome has the status `proved`, and its `key` is `proof`. | `period-not-current` |

Thus the event cannot end a wait, and it cannot remove the key of a request with an unknown result. If each check passes, the pass MUST remove the entry from `proofs`. The outcome is not met, and the next accepted action makes a request with a new key. Q-10 applies, so the pass makes one `rank` effect. Then the event goes to the listeners of its type. If a check fails, the pass changes only the sequence, no listener gets the event, and the pass makes no `rank` effect of Q-10.

The facts do not change. A fact that the person gave as a statement in the earlier period gives the status `reported` (Q-4), which does not meet the need. The application can remove that fact with a group (E-7).

The record of the pass MUST have the member `period`, an object with the members `outcome` and `proof` of the event and `result`, `accepted` or `refused`. A refused event also has `code`. No other record has this member. Its place in the order of Y-7 is directly after `proofs`. The records of the earlier period stay, with the key and the reference of the earlier proof (Q-11).

Example: the library desk has the period `repeated` for the outcome `loan-renewed`. The service `renewals` confirmed the renewal with the key `e4-1`. Later, the person borrows a different book. The application gives the event `{"outcome": "loan-renewed", "proof": "e4-1"}`. The outcome is open again, and the step `renew-loan` is in the ranked list again.

Example: at the library desk, the outcome `loan-renewed` has the field `loan.renewed_until` and the proof `{"kind": "confirmed", "period": "once", "service": "renewals"}`. The member writes "I renewed my book until 2027-01-20", and the application offers that date. The fact is admitted, the status is `reported`, and the step `renew-loan` stays in the list.

The member then selects `renew-loan` in the event with the sequence 4. The pass makes the effect `e4-1` with the key `e4-1`. The status is `waiting`, and the list has no step `renew-loan`. A second press gets `proof-pending`. The service answers `{"service": "confirmed", "key": "e4-1", "reference": "r-204"}`. The status is `proved`, and `loan-renewed` is met.

Example: the process of the host stops during the call. After the start, the result is `{"service": "unknown"}`, and the status is `uncertain`. The host sends nothing. The member presses the step again in the event with the sequence 9. The new effect `e9-1` has the key `e4-1`. The service did the work before, so it answers with the reference `r-204` and does not renew the loan a second time.

Example: the library desk decides if a person is a member. The outcome `member-known` has an empty array `fields` and the proof `{"kind": "decided", "period": "once", "calculation": "membership"}`. The calculation `membership` reads the card number and the branch. The person gives the two values in the event with the sequence 1. The pass makes the rank effect `e1-1` with an empty `met` and the effect `e1-2` for the calculation. The result `met` comes in the event with the sequence 2. Now the outcome is met, and the pass makes the rank effect `e2-1`. Later the person corrects the branch. The outcome is open again in that pass, until the calculation gives its new decision.

## 22. Link between the facts and the UI

A component of a page shows a fact only through a declared binding, and each edit of a value goes through the admission gate (constitution, principle 11). In this section, the owner declares which fields each view shows and which of them the person can edit there. The section does not name a UI kit. The layout, the labels and the texts stay with the application.

**J-1.** `views` of the third form MUST be an array of views. It can be empty. A view MUST be an object with exactly two members: `id`, an ID, and `bindings`, an array of 1 or more bindings. It MAY also have the member `lists` (J-9), and then `bindings` can be an empty array. A binding MUST be an object with exactly two members: `field`, a field path, and `edit`, the string `yes` or `no`. There is no default for `edit`. Two views MUST NOT have the same ID, and a path MUST NOT be in one array `bindings` two times. Thus the view and the path name one binding. The same field can have a binding in two views, with a different `edit`. A field with `edit` `yes` MUST have `user` in its `sources`, because the gate refuses each edit of a different field (A-17).

**J-2.** A binding is for a field. It is not for a calculation, an outcome, a task or a proof: the application shows these from the state, by the rules of their sections. A binding gives no permission to a model: a model proposes a value by A-2.

**J-3.** The operation `view` gives the values that a view shows. It is a pure function of these inputs: `declaration`, `graph` and `table`, `state`, and `view`, the bytes of the ID of a view. The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The code of C-2 |
| 2 | The state has the shape of P-6. | `state` | `invalid-state` |
| 3 | The declaration has a view with this ID, byte for byte. | `view` | `unknown-view` |

The operation accepts each state that `pass-3` accepts. A declaration of the first form or of the second form has no view, so it gets `unknown-view`. The operation changes nothing and makes no record.

**J-4.** The result of `view` MUST be `ok` with exactly these members: `status`, `view`, the ID of the view, `sequence`, the sequence of the state, and `bindings`, an array with one object for each binding, in the order of the declaration. For a view with `lists`, the result also has the member `lists` (J-10). An object of `bindings` MUST have these members, and no other:

| Member | Value | Present |
|---|---|---|
| `field`, `edit` | The values of the binding | Always |
| `value`, `source` | The value of the fact and its source (A-11) | Only when the field has a fact |
| `answer` | The string `unknown`: the person said that they do not know the value (A-25). | Only when the field has an unknown answer |
| `revision` | The revision of the field (A-17). | Always |
| `proposals` | The open proposals for the field, in the order of A-13. Each one is an object with exactly the members `event`, `proposal`, the ID of the proposal, and `value`. The array can be empty. | Always |

A binding with no `value` has no admitted value. The application MUST show it as not given, or with `answer` as an answer "I do not know". It MUST NOT show a default, the value of a proposal or an earlier value as the fact. An application that shows a proposal MUST show that the person did not confirm it. The result has no value of a field with no binding in the view and in its lists.

Of two results for one user, the result with the larger `sequence` is newer. A page MUST NOT replace a newer result with an older one.

**J-5.** An edit is what a person changed in one view. It MUST be an object with exactly three members:

- `view`, the ID of the view;
- `changes`, an array of 1 to 1,024 objects, each with exactly the members `field`, `expected_revision`, and `value`, a string, `remove`, the string `yes`, or `unknown`, the string `yes`. An object can also be a change of an item (A-28) or of a list (A-31), with the members of that clause and no `id` and no `source`;
- `checks`, an array of 0 to 1,024 objects, each with exactly the members `field` and `expected_revision`: the fields that the person read for the edit and did not change (E-7).

`view` is an ID, `field` is a field path of N-3 or of A-27, and `expected_revision` is a count. A path MUST NOT occur two times in the two arrays together, and the rules of E-7 for two changes of one item or of one list apply. `expected_revision` MUST be the revision that the view had when the person started the edit of that field. A page that gets a newer result during an edit MUST NOT change it. Thus the gate can find that the value changed after the person saw it.

**J-6.** The operation `edit` changes an edit into the data of a submission. It is a pure function of the inputs `declaration`, `graph`, `table` and `edit`, a JSON text. The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The code of C-2 |
| 2 | `edit` has 1,048,576 bytes maximum. The core does this check before it reads the JSON. | `edit` | `file-too-large` |
| 3 | `edit` is JSON that N-1 permits, and it has the shape of J-5. | `edit` | `invalid-edit` |
| 4 | The declaration has the view. | `edit` | `unknown-view` |
| 5 | The view has a binding for each field of `changes` and of `checks`. For a field of an item, a list of the view has the type and the field name. For a change of an item or of a list, the view has a list with the type. | `edit` | `unknown-binding` |
| 6 | The binding of each field of `changes` has `edit` `yes`. For a change of an item or of a list, the list of the type has `edit` `yes`. | `edit` | `binding-read-only` |

The subject of the checks 5 and 6 is the field, with the kind `field`. If a check fails for two fields or more, the subject is the smallest path in byte order. If it fails for no field, the subject is the smallest ID of a type of an item or of a list for which it fails, with the kind `fact-type`.

**J-7.** The result of `edit` MUST be `ok` with exactly the members `status`, `view` and `data`. `data` is a group of E-7: `group` has one change for each entry of `changes`, in the same order, and `checks` is the array `checks` of the edit. A change has the ID `p1` for the first entry, `p2` for the second entry and so on, the source `user`, and the members of the entry. The core MUST NOT change a value.

The operation admits nothing. It does not read the state, and it does not check the type or the range of a value, or if the field permits an unknown answer. It also does not check if the state has an item, or if a list is the present list. The application puts `data` in an event of a submission type, and the gate decides by A-17 to A-20. Thus all changes of an edit are admitted or none. A page that saves each field separately makes one edit for each field.

**J-8.** These are duties of the application:

- Each component that shows a fact MUST get it from a result of `view`, and each edit of a component MUST go through `edit`.
- A component MUST show an edit as saved only after the pass record gives the result `admitted` for it. Before that, the edit is a draft, and the page MUST NOT show it as the fact.
- After a refusal, the page MUST keep the text of the person and show the reason. After `stale-edit`, it MUST also show the new value of the fact before the person sends the edit again.
- A confirmation of a proposal is an entry of `confirms` (E-6) with `event` and `proposal` of the result of `view`. It MUST come from an action of the person.
- A draft can have information about a user. The application MUST NOT write it to a store outside the store of the user. After a withdrawal, each page MUST remove the earlier results of `view` and the drafts of that field.
- A component that asks if a list is complete MUST show each item of that list in the result of `view`, and the edit MUST name these items in `items` (A-31). A page that gets a newer result MUST NOT change `items` of an answer that the person gave before it.
- After `item-removed` or `unknown-item`, the page MUST NOT send the value for a different item.

Example: the library desk declares one view for the member. The member can edit the card number and the branch, and can read the title of the reservation:

```json
{"views": [{"id": "member-card", "bindings": [
  {"field": "member.card_number", "edit": "yes"},
  {"field": "member.branch", "edit": "yes"},
  {"field": "reservation.title", "edit": "no"}]}]}
```

The member gave the card number. A model proposed the branch `South` in the event `chat-3`. The result of `view` is:

```json
{"status": "ok", "view": "member-card", "sequence": "4", "bindings": [
  {"field": "member.card_number", "edit": "yes", "value": "LIB0042", "source": "user", "revision": "1", "proposals": []},
  {"field": "member.branch", "edit": "yes", "revision": "0", "proposals": [{"event": "chat-3", "proposal": "p1", "value": "South"}]},
  {"field": "reservation.title", "edit": "no", "revision": "0", "proposals": []}]}
```

The member selects `North`. The edit and its result are:

```json
{"view": "member-card", "changes": [{"field": "member.branch", "expected_revision": "0", "value": "North"}], "checks": []}
```

```json
{"status": "ok", "view": "member-card", "data": {
  "group": [{"id": "p1", "field": "member.branch", "source": "user", "expected_revision": "0", "value": "North"}], "checks": []}}
```

An edit of `reservation.title` in this view is refused with `binding-read-only`.

**J-9.** A view shows the items of a fact type (A-27) with the member `lists`: an array of 1 or more lists. A list MUST be an object with exactly three members:

- `type`, the ID of a fact type with items;
- `edit`, the string `yes` or `no`: if the person can add an item, remove an item, confirm the list and take the confirmation back in this view;
- `fields`, an array of 1 or more objects, each with exactly the members `field`, a field name, and `edit`, the string `yes` or `no`: the fields of each item that the view shows, and if the person can edit them there.

There is no default for the two members `edit`. They are independent: a view can permit the correction of a value and not the removal of an item. Two lists of one view MUST NOT have the same type, and a list MUST NOT have a field two times. If the declaration does not have the type with items, check 17 of C-2 refuses the fields of the list with `unknown-field`. A field with `edit` `yes` MUST have `user` in its `sources`, as in J-1. A binding of J-1 cannot name a field of an item, because the declaration does not know the items.

**J-10.** The member `lists` of the result of `view` MUST have one object for each list of the view, in the order of the declaration. An object MUST have exactly these members:

| Member | Value |
|---|---|
| `type`, `edit` | The values of the list |
| `complete` | The string `yes` when the person confirmed the list as complete (A-31). In each other case, the string `no`. |
| `items` | One object for each item of the type in the state, in the byte order of the addresses, with exactly the members `item`, the address, and `bindings`. The array can be empty. |

`bindings` of an item has one object for each field of the list, in the order of the declaration, with the members of J-4. Its `field` is the path of A-27. An item with no value is also in the result, because the person added it.

The order of the items tells nothing about the time when the person added them. The result does not have a removed item. An empty array with `complete` `no` says that the person gave no item until now. It does not say that there is none, and the application MUST NOT tell the person that there is none.

Example: a view for the borrowers of the card.

```json
{"id": "borrowers", "bindings": [], "lists": [
  {"type": "borrower", "edit": "yes", "fields": [{"field": "name", "edit": "yes"}, {"field": "birth_year", "edit": "yes"}]}]}
```

The card has the borrower `b1`, with a name and no birth year. The result of `view` is:

```json
{"status": "ok", "view": "borrowers", "sequence": "2", "bindings": [], "lists": [
  {"type": "borrower", "edit": "yes", "complete": "no", "items": [
    {"item": "borrower.b1", "bindings": [
      {"field": "borrower.b1.name", "edit": "yes", "value": "Ada", "source": "user", "revision": "1", "proposals": []},
      {"field": "borrower.b1.birth_year", "edit": "yes", "revision": "0", "proposals": []}]}]}]}
```

The person gives the birth year and says that the list is complete:

```json
{"view": "borrowers", "changes": [
  {"field": "borrower.b1.birth_year", "expected_revision": "0", "value": "1990"},
  {"list": "borrower", "complete": "yes", "items": ["borrower.b1"]}], "checks": []}
```

## 23. Plan of a reply

The ranked list says which steps are best. It does not say what the person sees next. In this section, the application gives one plan for each reply, and ottam checks it and makes its text. Each text is a text of the declaration. No model writes or selects a text in this section. An application that uses only this section is complete: it has no model call.

**Z-1.** The third form MAY have the member `replies`, an array of reply texts. If the declaration does not have it, it has no reply text. A reply text MUST be an object with the members `id`, an ID, `kind`, and `text` (Z-2). A text of the kind `request` or `reason` MUST also have the members `step`, the ID of a step of the graph, and `ask`, an array with 0 or 1 field path. A text of a different kind MUST NOT have these two members. Two reply texts MUST NOT have the same ID. For an unknown kind, the shape check reads only the members `id`, `kind` and `text`.

| Kind | Use |
|---|---|
| `answer` | A part: the answer to a question of the person |
| `correction` | A part: a value that changed |
| `saved` | A part: a value that the state has now |
| `clarification` | A part: a question about what the person means |
| `request` | A part: the question or the offer for the step of the card |
| `reason` | The card: why the step is useful to the person |

**Z-2.** `text` MUST be an array of 1 or more entries. An entry MUST be an object with exactly one member: `words`, a string with 1 byte or more, `field`, a field path, `items` or `count` (Z-10). An entry with `field`, `items` or `count` is a slot. The field of a slot with `field` MUST NOT have the type `item`, because its value is an ID and not a word for the person (A-32). A text of the kind `correction` or `saved` MUST have a slot. Thus it can only tell a value that the state has. The field of `ask` MUST be a field that the step needs: a field of the need rule of the outcome that the step meets, a field of the service of that rule, or a field of the calculation of that rule.

**Z-3.** An event of the kind `reply` gives the plan of one reply. The third form adds this kind to D-8. The members of `data` are:

- `after`, the sequence of the state from which the application made the plan;
- `parts`, the IDs of the texts of the reply, in the order in which the person sees them;
- `card`, the ID of one text of the kind `reason`, or an empty array for a reply with no step.

A plan with no part and no card is a plan with no reply, for example after the person stops. The application makes the plan. It decides which step of the list it offers, and it can offer no step when the list has one. It does not change the list, and the plan does not use the vazhi `suggest` operation.

**Z-4.** The pass of a reply MUST do these checks in this order, with the state before the pass. The first check that fails refuses the plan and gives the code.

| Order | Check | Code |
|---|---|---|
| 1 | `after` is the sequence of the state. With a card, also: no `rank` effect of the state has a larger sequence than the effect of `router`, or than 0 if the state has no `router` (R-5). | `stale-reply` |
| 2 | The declaration has each text of `parts` and of `card`. | `unknown-text` |
| 3 | The text of `card` has the kind `reason`, and no text of `parts` has it. No text is in `parts` two times. Only the last part can have the kind `clarification` or `request`. With a `request`, the plan has a card, and `step` and `ask` of the two texts are equal. | `invalid-reply-plan` |
| 4 | The state has a fact for the field of each slot with `field`, and for the field of each slot with `items` for each item of the type. | `missing-reply-value` |
| 5 | The state has an item of the type of each slot with `items`. | `reply-list-empty` |
| 6 | The state has the confirmation (A-31) of the list of each slot with `complete` `yes`. | `reply-list-not-complete` |
| 7 | With a card: the step is in `list` of `router` (R-7). | `not-in-list` |
| 8 | With a card: the score of the step in that list is larger than 0. | `score-not-positive` |
| 9 | With a card: the task of the step has no `active` instance. | `task-active` |
| 10 | With a card: the state has no fact for the field of `ask`. | `field-known` |
| 11 | The texts of the plan, each with the values of Z-7, have 16,384 bytes together maximum. | `reply-too-long` |

Thus a reply has one question maximum, and the question is its last part.

**Z-5.** If each check passes, the plan is accepted, and the pass gives the event to the listeners of its type (P-10). The checks change no state and make no effect. A refused plan gives no part of a reply: the application MUST NOT show some of its texts, because a correction that is not shown can change the meaning.

The record of the pass MUST have the member `reply`, an object with the members `parts` and `card` of the event and `result`, `accepted` or `refused`. A refused plan also has `code`. No other record has this member. Its place in the order of Y-7 is directly after `proofs` and the member `period` of Q-18. The record has no text and no value: the IDs, the declaration and the revisions in `facts` give the exact text again. For a slot with `items` or `count`, the state of a replay also gives the items. It shows that ottam accepted the plan. It does not show that the person saw it.

**Z-6.** The operation `reply` gives the text of the last reply. It is a pure function of the inputs `declaration`, `graph`, `table`, `state` and `event`, an event of the queue with its envelope. The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The code of C-2 |
| 2 | The state has the shape of P-6. It can be each state that `pass-3` accepts. | `state` | `invalid-state` |
| 3 | The event has the shape of E-1 and the shape of its kind (E-6). | `event` | `invalid-event` |
| 4 | The sequence of the event is the sequence of the state. | `event` | `out-of-order` |
| 5 | The event has the kind `reply`, `after` is the sequence of the event minus 1, and the plan passes the checks of Z-4 with this state, apart from the comparison of `after`. | `event` | `no-reply` |

Thus a reply is current only until the next event: a new message, an edit, a stop and a withdrawal each end it. The application then makes a new plan. A listener can also end it: when its task starts for the step of the card, or when its effect gives a result event.

**Z-7.** The result of `reply` MUST be `ok` with exactly these members: `status`, `reply`, the ID of the event, `sequence`, the sequence of the state, `parts`, and `card` only when the plan has a card. `parts` has one object for each part, in the order of the plan, with exactly the members `id`, `kind` and `text`. `card` is an object with exactly the members `id`, `step`, `ask` and `text`. `text` is a string: each `words` and each value of a slot, in the order of the entries, with nothing between them. The value of a slot with `field` is the value of the fact, with no change. Z-10 gives the value of the two other slots. The result has no score and no other step.

**Z-8.** A withdrawal erases the event and the record of a reply when the state before its pass had the field in a set (V-5, G-6).

**Z-9.** These are duties of the application:

- It MUST get the reply from the operation `reply`, from `model-output` (MT-7) or from `display` (DS-7), immediately before it shows it, and it MUST show the parts and the card of one result together. After `no-reply`, it MUST NOT show an earlier result as new.
- It MUST NOT show a score, and it MUST NOT give a score as a reason.
- It MUST NOT offer a step that the person refused or paused. Ottam does not know these states in this form.
- It MUST show a text as plain text, because a value of a person is in it.
- It MUST NOT put a value of a user in the ID of a reply text.
- A person MUST accept the texts with the declaration. Ottam checks the values of the slots. It cannot check that the words are true.

**Z-10.** A reply text can show the items of a fact type (A-27), for example the name of each borrower of a card. A slot MAY have the member `items` or `count` in place of `field`.

`items` MUST be an object with exactly these members. There is no default.

| Member | Value |
|---|---|
| `type` | The ID of a fact type with items |
| `field` | A field name of that type |
| `complete` | The string `yes` or `no` |
| `between` | The text between two values, a string with 1 byte or more, for example `", "` |
| `last` | The text between the last two values, a string with 1 byte or more, for example `" and "` |

`count` MUST be an object with exactly the members `type` and `complete`, with the same values.

- The value of a slot with `items` is the value of the field of each item of the type in the state, with no change, in the byte order of the addresses. `last` is between the last two values, and `between` is between each other two. Thus one item gives only its value, and two items have only `last` between them.
- The value of a slot with `count` is the number of the items of the type in the state, as a count (N-5). It is `0` for no item. An item with no value counts.
- `complete` with the value `yes` needs the confirmation of the list (A-31). Use it for each text that says that the list is all there is. With `no`, the plan also passes with a list that has no confirmation. Use it for example for the question if the list is complete.

A slot with `items` has no text for an empty list, and the core MUST refuse the plan. The application then selects a different reply text, for example one that says that the card has no borrower. The core MUST NOT leave out an item with no value: the plan gets `missing-reply-value`. An unknown answer is not a value.

Two slots with `items` of one text MUST NOT have the same type and the same field, and two slots with `count` of one text MUST NOT have the same type. Thus a slot of a model text (MT-4) names one of them. The same type can be in slots of the two kinds and in slots with different fields.

**Z-11.** These are duties of the application:

- The words near a slot with `count` MUST be correct for each number. Ottam does not change "borrowers" to "borrower" for the number 1.
- The order of the items tells nothing (A-27). The words MUST NOT say that it does, for example with "first".
- A value can have the characters of `between` or `last`. An application that must show each value apart uses a view (J-9).

Example: the library desk declares these reply texts.

```json
{"replies": [
  {"id": "north-hours", "kind": "answer", "text": [{"words": "North closes at 18:00."}]},
  {"id": "branch-changed", "kind": "correction", "text": [{"words": "I changed the branch to "}, {"field": "member.branch"}, {"words": "."}]},
  {"id": "title-request", "kind": "request", "step": "reserve-book", "ask": ["reservation.title"],
   "text": [{"words": "Which book do you want?"}]},
  {"id": "title-reason", "kind": "reason", "step": "reserve-book", "ask": ["reservation.title"],
   "text": [{"words": "The title tells the library which book to keep for you."}]}]}
```

The member writes "Use North. When do you close?". The application offers the branch, and the gate admits it. After the ranked list, the state has the sequence 4. The application sends the plan:

```json
{"id": "reply-5", "source": "desk-app", "type": "desk-reply",
 "data": {"after": "4", "parts": ["north-hours", "branch-changed"], "card": ["title-reason"]}}
```

The plan has no request, so the reply asks nothing. The card shows the step and the field that is missing:

```json
{"status": "ok", "reply": "reply-5", "sequence": "5", "parts": [
  {"id": "north-hours", "kind": "answer", "text": "North closes at 18:00."},
  {"id": "branch-changed", "kind": "correction", "text": "I changed the branch to North."}],
 "card": {"id": "title-reason", "step": "reserve-book", "ask": ["reservation.title"],
  "text": "The title tells the library which book to keep for you."}}
```

The member presses the card. The next plan has the part `title-request` and the same card. If the member changes the branch before the application shows a reply, the state has a later sequence, and the operation gives `no-reply`.

Example: the library desk also declares these texts with items.

```json
[{"id": "borrowers-saved", "kind": "saved", "text": [
   {"words": "Your card has "}, {"count": {"type": "borrower", "complete": "yes"}}, {"words": " borrowers: "},
   {"items": {"type": "borrower", "field": "name", "complete": "yes", "between": ", ", "last": " and "}}, {"words": "."}]},
 {"id": "borrowers-question", "kind": "clarification", "text": [
   {"words": "So far I have "}, {"items": {"type": "borrower", "field": "name", "complete": "no", "between": ", ", "last": " and "}},
   {"words": ". Is the list complete?"}]},
 {"id": "no-borrower", "kind": "answer", "text": [{"words": "Your card has no borrower."}]}]
```

The card has the borrowers Ada, Ben and Cy. The member did not confirm the list, so a plan with `borrowers-saved` gets the code `reply-list-not-complete`. A plan with `borrowers-question` passes, and its text is "So far I have Ada, Ben and Cy. Is the list complete?". After the member confirms the list, the text of `borrowers-saved` is "Your card has 3 borrowers: Ada, Ben and Cy.". If the member removes each borrower, the two texts get `reply-list-empty`, and the application uses `no-borrower`.

## 24. Screen of a free text

A person can write anything in a chat message. The admission gate and a declared field do not read free words. In this section, the application gives a text and its rules, and the core finds some written forms in the text: a long number, a declared form of an identifier, an `@` and a hidden character. The application can use this screen before a function or a remote call gets the text. It can also use its own screen.

The screen has no model. It cannot find the name of a person, an address in words, a number in words or a description that identifies a person.

**I-1.** The operation `screen` is a pure function of the inputs `rules` and `text`, the bytes of one text. It needs no declaration and no state, and it is not a part of a pass. The disclosure gate does the same screen in a pass, with the rules of the declaration (DG-9). The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The rules have 1,048,576 bytes maximum. | `rules` | `file-too-large` |
| 2 | The rules are JSON that N-1 permits, with the shape of I-2. | `rules` | `invalid-screen-rules` |
| 3 | The text has 65,536 bytes maximum. | `text` | `screen-text-too-large` |
| 4 | The text is valid UTF-8. | `text` | `invalid-screen-text` |
| 5 | The text passes the screen (I-9 and I-10). | `text` | The code of I-9 |

**I-2.** The rules MUST be an object with exactly four members. There is no default.

| Member | Value |
|---|---|
| `mode` | `refuse` or `remove` |
| `digits` | A count from 1 to 16: the smallest number of digits that makes a finding (I-5). With `1`, the screen finds each number that is not permitted. |
| `permitted` | An array of 0 to 256 strings, each with 1 to 64 characters from `0` to `9`. No string is in it two times. |
| `identifiers` | An array of 0 to 64 forms (I-6). No form is in it two times. |

A form MUST be a string of 4 to 64 characters. Each one MUST be a letter from `a` to `z` or from `A` to `Z`, a digit from `0` to `9`, or the character `#`, and one character or more MUST be `#`.

**I-3.** First, the core MUST make the normal text. Each sequence of characters with the property `White_Space` becomes one space (U+0020), and the text has no space at its start and at its end. No other character changes. The screen reads the normal text, and each text in a result comes from it.

**I-4.** The screen MUST use the general categories and the property `White_Space` of Unicode 17.0.0. Each character of the normal text has one class. The first row that applies gives the class.

| Class | Characters |
|---|---|
| joiner | U+200C, U+200D, U+200E, U+200F, U+FE0E and U+FE0F. Some scripts and some emoji need them. |
| hidden | The categories `Cc`, `Cf` and `Co`, and U+034F, U+115F, U+1160, U+17B4, U+17B5, U+180B to U+180D, U+180F, U+3164, U+FE00 to U+FE0D, U+FFA0 and U+E0100 to U+E01EF |
| digit | The categories `Nd`, `Nl` and `No`. Thus a digit of each script, a circled digit, a superscript and a fraction are each one digit. |
| letter | The category `L` |
| mark | The category `M` |
| separator | Each other character, for example a space, a hyphen, a dash, a full stop and a symbol |

Two characters are connected when the normal text has no letter and no digit between them, and 3 separators maximum. A joiner, a mark and a hidden character do not count.

**I-5.** A number is a longest sequence that starts with a digit and ends with a digit, in which each digit is connected to the next one. A part of a number is a longest sequence of its digits with no separator between them. A part is permitted when its digits are equal to a string of `permitted`. Only the characters from `0` to `9` are equal to a character of `permitted`. A number is a finding of the type `number` when its parts that are not permitted have together `digits` digits or more. The finding is the complete number, with its permitted parts.

**I-6.** A form of `identifiers` matches a sequence of characters of the normal text when each character of the form matches the next one and each character is connected to the next one. `#` matches each digit. A digit of the form matches the same digit from `0` to `9` or from U+FF10 to U+FF19. A letter of the form matches the same letter, with no difference between a capital letter and a small letter, in ASCII or from U+FF21 to U+FF3A and from U+FF41 to U+FF5A. Each match is a finding of the type `identifier`, also inside a longer word or a longer number. `permitted` has no effect on it.

**I-7.** Each word of the normal text that has U+0040 (`@`), U+FE6B or U+FF20 is a finding of the type `address`. A word is a longest sequence with no space. The finding is complete when each such character in the word is directly after a letter, a digit or a mark, and directly before a letter or a digit.

**I-8.** Each hidden character is a finding of the type `hidden`.

**I-9.** With no finding, the result is `ok` with the normal text. With the mode `refuse`, one finding or more MUST give a refusal. The first type of this table that the text has gives the code:

| Order | Type | Code |
|---|---|---|
| 1 | `identifier` | `text-has-identifier` |
| 2 | `address` | `text-has-address` |
| 3 | `number` | `text-has-number` |
| 4 | `hidden` | `text-has-hidden-character` |

**I-10.** With the mode `remove`, a finding of the type `address` that is not complete MUST give the refusal `text-has-address`, because the core does not know where the address starts or ends. In each other case, the core MUST combine the findings that have a character in common, until no two have one. Each combined finding gets its first type in the order of I-9. Then the core MUST replace each one with its type between square brackets, for example `[number]`. Then it MUST do the screen of the new text one more time with the mode `refuse`. If that screen gives a refusal, the operation gives the same refusal.

**I-11.** The result MUST be `ok` with exactly these members: `status`, `text`, the normal text after the replacements, and `removed`, an array with each type that a replacement has, one time, in the order of I-9. `removed` is empty when the core replaced nothing. A refusal has only the members of X-2. It MUST NOT have a part of the text, a position or a number of findings.

**I-12.** These are duties of an application that uses this screen:

- It MUST give the function or the remote call the text of the result, and not the text that the person wrote.
- When one request has more than one text of the person, it MUST also screen the texts together, because a number can start in one text and end in the next one.
- It MUST NOT tell the person that the text has no information about a person. It can say that the screen looks for the forms of this section.
- With the mode `remove`, it MUST show the changed text to the person before the text goes to a remote model.
- The rules are values that tuning can change. Thus a person accepts them before their first use, as for a declaration.

The limits of the screen are these. It does not find a name, an address in words, a number in words, for example "five five five", a number with letters in place of digits, or a web address. With a small value of `digits`, it refuses dates, prices and lists that identify no person. The value 5 finds a telephone number, and also the date `2027-01-08` when `2027` is not permitted.

Example: a library desk has these rules. A card number has the form `LIB####`.

```json
{"mode": "remove", "digits": "5", "permitted": ["2026", "2027"], "identifiers": ["LIB####"]}
```

The member writes "Can I renew a book in 2027?". The year is permitted, so the text does not change. Then the member writes "My card is lib-0042, call 555 0123 4567". The form matches `lib-0042`, and the number has 11 digits:

```json
{"status": "ok", "text": "My card is [identifier], call [number]", "removed": ["identifier", "number"]}
```

With the mode `refuse`, the result of the second text is a refusal, and the member can write the text again:

```json
{"status": "refused", "reason": "text-has-identifier", "input": "text"}
```

## 25. Context of a model call

A model gets one text for each call: the context. In this section, the core makes the exact bytes of that text from the activated declaration, the state, the last event, the current message and the pinned sources. The core selects, and nothing else adds or removes a part. The core calls no model, and this form sends nothing.

This form is for a model on the device. It gives no context to a function with the route `remote`, because this form sends no request. Section 30 has the gate that decides about such a request. Section 28 adds the earlier turns of a chat.

**CX-1.** The third form MAY have the members `functions`, `passages` and `passage_sources`. Each one MUST be an array of objects: the functions (CX-2), the passages and the sources (CX-3). If the declaration does not have a member, it has no such object. Two objects of one array MUST NOT have the same ID.

**CX-2.** A function is one kind of model call. It MUST be an object with these members and no other. There is no default.

| Member | Value |
|---|---|
| `id` | An ID |
| `turns` | Only for a function that gets earlier turns: `1`, `2`, `3` or `4` (HT-1). The other members do not depend on it. |
| `use` | `reply`, to write the text of an accepted plan (Z-5), or `select`, to select one step of the ranked list |
| `route` | `device` or `remote`: where the model runs |
| `instructions` | The fixed instructions for the model, a string with 1 byte or more |
| `limits` | An object. Each member has the name of a limit of CX-4 that a function can make smaller, and its value is a count. It can be empty. |
| `texts` | Only for the use `reply`: an array of 1 or more texts |
| `fields` | Only for the use `select`: an array of field paths. It can be empty. |

An entry of `texts` MUST be an object with exactly three members: `id`, the ID of a reply text (Z-1), `fields`, an array of field paths, and `passages`, an array of passage IDs. The two arrays can be empty. They name what the model needs to write this text. `fields` MUST have the field of each slot with `field` and the field of `ask` of the reply text. An entry of `texts`, and a function with the use `select`, MAY also have the member `lists` (CX-12). For each slot with `items` or `count` (Z-10), `lists` MUST have a list with the type of the slot. For a slot with `items`, `fields` of that list MUST have the field of the slot. A text MUST NOT be in one function two times, and a path or a passage MUST NOT be in one array two times.

A function with the route `remote` MUST NOT name a field that is a direct identifier (D-5). It has the three more members of DG-1, and it can have `derived_turns` (DG-1).

**CX-3.** A source is a text that does not change, for example the opening hours of a library. It MUST be an object with exactly three members: `id`, an ID, `version`, an ID, and `digest`, the digest (N-6) of the bytes of the text in UTF-8. A passage is a part of one source. It MUST be an object with exactly four members: `id`, an ID, `source`, the ID of a source, `start` and `end`. `start` and `end` are counts of bytes. The passage includes the byte at `start` and excludes the byte at `end`, and `start` MUST be smaller than `end`.

**CX-4.** Each limit counts the bytes of the part in the encoding of CX-7, and a part with exactly the limit is permitted. A function can declare a smaller value for the limits of this table with a name. It MUST NOT declare a larger one.

| Limit | Name in `limits` | Ceiling |
|---|---|---|
| The part `instructions` | | 2,048 bytes |
| The part `declaration` | | 2,048 bytes |
| The part `fields` | `fields` | 2,048 bytes, and 16 fields. Each list counts as CX-12 says. |
| The part `route` | `route` | 1,024 bytes |
| The part `passages` | `passages` | 6,144 bytes, and 3 passages with 2,048 bytes each |
| The part `history` | `history` | 4,096 bytes |
| The full context | `context` | 16,384 bytes |

The check of the declaration applies the first two limits. The other limits are checks of CX-5. A part above its limit MUST give the refusal `context-part-too-large` with the member `part`, the name of the first such part in the order of CX-7. The core MUST NOT make a part shorter, remove an entry or use a different text to hold a limit.

**CX-5.** The operation `context` is a pure function of the inputs `declaration`, `graph`, `table`, `state`, `event`, `call` and `sources`. `state` is a state of a user, and `event` is the event of its last pass, with the envelope. `call` MUST be an object with the members `function`, the ID of a function, and `message`, an array with the current message of the person, a string with 1 byte or more, or an empty array. It has one more member, `chat`, an ID, only for a function with `turns` (HT-5). `sources` MUST be an array of objects with exactly the members `id`, the ID of a source, and `text`, its full text. Two objects MUST NOT have the same ID. The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks of C-2 pass. | The input of C-2 | The code of C-2 |
| 2 | The state has the shape of P-6. It can be each state that `pass-3` accepts. | `state` | `invalid-state` |
| 3 | The event has the shape of E-1 and the shape of its kind (E-6). | `event` | `invalid-event` |
| 4 | The sequence of the event is the sequence of the state. | `event` | `out-of-order` |
| 5 | `call` has 1,048,576 bytes maximum, and then `sources` has 1,048,576 bytes maximum. | `call` or `sources` | `file-too-large` |
| 6 | `call` is JSON that N-1 permits, with its shape. | `call` | `invalid-context-call` |
| 7 | `sources` is JSON that N-1 permits, with its shape. | `sources` | `invalid-context-sources` |
| 8 | The declaration has the function. | `call` | `unknown-function` |
| 9 | The function has the route `device`. | `call` | `context-disclosure` |
| 10 | `call` has `chat` only when the function has `turns`, and it has `chat` when the function has `turns`. | `call` | `invalid-context-call` |
| 11 | For `reply`: the event is an accepted plan that is current (Z-6, check 5). | `event` | `no-reply` |
| 12 | For `reply`: the plan has a part. | `event` | `context-stopped` |
| 13 | For `reply`: the function has each text of `parts` of the plan. The subject is the ID of the text, with the kind `text`. | `event` | `context-undeclared` |
| 14 | For `select`: no `rank` effect of the state has a larger sequence than the effect of `router`, or than 0 if the state has no `router` (R-5). | `state` | `context-stale` |
| 15 | For `select`: the state has `router`, and its `list` has a step. | `state` | `context-step` |
| 16 | `sources` has each source of the selected passages and no other source, and each text has the digest of its source. | `sources` | `context-passage` |
| 17 | For each selected passage, `end` is not larger than the number of the bytes of the text, and `start` and `end` are each at the start of a character or at the end of the text. | `declaration` | `context-passage` |
| 18 | Each part is in its limits (CX-4). | `call` | `context-part-too-large` |
| 19 | The full context is in its limit (CX-4). | `call` | `context-too-large` |

Thus each rule of Z-4 also holds for the plan that a model gets: a request names a step of the current list with a score above 0, and it never asks for a field that has a fact.

**CX-6.** The core MUST select these inputs, and no other, from the plan, the function and the state:

- For `reply`, the fields and the passages of each text of `parts` in the entry of the function. The card of the plan is not selected: the application shows it with its fixed text.
- For `select`, the fields of the function and the steps of `list` (R-7). No passage is selected.
- For each list of these entries or of this function, the items of the type (CX-12).
- For a function with `turns`, the turns of HT-5.

**CX-7.** The context MUST be one JSON object with these six members in this order. The first two are the same in each call of one function of one declaration.

| Part | Value |
|---|---|
| `instructions` | The string `instructions` of the function |
| `declaration` | For `reply`, an array with the ID of each text of the function, in the order of the function. For `select`, an empty array. |
| `fields` | An array with one entry for each selected field, in the order of the fact types and of their fields in the declaration. An entry has the path and the state of the field (CX-11). Only the state `admitted` also has the value, and a field of the type `item` has no value in the context (A-32). After these entries, there is one entry for each selected list (CX-12). |
| `route` | For `reply`, `["plan", kind, parts]`, and a fourth entry with the ID of the step when the plan has a request. For `select`, `["list", steps]` with the IDs of the steps in the order of `list`, and with no score. |
| `passages` | An array with one entry for each selected passage, in the order of the declaration. An entry is `[id, source, version, start, end, text]`. |
| `history` | `[turns, message]`, with the array `message` of the call. `turns` is an array with one entry for each selected turn (HT-6). It is empty for a function with no member `turns`. |

`kind` of a plan is `clarify` when the last part is a clarification, `request` when the only part is a request, `answer-and-request` when a request comes after another part, and `answer` in each other case. `parts` has one array for each part, in the order of the plan: the kind of the text, its ID between square brackets, the name of each slot (MT-4) in the order of the text, the field of `ask`, and then the ID of each of its passages in the order of the declaration. A name or a field occurs one time in a part. A part has no words of the reply text and no value. A field path has a full stop, the name of a slot with `count` has the character `#`, and a passage ID has none of the two, so they are different.

The encoding MUST be JSON in UTF-8 with no white space outside a string, no byte order mark and no line end. In a string, `"` and `\` MUST have the character `\` before them, each character from U+0000 to U+001F MUST be `\u00` with two lowercase hex digits, and each other character MUST be its own bytes.

**CX-8.** The result MUST be `ok` with exactly these members: `status`, `function`, the ID of the function, `event`, the ID of the event, `sequence`, the sequence of the state, `context`, a string with the exact bytes of the context, `sizes`, an object with the number of the bytes of each part, and `size`, the number of the bytes of the full context. Each number is a count. A refusal MUST NOT have a part of the context.

**CX-9.** The operation changes no state, and no pass record has its result. The record of a display names the inputs that the core selected (DS-5). It is a pure function of its inputs. Thus the same inputs give the same bytes again with no model.

**CX-10.** These are duties of the application:

- It MUST call `context` immediately before the model, and it MUST give the model the bytes of `context` with no change and with no other text about the person.
- It MUST screen the message of the person before the call (constitution, principle 4).
- It MUST NOT send the context to a model outside the device of the person. The fields can have a direct identifier.
- The context and the text of a model are data of the person. It MUST NOT put them in a log.
- A person MUST accept the functions and the sources with the declaration. A passage is content. It gives no permission, and it confirms nothing.
- The text of a model is a proposal. It MUST NOT show the text before the operation `model-output` accepts it (section 26). The operation `reply` gives the fixed text.

**CX-11.** The state of a field in a context MUST be the first one of this table whose condition is true:

| Order | State | Condition | Entry |
|---|---|---|---|
| 1 | `admitted` | The state of the user has a fact for the field. | `[path, "admitted", value]`, or `[path, "admitted"]` for the type `item` (A-32) |
| 2 | `awaiting-decision` | The state of the user has an open proposal for the field (A-13): a model offered a value, and the person did not confirm it. | `[path, "awaiting-decision"]` |
| 3 | `does-not-know` | The person said that they do not know the value (A-25). | `[path, "does-not-know"]` |
| 4 | `not-answered` | Each other case | `[path, "not-answered"]` |

An open proposal MUST NOT give its value to the context, because the value is not a fact. A fact stays `admitted` when a model offered a different value for its field. Thus the context does not show that offer.

A field whose fact a group removed or a withdrawal erased (A-21, G-5) has no fact, so the state 2 or 4 applies. The context does not tell the model that the field had a value. An unknown answer removes each earlier offer of the field. Thus the state 2 with an unknown answer shows an offer that came after the answer. The states for a field that does not apply and for a value that can still come from an import are for a later form.

**CX-12.** A model can get the items of a fact type (A-27), for example to ask for the birth year of a borrower that has none. An entry of `texts` and a function with the use `select` MAY have the member `lists`: an array of 1 or more lists. A list MUST be an object with exactly two members: `type`, the ID of a fact type with items, and `fields`, an array of field names. `fields` can be empty: then the model gets only the number of the items and if the list is complete. Two lists of one array MUST NOT have the same type, and a field name MUST NOT be in one list two times. A function with the route `remote` MUST NOT name a field that is a direct identifier, as in CX-2.

For the limit of 16 fields in CX-4, a list counts as the number of its field names, and a list with no field name counts as 1. The number of the items does not count. The limit of the bytes applies to the full part with each item. The declaration check applies the limit of 16 to `fields` and `lists` of each entry of `texts` and of each function with the use `select` (C-4).

If a plan selects two lists of one type, they give one entry with the field names of the two. The entry of a list MUST be `[type, status, items]`:

- `type` is the ID of the fact type. The entries are in the order of the fact types in the declaration.
- `status` is `complete` when the person confirmed the list (A-31), and `not-complete` in each other case.
- `items` has one array for each item of the type in the state, in the byte order of the addresses. That array has one entry for each selected field, in the order of the fields in the declaration, with the field name and the state of CX-11, and with the value only for the state `admitted`.

The context MUST NOT have the address or the ID of an item. The core MUST NOT leave out an item to hold a limit: it refuses the context with `context-part-too-large`, and the application shows the fixed text. A list with no item and the status `not-complete` says that the person gave no item until now.

A model text has a slot for the items only when its reply text has that slot (Z-10, MT-4). If a model tells a value of an item in a different place, it writes the value in its own words, and ottam does not compare it with the fact. An application that needs the exact value uses a slot or a view (J-10).

Example: a text has `"lists": [{"type": "borrower", "fields": ["name", "birth_year"]}]`. The card has two borrowers. The second one has no birth year, and the list is not complete. The entry is:

```json
["borrower","not-complete",[[["name","admitted","Ada"],["birth_year","admitted","1990"]],[["name","admitted","Ben"],["birth_year","not-answered"]]]]
```

The state tells a model what ottam has. It gives no permission, and the model cannot confirm the proposal. The application tells the model in `instructions` what it does with each state.

Example: a model offered the branch `South`, and the member did not confirm it. The part `fields` is `[["member.branch","awaiting-decision"]]`. The model can then ask the member to confirm the offer, and it does not ask for the branch as a new question.

Example: a library desk declares this function, passage and source. The reply text `hours` has the kind `answer` and no slot.

```json
{"functions": [
  {"id": "hours", "use": "reply", "route": "device", "instructions": "Use slots.", "limits": {},
   "texts": [{"id": "hours", "fields": ["member.branch"], "passages": ["p1"]}]}],
 "passages": [{"id": "p1", "source": "desk-hours", "start": "0", "end": "22"}],
 "passage_sources": [{"id": "desk-hours", "version": "v1", "digest": "sha256:<64 lowercase hex digits>"}]}
```

The branch `North` is a fact. The member asks "When do you close?", and the application sends a plan with the part `hours` and no card. The context has exactly these 265 bytes:

```json
{"instructions":"Use slots.","declaration":["hours"],"fields":[["member.branch","admitted","North"]],"route":["plan","answer",[["answer","[hours]","p1"]]],"passages":[["p1","desk-hours","v1","0","22","North closes at 18:00."]],"history":[[],["When do you close?"]]}
```

The sizes of the parts are 12, 9, 38, 45, 60 and 27. With `"limits": {"history": "26"}`, the same call is refused, and no part is made shorter:

```json
{"status": "refused", "reason": "context-part-too-large", "input": "call", "part": "history"}
```

## 26. Output of a model

A model that gets a context (section 25) returns an output. In this section, the core checks the output and puts the values of the facts into it. Thus the model supplies no value of a slot, and a person sees only a text that passed each check. If a check fails, the application shows the fixed text of the same plan.

These checks find a wrong form. They do not find a wrong fact. A model can write "North closes at 17:00." and cite a passage that says 18:00, and each check passes. The same is true for a wrong name, a wrong promise and a wrong number in words. A reply text that must be exact needs the fixed text. An application can keep it out of each function (CX-2).

**MT-1.** The output for a function with the use `reply` MUST be a JSON object with exactly one member, `parts`, an array of objects. Each one MUST have exactly these members:

| Member | Value |
|---|---|
| `id` | The ID of the reply text that the model writes, a string |
| `text` | The text for the person, a string with 1 byte or more. It has a slot in the place of each value (MT-4). |
| `cites` | The IDs of the passages from which the text comes, an array of strings. It can be empty. |

**MT-2.** The output for a function with the use `select` MUST be a JSON object with exactly one member, `step`, an array of strings with the ID of the selected step, or an empty array when the model selects no step.

**MT-3.** The operation `model-output` is a pure function of the inputs `declaration`, `graph`, `table`, `state`, `event`, `call` and `output`. `state` is a state of a user, and `event` is the event of its last pass, with the envelope. `call` MUST be an object with exactly two members: `function`, the ID of the function, and `sequence`, the count `sequence` of the result of `context` (CX-8) from which the model wrote. `output` has the bytes that the model returned. The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks 1 to 4 of CX-5 pass. | The input of the check | The code of the check |
| 2 | `call` has 1,048,576 bytes maximum, and then `output` has 1,048,576 bytes maximum. | `call` or `output` | `file-too-large` |
| 3 | `call` is JSON that N-1 permits, with its shape. | `call` | `invalid-output-call` |
| 4 | The declaration has the function. | `call` | `unknown-function` |
| 5 | The function has the route `device`. | `call` | `context-disclosure` |
| 6 | `sequence` of the call is the sequence of the state. | `call` | `output-stale` |
| 7 | The checks 11 to 15 of CX-5 pass. | The input of the check | The code of the check |
| 8 | `output` is JSON that N-1 permits, with the shape of MT-1 or MT-2 for the use of the function. | `output` | `invalid-output` |
| 9 | For `reply`: `parts` has the IDs of `parts` of the plan, each one time and in the same order. | `output` | `output-parts` |
| 10 | For `reply`: the slots of each text obey MT-4. | `output` | `output-slot` |
| 11 | For `reply`: the question marks of each text obey MT-5. | `output` | `output-question` |
| 12 | For `reply`: the citations of each text obey MT-6. | `output` | `output-citation` |
| 13 | For `reply`: the texts with the values of their slots, and the text of the card, have 16,384 bytes together maximum. | `output` | `output-too-large` |
| 14 | For `select`: a selected step is in `list` of `router` (R-7). | `output` | `output-step` |

The subject of the checks 10, 11 and 12 has the kind `text`. It is the first text in the order of the plan that fails the check. A refusal MUST NOT have a part of the output, apart from this ID of the plan.

**MT-4.** A slot of a model text is `[`, the name of a slot of the reply text (Z-2), and `]`, for example `[member.branch]`. The name of a slot with `field` is its field path. The name of a slot with `items` is the ID of the type, the character `.` and the field name, for example `[borrower.name]`. The name of a slot with `count` is the character `#` and the ID of the type, for example `[#borrower]`. A model text MUST have each slot of its reply text one time or more, and it MUST NOT have a `[` or a `]` that is not a part of such a slot. The field of `ask` is not a slot, because it has no value. The core MUST put the value of the slot (Z-7, Z-10) in the place of each slot, with no change, and it MUST NOT look for a slot in a value. For `items`, the values have `between` and `last` of the reply text.

**MT-5.** The question marks are the characters U+003F, U+037E, U+055E, U+061F, U+2047, U+2048, U+2049, U+FE56 and U+FF1F. A model text for the kind `clarification` or `request` MUST NOT have more than one. A model text for a different kind MUST NOT have one. A question mark in the value of a slot does not count. The check finds no question without a question mark.

**MT-6.** `cites` MUST have only passages of the entry of the text in the function (CX-2), and each one MUST NOT occur more than one time. When that entry has a passage, `cites` MUST have one or more. Thus a text that needs a source always names it. The check does not show that the passage supports the text.

**MT-7.** The result for the use `reply` MUST be `ok` with exactly these members: `status`, `function`, the ID of the function, `event`, the ID of the event, `sequence`, the sequence of the state, `parts`, and `card` only when the plan has a card. `parts` has one object for each part, in the order of the plan, with exactly the members `id`, `kind`, `text`, the model text with its values, and `cites`. `cites` has one object for each citation, in the order of the output, with exactly the members `passage`, `source`, `version`, `start` and `end` of the declaration (CX-3). `card` is the card of Z-7. It always has its fixed text.

The result for the use `select` MUST be `ok` with exactly the members `status`, `function`, `event`, `sequence` and `step`, the array of the output. A selected step is not yet an offer: the application puts it in a plan, and the plan must pass Z-4, which also refuses a score of 0 or less.

**MT-8.** The operation changes no state, and it makes no pass record. Only an event of the kind `display` records which text ottam released (section 27). Without that event, a replay shows that ottam accepted the plan, and not if the application used the text of a model.

**MT-9.** These are duties of the application:

- It MUST call `model-output`, or `display` for an accepted display (DS-6), immediately before it shows the text, and it MUST show the parts and the card of one result together.
- After a refusal, it MUST NOT show a part of the output. It shows the result of `reply` for the same plan, if that plan is still current.
- It MUST NOT call the model a second time for the same plan because the output was refused.
- It MUST show a text as plain text. A model and a person can each write characters of a markup.
- It MUST NOT use a selected step as an intent of the person. Only the person confirms an intent (constitution, principle 10).
- It MUST NOT put the output or the result in a log, because a value of a person can be in it.
- A person MUST compare the texts of the model with the fixed texts before the application shows the texts of a model by default.

Example: the member of section 25 asks when the library closes. The sequence of the context is 5, so the call is `{"function": "hours", "sequence": "5"}`. The model returns this output:

```json
{"parts": [{"id": "hours", "text": "The desk closes at 18:00.", "cites": ["p1"]}]}
```

The result has the text and the place of its source:

```json
{"status": "ok", "function": "hours", "event": "reply-5", "sequence": "5", "parts": [
  {"id": "hours", "kind": "answer", "text": "The desk closes at 18:00.",
   "cites": [{"passage": "p1", "source": "desk-hours", "version": "v1", "start": "0", "end": "22"}]}]}
```

With `"cites": []`, the same output is refused, and the application shows the fixed text:

```json
{"status": "refused", "reason": "output-citation", "input": "output", "subject": {"kind": "text", "id": "hours"}}
```

## 27. Display of a reply

The record of a plan (Z-5) shows that ottam accepted the plan. It does not show if the person got the fixed text or the text of a model. In this section, the application asks ottam to release one text, and the pass record keeps which one. An application can use sections 23, 25 and 26 without this section.

**DS-1.** An event of the kind `display` asks for the display of one reply. The third form adds this kind to D-8. The members of `data` are:

- `after`, the sequence of the state from which the application got the text: the member `sequence` of the result of `reply` or of `model-output`;
- `parts` and `card`, with the values of the plan (Z-3);
- `function`, the ID of the function whose model wrote the text, or an empty array for the fixed text;
- `output`, the output of that model (MT-1) that `model-output` accepted, or an empty array for the fixed text;
- `chat`, the ID of the chat, or an empty array;
- `message`, the message of the person that this reply answers, or an empty array (HT-2).

**DS-2.** The output is in the event, as the model wrote it, with its slots. The event has no value of a slot. The model can write a value in its words, so the event is data of the person.

**DS-3.** The pass of a display MUST do these checks in this order, with the state before the pass. The first check that fails refuses the display and gives the code.

| Order | Check | Code |
|---|---|---|
| 1 | The checks of Z-4 pass for `after`, `parts` and `card`. | The code of the check |
| 2 | The plan has a part or a card. With a function, it has a part. | `nothing-to-show` |
| 3 | With a function: the declaration has the function, and its use is `reply`. | `unknown-function` |
| 4 | With a function: its route is `device`. | `context-disclosure` |
| 5 | With a function: it has each text of `parts`. | `context-undeclared` |
| 6 | With a function that has `turns`: `chat` has an ID. | `chat-missing` |
| 7 | With a function: the output passes the checks 9 to 13 of MT-3, in their order. | The code of the check |

**DS-4.** If each check passes, the display is accepted, and the pass gives the event to the listeners of its type (P-10). An accepted display can add one turn to the state (HT-3). The pass changes no other part of the state and makes no effect. The pass has only the state, and the state has no plan. Thus the pass does not compare the display with an earlier event of the kind `reply`. It does each check of a plan again.

**DS-5.** The record of the pass MUST have the member `display`, an object with these members and no other:

| Member | Value | Present |
|---|---|---|
| `parts` and `card` | The values of the event | Always |
| `by` | `fixed` or `model` | Always |
| `function` | The ID of the function | Only with `by` `model` |
| `fields` | The paths of the fields that CX-6 selects, in the order of CX-7 | Only for an accepted display with `by` `model` |
| `lists` | An array with one object for each list that CX-6 selects, in the order of CX-12, with exactly the members `type` and `fields`, the selected field names in the order of the declaration | Only for an accepted display with `by` `model`, and only when there is one |
| `passages` | The IDs of the passages that CX-6 selects, in the order of CX-7 | Only for an accepted display with `by` `model` |
| `cites` | An array with one array for each part: the IDs of `cites`, in their order | Only for an accepted display with `by` `model` |
| `turns` | The sequences of the turns that HT-5 selects, in their order | Only for an accepted display with a function that has `turns` |
| `result` | `accepted` or `refused` | Always |
| `code` | The code of DS-3 | Only for a refused display |

No other record has this member. Its place in the order of Y-7 is directly after `reply`. The record has no text and no value. The revisions in `facts`, the declaration and the event give the exact text again. A replay does the checks of DS-3 again from the event, and it calls no model.

The record does not have the size or a digest of the context. The pass does not have the text of a source, and an event can have no message, so it cannot make the context again. Thus the record shows which inputs the core selects for this plan. It does not prove which bytes the model got.

**DS-6.** The operation `display` gives the text of the last display. It is a pure function of the inputs `declaration`, `graph`, `table`, `state` and `event`. The core MUST do the checks 1 to 4 of Z-6, and then this check: the event has the kind `display`, `after` is the sequence of the event minus 1, and the event passes the checks of DS-3 with this state, apart from the comparison of `after`. If this check fails, the operation MUST refuse with `no-display` and the input `event`. Thus a display is current only until the next event, as a reply is.

**DS-7.** The result of `display` MUST be `ok` with exactly these members: `status`, `display`, the ID of the event, `sequence`, the sequence of the state, `by`, `function` only with `by` `model`, `parts`, and `card` only when the plan has a card. With `by` `fixed`, `parts` and `card` have the form of Z-7. With `by` `model`, they have the form of MT-7.

**DS-8.** A withdrawal erases the event and the record of a display with the text of a model or with a message. It erases those of each other display when the state before its pass had the field in a set (V-5, G-6).

**DS-9.** These are duties of the application:

- It MUST send a display only for a text that it is ready to show. After the pass, it MUST show the result of `display` immediately, and it MUST NOT show a text of a refused display.
- The record shows that ottam released the text. It does not prove that the person saw it. The application MUST NOT say more than that.
- After a refused display, it can send a new plan. It MUST NOT send the same output with a different `after`, because the model wrote it for the earlier state.

Example: the member of section 26 gets the text of the model. The plan has the sequence 5, and the application sends this event:

```json
{"id": "display-6", "source": "desk-app", "type": "desk-display",
 "data": {"after": "5", "parts": ["hours"], "card": [], "function": ["hours"],
  "output": [{"parts": [{"id": "hours", "text": "The desk closes at 18:00.", "cites": ["p1"]}]}],
  "chat": [], "message": []}}
```

The record of the pass has this member:

```json
{"display": {"parts": ["hours"], "card": [], "by": "model", "function": "hours",
  "fields": ["member.branch"], "passages": ["p1"], "cites": [["p1"]], "result": "accepted"}}
```

If the member changes the branch first, the state has a later sequence. The record then has the result `refused` with the code `stale-reply`, and the application makes a new plan.

## 28. Earlier turns of a chat

A person asks "When do you close?" and then "And tomorrow?". With only the second message, a model cannot know the subject. In this section, a function can get the last turns of the same chat. The default is no earlier turn: the model gets the facts and the current message.

A turn is one message of the person and the reply that ottam released for it. A display with no message makes no turn, and a message with no released reply makes none.

**HT-1.** A function (CX-2) MAY have the member `turns`, one of the strings `1`, `2`, `3` and `4`: the largest number of earlier turns that the function gets. A function with no such member gets none. A function with the route `remote` MUST NOT have it in this form. Each other value is a wrong shape (`invalid-shape`).

**HT-2.** The application gives each chat an ID. The turns of one context have one chat, so the ID is the limit of what a model can read from earlier. An application that separates two conversations or two tasks gives each of them its own ID. In a display, `message` is the message of `call` for which the application made the reply. A message above 4,096 bytes fits in no context, so the event is refused (E-6).

**HT-3.** When a pass accepts a display with a message, it MUST add one turn at the end of the member `turns` of the state. If the state then has more than 4 turns, the pass MUST remove the first ones until it has 4. The limit counts the turns of all chats together. No other pass adds a turn. A turn MUST be an object with exactly these members:

| Member | Value |
|---|---|
| `sequence` | The sequence of the display |
| `chat` | The ID of the chat |
| `message` | The message of the person, the exact string of the event |
| `reply` | An array with one string for each part, and then one for the card if there is one (HT-4) |
| `facts` | An array of the fields that the reply used and their revisions, in the byte order of the paths, as in the member `facts` of a record (L-1). It can be empty. |

The fields of `facts` are the field of each slot of the texts of the plan, also of the card, for a slot with `items` that field of each item of the state, and for the text of a model also the fields that CX-6 selects, with each selected field of each item (CX-12). Only a field that has a fact in the state is in `facts`.

In `turns`, the sequences MUST become larger from entry to entry, and no sequence is above the sequence of the state. Each string has 1 byte or more, and `reply` has 1 to 9 strings. A state with a different form is refused with `invalid-state`.

**HT-4.** The reply of a turn has its slots and not the values. A slot is its name between square brackets, as in MT-4. For the text of a model, the string is `text` of the output. For a fixed text, the string has the words and the slots of the reply text in the order of `text` (Z-2). The card always has its fixed text. Thus a turn never repeats a value or a number that the core put into a reply. The words of a model and of the person can have a value.

**HT-5.** For a function with `turns`, `call` names the chat. The core MUST select the turns in two steps:

1. Take the last turns of the state with this chat, as many as `turns` of the function permits.
2. Leave out each turn that is not current. A turn is current if the state has a fact with the same revision for each entry of `facts` of the turn.

The core MUST NOT take an older turn in place of a turn that step 2 left out. Thus a reply that used an earlier value of a field does not go to a model after the value changed. A new fact for a field that had no fact leaves the turn current. An item that the person adds, and a confirmation of a list, also leave it current: the turn has the name of a slot and not its value.

**HT-6.** The entry of a turn in the part `history` is `[message, reply]` with the two values of the turn. The entries are in the order of their sequences. The limits of CX-4 apply to the part with these entries. The core MUST NOT make a message shorter or leave out a turn to hold a limit: it refuses the context.

**HT-7.** Ottam does not know which fields the words of a message tell. Thus each turn has the set `all` (V-3). `sources` of the state does not have this set, because it is the same for each turn. A withdrawal of each field MUST remove all turns from the state, and it erases the event of each turn (DS-8). A turn does not give the refusal `sources-unknown` (G-4).

**HT-8.** A turn is content for a model. It MUST NOT change a fact, confirm a proposal, give an agreement or start a task.

**HT-9.** These are duties of the application:

- It MUST screen the message before it sends the display, as for the context (CX-10), and it MUST send the same message in the two.
- It MUST NOT use one chat ID for two persons, and it MUST NOT put data of a person in the ID.
- HT-5 compares only the fields in `facts`. A message, or the words of a fixed text with no slot, can tell a value that changed later. If that is a problem for a function, the application uses a slot, a new chat ID or a function with no `turns`.
- After the refusal `context-part-too-large` for `history`, it can use the fixed text, a function with a smaller `turns` or a new chat ID.

Example: the function `hours-chat` has `"turns": "2"`. The member asked "When do you close?" in the chat `chat-1`, and ottam released the text of the model in the pass 6. The state has this member:

```json
{"turns": [{"sequence": "6", "chat": "chat-1", "message": "When do you close?",
  "reply": ["The desk closes at 18:00."], "facts": [{"field": "member.branch", "revision": "1"}]}]}
```

The member then asks "And tomorrow?". The part `history` of the next context has exactly these 74 bytes:

```json
[[["When do you close?",["The desk closes at 18:00."]]],["And tomorrow?"]]
```

If the member changes the branch first, the part is `[[],["And tomorrow?"]]`.

## 29. Destinations and agreements

Some uses of the data of a person need the agreement of that person, for example a chat with a model of a provider (constitution, principle 4). The declaration names each such use, and the state keeps each agreement. This form sends nothing: a function with the route `remote` stays refused (CX-5, MT-3, DS-3). The disclosure gate reads the agreements (section 30).

**AG-1.** The third form MAY have the member `destinations`, an array of the places outside the store that can get data of a person. A destination MUST be an object with these members and no other. There is no default.

| Member | Value |
|---|---|
| `id` | An ID |
| `party` | `operator`, for a server of the operator of the application, or `provider`, for a different organization |
| `retention` | The number of days that the destination keeps the data, a count. `0` says that it does not keep the data after the answer |

Two destinations MUST NOT have the same ID. Ottam cannot examine what a destination keeps. The value is a statement of the owner of the application, and the person reads it in the text of the agreement.

**AG-2.** The third form MAY have the member `agreements`, an array. An agreement MUST be an object with these members and no other. There is no default.

| Member | Value |
|---|---|
| `id` | An ID |
| `text` | The digest (N-6) of the bytes of the text that the person reads, in UTF-8 |
| `span` | `store`: the agreement applies until the person withdraws it. `chat`: it applies to one chat |
| `destinations` | An array of the IDs of the destinations that the text names. It can be empty, for example for the storage on the device |

Two agreements MUST NOT have the same ID, and an ID MUST NOT be in `destinations` two times. One agreement never gives a different one.

**AG-3.** An event of the kind `agreement` tells that the person gave or withdrew one agreement. The third form adds this kind to D-8. The members of `data` are `agreement`, the ID of the agreement, `chat`, an array with the ID of the chat or an empty array, and one of these two members:

- `text`: the person agreed. The value is the digest of the text that the page showed to the person.
- `withdraw`, the string `yes`: the person withdrew the agreement.

**AG-4.** For an event with `text`, the pass MUST do these checks in this order. The first check that fails refuses the event and gives the code.

| Order | Check | Code |
|---|---|---|
| 1 | The declaration has the agreement. | `unknown-agreement` |
| 2 | `chat` has an ID when `span` is `chat`, and it is empty when `span` is `store`. | `agreement-chat` |
| 3 | `text` of the event is `text` of the agreement. | `agreement-text-changed` |
| 4 | The state has an entry with this agreement and this chat, or it has less than 256 entries. | `agreement-limit` |

If each check passes, the pass MUST write the entry of AG-5. It replaces an entry with the same agreement and the same chat.

For an event with `withdraw`, the one check is that the state has an entry with this agreement and this chat. If it does not, the code is `agreement-not-given`. If it does, the pass MUST remove the entry. The pass does not read the declaration for this check. Thus a person can withdraw an agreement that a later declaration changed or does not have.

An accepted event goes to the listeners of its type. The pass changes no other part of the state, and it makes no `rank` effect. If a check fails, the pass changes only the sequence, and no listener gets the event.

**AG-5.** An entry of the member `agreements` of the state MUST be an object with exactly these members:

| Member | Value |
|---|---|
| `agreement` | The ID of the agreement |
| `chat` | An array with the ID of the chat, or an empty array |
| `text` | The digest of the text that the person read |
| `destinations` | The destinations of the agreement as the declaration of the pass had them, in the byte order of their IDs: an array of 0 to 64 objects with the members of AG-1, in which no ID is two times |
| `event` | The ID of the event with which the person gave the agreement |
| `time` | The time of that event, in the form of N-7 |

Thus the state shows the terms to which the person agreed. A later declaration can have a different text, party or retention with the same IDs, and a comparison with the entry finds this. The entries have the byte order of the agreements. For one agreement, they have the byte order of the chats, and an entry with no chat is the first one. Two entries MUST NOT have the same agreement and the same chat, and the state has 256 entries maximum. A state with a different form is refused with `invalid-state`.

**AG-6.** The record of the pass MUST have the member `agreement`, an object with the members `agreement` and `chat` of the event, `answer`, the string `given` or `withdrawn`, and `result`, `accepted` or `refused`. A refused event also has `code`. No other record has this member. Its place in the order of Y-7 is directly after `display`.

**AG-7.** An agreement has no value of a field, so its event has the empty set (V-5), and its entry has no set in `sources`. A withdrawal of a value (section 19) changes no agreement, and the withdrawal of an agreement erases no value.

The record of the pass also has the needs, the proofs and the calculations after the pass, and a value of a field can reach them. Then `from` has that field (V-9), and the withdrawal of the field erases the record and the event of the agreement (G-6). Thus the entry of AG-5 is the receipt that stays: it has the text, the destinations, the event ID and the time. An agreement that the person withdrew has no entry, so the store possibly does not show it after the withdrawal of a value.

**AG-8.** These are duties of the application:

- It MUST show the exact text with the digest of the event. The text MUST name each destination of the agreement with its party and its retention, and it MUST tell what goes there.
- It MUST send the event only after an action of the person for this agreement. The words of a message, the output of a model and an action for a step do not give an agreement.
- A change of a use, of a destination or of its retention MUST change the text.
- The person MUST be able to withdraw each agreement at all times. Before the person agrees, the text MUST tell that a withdrawal does not bring back the data that went out.
- It MUST withdraw the agreement of a chat when that chat ends. It MUST NOT put data of a person in the ID of a chat (HT-9).
- The agreement to process data in a session comes before the first event, so it has no event. The application MUST get it before it starts the host.

Example: a library desk uses a model of a provider in a chat. The declaration has these members:

```json
{"destinations": [{"id": "cloud-model", "party": "provider", "retention": "30"}],
 "agreements": [{"id": "cloud-chat", "text": "sha256:<64 lowercase hex digits>", "span": "chat", "destinations": ["cloud-model"]}]}
```

The member reads the text in the chat `chat-1` and agrees. The application gives the event `agree-1`. The state has this entry after the pass:

```json
{"agreement": "cloud-chat", "chat": ["chat-1"], "text": "sha256:<64 lowercase hex digits>",
 "destinations": [{"id": "cloud-model", "party": "provider", "retention": "30"}], "event": "agree-1", "time": "2027-01-02T09:01:00Z"}
```

The record has the member `{"agreement": "cloud-chat", "chat": ["chat-1"], "answer": "given", "result": "accepted"}`. In the chat `chat-2`, the person agrees again, because this agreement is for one chat.

The owner then changes the retention to 60 days and writes a new text. A page that is older sends the digest of the earlier text, and the code is `agreement-text-changed`. The member withdraws the agreement for `chat-1` with `{"agreement": "cloud-chat", "chat": ["chat-1"], "withdraw": "yes"}`. This event is accepted, and the state has no agreement.

## 30. The disclosure gate

Before the data of a person can go to a remote model, one place decides if the request is permitted, and a record shows why (constitution, principle 3). The application asks with an event, and the pass gives the decision. In this form the decision opens no path: the operations `context` and `model-output` and a display refuse a function with the route `remote` as before (CX-5, MT-3, DS-3), and no operation gives the bytes of the request. A request can have the current message of the person, and the gate does the screen of section 24 on it. It has no earlier turn (HT-1). The operation `release` is the check immediately before the sending (DG-10).

**DG-1.** A function with the route `remote` MUST have these three more members. A function with the route `device` MUST NOT have one of them. There is no default.

| Member | Value |
|---|---|
| `destination` | The ID of the destination that gets the request (AG-1) |
| `agreements` | An array of 1 or more IDs of agreements (AG-2). A request needs each of them. |
| `derived` | An array of field paths: the fields that a request can tell without their value (DG-4). It can be empty. |

One or more of the agreements MUST name the destination of the function in its `destinations`. Thus the person reads about this destination before a request is permitted. An agreement or a path MUST NOT be in one array two times.

A path of `derived` is a field of a fact type, also of a fact type with items, for example `borrower.name`. It names the field for each item. It can be a direct identifier, because its value does not go out. It can also be a field that the function names in `fields` or in a list.

A function with the route `remote` and the use `reply` MAY also have the member `derived_turns` with the value `yes`. It declares that a request can tell words of the earlier turns (DG-4). Each other value, and the member in a different function, is a wrong shape (`invalid-shape`). A function with no such member does not declare this.

**DG-2.** An event of the kind `disclosure` asks if one request is permitted. The third form adds this kind to D-8. The members of `data` are:

- `after`, the sequence of the state from which the application makes the request;
- `function`, the ID of the function;
- `parts` and `card`, with the values of the plan (Z-3) for a function with the use `reply`. They are empty arrays for the use `select`;
- `chat`, the ID of the chat, or an empty array;
- `message`, the current message of the person, the value that `call` of a context has (CX-5), or an empty array.

**DG-3.** The pass MUST do these checks in this order, with the state before the pass. The first check that fails refuses the request and gives the code.

| Order | Check | Code |
|---|---|---|
| 1 | `after` is the sequence of the state. | `stale-disclosure` |
| 2 | The declaration has the function. | `unknown-function` |
| 3 | Its route is `remote`. | `function-not-remote` |
| 4 | `chat` has an ID when an agreement of the function has the span `chat`, and it is empty when no agreement of the function has it. | `agreement-chat` |
| 5 | Each agreement of the function is valid. The state has an entry (AG-5) with the agreement. Its `chat` is the chat of the event for the span `chat`, and it is empty for the span `store`. Its `text` is the text of the agreement in the declaration. Its `destinations` have the same destinations with the same members as the declaration. | `agreement-missing` |
| 6 | With a message: the declaration has `screen` (DG-9). | `screen-missing` |
| 7 | With a message: the screen of DG-9 has no finding. | The code of I-9 |
| 8 | With a message: it is equal to its normal text (I-3). | `message-not-normal` |
| 9 | For `reply`: the checks of Z-4 pass for `parts` and `card`. For `select`: the two arrays are empty. | The code of the check, or `invalid-reply-plan` for `select` |
| 10 | For `reply`: the plan has a part. | `context-stopped` |
| 11 | For `reply`: the function has each text of `parts`. | `context-undeclared` |
| 12 | For `select`: the check 14 of CX-5 passes. | `context-stale` |
| 13 | For `select`: the check 15 of CX-5 passes. | `context-step` |
| 14 | For `reply`: the state has no `turns`, or the function has `derived_turns`. | `turns-undeclared` |
| 15 | The set of the request is declared (DG-4). | `disclosure-undeclared` |

The gate does not do the checks 16 to 19 of CX-5, because the pass does not have the text of a source. They are about the form of the context and not about the permission.

**DG-4.** A request can tell a fact without its value. For example, a list with a step that needs a known member tells that the person gave a card number. Thus the gate uses the sets of section 18. The set of the request MUST be the union of these sets:

- for `reply`, the union of each set in `sources` of the state, because the application can read the full state before it makes the plan;
- for `select`, the set of `router`;
- for each field that CX-6 selects, also for each field of each item of a selected list, the set of each entry with this field in `facts`, `proposals`, `unknown_answers` and `removed`.

The set is declared when it is not `all` and each of its paths is declared. A path of a fact type with no items is declared when the path is in `fields` of the function, in `fields` of one of its texts or in `derived`. A path of an item, for example `borrower.b1.name`, is declared when its field is in a list of the function or of one of its texts, or when `derived` has the path with no item, for example `borrower.name`. A path of an earlier declaration that the present one does not have is not declared.

The gate does not remove a part of a request. When a field is not declared, it refuses the full request. The owner of the application then adds the field to `derived`, or changes the function, in a new version of the declaration. A fact has the fields that the application read for its decision (V-6), so `derived` can need more fields than the steps of the list do.

The application can also read the earlier turns of each chat before it makes a plan, and ottam does not know which fields their words tell (HT-7). The ID of a text can then tell something of these words. `sources` of the state does not have this set. Thus the check 14 is separate: the function declares it with `derived_turns`, and the record names the turns (DG-6). The words of a turn do not go into the request (HT-1). The set of the event is `all` in this case (V-5). A list of the router has no information of a turn, because a turn changes no fact (HT-8).

The current message goes into the request with its words. It can tell each field, and ottam does not compare it with the declared fields. The person wrote it after an agreement for this chat, and the screen found none of its forms in it (DG-9, I-12).

**DG-5.** If each check passes, the request is accepted, and the pass gives the event to the listeners of its type (P-10). The pass changes no other part of the state, and it makes no effect. If a check fails, the pass changes only the sequence, and no listener gets the event.

**DG-6.** The record of the pass MUST have the member `disclosure`, an object with these members and no other. It is the receipt of the decision.

| Member | Value | Present |
|---|---|---|
| `function`, `parts`, `card` and `chat` | The values of the event. The record does not have the message. | Always |
| `destination` | The ID of the destination of the function | Only for an accepted request |
| `fields` | The paths of the fields that CX-6 selects, in the order of CX-7 | Only for an accepted request |
| `lists` | The selected lists, in the form of DS-5 | Only for an accepted request, and only when there is one |
| `passages` | The IDs of the passages that CX-6 selects, in the order of CX-7 | Only for an accepted request |
| `derived` | Each path of the set of the request that is not in `fields` or in `lists` of this record, with no item, in byte order and one time | Only for an accepted request |
| `turns` | The `sequence` of each turn of the state, in its order | Only for an accepted request of a function with the use `reply`, and only when the state has a turn |
| `message` | The string `screened` | Only for an accepted request with a message |
| `agreements` | An array with one object for each agreement of the function, in the order of the function, with exactly the members `agreement` and `event`, the ID of the event of its entry | Only for an accepted request |
| `result` | `accepted` or `refused` | Always |
| `code` | The code of DG-3 | Only for a refused request |
| `subject` | An object with the members `kind` and `id`. For `agreement-missing`: `agreement` and the first agreement of the function that is not valid. For `disclosure-undeclared`: `field` and the first path, with no item, that is not declared, in byte order. | Only for these two codes, and not for a set `all` |

No other record has this member. Its place in the order of Y-7 is directly after `agreement`. The record has no value, no text and no digest of a text. The member `reads` has the revision of each fact before the pass, so the record shows the revision of each field of the request. A replay makes the same decision again from the state and the event.

**DG-7.** The event of a request has the set of V-5, so the record has each field of the request in `from`. The withdrawal of such a field erases the event and the record (G-6). With a message, and with a plan after an earlier turn, the set is `all`, so the withdrawal of each field erases them. A withdrawal does not bring back data that went out.

**DG-8.** These are duties of the application:

- It MUST NOT send a request to a remote model in this form, also after an accepted disclosure. The receipt shows a decision. It does not show that a request went out.
- A person MUST read `derived` of each function before the activation of the declaration. Each path in it is a statement that a remote model can find out something about this field.
- It MUST do the screen with the rules of the declaration before it gives a message to the gate, and it MUST give the text of that result (I-12). The event of a refused request keeps its message in the store of the person.
- The text of an agreement for a function with `derived_turns` MUST tell the person that a request can show something about earlier messages, also of a different chat.
- After `agreement-missing`, it MUST show the present text of the agreement and ask the person (AG-8). It MUST NOT use a different function without the person to get around the refusal.

**DG-9.** The third form MAY have the member `screen`, an object with the rules of I-2. A value that is not in the shape of I-2 is a wrong shape (`invalid-shape`). The gate MUST use these rules with the mode `refuse`, for each value of `mode`, and it MUST NOT change a message. `mode` tells the application how it does its own screen: with `remove`, it shows the changed text to the person and then gives that text to the gate (I-12).

A request of a function with no agreement for one chat has no chat (DG-3, check 4), so it also has no message (E-6).

Example: the declaration has the rules of section 24. The member writes "Can I renew a book in 2027?" in the chat `chat-1`. The gate accepts the request, and the record has `"message": "screened"`. Then the member writes "Call 555 0123 4567", and the code is `text-has-number`.

**DG-10.** The person can withdraw an agreement or change a fact after the pass accepted a request. Thus the operation `release` tells if the decision is still current. It is a pure function of the inputs `declaration`, `graph`, `table`, `state`, `event`, `record` and `key`. `state` is the present state, `event` is the event of its last pass, `record` is the record of that pass, and `key` is its key (P-12). The core MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | The checks 1 to 4 of Z-6 pass. | The input of Z-6 | The code of Z-6 |
| 2 | The event has the kind `disclosure`. | `event` | `no-disclosure` |
| 3 | The record is JSON that N-1 permits, with the shape of a `record/3` (L-1). When it has the member `disclosure`, that member has exactly the members of DG-6 for its `result`, and each value has the type that DG-6 gives. | `record` | `invalid-release-record` |
| 4 | The key has 32 bytes. | `key` | `invalid-key` |
| 5 | The record has the ID, the type and the sequence of the event, its `event_tag` is the tag of the event with the key (P-12), and it has the member `disclosure`. The values of `function`, `parts`, `card` and `chat` in that member are those of the event. | `record` | `record-mismatch` |
| 6 | `declaration` of the record has the version and the digest of the declaration. | `record` | `declaration-mismatch` |
| 7 | `result` of `disclosure` is `accepted`. | `record` | `disclosure-refused` |
| 8 | The declaration has the function, and `destination` of `disclosure` is its destination. `disclosure` has the member `message` only when the event has a message, and always then. | `record` | `record-mismatch` |

Thus a decision is current only until the next event, as a reply and a display are (Z-6, DS-6). Each later event ends it: a withdrawal, a new fact, and also an event that changes nothing in the request. The code is then `out-of-order`. The application asks again with a new event of the kind `disclosure`. The operation does not do the checks of DG-3 again, because the state and the declaration are those of the decision.

The result MUST be `ok` with exactly these members: `status`, `disclosure`, the ID of the event, `sequence`, the sequence of the state, `function`, the ID of the function, and `destination`, the ID of the destination in the record. It is not the bytes of a request, and it is not a record that a request went out. The operation changes no state.

**DG-11.** These are duties of the part that sends a request to a remote model, when a later form opens a path. No part of this form sends one (DG-8).

- It MUST call `release` immediately before it writes `sent`, in the same turn of the host, with no pass between the two. An event in the queue is not in the state. Thus it MUST NOT send while the queue has an event with no pass: the event can be a withdrawal.
- It MUST make a new request key for each request, with 128 random bits or more, and it MUST write the key in the same transaction as `sent`. The key MUST NOT come from the ID of an effect, from a sequence or from data of the person. A session in memory starts again at the sequence `1`, so two sessions can have the same ID of an effect. With a key from that ID, a server can give one session the answer of a different one.
- It MUST NOT repeat a request with no answer by itself. The application asks the gate again, and the new request has a new key.
- With a store in memory, a reload of the page loses the record of `sent`, the answer and the receipt. The page MUST tell the person this before the first request. A new session MUST NOT repeat a request of an earlier session.
- A request that does work outside, for example a request of a service, needs a store that stays. It MUST NOT use a store in memory.

Example: a library desk has the function `next-step`. It selects a step with a model of a provider, and it declares the branch. The list has the step `renew-loan`, because the member is known, so the request can tell that the member gave a card number. The function declares this:

```json
{"id": "next-step", "use": "select", "route": "remote", "destination": "cloud-model", "agreements": ["cloud-chat"],
 "derived": ["member.card_number"], "instructions": "Select one step.", "limits": {}, "fields": ["member.branch"]}
```

The member agreed in the chat `chat-1` with the event `agree-1`. The application gives the event `ask-7` with this `data`:

```json
{"after": "6", "function": "next-step", "parts": [], "card": [], "chat": ["chat-1"], "message": []}
```

The record of the pass has this member:

```json
{"function": "next-step", "parts": [], "card": [], "chat": ["chat-1"], "destination": "cloud-model", "fields": ["member.branch"],
 "passages": [], "derived": ["member.card_number"], "agreements": [{"agreement": "cloud-chat", "event": "agree-1"}], "result": "accepted"}
```

With an empty array `derived` in the declaration, the code is `disclosure-undeclared`, and `subject` is `{"kind": "field", "id": "member.card_number"}`. After the member withdraws the agreement, the code is `agreement-missing`, and `subject` is `{"kind": "agreement", "id": "cloud-chat"}`.

Immediately after the pass of `ask-7`, `release` gives this result. After one more event, it gives the refusal `out-of-order`.

```json
{"status": "ok", "disclosure": "ask-7", "sequence": "7", "function": "next-step", "destination": "cloud-model"}
```

## 31. Seal of a store

A person or a program that can write to a store can change a record, for example the agreement in a state. The state has no tag, and the key of each pass is in the same store (P-13). A seal finds such a change, because its key is not in the store. A seal does not encrypt the store, and it does not control the access to the store.

This section has three pure operations: `seal` makes the tags of a content, `check-seal` checks a content, and `restore` makes the record from which a user continues after an old copy (SL-12 to SL-14). SL-7 to SL-11 have the rules of the host, of its store and of the place for the mark.

**SL-1.** The application gives three values, and none of them is in the store:

- the seal key, 32 random bytes;
- the name of the store, an ID with no data of the person. Each store has a different name, also when one key seals many stores;
- the mark: the number `queue`, the sequence of the last event of the queue, the number `passes`, the sequence of the last commit, and the number `sent`, the number of the effects of that commit that are `sent`. The application last kept these numbers outside the store. An event makes `queue` larger, a commit makes `passes` larger, and a write of `sent` makes `sent` larger. Thus each write of the store gives a larger mark, and each earlier copy is older than it.

The content of a store has three parts:

| Part | Value |
|---|---|
| The progress | The numbers of P-15 and one more number: `queue`, `passes`, `effects` and `sent`, and `records`, the number of the records in the store |
| The IDs | The ID of each event, in the order of the sequence, from 1. An erase removes no ID (P-18). A lost sequence and the sequence of a `start/2` have the empty string (SL-14). |
| The records | Each record with its reference (P-17) and its exact bytes |

**SL-2.** The seal has one tag for the progress, one for each ID and one for each record. A tag MUST be the string `hmac-sha256:` and the HMAC-SHA-256 value (RFC 2104) of a message with the seal key, as 64 lowercase hex digits. A message has these lines. Each line except the last one ends with the byte `0x0A`, and no byte comes after the last one. Each number is a count (N-5).

| Tag | Lines |
|---|---|
| Of the progress | `ottam-progress/1`, the name of the store, `queue`, `passes`, `effects`, `sent`, `records` |
| Of an ID | `ottam-id/1`, the name of the store, the sequence of the event, the ID |
| Of a record | `ottam-record/1`, the name of the store, the kind, the sequence, the number, the exact bytes of the record |

The bytes of a record can have the byte `0x0A`, and they are the last part. Thus two different records cannot give the same message. The name of the store is in each message, so a record of one store does not pass the check in a different store.

**SL-3.** The operation `seal` takes the inputs `store`, the name, `key`, the seal key, and `content`, the content with no tags. It MUST do these checks in this order:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | `store` is an ID. | `store` | `invalid-seal-input` |
| 2 | `key` has exactly 32 bytes. | `key` | `invalid-key` |
| 3 | Each number of the progress, and the sequence and the number of each record, is a count. The kind of each record is in the table of P-17. | `content` | `invalid-seal-input` |

The result MUST be `ok` with exactly the members `status`, `progress`, the tag of the progress, `ids`, an array with the tag of each ID, and `records`, an array with the tag of each record. The arrays have the order of the input. The operation does not check that the content is complete.

**SL-4.** The operation `check-seal` takes the inputs `store`, `key`, `mark` and `content`, the content with its tags. It MUST do these checks in this order. The first check that fails gives the refusal:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | `store` is an ID. | `store` | `invalid-seal-input` |
| 2 | `key` has exactly 32 bytes. | `key` | `invalid-key` |
| 3 | `queue`, `passes` and `sent` of the mark are counts, and `passes` is not more than `queue`. | `mark` | `invalid-seal-input` |
| 4 | Each number is a count, and the kind of each record is in the table of P-17. | `content` | `store-changed` |
| 5 | Each tag is the tag of SL-2. | `content` | `store-changed` |
| 6 | The content is complete (SL-5). | `content` | `store-changed` |
| 7 | `queue` of the progress is not less than `queue` of the mark, and `passes` of the progress is not less than `passes` of the mark. When the two values of `passes` are equal, `sent` of the progress is not less than `sent` of the mark. | `content` | `store-old` |

The time of the comparison of two tags MUST NOT depend on the position of the first byte that is different. The result MUST be `ok` with exactly the members `status`, `queue`, `passes` and `sent`, the numbers of the progress. They are the next mark. A refusal does not tell which record is wrong.

A store that is newer than the mark passes. The host can stop after it wrote the store and before the application keeps the new mark. An old copy of the complete store has correct tags, and only check 7 finds it. The check of `sent` is necessary: a copy from immediately before a write of `sent` has the effect as `pending`, and a host does a `pending` effect (F-5). Without the check, the effect occurs two times.

**SL-5.** A content is complete when each of these rules is true:

1. `passes` is not more than `queue`, `sent` is not more than `effects`, and `records` is the number of the records. The number of the IDs is `queue`.
2. No two records have the same reference. The number of a record is 1 or more. For each kind except `effect` and `delivery`, it is 1.
3. With `passes` `0`, no record has the kind `state`. In each other case, one record has the kind `state`, and its sequence is `passes`.
4. Each record of the kind `start` has the form of G-7 or of SL-13. Each sequence from 1 to `passes` is in one of these cases: it is in `erased` of the last start record, and no record has it; or it has a record `start` and a record `key`, and no record `event` or `pass`; or it has a record `event`, a record `pass` and a record `key`, and no record `start`.
5. Each sequence after `passes` up to `queue` has one record of the kind `event` and no other record. No record has the sequence 0 or a sequence after `queue`.
6. The effects of the last commit are there: with `passes` not `0`, the records of the kind `effect` with the sequence `passes` have exactly the numbers from 1 to `effects`.
7. For each record of the kind `delivery`, a record of the kind `effect` has the same sequence and the same number.

Thus the check finds a record that someone changed, added, removed or moved. Two cases stay. A person who has an earlier copy can put back an event that the host replaced with the same reference (G-6, G-8). The tag of that event is correct. And each tag is correct for a person who has the seal key.

**SL-6.** A seal is only as good as the place of its key. The application MUST keep the seal key and the mark outside the store and outside each copy of the store. It MUST NOT write the seal key to a log, to the telemetry or to a record. The seal does not stop a person who controls the process or the page of the application. In a browser with no install, the key and the store are in the same profile, so a program that can change the store can possibly also read the key. The application MUST NOT tell the person that the seal protects more than this.

**SL-7.** A seal is optional for the application. With a seal, the application gives the name of the store, the seal key and the place for the mark (SL-11) to the host at each start. The host MUST refuse the start in each of these cases:

- The name or the key does not pass the checks 1 and 2 of SL-3. The refusal has the reason code of that check.
- The store cannot keep the tags of SL-2, or the application gives no place for the mark.
- The store has content and no tags, or the tags do not pass the check of SL-9. Thus a store from before the seal gets `store-changed`. A later part has the first seal of such a store.
- The application gives no seal, and the store has tags. If the host cannot read whether the store has tags, it MUST NOT start.

A new store has no content and no tags, and it passes when the place has no mark or the mark 0. With a larger mark, a store with no content is an old copy. The first write gives it its tags. The host MUST NOT write the seal key to the store, to a record, to a log or to the telemetry.

**SL-8.** A store for a seal MUST keep the tag of the progress, the number of the records, the tag of each ID and the tag of each record. It MUST write each tag in the same transaction as the part that the tag covers. This applies to each event of the queue, each commit and each write of `sent`. An erase of a record MUST also erase its tag. The store does not have the key. In the transaction, it gives the present numbers with their tag and the new numbers to the host, and the host gives the new tags.

Before the host makes a new tag of the progress, it MUST check the earlier tag of the progress. If the earlier tag is not correct, the host MUST refuse the write with `store-changed`, and the store MUST NOT change. If not, the new tag hides the change. The store MUST refuse a write with no seal when it has tags, also a write of a host that started before the first tag.

**SL-9.** With a seal, the host MUST do these checks:

| When | Check |
|---|---|
| At the start, and each time that it reads the state | The tag of the progress, the tag of the state, and rule 3 of SL-5. Then the mark (SL-11) |
| After it gets the role of the writer (W-1), before its first write, call or pass | The operation `check-seal` with the complete content and the mark |
| When it reads one event, for example the event of the next pass | The tag of the progress and the tag of the event. An event that waits in the queue MUST be there. The event of the last commit, or a start record with its sequence, MUST be there. Then the mark (SL-11) |
| When it reads many records, for example for a replay or for a withdrawal | The operation `check-seal` with the complete content and the mark |
| In the transaction of each write, before the change | The tag of the progress (SL-8). Then the mark (SL-11) |

The host MUST read each part together with its tag and the progress in one consistent read. A program that changes the store between two checks is found at the next check of that part.

**SL-10.** After a check gives `store-changed` or `store-old`, the host MUST NOT do a pass, start a call, take an event or write to the store. It MUST NOT repair the store. Each later operation on the store MUST give the same refusal. The host MUST be able to return the role of the writer, and it MUST return the role when the check after W-1 fails.

The copy of a user (section 16) has no seal key. It MUST copy each tag as it is, and the target keeps the name of the store. If the target does not have the same tags, the copy MUST refuse with `copy-different`. The next host with the seal checks the target. An operation that reads a store with no host, and with no key, does not check the seal.

**SL-11.** The place for the mark is outside the store, and the application gives it. All hosts of one store MUST use the same place. The place MUST obey these rules:

- It tells if it has a mark. The mark 0 is a mark. If the place cannot tell this, it gives an error.
- After it keeps a mark with no error, the mark is there also after a stop.
- If the new mark is older than the mark that it has, it changes nothing and gives no error. The comparison and the write are one step. One mark is older than a second one when a store with its numbers does not pass check 7 of SL-4 with the second one.

The host MUST obey these rules:

1. It reads the mark immediately before each operation on the store, and it compares the numbers of that operation with this mark by check 7 of SL-4. An older store gives `store-old`. The order is important: a different host writes the store first and then the mark, so with the other order a correct store can look old.
2. It writes the store first and then the mark. After a write with no error, the place MUST have the new mark before the operation gives its result and before a call starts. Thus no copy from before a write of `sent` passes after the call of that effect starts.
3. After an error of a write, the host does not know if the store has the write. It MUST NOT give that mark to the place, because a mark that is newer than the store makes the store unusable.
4. When a check shows a correct store that is newer than the mark, the place gets the numbers of the store. Thus a stop between the store and the mark does not make the store unusable. An event that the store has already (E-5) also needs this check.
5. Before the first write to a new store, the place MUST have the mark 0. If the store has content and the place has no mark, the host MUST refuse the operation, and the store does not change. The application possibly lost the mark, so the host cannot find an old copy.

An error of the place is an error of the operation. The store can then have the write, for example the event of the application. The application can send the event again, and the result is then `duplicate`.

One case stays. After an error or a stop between the store and the place, the last write is not in the mark. Until the next operation of a host, a copy from before that write is not found. No call of an effect started from that write, and the operation gave no result to the application.

**SL-12.** The operation `restore` makes a new start for a user in two cases: an old copy of the store comes back and the person accepts it, or a store from before the seal gets its first seal. It takes these inputs: `cause`, the string `restore` or `first-seal`, `state`, the state of the store with each `sent` of F-13, or the state of P-6 for a store with no pass, `records`, each pass record and each start record of the store in the order of their sequences, `last`, the largest sequence that the user had, `time`, the time of the restore, and `key`, a new key of 32 bytes (P-13). For an old copy, `last` is the larger one of `queue` of the mark and `queue` of the store. The operation MUST do these checks in this order. The first check that fails gives the refusal:

| Order | Check | Input | Reason code |
|---|---|---|---|
| 1 | `cause` is `restore` or `first-seal`. | `cause` | `invalid-restore-input` |
| 2 | V-4 accepts the state. | `state` | `invalid-state` |
| 3 | The records pass the check 5 of G-4. | `records` | `invalid-restore-input` |
| 4 | `last` is a count that is not less than `sequence` of the state, and `last` plus 1 is a count. | `last` | `invalid-restore-input` |
| 5 | `time` has the form of N-7. | `time` | `invalid-restore-input` |
| 6 | `key` has exactly 32 bytes. | `key` | `invalid-key` |

The result MUST be `ok` with exactly the members `status` and `start`, the start record of SL-13. The operation reads no declaration, and it makes no call and no effect.

**SL-13.** The operation MUST convert the state by V-4 and then make these changes and no other:

1. Each agreement ends: the member `agreements` goes out of the state. The person possibly withdrew an agreement after the copy, and the copy does not show this. For a first seal, no tag shows that the person gave the agreement.
2. Each effect that is `pending` becomes `sent`. The host possibly did its call after the copy, so it MUST NOT start that call again as a new one. F-9 and F-10 then give the result. For a delivery and for a service, the result is unknown.
3. `sequence` becomes `last` plus 1.

The start record MUST be an object with exactly these members:

| Member | Value |
|---|---|
| `ottam` | The string `start/2` |
| `cause` | The input `cause` |
| `time` | The input `time` |
| `before` | `sequence` of the state before the operation |
| `sequence` | `last` plus 1 |
| `erased` | In the form of G-7: each sequence of `erased` of the last start record, each sequence with a `record/1` or a `record/2`, and each sequence after `before` up to `last`. |
| `state` | The complete state after the changes. V-4 accepts it as a `state/2`, and it has no `agreements` and no `pending` effect. It can have the set `all`. |
| `tag` | The tag of G-7, with the input `key` |

The sequences after `before` up to `last` are lost. No pass uses them again, so the ID of no effect comes back (F-3). This is important for the request key of a service (Q-7): a service can take a new request with an earlier key for a repeat.

A `record/1` and a `record/2` have no `from`, and `replay-4` cannot run them. Thus the store erases their sequences, as in G-6. The facts that came from them stay in the state.

**SL-14.** A `start/2` is a start record in each rule of sections 16 and 19 and of this section, with these differences:

- It has no event. The sequence of a `start/2` and each lost sequence have the empty string as their ID. An application can send a lost event again with its ID, because the store does not know that ID (E-5).
- For a withdrawal, it is also affected if its state has a set `all` (G-6).
- `replay-4` gives the result `start` for it. This proves only that the record has its tag.

After a restore or a first seal, the store has `queue` and `passes` equal to `sequence` of the start record, and `effects` and `sent` are 0. An event that waited in the queue of the copy does not get a pass. It can be an earlier agreement, and its sequence is a lost sequence. In this form no host does the operation. A later part has the rules of the host.

Example: the store of a member has 6 passes and the agreement `cloud-chat`. The member withdraws the agreement with event 7, and events 8 and 9 follow. An operator restores the copy with 6 passes, and the host stops with `store-old`. The member accepts the restore. The start record has `cause` `restore`, `before` 6, `sequence` 10 and `erased` from 7 to 9. The branch of the member is in the state, and the agreement is not. The next event has the sequence 11.

Example: the store `desk-member-1` has `queue` 4, `passes` 4 and `sent` 1, and the place has the same numbers. An operator restores the backup of the day before, with `queue` 2 and `passes` 2. Each tag in the backup is correct. The next event of the member gives `store-old`, and the event does not go into the store.

Example of a tag: the store `desk-member-1` has one pass with one effect, and the progress is `queue` 1, `passes` 1, `effects` 1, `sent` 1 and `records` 5. The message of the progress is `ottam-progress/1`, `desk-member-1`, `1`, `1`, `1`, `1`, `5`, each on its own line. If someone changes the branch in the state, `check-seal` gives `store-changed`. If someone puts back a complete copy from before the last commit, each tag is correct, and the mark has a larger number. The result is then `store-old`.
