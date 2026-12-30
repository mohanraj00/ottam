# Host

This folder has the Go module of the host for one process. The host takes the events of one user, calls the core, commits each transition and does each effect. [SPEC.md](../SPEC.md) gives the rules, and the [quickstart](../docs/QUICKSTART.md) shows a complete example.

## Keys of the passes

The host makes a key of 32 random bytes for each new pass and gives it to `Commit` in the member `Key` of the transition (P-13). The store must write it in the same transaction as the state and the record, and it must keep it apart from the events and the records. Only the method `Keys` gives it. Do not put a key in a log or in an export of the records.

A store of the release `v0.1.0` has passes with no key. Its events, records and state need no change. Add a place for the keys, and let `Keys` name only the passes that have one.

## A stop of the host

The first `Step` after a start gives a result to each effect that is `sent` and has no result event (F-9):

- For a `rank` effect, the host does the local call again. The result has the same bytes.
- For a `deliver` effect, the host does not repeat the delivery, because it cannot know if the delivery occurred. The script of the task gets the result `{"delivery": "unknown"}`, and the pass record has the code `delivery-unknown`.

An application that wants a second try must ask for it in the script: a new notification makes a new effect with a new ID. Then a person can get the same text two times. Do this only if a second copy does no harm, or if the receiver can find a copy. For that purpose, put a value in `body` that names the reminder, for example the ID of the loan and its date, and let the receiver ignore a second one. If a second copy can do harm, show the person that the state of the notification is not known.

## Local calculations

A declaration of the second form can name local calculations, for example a delivery price (section 15 of the specification). Give the implementation of each one in `Config.Calculations`, with the same digest as the declaration. The digest names the program and its fixed data. If you change the program, change the digest and activate a new declaration.

The member `calculations` of the state gives each result. Follow these rules when you show one:

- Show a value as current only when `status` is `current` and `declaration` is the digest of the activated declaration.
- If `status` is `waiting`, no result exists for the present inputs. The earlier value is not in the state.
- If `status` is `failed`, `code` gives the reason. With the code `calculation-input-missing`, `field` names the input that the person must give.
- If `marks` names a field, the last value that the person offered for it was refused. The result belongs to the earlier admitted value.

After the activation of a new declaration, the first pass starts each calculation again. If no event waits, submit an event, for example a submission with no proposal.

`CheckCalculations` runs each calculation with a current result again and names each one with a different value. A replay does not call a calculation.

## A new declaration

A pass record names the digest of its declaration. If a store has passes of an earlier declaration, give the files of that declaration in `Config.Earlier`. Only `Replay` reads them. Without these files, the replay gives `inputs-unavailable` for each such pass and for each later pass. Thus keep the files of each declaration that you activated.

## Write a store

A store keeps the records of one user. It has the methods of the interface `Store` in [store.go](store.go). The store `Memory` keeps the records only in memory.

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
	})
}
```

Only `New` is necessary. Each other member of `Options` shows one more part of the contract:

| Member | Tests that need it |
|---|---|
| `Reopen` | The store gives the same bytes after a stop and a new start. |
| `NewTwo` | Two users in one database stay apart. |
| `FailCommit` | A fault during `Commit` leaves the complete earlier state. |
| `FailWriteSent` | A fault during `WriteSent` leaves the earlier state and no delivery request. |
| `Deliveries` | `WriteSent` keeps each delivery request, one time and in order. |
| `Effects` | `Commit` keeps each effect record, in order. |

If a member is nil, `Run` skips its tests, and the output names the member. A skipped test shows nothing about the store. For a store that keeps its data after a stop, give `Reopen`, `FailCommit` and `FailWriteSent`.

## Change facts together

A submission can have a group of changes (E-7 and A-17 to A-20 of the specification). The gate admits all changes of the group or none. Use a group when one change is correct only with a different change, for example a membership type and the number of its persons.

- Give each change the revision that the person saw, in `expected_revision`. If the fact has a newer revision at the pass, the gate refuses the group with `stale-edit`. Give the fields that the person only read in `checks`.
- Give the decision in `Config.DecideGroup`. Its input has the facts before the group and the facts after it.
- A change with `remove` takes a fact out of the state. This is not an erase: the events and the records keep the earlier value. Do not tell the person that the value is erased.
- If the gate refuses the group, keep the text of the person in the form, show the present facts, and let the person decide. Do not send the edit again with a newer revision without the person.
- The other form of a submission, with `proposals` and `confirms`, has no expected revision. An edit in that form can replace a newer value.

## Copy a user to a different store

`Copy` copies each record of one user from a source store to a new empty store. It compares each record byte for byte, and it replays each pass from the target. The two stores must have the interface `CopyStore`, and `Memory` has it. `storetest.RunCopy` has the contract tests for a store that you write.

1. Stop the host of the user, or make sure that no event arrives. If the source changes during the copy, `Copy` refuses with `source-changed`.
2. Call `Copy` with the files of each declaration of the store.
3. If the error is nil, start the host with the target. If not, continue with the source. For a second try, use a new empty store.
4. Erase the source when you do not need it. `Copy` does not erase it.

If you put a store in a wrapper type, give the wrapper the methods of `CopyStore` too. If not, `Start` cannot read the mark of an incomplete copy, and the first `Step` gives the error of the store.

CAUTION: Do not run a host with each of the two stores at one time. The two stores then become different, and ottam cannot merge them.

`Copy` does no effect. An effect with no result keeps its state, and the host does the rules of a stop when it starts with the target. `Copy` calls no part of the application. The result has only numbers and the digest of the state. Write only the numbers to a log, because a person can test a guess of a small state against the digest.
