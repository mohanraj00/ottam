package core

import "slices"

// The plan of a reply (SPEC.md, section 23).

// The kinds of a reply text (Z-1).
const (
	textAnswer        = "answer"
	textCorrection    = "correction"
	textSaved         = "saved"
	textClarification = "clarification"
	textRequest       = "request"
	textReason        = "reason"
)

// The limits of C-4 for the reply texts, of E-6 for the parts of a plan and of Z-4 for the text of a reply.
const (
	maxReplyTexts   = 1024
	maxTextEntries  = 32
	maxTextWords    = 2048
	maxReplyParts   = 8
	maxReplyContent = 16384
)

// replyText is a reply text of the declaration (Z-1).
type replyText struct {
	id, kind string
	step     string   // Only for the kinds request and reason.
	ask      []string // Only for the kinds request and reason: 0 or 1 field path.
	entries  []entry
}

// entry is an entry of a reply text (Z-2): the words, the field of a slot, or a slot for the items of a type (Z-10).
type entry struct {
	words, field string
	list         *itemSlot
}

// name gives the name of a slot (MT-4), or an empty string for words.
func (e entry) name() string {
	if e.list != nil {
		return e.list.name()
	}
	return e.field
}

func asksStep(kind string) bool { return kind == textRequest || kind == textReason }

// textKnown is the part of check 7 of C-2 for a reply text (Z-1).
func textKnown(t value) bool {
	switch t.text("kind") {
	case textAnswer, textCorrection, textSaved, textClarification, textRequest, textReason:
		return true
	}
	return false
}

// textShape is the part of check 5 of C-2 for a reply text (Z-1, Z-2).
func textShape(t value) bool {
	if t.kind != kindObject || !isString(t, "id") || !isString(t, "kind") || !isArray(t, "text") || len(t.list("text")) == 0 {
		return false
	}
	slots := 0
	for _, e := range t.list("text") {
		if (isObject(e, "field") && isString(e, "field")) || itemSlotShape(e) {
			slots++
		} else if !isObject(e, "words") || !isString(e, "words") || e.text("words") == "" {
			return false
		}
	}
	switch kind := t.text("kind"); {
	case !textKnown(t):
		return true // Check 7 gives the code of an unknown kind.
	case asksStep(kind):
		ask, _ := t.get("ask")
		return isObject(t, "id", "kind", "text", "step", "ask") && isString(t, "step") && allStrings(ask) && len(ask.items) <= 1
	case kind == textCorrection || kind == textSaved:
		return isObject(t, "id", "kind", "text") && slots > 0
	}
	return isObject(t, "id", "kind", "text")
}

// textIDs is the part of check 6 of C-2 for a reply text. Check 7 gives the code of an unknown kind, so this check reads the
// step and the field of ask only for a known kind.
func textIDs(t value) bool {
	r := readText(t)
	return isID(r.id) && (!asksStep(r.kind) || isID(r.step)) && !slices.ContainsFunc(t.list("text"), func(e value) bool { return !itemSlotIDs(e) }) &&
		!slices.ContainsFunc(r.fields(), func(path string) bool { return !isFieldPath(path) })
}

// textInLimits is the part of check 12 of C-2 for a reply text (C-4).
func textInLimits(t value) bool {
	words := 0
	for _, e := range t.list("text") {
		words += len(e.text("words"))
		if l := readItemSlot(e); l != nil {
			words += len(l.between) + len(l.last)
		}
	}
	return len(t.list("text")) <= maxTextEntries && words <= maxTextWords
}

func readText(t value) replyText {
	r := replyText{id: t.text("id"), kind: t.text("kind")}
	if asksStep(r.kind) {
		r.step, r.ask = t.text("step"), texts(value{items: t.list("ask")})
	}
	for _, e := range t.list("text") {
		r.entries = append(r.entries, entry{words: e.text("words"), field: slot(e), list: readItemSlot(e)})
	}
	return r
}

