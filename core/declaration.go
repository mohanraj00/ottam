package core

import "slices"

// field is one field of a fact type (D-4, D-5).
type field struct {
	path         string // The field path (N-3).
	factType     string
	kind         string // "text", "decimal", "choice" or "item".
	minLength    int
	maxLength    int
	min          int64 // In units of 0.000001.
	max          int64
	values       []string
	selects      string // The type of the item that the value names, only for the type item (A-32).
	sources      []string
	scale        string // The number of decimals of each value, or empty for each form (A-26).
	allowUnknown bool   // The person can say that they do not know the value (A-24).
}

type needRule struct {
	outcome     string
	fields      []string
	tests       []itemTest // S-4.
	service     string     // Only with the proof confirmed (Q-2).
	calculation string     // Only with the proof decided (Q-14).
	period      string     // Only with the proof confirmed (Q-2, Q-17).
}

type eventType struct {
	kind      string
	listeners []string
}

// calculation is one local calculation (M-1). result has the type and the range of its value.
type calculation struct {
	id     string
	digest string
	reads
	result *field
}

// declaration is a declaration that passed each check of C-2.
type declaration struct {
	version   string
	digest    string
	graph     string
	table     string
	listLimit int
	fields    map[string]*field    // Each field of a type with no items, by its path.
	items     map[string]*itemType // The types with items, by their IDs (A-27).
	needs     []needRule
	tasks     []string          // The task IDs.
	stepTask  map[string]string // The task of each step (D-7).
	events    map[string]eventType
	second    bool          // The declaration has the second form or the third form (D-1, Q-1).
	third     bool          // The declaration has the third form (Q-1).
	calcs     []calculation // In the byte order of their IDs.
	services  map[string]service
	views     []view // In the order of the declaration (J-1).
	replies   map[string]replyText
	order     []string // The path of each field, in the order of the declaration.
	itemTypes []string // The ID of each fact type with items, in the order of the declaration.

	functions      []function // In the order of the declaration (CX-1).
	passages       []passage  // In the order of the declaration (CX-1).
	destinations   map[string]destination
	agreements     map[string]agreement
	screen         *screenRules // The rules of DG-9, or nil.
	passageSources map[string]passageSource

	stepMeets map[string]string // The outcome that each step meets. Only in the third form.
	warnings  value             // The array warnings of the vazhi check (C-5).
}

var topParts = map[string]bool{"ottam": true, "version": true, "graph": true, "table": true,
	"fact_types": true, "needs": true, "tasks": true, "events": true, "policies": true}

// thirdParts are the parts that only the third form has (D-11).
var thirdParts = map[string]bool{"services": true, "views": true, "replies": true, "functions": true, "passages": true, "passage_sources": true, "destinations": true, "agreements": true, "screen": true}

var eventKinds = map[string]bool{"submission": true, "action": true, "suggestion": true, "timer": true}

// The limits of C-4.
const (
	maxFactTypes      = 256
	maxTypeFields     = 64
	maxFields         = 1024
	maxNeedRules      = 1024
	maxNeedFields     = 64
	maxTasks          = 1024
	maxEventTypes     = 256
	maxListeners      = 64
	maxCalculations   = 64
	maxCalcFields     = 64
	maxCalcText       = 1 << 20 // Also for the services.
	maxServices       = 64
	maxServiceFields  = 64
	maxViews          = 256
	maxChoiceValues   = 256
	maxChoiceBytes    = 256
	maxTextLength     = 65536
	defaultListLimit  = 3 // D-9: the default of principle 9 of the constitution.
	smallestListLimit = 1
	largestListLimit  = 3
)

// allStrings tells if v is an array in which each item is a string.
func allStrings(v value) bool {
	if v.kind != kindArray {
		return false
	}
	for _, item := range v.items {
		if item.kind != kindString {
			return false
		}
	}
	return true
}

func texts(v value) []string {
	out := make([]string, 0, len(v.items))
	for _, item := range v.items {
		out = append(out, item.str)
	}
	return out
}

// hasTwice tells if one string is in the list two times.
func hasTwice(items []string) bool {
	seen := map[string]bool{}
	for _, s := range items {
		if seen[s] {
			return true
		}
		seen[s] = true
	}
	return false
}

// rangeNames gives the member names of range for a type (D-4). An unknown type has no row. selects tells if the position
// permits the type item (A-32).
func rangeNames(kind string, selects bool) ([]string, bool) {
	switch kind {
	case "text":
		return []string{"min_length", "max_length"}, true
	case "decimal":
		return []string{"min", "max"}, true
	case "choice":
		return []string{"values"}, true
	case typeItem:
		return []string{"type"}, selects
	}
	return nil, false
}

