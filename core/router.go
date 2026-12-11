package core

import vazhi "github.com/mohanraj00/vazhi/core"

// This file is the one call point of the core for the router. No other file of the package imports
// the vazhi core. The call point is internal, and it is not a public contract.

// routed is a result of vazhi, as the JSON value that vazhi gives (C-3, U-4).
type routed struct {
	ok     bool
	reason string // Only in a refusal: the reason code of vazhi.
	input  string // Only in a refusal: the input that vazhi names.
	full   value  // The full result, with no change.
}

func routedResult(r vazhi.Result) routed {
	// The vazhi core writes strict JSON, so this read cannot fail. If it fails, the result is not ok.
	full, err := readJSON(r.JSON())
	return routed{ok: err == nil && r.Status == "ok", reason: r.Reason, input: r.Input, full: full}
}

// routerCheck does the vazhi check operation (C-3).
func routerCheck(graph, table []byte) routed { return routedResult(vazhi.Check(graph, table)) }

// routerAct does the vazhi act operation (U-2).
func routerAct(graph, table []byte, request value) routed {
	return routedResult(vazhi.Act(graph, table, request.json()))
}

// routerSuggest does the vazhi suggest operation (U-6).
func routerSuggest(graph, table []byte, request value) routed {
	return routedResult(vazhi.Suggest(graph, table, request.json()))
}

// routerReplay does the vazhi replay operation (Y-5).
func routerReplay(graph, table []byte, receipt value) routed {
	return routedResult(vazhi.Replay(graph, table, receipt.json()))
}
