# Host

This folder has the Go module of the host for one process. The host takes the events of one user, calls the core, commits each transition and does each effect. [SPEC.md](../SPEC.md) gives the rules, and the [quickstart](../docs/QUICKSTART.md) shows a complete example.

## Keys of the passes

The host makes a key of 32 random bytes for each new pass and gives it to `Commit` in the member `Key` of the transition (P-13). The store must write it in the same transaction as the state and the record, and it must keep it apart from the events and the records. Only the method `Keys` gives it. Do not put a key in a log or in an export of the records.

A store of the release `v0.1.0` has passes with no key. Its events, records and state need no change. Add a place for the keys, and let `Keys` name only the passes that have one.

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