// typeShape is the part of check 5 of C-2 for the members type and range of v (D-4).
func typeShape(v value, selects bool) bool {
	limits, _ := v.get("range")
	if !isString(v, "type") || limits.kind != kindObject {
		return false
	}
	// Check 7 gives the code of an unknown type. For a known type, range has exactly the members of its row.
	names, known := rangeNames(v.text("type"), selects)
	if !known {
		return true
	}
	if !isObject(limits, names...) {
		return false
	}
	if v.text("type") == "choice" {
		values, _ := limits.get("values")
		return allStrings(values)
	}
	return !slices.ContainsFunc(names, func(name string) bool { return !isString(limits, name) })
}

// fieldShape is the part of check 5 of C-2 for one field (D-4, D-5, A-24, A-26). selects is the one of rangeNames.
func fieldShape(f value, third, selects bool) bool {
	members := []string{"name", "type", "range", "sources", "identifier"}
	if _, has := f.get("allow_unknown"); has && third {
		members = append(members, "allow_unknown")
		if allow := f.text("allow_unknown"); !isString(f, "allow_unknown") || (allow != "yes" && allow != "no") {
			return false
		}
	}
	if _, has := f.get("scale"); has && third && f.text("type") == "decimal" {
		members = append(members, "scale")
		if scale := f.text("scale"); !isString(f, "scale") || len(scale) != 1 || scale[0] < '0' || scale[0] > '6' {
			return false
		}
	}
	if !isObject(f, members...) || !isString(f, "name") ||
		!isString(f, "identifier") {
		return false
	}
	if id := f.text("identifier"); id != "yes" && id != "no" {
		return false
	}
	sources, _ := f.get("sources")
	if !allStrings(sources) || len(sources.items) < 1 || len(sources.items) > 2 || hasTwice(texts(sources)) {
		return false
	}
	return typeShape(f, selects)
}

// declarationShape is check 5 of C-2 (D-1 to D-9).
func declarationShape(top value) bool {
	third := top.text("ottam") == thirdForm
	if !onlyText(top) {
		return false
	}
	for _, name := range []string{"fact_types", "needs", "tasks", "events"} {
		if !isArray(top, name) {
			return false
		}
	}
	if !isString(top, "version") || !isString(top, "graph") || !isString(top, "table") ||
		!isDigest(top.text("graph")) || !isDigest(top.text("table")) {
		return false
	}
	for _, t := range top.list("fact_types") {
		members := []string{"id", "fields"}
		if _, has := t.get("max_items"); has && third {
			members = append(members, "max_items")
			if !isString(t, "max_items") {
				return false
			}
		}
		if !isObject(t, members...) || !isString(t, "id") || !isArray(t, "fields") || len(t.list("fields")) == 0 {
			return false
		}
		for _, f := range t.list("fields") {
			if !fieldShape(f, third, selectsItems(top, t)) {
				return false
			}
		}
	}
	for _, n := range top.list("needs") {
		fields, _ := n.get("fields")
		members := []string{"outcome", "fields"}
		if third {
			members = append(members, "proof")
			if _, has := n.get("items"); has {
				members = append(members, "items")
			}
		}
		if !isObject(n, members...) || !isString(n, "outcome") || !allStrings(fields) {
			return false
		}
		if (third && !(testsShape(n) && proofShape(n))) || (!third && len(fields.items) == 0) {
			return false
		}
	}
	for _, t := range top.list("tasks") {
		if !isObject(t, "id", "kind", "step") || !isString(t, "id") || !isString(t, "kind") || !isString(t, "step") {
			return false
		}
	}
	for _, e := range top.list("events") {
		listeners, _ := e.get("listeners")
		if !isObject(e, "type", "kind", "listeners") || !isString(e, "type") || !isString(e, "kind") || !allStrings(listeners) {
			return false
		}
		// E-2: the declaration does not name the type of a result event.
		if e.text("type") == resultType {
			return false
		}
	}
	if top.text("ottam") != firstForm && !isArray(top, "calculations") {
		return false
	}
	if replies, has := top.get("replies"); has && (replies.kind != kindArray || slices.ContainsFunc(replies.items, func(t value) bool { return !textShape(t) })) {
		return false
	}
	if !functionsShape(top) || !agreementsShape(top) {
		return false
	}
	if screen, has := top.get("screen"); has {
		if _, ok := screenRulesOf(screen); !ok {
			return false
		}
	}
	if third && (!isArray(top, "services") || !isArray(top, "views") || slices.ContainsFunc(top.list("views"), func(v value) bool { return !viewShape(v) })) {
		return false
	}
	for _, s := range top.list("services") {
		if !readsShape(s, third, "id", "fields") {
			return false
		}
	}
	for _, c := range top.list("calculations") {
		if !calcShapeDeclared(c, top.text("ottam") == thirdForm) {
			return false
		}
	}
	if policies, ok := top.get("policies"); ok {
		if policies.kind != kindObject {
			return false
		}
		for _, m := range policies.members {
			if m.name != "list_limit" || m.value.kind != kindString {
				return false
			}
		}
	}
	return true
}