// slot gives the field of a slot. An entry with words gives an empty string, which is not a field path, and an entry with an
// empty field gives a string that is also not a field path.
func slot(e value) string {
	if field, has := e.get("field"); has {
		if field.str == "" {
			return "."
		}
		return field.str
	}
	return ""
}

// fields gives the field of ask and of each slot with field.
func (r replyText) fields() []string {
	out := slices.Clone(r.ask)
	for _, e := range r.entries {
		if e.field != "" {
			out = append(out, e.field)
		}
	}
	return out
}

// slotNames gives the name of each slot in the order of the text (MT-4).
func (r replyText) slotNames() []string {
	var out []string
	for _, e := range r.entries {
		if name := e.name(); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// canAsk tells if the step of a reply text needs the field of ask (Z-2).
func (d *declaration) canAsk(r replyText) bool {
	at := slices.IndexFunc(d.needs, func(n needRule) bool { return n.outcome == d.stepMeets[r.step] })
	return !slices.ContainsFunc(r.ask, func(path string) bool {
		if at < 0 {
			return true
		}
		need := d.needs[at]
		reads := func(c calculation) bool { return c.id == need.calculation && slices.Contains(c.fields, path) }
		return !slices.Contains(need.fields, path) && !slices.Contains(d.services[need.service].fields, path) && !slices.ContainsFunc(d.calcs, reads)
	})
}

// planShape tells if data is the data of a reply (E-6).
func planShape(data value) bool {
	parts, _ := data.get("parts")
	card, _ := data.get("card")
	_, ok := count(data.text("after"))
	return isObject(data, "after", "parts", "card") && isString(data, "after") && ok && allStrings(parts) && allStrings(card) &&
		len(parts.items) <= maxReplyParts && len(card.items) <= 1 &&
		!slices.ContainsFunc(slices.Concat(parts.items, card.items), func(id value) bool { return !isID(id.str) })
}

// filledSize gives the size of the text with the value of each slot, and it builds no text. A value can be in many slots, so the
// caller checks the limit of Z-4 before fill. Each slot has its value, because slotsUnfilled found it.
func (s *state) filledSize(r replyText) int {
	size := 0
	for _, e := range r.entries {
		for _, piece := range s.pieces(e) {
			size += len(piece)
		}
	}
	return size
}

// fill gives the text with the value of each slot (Z-7, Z-10).
func (s *state) fill(r replyText) string {
	var out []byte
	for _, e := range r.entries {
		for _, piece := range s.pieces(e) {
			out = append(out, piece...)
		}
	}
	return string(out)
}

// positive tells if a score of a list of vazhi is larger than 0. The score is a decimal with no limit on its digits.
func positive(score string) bool {
	if score == "" || score[0] == '-' {
		return false
	}
	for i := 0; i < len(score); i++ {
		if score[i] >= '1' && score[i] <= '9' {
			return true
		}
	}
	return false
}

// plan does the checks of Z-4 on the plan of the event, apart from the comparison of after. It gives the parts and the card in
// the form of Z-7, or the code of the first check that fails.
func (p *pass) plan() (parts []value, card *value, code string) {
	ids, cards := texts(value{items: p.e.data.list("parts")}), texts(value{items: p.e.data.list("card")})
	held := 0
	if p.s.router != nil {
		held, _ = numbered(p.s.router.effect, 'e')
	}
	if len(cards) > 0 && p.newerRank(held) {
		return nil, nil, "stale-reply"
	}
	var plan []replyText // The parts, and then the card.
	for _, id := range slices.Concat(ids, cards) {
		r, has := p.d.replies[id]
		if !has {
			return nil, nil, "unknown-text"
		}
		plan = append(plan, r)
	}
	var shown *replyText
	if len(cards) > 0 {
		shown = &plan[len(ids)]
	}
	if hasTwice(ids) || (shown != nil && shown.kind != textReason) {
		return nil, nil, "invalid-reply-plan"
	}
	for i, r := range plan[:len(ids)] {
		question := r.kind == textClarification || r.kind == textRequest
		if r.kind == textReason || (question && i < len(ids)-1) ||
			(r.kind == textRequest && (shown == nil || r.step != shown.step || !slices.Equal(r.ask, shown.ask))) {
			return nil, nil, "invalid-reply-plan"
		}
	}
	if code := p.s.slotsUnfilled(plan); code != "" {
		return nil, nil, code
	}
	size := 0
	for _, r := range plan {
		size += p.s.filledSize(r)
	}
	if shown != nil {
		if code := p.offer(*shown); code != "" {
			return nil, nil, code
		}
	}
	if size > maxReplyContent {
		return nil, nil, "reply-too-long"
	}
	for _, r := range plan[:len(ids)] {
		parts = append(parts, obj("id", r.id, "kind", r.kind, "text", p.s.fill(r)))
	}
	if shown != nil {
		v := obj("id", shown.id, "step", shown.step, "ask", strs(shown.ask), "text", p.s.fill(*shown))
		card = &v
	}
	return parts, card, ""
}

// offer does the checks 7 to 10 of Z-4 on the text of the card.
func (p *pass) offer(r replyText) string {
	var list []value
	if p.s.router != nil {
		list = p.s.router.list.items
	}
	at := slices.IndexFunc(list, func(e value) bool { return isString(e, "step") && e.text("step") == r.step })
	switch {
	case at < 0:
		return "not-in-list"
	case !positive(list[at].text("score")):
		return "score-not-positive"
	case p.active(p.d.stepTask[r.step]) >= 0:
		return "task-active"
	case slices.ContainsFunc(r.ask, p.s.hasFact):
		return "field-known"
	}
	return ""
}

// reply is the pass of the plan of a reply (Z-4, Z-5). It tells if the plan is accepted.
func (p *pass) reply() bool {
	parts, _ := p.e.data.get("parts")
	card, _ := p.e.data.get("card")
	code := "stale-reply"
	if after, _ := count(p.e.data.text("after")); after == p.s.sequence {
		_, _, code = p.plan()
	}
	result := obj("parts", parts, "card", card, "result", "accepted")
	if code != "" {
		result = result.with("result", str("refused")).with("code", str(code))
	}
	p.planned = &result
	return code == ""
}

// currentPlan is check 5 of Z-6. s is the state after the pass of the event.
func currentPlan(d *declaration, s *state, e *event) (parts []value, card *value, ok bool) {
	after, _ := count(e.data.text("after"))
	if e.kind != "reply" || after != e.sequence-1 {
		return nil, nil, false
	}
	parts, card, code := (&pass{d: d, s: s, e: e}).plan()
	return parts, card, code == ""
}

// lastPass does the checks 1 to 4 of Z-6, which are also the first checks of CX-5 and MT-3.
func lastPass(files, graph, table, held, last []byte) (*declaration, *state, *event, *refusal) {
	d, fault := checkFiles(files, graph, table)
	if fault != nil {
		return nil, nil, nil, fault
	}
	s, ok := readState(held, form{second: true, third: true})
	if !ok {
		return nil, nil, nil, refuse("invalid-state", "state")
	}
	e, ok := readEvent(d, last, form{second: true, third: true})
	if !ok {
		return nil, nil, nil, refuse("invalid-event", "event")
	}
	if e.sequence != s.sequence {
		return nil, nil, nil, refuse("out-of-order", "event")
	}
	return d, s, e, nil
}

// Reply does the operation reply (Z-6): the text of the last reply, while no later event exists. state is the state after the
// last pass, and event is the event of that pass.
func Reply(declaration, graph, table, state, event []byte) Result {
	d, s, e, fault := lastPass(declaration, graph, table, state, event)
	if fault != nil {
		return fault.result()
	}
	parts, card, ok := currentPlan(d, s, e)
	if !ok {
		return refuse("no-reply", "event").result()
	}
	out := obj("status", "ok", "reply", e.id, "sequence", countText(s.sequence), "parts", arr(parts...))
	if card != nil {
		out = out.with("card", *card)
	}
	return Result{Status: "ok", json: out}
}
