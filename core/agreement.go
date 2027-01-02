package core

import "slices"

// The destinations and the agreements (SPEC.md, section 29).

// The limits of C-4 and of AG-5.
const (
	maxDestinations = 64
	maxAgreements   = 64
	maxAgreed       = 256
)

const (
	spanStore = "store"
	spanChat  = "chat"
)

// destination is a place outside the store that can get data of a person (AG-1).
type destination struct{ id, party, retention string }

func (t destination) json() value { return obj("id", t.id, "party", t.party, "retention", t.retention) }

func destinationShape(v value) bool {
	return isObject(v, "id", "party", "retention") && isString(v, "id") && isString(v, "retention") && isString(v, "party") &&
		(v.text("party") == "operator" || v.text("party") == "provider")
}

// agreement is one use of the data that needs the agreement of the person (AG-2).
type agreement struct {
	text, span   string
	destinations []string
}

// agreed is an agreement that the person gave (AG-5).
type agreed struct {
	agreement, text, event, time string
	chat                         []string // Empty, or the ID of one chat.
	destinations                 []destination
}

// key gives the place of an entry. No ID has a zero byte, so an entry with no chat is the first one.
func (a agreed) key() string { return agreedKey(a.agreement, a.chat) }

func agreedKey(id string, chat []string) string {
	for _, one := range chat {
		id += "\x00" + one
	}
	return id
}

// agreementsShape is the part of check 5 of C-2 for the destinations and the agreements.
func agreementsShape(top value) bool {
	destinations, some := top.get("destinations")
	agreements, any := top.get("agreements")
	return (!some || listOfObjects(destinations, destinationShape)) && (!any || listOfObjects(agreements, func(v value) bool {
		named, _ := v.get("destinations")
		return isObject(v, "id", "text", "span", "destinations") && isString(v, "id") && isString(v, "text") && isDigest(v.text("text")) &&
			isString(v, "span") && (v.text("span") == spanStore || v.text("span") == spanChat) && allStrings(named)
	}))
}

// agreementsIDs is the part of check 6 of C-2 for the destinations and the agreements.
func agreementsIDs(top value) bool {
	bad := func(v value) bool { return !isID(v.text("id")) }
	return !slices.ContainsFunc(top.list("destinations"), bad) && !slices.ContainsFunc(top.list("agreements"), func(v value) bool {
		return bad(v) || slices.ContainsFunc(v.list("destinations"), func(id value) bool { return !isID(id.str) })
	})
}

// readAgreements reads the destinations and the agreements. The result is false when a retention is not a count (check 8 of C-2).
func (d *declaration) readAgreements(top value) bool {
	numbers := true
	d.destinations, d.agreements = map[string]destination{}, map[string]agreement{}
	for _, v := range top.list("destinations") {
		_, ok := count(v.text("retention"))
		numbers = numbers && ok
		d.destinations[v.text("id")] = destination{v.text("id"), v.text("party"), v.text("retention")} // Check 11 refuses a second one.
	}
	for _, v := range top.list("agreements") {
		d.agreements[v.text("id")] = agreement{v.text("text"), v.text("span"), texts(value{items: v.list("destinations")})}
	}
	return numbers
}

// twiceInAgreements is the part of check 11 of C-2 for the destinations and the agreements.
func twiceInAgreements(top value, destinations, agreements *smallest) {
	for name, id := range map[string]*smallest{"destinations": destinations, "agreements": agreements} {
		var ids []string
		for _, v := range top.list(name) {
			ids = append(ids, v.text("id"))
		}
		twice(ids, id)
	}
	for _, v := range top.list("agreements") {
		twice(texts(value{items: v.list("destinations")}), destinations)
	}
}

// unknownDestination is check 34 of C-2.
func (d *declaration) unknownDestination() (id smallest) {
	for _, a := range d.agreements {
		for _, name := range a.destinations {
			if _, has := d.destinations[name]; !has {
				id.add(name)
			}
		}
	}
	for _, f := range d.functions {
		if _, has := d.destinations[f.destination]; f.route == routeRemote && !has {
			id.add(f.destination)
		}
	}
	return id
}

func chatShape(v value) bool {
	chat, _ := v.get("chat")
	return allStrings(chat) && len(chat.items) <= 1 && !slices.ContainsFunc(chat.items, func(id value) bool { return !isID(id.str) })
}