func fieldPath(factType, f value) string { return factType.text("id") + "." + f.text("name") }

// declarationIDs is check 6 of C-2: each ID, field name and field path is a full match of its grammar.
func declarationIDs(top value) bool {
	if !isID(top.text("version")) {
		return false
	}
	for _, t := range top.list("fact_types") {
		if !isID(t.text("id")) {
			return false
		}
		for _, f := range t.list("fields") {
			if !isFieldName(f.text("name")) {
				return false
			}
			if limits, _ := f.get("range"); f.text("type") == typeItem && selectsItems(top, t) && !isID(limits.text("type")) {
				return false
			}
		}
	}
	for _, n := range top.list("needs") {
		if !isID(n.text("outcome")) {
			return false
		}
		for _, path := range n.list("fields") {
			if !isFieldPath(path.str) {
				return false
			}
		}
		if slices.ContainsFunc(n.list("items"), func(t value) bool { return !testIDs(t) }) {
			return false
		}
		// Check 7 gives the code of an unknown kind, so this check reads only the service or the calculation of a known kind.
		if p, _ := n.get("proof"); p.text("kind") == proofConfirmed && !isID(p.text("service")) || p.text("kind") == proofDecided && !isID(p.text("calculation")) {
			return false
		}
	}
	for _, c := range slices.Concat(top.list("calculations"), top.list("services")) {
		if !isID(c.text("id")) || slices.ContainsFunc(c.list("fields"), func(path value) bool { return !isFieldPath(path.str) }) || !neededIDs(c) {
			return false
		}
	}
	for _, v := range top.list("views") {
		if !viewIDs(v) {
			return false
		}
	}
	if slices.ContainsFunc(top.list("replies"), func(t value) bool { return !textIDs(t) }) || !functionsIDs(top) || !agreementsIDs(top) {
		return false
	}
	for _, t := range top.list("tasks") {
		if !isID(t.text("id")) || !isID(t.text("step")) {
			return false
		}
	}
	for _, e := range top.list("events") {
		if !isID(e.text("type")) {
			return false
		}
		for _, listener := range e.list("listeners") {
			if !isID(listener.str) {
				return false
			}
		}
	}
	return true
}

// unknownKind is check 7 of C-2. It reads the kind field first, then task, then event-type (C-6).
func unknownKind(top value) *refusal {
	var id smallest
	for _, t := range top.list("fact_types") {
		for _, f := range t.list("fields") {
			_, known := rangeNames(f.text("type"), selectsItems(top, t))
			for _, source := range f.list("sources") {
				known = known && (source.str == "user" || source.str == "model")
			}
			if !known {
				id.add(fieldPath(t, f))
			}
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "field", id.id)
	}
	for _, t := range top.list("tasks") {
		if t.text("kind") != "script" {
			id.add(t.text("id"))
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "task", id.id)
	}
	for _, e := range top.list("events") {
		if !eventKinds[e.text("kind")] && !(slices.Contains([]string{"reply", "display", "period", "agreement", "disclosure"}, e.text("kind")) && top.text("ottam") == thirdForm) {
			id.add(e.text("type"))
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "event-type", id.id)
	}
	for _, c := range top.list("calculations") {
		result, _ := c.get("result")
		if _, known := rangeNames(result.text("type"), false); !known {
			id.add(c.text("id"))
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "calculation", id.id)
	}
	for _, n := range top.list("needs") {
		if top.text("ottam") == thirdForm && (!proofKnown(n) || slices.ContainsFunc(n.list("items"), func(t value) bool { return !testKnown(t) })) {
			id.add(n.text("outcome"))
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "outcome", id.id)
	}
	for _, t := range top.list("replies") {
		if !textKnown(t) {
			id.add(t.text("id"))
		}
	}
	if id.found {
		return refuseSubject("unknown-kind", "declaration", "text", id.id)
	}
	return nil
}

