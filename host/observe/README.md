# Local observation fixture (#89)

This package implements the bounded report of O-1 to O-4. It is a process-local recorder. Its report has no link to a user store record and no send operation. An application discards the recorder when it closes the local host. The Go host in this checkout is exercised by a fixture with wrappers around its interfaces. Integration into the host and device host is a separate seam. The fixture uses the released context API of #93 and state lifetime rule of #71 in v0.3.0.

The package limits are 1024 entries and 24 hours. At those limits, the compact JSON report is at most 52,282 bytes. The fixture uses smaller limits. An entry expires on the next read or write of the recorder. A close clears the ring. A copy of a report must stay within the same local retention policy.

The fixture measures queue intake, application admission decisions, commit, rank, local calculation, effect recovery, and replay. The admission decision is only the application call of A-8. It does not measure the entire gate. The fixture has no browser render, model or external delivery channel. The delivery of T-7 is a local record. The disk fault fixture models a process stop while the test process stays live. Its recorder is in that test process. A real process stop loses its recorder. The recovery record in the store is the source of the next observation. The recovery timing in this fixture includes the restart, search and result pass.

## Fixed synthetic workload and expected results

The library desk uses the existing declaration, graph, table and activation fixtures. The event clock is fixed at 2026-12-15 09:00:00 UTC. The elapsed clock is the monotonic clock of the process. The observed mode has 64 entries and a retention interval of 60 seconds. Each trial starts with an empty store and a new recorder. The baseline has the same calls and assertions with a disabled recorder.

Before any run, these are the expected outcomes:

- An initial queue write is cancelled before the write. It gives an aborted attempt and no event. The same form can then be submitted.
- Form with card `LIB0042` and branch `North`: queued, two admitted decisions. One successful commit, one rank call, one rank result pass. The branch has revision 1.
- A duplicate form: duplicate. No new pass. A malformed event: refused. No new pass.
- A valid edit of the branch to `South`: queued. The application refuses it with code `policy`. The first commit attempt gets a synthetic timeout before the write, and the retry commits the refusal. The branch stays `North` at revision 1. Both admission decisions are refused, since the pass runs twice.
- A renewal action: queued. The action pass commits, and the process stops after the write of `sent` for the delivery. The fixture records an unknown effect outcome. A new writer recovers the result `unknown`, commits the result pass and completes the task. The completed instance is in one pass record and no task instance stays in the state (K-7). The old delivery request stays once, and the late duplicate result does not create a pass.
- Replay gives five `equal` comparisons, no new delivery and no application calls. Recovery gives one result pass. A closed recorder gives no report and the same state and pass results.
- Separate toy shop: an order of weight 2, zone 4 gives price 6.00, one calculation call and successful replay. An error from the calculation gives `failed` with no raw error in diagnostics.

Paired report (`TestObserverMeasurement`): 60 consecutive paired trials of the library workload, alternating baseline-first and observed-first. No excluded warm-up trials. Each trial times the complete sequence after the initial start, including refusal, duplicate, timeout, retry, stop, restart, late result and replay. Each operation is also timed from before its call until return. All attempts are included; each trial must have the expected results above. Report nearest-rank p50 and p95 (ceil(p*n)), count and total elapsed for both modes, and the percentage change in p95 of the complete sequence. Do not stop a run to remove a slow sample. The toy shop is a correctness fixture, outside this measurement. This report has no limit, because it cannot find a change of 5%: with no recorder in either mode (`OTTAM_OBSERVER_CONTROL=1`), 5 of 20 runs gave more than 5%.

Direct cost (`TestObserverDirectCost`): the target is at most 5% of the library workload. The share is (21 attempts x the p95 of the batch means + one life of a recorder) / the p50 of 60 sequences with no recorder. A batch is 105,000 pairs of `Begin` and `End` on a full ring of 64 entries, and there are 60 batches. A life is `New`, an empty `Snapshot` and `Close`. In the same run, a control adds a wait of 10% of the sequence, and the method must then give more than 5%, else the run fails. The method measures the time in the recorder only. It does not measure indirect effects, for example on the processor cache or on concurrent calls.

Result on 2026-12-30, one run, Linux, 8 vCPUs, Go 1.27.2, `GOMAXPROCS=2`:

