package core

import "slices"

// The earlier turns of a chat (SPEC.md, section 28).

const (
	maxTurns       = 4    // The turns of a state (HT-3), and of a function (HT-1).
	maxTurnMessage = 4096 // The bytes of a message (E-6).
	maxTurnTexts   = 9    // 8 parts and a card.
)

// turn is one message of the person and the reply that ottam released for it (HT-3). Its set is always all (HT-7).
type turn struct {
	sequence      int
	chat, message string
	reply         []string
	facts         []input
}

func (t turn) json() value {
	facts := arr()
	for _, f := range t.facts {
		facts.items = append(facts.items, obj("field", f.field, "revision", countText(f.revision)))
	}
	return obj("sequence", countText(t.sequence), "chat", t.chat, "message", t.message, "reply", strs(t.reply), "facts", facts)
}

// readTurns reads the member turns of a state with the form of HT-3.
func (s *state) readTurns(list value) bool {
	if list.kind != kindArray || len(list.items) == 0 || len(list.items) > maxTurns {
		return false
	}
	last := -1
	for _, v := range list.items {
		reply, _ := v.get("reply")
		sequence, ok := count(v.text("sequence"))
		if !isObject(v, "sequence", "chat", "message", "reply", "facts") || !isString(v, "sequence") || !ok || sequence <= last || sequence > s.sequence ||
			!isIDMember(v, "chat") || !isString(v, "message") || !messageFits(v.text("message")) ||
			!allStrings(reply) || len(reply.items) == 0 || len(reply.items) > maxTurnTexts ||
			slices.ContainsFunc(reply.items, func(text value) bool { return text.str == "" }) || !revisionList(v, "facts") {
			return false
		}
		t := turn{sequence: sequence, chat: v.text("chat"), message: v.text("message"), reply: texts(reply)}
		var paths []string
		for _, f := range v.list("facts") {
			revision, _ := count(f.text("revision"))
			t.facts, paths = append(t.facts, input{field: f.text("field"), revision: revision}), append(paths, f.text("field"))
		}
		if !inOrder(paths) {
			return false
		}
		s.turns, last = append(s.turns, t), sequence
	}
	return true
}

func messageFits(message string) bool { return message != "" && len(message) <= maxTurnMessage }

// turnsFor gives the turns that a function gets (HT-5). A turn that is not current keeps its place in the window.
func (s *state) turnsFor(f function, chat string) []turn {
	var out []turn
	for _, t := range s.turns {
		if t.chat == chat {
			out = append(out, t)
		}
	}
	out = out[max(0, len(out)-f.turns):]
	return slices.DeleteFunc(out, func(t turn) bool {
		return slices.ContainsFunc(t.facts, func(used input) bool {
			return !slices.ContainsFunc(s.facts, func(now fact) bool { return now.field == used.field && now.revision == used.revision })
		})
	})
}

// slots gives the text with its slots and not with the values (HT-4).
func (r replyText) slots() string {
	out := ""
	for _, e := range r.entries {
		out += e.words
		if name := e.name(); name != "" {
			out += "[" + name + "]"
		}
	}
	return out
}

// keepTurn adds the turn of an accepted display to the state (HT-3).
func (p *pass) keepTurn(shown release) {
	message := p.e.data.list("message")
	if len(message) == 0 {
		return
	}
	t := turn{sequence: p.e.sequence, chat: p.e.data.list("chat")[0].str, message: message[0].str, reply: shown.written}
	used := slices.Concat(shown.chosen.fields, p.s.itemPaths(p.d.mergeLists(shown.chosen.lists)))
	for i, id := range slices.Concat(p.e.data.list("parts"), p.e.data.list("card")) {
		r := p.d.replies[id.str]
		used = append(used, r.fields()[len(r.ask):]...)
		for _, l := range r.itemSlots() {
			if l.field != "" {
				used = append(used, p.s.itemPaths([]neededList{{typ: l.typ, fields: []string{l.field}}})...)
			}
		}
		if i >= len(shown.written) {
			t.reply = append(t.reply, r.slots())
		}
	}
	for _, f := range p.s.facts { // In the byte order of the paths (P-6).
		if slices.Contains(used, f.field) {
			t.facts = append(t.facts, input{field: f.field, revision: f.revision})
		}
	}
	p.s.turns = append(p.s.turns, t)
	p.s.turns = p.s.turns[max(0, len(p.s.turns)-maxTurns):]
}