// readField reads one field after check 7. The second result is false when a decimal or a count is
// not a full match of its grammar (check 8).
func readField(t, f value) (*field, bool) {
	out, ok := readType(f)
	out.path, out.factType, out.sources = fieldPath(t, f), t.text("id"), texts(value{items: f.list("sources")})
	out.allowUnknown, out.scale = f.text("allow_unknown") == "yes", f.text("scale")
	return out, ok
}

// readType reads the members type and range of v (D-4).
func readType(v value) (*field, bool) {
	out := &field{kind: v.text("type")}
	limits, _ := v.get("range")
	ok1, ok2 := true, true
	switch out.kind {
	case "text":
		out.minLength, ok1 = count(limits.text("min_length"))
		out.maxLength, ok2 = count(limits.text("max_length"))
	case "decimal":
		out.min, ok1 = decimal(limits.text("min"))
		out.max, ok2 = decimal(limits.text("max"))
	case "choice":
		out.values = texts(value{items: limits.list("values")})
	case typeItem:
		out.selects = limits.text("type")
	}
	return out, ok1 && ok2
}

// rangeValid is check 10 of C-2 for one field (D-4, A-26).
func rangeValid(f *field) bool {
	switch f.kind {
	case "text":
		return f.minLength <= f.maxLength && f.maxLength >= 1 && f.maxLength <= maxTextLength
	case "decimal":
		step := int64(1)
		if f.scale != "" {
			for i := f.scale[0]; i < '6'; i++ {
				step *= 10
			}
		}
		return f.min <= f.max && f.min%step == 0 && f.max%step == 0
	case typeItem:
		return true // Check 32 of C-2 looks for the type.
	}
	if len(f.values) < 1 || len(f.values) > maxChoiceValues || hasTwice(f.values) {
		return false
	}
	for _, s := range f.values {
		if len(s) < 1 || len(s) > maxChoiceBytes {
			return false
		}
	}
	return true
}

// twice gives the smallest string that is in the list two times.
func twice(items []string, id *smallest) {
	seen := map[string]bool{}
	for _, s := range items {
		if seen[s] {
			id.add(s)
		}
		seen[s] = true
	}
}

// duplicate is check 11 of C-2. The kinds have the order of the list after C-2 (C-6).
func duplicate(top value) *refusal {
	var typeIDs, taskIDs, steps, outcomes, eventTypes, calcIDs, serviceIDs, viewIDs, replyIDs []string
	var fields, tasks, first smallest
	for _, t := range top.list("fact_types") {
		typeIDs = append(typeIDs, t.text("id"))
		var paths []string
		for _, f := range t.list("fields") {
			paths = append(paths, fieldPath(t, f))
		}
		twice(paths, &fields)
	}
	for _, n := range top.list("needs") {
		outcomes = append(outcomes, n.text("outcome"))
		twice(texts(value{items: n.list("fields")}), &fields)
		for _, t := range n.list("items") {
			twice(testPaths(t), &fields)
		}
	}
	for _, t := range top.list("tasks") {
		taskIDs = append(taskIDs, t.text("id"))
		steps = append(steps, t.text("step"))
	}
	twice(taskIDs, &tasks)
	for _, e := range top.list("events") {
		eventTypes = append(eventTypes, e.text("type"))
		twice(texts(value{items: e.list("listeners")}), &tasks)
	}
	for _, c := range top.list("calculations") {
		calcIDs = append(calcIDs, c.text("id"))
		twice(texts(value{items: c.list("fields")}), &fields)
		twiceInLists(c, &first, &fields)
	}
	for _, s := range top.list("services") {
		serviceIDs = append(serviceIDs, s.text("id"))
		twice(texts(value{items: s.list("fields")}), &fields)
		twiceInLists(s, &first, &fields)
	}
	for _, v := range top.list("views") {
		viewIDs = append(viewIDs, v.text("id"))
		var paths []string
		for _, b := range v.list("bindings") {
			paths = append(paths, b.text("field"))
		}
		twice(paths, &fields)
		var types []string
		for _, l := range v.list("lists") {
			types = append(types, l.text("type"))
			var names []string
			for _, b := range l.list("fields") {
				names = append(names, l.text("type")+"."+b.text("field"))
			}
			twice(names, &fields)
		}
		twice(types, &first)
	}
	for _, t := range top.list("replies") {
		replyIDs = append(replyIDs, t.text("id"))
		twiceInSlots(t, &first, &fields)
	}
	var outcome, step, eventType, calc, served, shown, reply, functions, passages, sources, destinations, agreements smallest
	twiceInAgreements(top, &destinations, &agreements)
	twiceInFunctions(top, &first, &fields, &reply, &functions, &passages, &sources, &agreements)
	twice(replyIDs, &reply)
	twice(viewIDs, &shown)
	twice(calcIDs, &calc)
	twice(serviceIDs, &served)
	twice(typeIDs, &first)
	twice(outcomes, &outcome)
	twice(steps, &step)
	twice(eventTypes, &eventType)
	for _, found := range []struct {
		kind string
		id   smallest
	}{{"fact-type", first}, {"field", fields}, {"outcome", outcome}, {"task", tasks}, {"step", step}, {"event-type", eventType}, {"calculation", calc}, {"service", served}, {"view", shown}, {"text", reply},
		{"function", functions}, {"passage", passages}, {"source", sources}, {"destination", destinations}, {"agreement", agreements}} {
		if found.id.found {
			return refuseSubject("duplicate-id", "declaration", found.kind, found.id.id)
		}
	}
	return nil
}