// agreementEventShape tells if data is the data of an event of the kind agreement (E-6).
func agreementEventShape(data value) bool {
	given := isObject(data, "agreement", "chat", "text") && isString(data, "text") && isDigest(data.text("text"))
	withdrawn := isObject(data, "agreement", "chat", "withdraw") && isString(data, "withdraw") && data.text("withdraw") == "yes"
	return (given || withdrawn) && isIDMember(data, "agreement") && chatShape(data)
}

// agree is the pass of an event of the kind agreement (AG-4, AG-6). It tells if the event is accepted.
func (p *pass) agree() bool {
	id, chat := p.e.data.text("agreement"), texts(value{items: p.e.data.list("chat")})
	at, held := slices.BinarySearchFunc(p.s.agreements, agreedKey(id, chat), func(a agreed, key string) int { return compare(a.key(), key) })
	answer, code := "given", ""
	if _, withdraw := p.e.data.get("withdraw"); withdraw {
		answer = "withdrawn"
		if held {
			p.s.agreements = slices.Delete(p.s.agreements, at, at+1)
		} else {
			code = "agreement-not-given"
		}
	} else {
		declared, known := p.d.agreements[id]
		switch {
		case !known:
			code = "unknown-agreement"
		case (declared.span == spanChat) != (len(chat) == 1):
			code = "agreement-chat"
		case declared.text != p.e.data.text("text"):
			code = "agreement-text-changed"
		case !held && len(p.s.agreements) >= maxAgreed:
			code = "agreement-limit"
		default:
			entry := agreed{agreement: id, chat: chat, text: declared.text, event: p.e.id, time: p.e.full.text("time"), destinations: p.d.terms(declared)}
			if held {
				p.s.agreements[at] = entry
			} else {
				p.s.agreements = slices.Insert(p.s.agreements, at, entry)
			}
		}
	}
	result := obj("agreement", id, "chat", strs(chat), "answer", answer, "result", "accepted")
	if code != "" {
		result = result.with("result", str("refused")).with("code", str(code))
	}
	p.agreed = &result
	return code == ""
}

// terms gives the destinations of an agreement in the byte order of their IDs (AG-5).
func (d *declaration) terms(a agreement) (out []destination) {
	for _, name := range a.destinations {
		out = append(out, d.destinations[name])
	}
	slices.SortFunc(out, func(a, b destination) int { return compare(a.id, b.id) })
	return out
}

// readAgreed reads the member agreements of a state with the form of AG-5.
func (s *state) readAgreed(list value) bool {
	if list.kind != kindArray || len(list.items) == 0 || len(list.items) > maxAgreed {
		return false
	}
	var keys []string
	for _, v := range list.items {
		destinations, _ := v.get("destinations")
		if !isObject(v, "agreement", "chat", "text", "destinations", "event", "time") || !isIDMember(v, "agreement") || !isIDMember(v, "event") || !chatShape(v) ||
			!isString(v, "text") || !isDigest(v.text("text")) || !isString(v, "time") || !isTime(v.text("time")) || !listOfObjects(destinations, destinationShape) || len(destinations.items) > maxDestinations {
			return false
		}
		a := agreed{agreement: v.text("agreement"), chat: texts(value{items: v.list("chat")}), text: v.text("text"), event: v.text("event"), time: v.text("time")}
		var ids []string
		for _, t := range destinations.items {
			if _, ok := count(t.text("retention")); !ok || !isID(t.text("id")) {
				return false
			}
			a.destinations, ids = append(a.destinations, destination{t.text("id"), t.text("party"), t.text("retention")}), append(ids, t.text("id"))
		}
		if !inOrder(ids) {
			return false
		}
		s.agreements, keys = append(s.agreements, a), append(keys, a.key())
	}
	return inOrder(keys)
}

// agreedList gives the member agreements of a state (AG-5).
func (s *state) agreedList() value {
	out := arr()
	for _, a := range s.agreements {
		destinations := arr()
		for _, t := range a.destinations {
			destinations.items = append(destinations.items, t.json())
		}
		out.items = append(out.items, obj("agreement", a.agreement, "chat", strs(a.chat), "text", a.text, "destinations", destinations, "event", a.event, "time", a.time))
	}
	return out
}
