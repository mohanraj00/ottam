// Package core is the ottam core: the operations check, start, intake, pass, withdraw, replay, view, edit, reply, context, model-output, display and screen of SPEC.md.
//
// Each operation is a pure function of its inputs. It gets the exact bytes of each input, and it
// returns one result. It reads no clock, no random source, no environment, no file and no network
// (C-1, P-4). The package keeps no data between two calls.
package core

// Subject is the ID that a refusal names (X-3).
type Subject struct {
	Kind string // "fact-type", "field", "outcome", "step", "task", "event-type", "calculation", "service", "view", "text", "function", "passage" or "source".
	ID   string
}

// Result is the result of an operation (X-1). JSON gives its JSON form.
type Result struct {
	Status  string   // "ok" or "refused".
	Reason  string   // Only in a refusal: a reason code of X-6.
	Input   string   // Only in a refusal: the name of the input that has the fault (X-2).
	Subject *Subject // Only in a refusal whose reason code has a subject (X-3).

	Version   string // check and start: the version of the declaration.
	Digest    string // check and start: the digest of the declaration.
	ListLimit string // check: the list limit, a count (C-5).

	Kind string // intake: the kind of the event (E-3).

	State   []byte   // pass: the state of the user after the pass, as JSON (P-7).
	Effects [][]byte // pass: the effect records that the pass made, each as JSON, in their order (P-7).
	Record  []byte   // pass: the pass record, as JSON (P-11).

	Start  []byte   // withdraw: the start record, as JSON (G-7). State has its state.
	Erase  []int    // withdraw: the sequences that the store erases, in order (G-6).
	Queued [][]byte // withdraw: the events that replace an affected event of the queue, in order (G-6).

	Data []byte // edit: the data of the submission, as JSON (J-7). context: the context of the call, as JSON (CX-8).
	Part string // context: only in a refusal with the reason context-part-too-large, the name of the part (CX-4).

	Text string // screen: the text that passed the screen (I-11).

	json value
}

// JSON gives the result as one JSON object, in the form of SPEC.md.
func (r Result) JSON() []byte { return r.json.json() }

// refusal is a refusal before it becomes a result.
type refusal struct {
	reason  string
	input   string
	subject *Subject
	vazhi   *value
}

func refuse(reason, input string) *refusal { return &refusal{reason: reason, input: input} }

func refuseSubject(reason, input, kind, id string) *refusal {
	return &refusal{reason: reason, input: input, subject: &Subject{Kind: kind, ID: id}}
}

func (f *refusal) result() Result {
	r := Result{Status: "refused", Reason: f.reason, Input: f.input, Subject: f.subject}
	r.json = obj("status", "refused", "reason", f.reason, "input", f.input)
	if f.subject != nil {
		r.json.members = append(r.json.members, member{"subject", obj("kind", f.subject.Kind, "id", f.subject.ID)})
	}
	if f.vazhi != nil {
		r.json.members = append(r.json.members, member{"vazhi", *f.vazhi})
	}
	return r
}