// inLimits is check 12 of C-2 (C-4).
func inLimits(top value) bool {
	total := 0
	for _, t := range top.list("fact_types") {
		n, times := len(t.list("fields")), 1
		if most, has := t.get("max_items"); has {
			times, _ = count(most.str)
		}
		total += n * times
		if n > maxTypeFields {
			return false
		}
	}
	for _, n := range top.list("needs") {
		if len(n.list("fields")) > maxNeedFields || len(n.list("items")) > maxItemTests {
			return false
		}
	}
	for _, e := range top.list("events") {
		if len(e.list("listeners")) > maxListeners {
			return false
		}
	}
	for _, c := range top.list("calculations") {
		if len(c.list("fields"))+weight(neededLists(c)) > maxCalcFields {
			return false
		}
	}
	for _, s := range top.list("services") {
		if len(s.list("fields"))+weight(neededLists(s)) > maxServiceFields {
			return false
		}
	}
	if len(top.list("replies")) > maxReplyTexts || slices.ContainsFunc(top.list("replies"), func(t value) bool { return !textInLimits(t) }) {
		return false
	}
	return len(top.list("calculations")) <= maxCalculations && len(top.list("services")) <= maxServices && len(top.list("views")) <= maxViews && len(top.list("destinations")) <= maxDestinations && len(top.list("agreements")) <= maxAgreements && len(top.list("fact_types")) <= maxFactTypes && total <= maxFields && len(top.list("needs")) <= maxNeedRules &&
		len(top.list("tasks")) <= maxTasks && len(top.list("events")) <= maxEventTypes
}

// textInLimit is the limit of C-4 for the text that the calculations and the services read. A field counts one time for
// each calculation and each service that reads it.
func (d *declaration) textInLimit(fields []*field) bool {
	length := map[string]int{}
	for _, f := range fields {
		length[f.path] = f.maxLength
	}
	total := 0
	for _, c := range d.calcs {
		for _, path := range c.fields {
			total += length[path]
		}
		total += d.listText(c.reads)
	}
	for _, s := range d.services {
		for _, path := range s.fields {
			total += length[path]
		}
		total += d.listText(s.reads)
	}
	return total <= maxCalcText
}

// graphIDs gives the outcome IDs of a graph that vazhi accepted, and the outcome that each step meets.
func graphIDs(graph []byte) (map[string]bool, map[string]string) {
	outcomes, steps := map[string]bool{}, map[string]string{}
	top, _ := readJSON(graph)
	for _, o := range top.list("outcomes") {
		outcomes[o.text("id")] = true
	}
	for _, s := range top.list("steps") {
		steps[s.text("id")] = s.text("meets")
	}
	return outcomes, steps
}

// The markers of the three forms of a declaration (D-1).
const (
	firstForm  = "declaration/1"
	secondForm = "declaration/2"
	thirdForm  = "declaration/3"
)

// checkFiles does the checks of C-2 in their order. Each check reads the full input before the next
// check starts.
func checkFiles(data, graph, table []byte) (*declaration, *refusal) {
	return checkForm(data, graph, table, form{second: true, third: true})
}

