package core

import "slices"

// The display of a reply (SPEC.md, section 27).

const (
	byFixed = "fixed"
	byModel = "model"
)

// displayShape tells if data is the data of a display (E-6).
func displayShape(data value) bool {
	parts, _ := data.get("parts")
	card, _ := data.get("card")
	after, _ := data.get("after")
	function, _ := data.get("function")
	output, _ := data.get("output")
	chat, _ := data.get("chat")
	message, _ := data.get("message")
	return isObject(data, "after", "parts", "card", "function", "output", "chat", "message") && planShape(obj("after", after, "parts", parts, "card", card)) &&
		allStrings(function) && output.kind == kindArray && len(function.items) <= 1 && len(function.items) == len(output.items) &&
		allStrings(chat) && allStrings(message) && len(chat.items) <= 1 && len(message.items) <= len(chat.items) &&
		!slices.ContainsFunc(chat.items, func(id value) bool { return !isID(id.str) }) &&
		!slices.ContainsFunc(message.items, func(m value) bool { return !messageFits(m.str) }) &&
		!slices.ContainsFunc(function.items, func(id value) bool { return !isID(id.str) }) &&
		!slices.ContainsFunc(output.items, func(v value) bool { _, ok := readOutput(v); return !ok })
}

// release is the result of the checks of DS-3.
type release struct {
	function string // An empty string for the fixed text.
	parts    []value
	card     *value
	chosen   selection // Only for the text of a model.
	cites    []value
	written  []string // The texts of the model, with their slots.
	turns    []value  // The sequences of the selected turns. nil for a function with no turns.
}

// release does the checks of DS-3 on the display of the event, apart from the comparison of after. It gives the code of the first
// check that fails.
func (p *pass) release() (release, string) {
	parts, card, code := p.plan()
	if code != "" {
		return release{}, code
	}
	functions, output := p.e.data.list("function"), p.e.data.list("output")
	if len(parts) == 0 && (card == nil || len(functions) > 0) {
		return release{}, "nothing-to-show"
	}
	if len(functions) == 0 {
		return release{parts: parts, card: card}, ""
	}
	f, fault := p.d.deviceFunction(functions[0].str)
	if fault != nil {
		return release{}, fault.reason
	}
	if f.use != useReply {
		return release{}, "unknown-function"
	}
	var plan []replyText
	for _, id := range p.e.data.list("parts") {
		plan = append(plan, p.d.replies[id.str])
	}
	chosen, undeclared := f.selectReply(plan, p.d.passages)
	if undeclared != "" {
		return release{}, "context-undeclared"
	}
	chat := p.e.data.list("chat")
	if f.turns > 0 && len(chat) == 0 {
		return release{}, "chat-missing"
	}
	written, _ := readOutput(output[0]) // The shape of the event has the shape of the output.
	parts, fault = p.d.modelParts(f, p.s, texts(value{items: p.e.data.list("parts")}), card, written)
	if fault != nil {
		return release{}, fault.reason
	}
	out := release{function: f.id, parts: parts, card: card, chosen: chosen}
	for _, m := range written {
		out.cites, out.written = append(out.cites, strs(m.cites)), append(out.written, m.text)
	}
	if f.turns > 0 {
		out.turns = []value{}
		for _, t := range p.s.turnsFor(f, chat[0].str) {
			out.turns = append(out.turns, str(countText(t.sequence)))
		}
	}
	return out, ""
}

// selected adds the members fields, lists and passages of a record (DS-5, DG-6).
func (d *declaration) selected(result value, chosen selection) value {
	fields, passages := arr(), arr()
	for _, path := range d.order {
		if slices.Contains(chosen.fields, path) {
			fields.items = append(fields.items, str(path))
		}
	}
	for _, one := range d.passages {
		if slices.Contains(chosen.passages, one.id) {
			passages.items = append(passages.items, str(one.id))
		}
	}
	result = result.with("fields", fields)
	if lists := d.mergeLists(chosen.lists); len(lists) > 0 {
		selected := arr()
		for _, l := range lists {
			selected.items = append(selected.items, obj("type", l.typ, "fields", strs(l.fields)))
		}
		result = result.with("lists", selected)
	}
	return result.with("passages", passages)
}

// display is the pass of a display (DS-3 to DS-5). It tells if the display is accepted.
func (p *pass) display() bool {
	parts, _ := p.e.data.get("parts")
	card, _ := p.e.data.get("card")
	var shown release
	code := "stale-reply"
	if after, _ := count(p.e.data.text("after")); after == p.s.sequence {
		shown, code = p.release()
	}
	result := obj("parts", parts, "card", card, "by", byFixed)
	if function := p.e.data.list("function"); len(function) > 0 {
		result = result.with("by", str(byModel)).with("function", function[0])
	}
	if code != "" {
		result = result.with("result", str("refused")).with("code", str(code))
	} else {
		if shown.function != "" {
			result = p.d.selected(result, shown.chosen).with("cites", arr(shown.cites...))
			if shown.turns != nil {
				result = result.with("turns", arr(shown.turns...))
			}
		}
		result = result.with("result", str("accepted"))
		p.keepTurn(shown)
	}
	p.displayed = &result
	return code == ""
}

// Display does the operation display (DS-6): the text of the last display, while no later event exists. state is the state after the
// last pass, and event is the event of that pass.
func Display(declaration, graph, table, state, event []byte) Result {
	d, s, e, fault := lastPass(declaration, graph, table, state, event)
	if fault != nil {
		return fault.result()
	}
	after, _ := count(e.data.text("after"))
	if e.kind != "display" || after != e.sequence-1 {
		return refuse("no-display", "event").result()
	}
	shown, code := (&pass{d: d, s: s, e: e}).release()
	if code != "" {
		return refuse("no-display", "event").result()
	}
	out := obj("status", "ok", "display", e.id, "sequence", countText(s.sequence), "by", byFixed)
	if shown.function != "" {
		out = out.with("by", str(byModel)).with("function", str(shown.function))
	}
	out = out.with("parts", arr(shown.parts...))
	if shown.card != nil {
		out = out.with("card", *shown.card)
	}
	return Result{Status: "ok", json: out}
}