| Value | Result |
|---|---:|
| Share of the recorder in one sequence | 0.079% |
| Share with the added wait (control) | 10.18% |
| p50 of the sequence with no recorder | 10.34 ms |
| One life of a recorder | 2.9 µs |
| Paired report, recorder in the second mode, p95 | +2.2% |
| Paired report, no recorder in either mode, p95 | -5.6% |

Before this method, two paired runs with the limit of 5% gave 18.20% and 8.28%. They are misses of that method. The [method](https://github.com/mohanraj00/ottam/pull/95#issuecomment-8236913216) was set before the run, and the [result](https://github.com/mohanraj00/ottam/pull/95#issuecomment-8236944522) gives the evidence.

The actual device store, withdrawal list, restore, typed binding and render still require the released Aavanam and Mugham contracts. Vazhi core v0.2.0 is the host module's current pin. The `v0.2.0` Ottam tags contain F-9 and M-1 to M-9. The v0.3.0 release has the writer, source, withdrawal, context and state lifetime rules. The device store and binding integrations still need their own producer pins.


## Stage 2 integration points (#14 and #54)

The first fixture base was `8aeb9b1`. The next base used the context API on `4001316` (#93). The current fixture uses the release v0.3.0, with the local core and host modules and the released vazhi core v0.2.0. Ottam `v0.3.0`, `core/v0.3.0` and `host/v0.3.0` all name `4e76fed4b3ff8b6d95b0a26244235ac8a5325c57`. The removal of a completed task instance under K-7 changes the final state expectation. The pass history and the five replay comparisons stay. The stage 2 device integration still requires the producer releases below.

| Part | Contract and acceptance case |
|---|---|
| Device store | Aavanam #318, #319, #320 and #286. Map the host record kinds and opaque references of P-15 to P-18 to one user store. Keep the state sequence apart from the store revision. A transaction commits each pass and receipt together. A second writer cannot commit, also after a stop or loss of the writer role. Test `storetest` against the released device profile and run a real two-tab writer test. |
| Erase and restore | Aavanam #321. A withdrawal applies G-8 to each affected record and commits the start record. An encrypted backup restores only after it applies the current withdrawal list, which the person keeps outside the device in stage 2. Test removal of one fact, the effects and records that it reached, a retry of its event ID, a late effect result, an independent fact that stays and replay with `erased`, `start` and `equal` as applicable. Test old backups and an interrupted restore. |
| Typed binding | Mugham #355 to #363. Use the declared bind point and its type, range and opaque revision. The wrapper sends an edit through A-8 and uses the receipt to show the result at the field. A stale revision, invalid edit, and changed meaning refuse or ask again as defined by the binding and change contracts. Keep unsubmitted edits in memory and show an independent admitted field after a refusal. |
| Browser | Use the Go cores as WebAssembly with the released vazhi device form (#38). Compare device results with the same core vectors. Record size and start time on the declared phone workload after its limits and expected results are set. The browser observer uses the same stage and result codes, a monotonic clock in the worker, process-local bounds and no export. |
| Change of declaration | #54 needs a checked change record for the exact pair of activations. The change of state and version pointer and the receipt commit together. A changed meaning with identical choices needs a new decision. A late service result belongs to its original request, and a late rank result cannot become the new list. The current `state/2` and `record/3` already have source tracking, so the next version of the change record must fit these forms. Check the change contract before it is implemented. |

At the dependency check, Aavanam #319 and vazhi #38 were closed. The other device store and backup issues and each of the Mugham typed binding issues were open. The newest Mugham release was v1.4.0. These observations do not establish a released producer for the device store or typed edit contracts. Pin and verify the actual producer releases before the device run. The fixture tests on the Go memory store are an independent tier.

A stage 3 count collector uses only counters from an approved declaration, with its own clipping, noise, consent, budget, group size and rate limits. A report of this package is local. It has detailed durations and cannot itself be an upload. Stage 5 delivery proof needs an independent synthetic receiver and a result that comes from evidence of that receiver. Stage 6 tuning needs valid aggregates and proof of an outcome, including an abstention case. O-1 to O-4 neither prove these contracts nor require one of them to start a local observer.