// checkForm does the checks of C-2. The operation pass refuses the second form and the third form, and pass-2 refuses the third
// form (M-1, Q-1).
func checkForm(data, graph, table []byte, f form) (*declaration, *refusal) {
	const in = "declaration"
	if len(data) > maxBytes {
		return nil, refuse("file-too-large", in)
	}
	top, err := readJSON(data)
	if err != nil {
		return nil, refuse("invalid-json", in)
	}
	marker, _ := top.get("ottam")
	if top.kind != kindObject || marker.kind != kindString || (marker.str != firstForm && !(marker.str == secondForm && f.second) && !(marker.str == thirdForm && f.third)) {
		return nil, refuse("unknown-format", in)
	}
	for _, m := range top.members {
		if !topParts[m.name] && !(m.name == "calculations" && marker.str != firstForm) && !(thirdParts[m.name] && marker.str == thirdForm) {
			return nil, refuse("unknown-part", in)
		}
	}
	if !declarationShape(top) {
		return nil, refuse("invalid-shape", in)
	}
	if !declarationIDs(top) {
		return nil, refuse("invalid-id", in)
	}
	if f := unknownKind(top); f != nil {
		return nil, f
	}
	d := &declaration{version: top.text("version"), digest: digest(data), graph: top.text("graph"), table: top.text("table"),
		listLimit: defaultListLimit, fields: map[string]*field{}, stepTask: map[string]string{}, events: map[string]eventType{}}
	numbers := true
	var fields, itemFields []*field // itemFields has the fields of the types with items.
	d.items = map[string]*itemType{}
	for _, t := range top.list("fact_types") {
		most, repeats := t.get("max_items")
		typ := &itemType{fields: map[string]*field{}}
		if repeats {
			var ok bool
			typ.max, ok = count(most.str)
			numbers = numbers && ok
			d.itemTypes = append(d.itemTypes, t.text("id"))
			d.items[t.text("id")] = typ // Check 11 refuses a second type with this ID.
		}
		for _, f := range t.list("fields") {
			item, ok := readField(t, f)
			numbers = numbers && ok
			if repeats {
				typ.fields[f.text("name")] = item
				typ.order = append(typ.order, f.text("name"))
				itemFields = append(itemFields, item)
			} else {
				fields = append(fields, item)
			}
		}
	}
	d.second, d.third = marker.str != firstForm, marker.str == thirdForm
	for _, item := range top.list("calculations") {
		typed, _ := item.get("result")
		result, ok := readType(typed)
		numbers = numbers && ok
		c := calculation{id: item.text("id"), digest: item.text("digest"), reads: readsOf(item), result: result}
		d.calcs = append(d.calcs, c)
	}
	slices.SortStableFunc(d.calcs, func(a, b calculation) int { return compare(a.id, b.id) })
	d.services = map[string]service{}
	for _, item := range top.list("services") {
		s := service{id: item.text("id"), reads: readsOf(item)}
		if _, held := d.services[s.id]; !held { // Check 11 refuses a second service with this ID.
			d.services[s.id] = s
		}
	}
	for _, item := range top.list("views") {
		d.views = append(d.views, readView(item))
	}
	d.replies = map[string]replyText{}
	for _, item := range top.list("replies") {
		r := readText(item)
		d.replies[r.id] = r // Check 11 refuses a second text with this ID.
	}
	numbers = d.readFunctions(top) && numbers
	numbers = d.readAgreements(top) && numbers
	if screen, has := top.get("screen"); has {
		rules, _ := screenRulesOf(screen) // Check 5 of C-2 accepted the rules.
		d.screen = &rules
	}
	tests := map[string][]itemTest{} // By the outcome of the need rule.
	for _, n := range top.list("needs") {
		for _, item := range n.list("items") {
			t, ok := readTest(item)
			numbers = numbers && ok
			tests[n.text("outcome")] = append(tests[n.text("outcome")], t) // Check 11 refuses a second rule with this outcome.
		}
	}
	policies, _ := top.get("policies")
	if limit, ok := policies.get("list_limit"); ok {
		n, valid := count(limit.str)
		numbers = numbers && valid
		d.listLimit = n
	}
	if !numbers {
		return nil, refuse("invalid-number", in)
	}
	if d.listLimit < smallestListLimit || d.listLimit > largestListLimit {
		return nil, refuse("list-limit-out-of-range", in)
	}
	var id smallest
	for _, f := range slices.Concat(fields, itemFields) {
		if !rangeValid(f) {
			id.add(f.path)
		}
	}
	if id.found {
		return nil, refuseSubject("invalid-range", in, "field", id.id)
	}
	for _, c := range d.calcs {
		if !rangeValid(c.result) {
			id.add(c.id)
		}
	}
	if id.found {
		return nil, refuseSubject("invalid-range", in, "calculation", id.id)
	}
	for _, p := range d.passages {
		if p.start >= p.end {
			id.add(p.id)
		}
	}
	if id.found {
		return nil, refuseSubject("invalid-range", in, "passage", id.id)
	}
	for typ, t := range d.items {
		if t.max < 1 || t.max > maxItems {
			id.add(typ)
		}
	}
	if id.found {
		return nil, refuseSubject("invalid-range", in, "fact-type", id.id)
	}
	for outcome, of := range tests {
		if slices.ContainsFunc(of, func(t itemTest) bool { return !d.limitsAgree(t) }) {
			id.add(outcome)
		}
	}
	if id.found {
		return nil, refuseSubject("invalid-range", in, "outcome", id.id)
	}
	if f := duplicate(top); f != nil {
		return nil, f
	}
	if !inLimits(top) || !d.textInLimit(fields) || !d.functionsInLimits(top) {
		return nil, refuse("too-many-items", in)
	}
	if digest(graph) != d.graph {
		return nil, refuse("graph-mismatch", "graph")
	}
	if digest(table) != d.table {
		return nil, refuse("table-mismatch", "table")
	}
	checked := routerCheck(graph, table)
	if !checked.ok {
		return nil, &refusal{reason: "vazhi-refused", input: checked.input, vazhi: &checked.full}
	}
	d.warnings, _ = checked.full.get("warnings")
	for _, f := range fields {
		d.fields[f.path] = f
		d.order = append(d.order, f.path)
	}
	outcomes, steps := graphIDs(graph)
	if d.third {
		d.stepMeets = steps
	}
	var unknownOutcome, unknownField, unknownStep, unknownTask, unknownService, unknownCalculation, notDecision, notEditable, notAsked, unknownType, notSlot smallest
	for _, f := range fields {
		if f.kind == typeItem && d.items[f.selects] == nil {
			unknownType.add(f.selects)
		}
	}
	ruled := map[string]bool{}
	for _, n := range top.list("needs") {
		rule := needRule{outcome: n.text("outcome"), fields: texts(value{items: n.list("fields")}), tests: tests[n.text("outcome")]}
		if p, _ := n.get("proof"); p.text("kind") == proofConfirmed {
			rule.service, rule.period = p.text("service"), p.text("period")
			if _, has := d.services[rule.service]; !has {
				unknownService.add(rule.service)
			}
		} else if p.text("kind") == proofDecided {
			rule.calculation = p.text("calculation")
			if at := slices.IndexFunc(d.calcs, func(c calculation) bool { return c.id == rule.calculation }); at < 0 {
				unknownCalculation.add(rule.calculation)
			} else if !d.calcs[at].decides() {
				notDecision.add(rule.calculation)
			}
		}
		d.needs = append(d.needs, rule)
		ruled[rule.outcome] = true
		if !outcomes[rule.outcome] {
			unknownOutcome.add(rule.outcome)
		}
		for _, path := range rule.fields {
			if d.fields[path] == nil {
				unknownField.add(path)
			}
		}
	}
	for _, rule := range d.needs {
		for _, t := range rule.tests {
			typ := d.items[t.typ]
			if typ == nil {
				unknownType.add(t.typ)
			}
			for _, name := range t.fields {
				if typ == nil || typ.fields[name] == nil {
					unknownField.add(t.typ + "." + name)
				}
			}
		}
	}
	readsKnown := func(r reads) {
		for _, path := range r.fields {
			if d.fields[path] == nil {
				unknownField.add(path)
			}
		}
		for _, l := range r.lists {
			typ := d.items[l.typ]
			if typ == nil {
				unknownType.add(l.typ)
			}
			for i, path := range l.paths() {
				if typ == nil || typ.fields[l.fields[i]] == nil {
					unknownField.add(path)
				}
			}
		}
	}
	for _, c := range d.calcs {
		readsKnown(c.reads)
	}
	for _, s := range d.services {
		readsKnown(s.reads)
	}
	for _, v := range d.views {
		for _, b := range v.bindings {
			if f := d.fields[b.field]; f == nil {
				unknownField.add(b.field)
			} else if b.edit && !slices.Contains(f.sources, "user") {
				notEditable.add(b.field)
			}
		}
		for _, l := range v.lists {
			typ := d.items[l.typ]
			for _, b := range l.fields {
				if typ == nil || typ.fields[b.field] == nil {
					unknownField.add(l.typ + "." + b.field)
				} else if b.edit && !slices.Contains(typ.fields[b.field].sources, "user") {
					notEditable.add(l.typ + "." + b.field)
				}
			}
		}
	}
	for _, r := range d.replies {
		for _, path := range r.fields() {
			if d.fields[path] == nil {
				unknownField.add(path)
			}
		}
		for _, e := range r.entries {
			if f := d.fields[e.field]; f != nil && f.kind == typeItem {
				notSlot.add(e.field)
			}
		}
		for _, l := range r.itemSlots() {
			if typ := d.items[l.typ]; typ == nil {
				unknownType.add(l.typ)
				if l.field != "" {
					unknownField.add(l.name())
				}
			} else if l.field != "" && typ.fields[l.field] == nil {
				unknownField.add(l.name())
			}
		}
		if _, has := steps[r.step]; asksStep(r.kind) && !has {
			unknownStep.add(r.step)
		} else if !d.canAsk(r) {
			notAsked.add(r.id)
		}
	}
	identifier := map[string]bool{}
	for _, t := range top.list("fact_types") {
		for _, f := range t.list("fields") {
			identifier[fieldPath(t, f)] = f.text("identifier") == "yes"
		}
	}
	faults := d.functionFaults(identifier)
	if faults.field.found {
		unknownField.add(faults.field.id)
	}
	remoteField, noAgreement, notAgreed := d.remoteFaults()
	if remoteField.found {
		unknownField.add(remoteField.id)
	}

	if faults.itemType.found {
		unknownType.add(faults.itemType.id)
	}
	known := map[string]bool{}
	for _, t := range top.list("tasks") {
		d.tasks = append(d.tasks, t.text("id"))
		d.stepTask[t.text("step")] = t.text("id")
		known[t.text("id")] = true
		if _, has := steps[t.text("step")]; !has {
			unknownStep.add(t.text("step"))
		}
	}
	for _, e := range top.list("events") {
		listeners := texts(value{items: e.list("listeners")})
		d.events[e.text("type")] = eventType{kind: e.text("kind"), listeners: listeners}
		for _, listener := range listeners {
			if !known[listener] {
				unknownTask.add(listener)
			}
		}
	}
	var noRule, noTask smallest
	for outcome := range outcomes {
		if !ruled[outcome] {
			noRule.add(outcome)
		}
	}
	for step := range steps {
		if _, ok := d.stepTask[step]; !ok {
			noTask.add(step)
		}
	}
	for _, found := range []struct {
		reason, kind string
		id           smallest
	}{{"unknown-outcome", "outcome", unknownOutcome}, {"unknown-field", "field", unknownField}, {"unknown-step", "step", unknownStep},
		{"unknown-task", "task", unknownTask}, {"missing-need-rule", "outcome", noRule}, {"missing-task", "step", noTask}, {"unknown-service", "service", unknownService},
		{"unknown-calculation", "calculation", unknownCalculation}, {"decision-not-possible", "calculation", notDecision}, {"edit-not-possible", "field", notEditable}, {"ask-not-possible", "text", notAsked},
		{"unknown-reply-text", "text", faults.text}, {"unknown-source", "source", faults.source}, {"unknown-passage", "passage", faults.passage},
		{"slot-not-declared", "field", faults.slot}, {"slot-not-declared", "fact-type", faults.slotType}, {"remote-identifier", "field", faults.identifier}, {"unknown-item-type", "fact-type", unknownType}, {"slot-not-possible", "field", notSlot}, {"unknown-destination", "destination", d.unknownDestination()},
		{"unknown-agreement", "agreement", noAgreement}, {"destination-not-agreed", "function", notAgreed}} {
		if found.id.found {
			return nil, refuseSubject(found.reason, in, found.kind, found.id.id)
		}
	}
	return d, nil
}

// Check does the operation check (C-1 to C-7) on the bytes of a declaration, of a vazhi graph file
// and of a vazhi table file.
func Check(declaration, graph, table []byte) Result {
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	limit := countText(d.listLimit)
	return Result{Status: "ok", Version: d.version, Digest: d.digest, ListLimit: limit,
		json: obj("status", "ok", "version", d.version, "digest", d.digest, "list_limit", limit, "warnings", d.warnings)}
}
