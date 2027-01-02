package core

import "slices"

// The output of a model (SPEC.md, section 26).

// questionMarks are the characters of MT-5.
var questionMarks = []rune{0x003F, 0x037E, 0x055E, 0x061F, 0x2047, 0x2048, 0x2049, 0xFE56, 0xFF1F}

// modelText is a text that a model wrote for one part of a reply (MT-1). spans has the words and the slots of text.
type modelText struct {
	id, text string
	cites    []string
	spans    []entry
}

// readOutput reads the output for a function with the use reply (MT-1).
func readOutput(v value) ([]modelText, bool) {
	parts, _ := v.get("parts")
	if !isObject(v, "parts") || !listOfObjects(parts, func(p value) bool {
		cites, _ := p.get("cites")
		return isObject(p, "id", "text", "cites") && isString(p, "id") && isString(p, "text") && p.text("text") != "" && allStrings(cites)
	}) {
		return nil, false
	}
	var out []modelText
	for _, p := range parts.items {
		out = append(out, modelText{id: p.text("id"), text: p.text("text"), cites: texts(value{items: p.list("cites")})})
	}
	return out, true
}

// split finds the slots of the text (MT-4). The result is false when a bracket is not a part of a slot of r, or when a slot of r is
// not in the text.
func (m *modelText) split(r replyText) bool {
	slots := r.slotNames()
	var found []string
	start, open := 0, -1
	for i := 0; i < len(m.text); i++ {
		switch m.text[i] {
		case '[':
			if open >= 0 {
				return false
			}
			open = i
		case ']':
			if open < 0 || !slices.Contains(slots, m.text[open+1:i]) {
				return false
			}
			name := m.text[open+1 : i]
			at := slices.IndexFunc(r.entries, func(e entry) bool { return e.name() == name })
			m.spans = append(m.spans, entry{words: m.text[start:open]}, r.entries[at])
			if !slices.Contains(found, name) {
				found = append(found, name)
			}
			start, open = i+1, -1
		}
	}
	m.spans = append(m.spans, entry{words: m.text[start:]})
	return open < 0 && !slices.ContainsFunc(slots, func(name string) bool { return !slices.Contains(found, name) })
}

// questions tells if the question marks of the text obey MT-5. A slot has no question mark, because the name of a slot has none.
func (m *modelText) questions(kind string) bool {
	n := 0
	for _, c := range m.text {
		if slices.Contains(questionMarks, c) {
			n++
		}
	}
	return n == 0 || (n == 1 && (kind == textClarification || kind == textRequest))
}

// cited tells if the citations of the text obey MT-6. permitted has the passages of the text in the function.
func (m *modelText) cited(permitted []string) bool {
	return (len(m.cites) > 0 || len(permitted) == 0) && !hasTwice(m.cites) &&
		!slices.ContainsFunc(m.cites, func(id string) bool { return !slices.Contains(permitted, id) })
}

// ModelOutput does the operation model-output (MT-3): it checks the output of a model for a context, and it gives the texts with the
// values of the facts, or the selected step. event is the event of the last pass of state, and call names the function and the
// sequence of the context. The operation calls no model.
func ModelOutput(declaration, graph, table, state, event, call, output []byte) Result {
	d, s, e, fault := lastPass(declaration, graph, table, state, event)
	if fault != nil {
		return fault.result()
	}
	if len(call) > maxBytes {
		return refuse("file-too-large", "call").result()
	}
	if len(output) > maxBytes {
		return refuse("file-too-large", "output").result()
	}
	c, err := readJSON(call)
	sequence, counted := count(c.text("sequence"))
	if err != nil || !isObject(c, "function", "sequence") || !isIDMember(c, "function") || !isString(c, "sequence") || !counted {
		return refuse("invalid-output-call", "call").result()
	}
	f, fault := d.deviceFunction(c.text("function"))
	if fault != nil {
		return fault.result()
	}
	if sequence != s.sequence {
		return refuse("output-stale", "call").result()
	}
	chosen, fault := d.choose(f, s, e)
	if fault != nil {
		return fault.result()
	}
	v, err := readJSON(output)
	if err != nil {
		return refuse("invalid-output", "output").result()
	}
	out := obj("status", "ok", "function", f.id, "event", e.id, "sequence", countText(s.sequence))
	if f.use == useSelect {
		step, _ := v.get("step")
		if !isObject(v, "step") || !allStrings(step) || len(step.items) > 1 {
			return refuse("invalid-output", "output").result()
		}
		if len(step.items) == 1 && !slices.ContainsFunc(chosen.route.items[1].items, func(listed value) bool { return listed.str == step.items[0].str }) {
			return refuse("output-step", "output").result()
		}
		return Result{Status: "ok", json: out.with("step", step)}
	}
	written, ok := readOutput(v)
	if !ok {
		return refuse("invalid-output", "output").result()
	}
	_, card, _ := currentPlan(d, s, e)
	parts, fault := d.modelParts(f, s, texts(value{items: e.data.list("parts")}), card, written)
	if fault != nil {
		return fault.result()
	}
	out = out.with("parts", arr(parts...))
	if card != nil {
		out = out.with("card", *card)
	}
	return Result{Status: "ok", json: out}
}

// modelParts does the checks 9 to 13 of MT-3 and gives the member parts of MT-7. plan has the IDs of the parts of an accepted plan,
// and card has its card. The function declares each text of the plan.
func (d *declaration) modelParts(f function, s *state, plan []string, card *value, written []modelText) ([]value, *refusal) {
	if !slices.EqualFunc(plan, written, func(id string, m modelText) bool { return id == m.id }) {
		return nil, refuse("output-parts", "output")
	}
	permitted := func(id string) []string {
		return f.texts[slices.IndexFunc(f.texts, func(t functionText) bool { return t.id == id })].passages
	}
	for _, check := range []struct {
		code   string
		passes func(m *modelText) bool
	}{
		{"output-slot", func(m *modelText) bool { return m.split(d.replies[m.id]) }},
		{"output-question", func(m *modelText) bool { return m.questions(d.replies[m.id].kind) }},
		{"output-citation", func(m *modelText) bool { return m.cited(permitted(m.id)) }},
	} {
		for i := range written {
			if !check.passes(&written[i]) {
				return nil, refuseSubject(check.code, "output", "text", written[i].id)
			}
		}
	}
	size := 0
	if card != nil {
		size = len(card.text("text"))
	}
	for _, m := range written {
		size += s.filledSize(replyText{entries: m.spans})
	}
	if size > maxReplyContent {
		return nil, refuse("output-too-large", "output")
	}
	var parts []value
	for _, m := range written {
		cites := arr()
		for _, id := range m.cites {
			p := d.passages[slices.IndexFunc(d.passages, func(p passage) bool { return p.id == id })]
			cites.items = append(cites.items, obj("passage", p.id, "source", p.source, "version", d.passageSources[p.source].version,
				"start", countText(p.start), "end", countText(p.end)))
		}
		parts = append(parts, obj("id", m.id, "kind", d.replies[m.id].kind, "text", s.fill(replyText{entries: m.spans}), "cites", cites))
	}
	return parts, nil
}
