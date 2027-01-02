# Security boundary

This page gives the security boundary of the code of the release `v0.3.0`: the Go core in `core/`, the host for one process in `host/` and the two commands. The [release notes](docs/releases/v0.3.0.md) give the parts that are for a later release.

## Inputs

The core reads a declaration, a vazhi graph file, a vazhi table file, an activation record, the state of a user, each event and the output of each call of the application. It treats each one as data. It never loads or runs code from an input. It refuses an input that is not valid, with a reason code. It never uses a default in place of a missing value, apart from the list limit that the constitution gives.

The core is a pure function. It reads no clock, no file, no environment and no network, and it calls no model. The host of the release opens no network connection.

The loop runs only from an activated declaration. The host checks the activation record at the start, and it keeps its own copy of the declaration, the graph file and the table file.

A submission can only propose a fact. A fact goes into the state only through the admission gate, after the checks of the gate and the decision of the application. A step ID of an action or of a suggestion is data. Vazhi checks that the step is possible, and the core checks a suggested step against the ranked list.

A replay calls no part of the application. It uses the recorded output of each call.

The host makes a key for each pass, and the pass record has a keyed tag of the event. The replay finds a change of an event with the key. The key stays in the store of the user, and no record has it. The replay does not find a store in which a person replaced the events, the records and the keys together.

An application can give the host a seal key that is not in the store. The host then finds a record that a person with no key changed, added, removed or moved, and it does no pass and no call. With a mark that is also outside the store, it finds an old copy of the complete store, for example a restored backup. It does not stop a person who has the key or controls the process.

A withdrawal erases a value and each record that it reached, in one transaction of the store. It erases only records in the store that the host uses. The sources of an item show what a call received, and they have names of fields and no value. If the sources are not known, the host refuses the withdrawal until the application accepts the erase of each value with no known sources.

One host at a time has the role of the writer. The store checks the role in each write of the loop. The role does not stop a call that an earlier host started.

## Not in the release

The disclosure gate is for a later release. The release has no function, no model call and no network connection that carries data of a user. The record of the activation does not say who approved the declaration.

## What the application must do

- Decide the admission of each fact. Ottam does not check that a fact is true.
- Check the actor and the tenant of each incoming action.
- Make each service check that the user can do the action. Do not accept a request only because ottam sent it: a person who can write to the store of a user can also make a false request.
- Check the identity of the person before a withdrawal, and tell the person its limits first. Erase the value in each backup, replica and log of the database.
- Do not put a value of a user in an ID. A withdrawal does not erase an ID.
- Declare each field that a function sends, and each use of the data that needs the agreement of the user.
- Tell the user, in a prominent place, what it shares and what it uses.
- Own access control, tenant isolation, deletion and residency for each store. A pass record has data of the user: its member `calls` has the input of each call of the application.
- Protect the keys of the passes in the store. A person with a record and its key can test each value of a small set against the tag of the event.
- With a seal, keep its key and its mark outside the store and outside each backup of the store. A mark that goes back together with the store does not show an old copy. Without a seal, the host does not find a change of the store.
- Keep credentials out of the declaration, the state, the receipts, the logs and the telemetry.

## Reporting

Use neutral data when you report a problem. For a possible vulnerability, use GitHub private vulnerability reporting. Do not post sensitive payloads or exploit details in a public issue. No response time is promised.
