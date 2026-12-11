package core

// Start does the operation start (H-2, H-3, H-5). A nil activation is a start with no activation
// record. scripts has the names of the scripts that the application registered.
func Start(activation, declaration, graph, table []byte, scripts []string) Result {
	if activation == nil {
		return refuse("activation-missing", "activation").result()
	}
	if len(activation) > maxBytes {
		return refuse("file-too-large", "activation").result()
	}
	record, err := readJSON(activation)
	if err != nil || !isObject(record, "ottam", "version", "declaration") || !isString(record, "ottam") || record.text("ottam") != "activation/1" ||
		!isIDMember(record, "version") || !isString(record, "declaration") || !isDigest(record.text("declaration")) {
		return refuse("invalid-activation", "activation").result()
	}
	if record.text("declaration") != digest(declaration) {
		return refuse("declaration-mismatch", "declaration").result()
	}
	d, fault := checkFiles(declaration, graph, table)
	if fault != nil {
		return fault.result()
	}
	if d.version != record.text("version") {
		return refuse("declaration-mismatch", "declaration").result()
	}
	registered := map[string]bool{}
	for _, name := range scripts {
		registered[name] = true
	}
	var absent smallest
	for _, task := range d.tasks {
		if !registered[task] {
			absent.add(task)
		}
	}
	if absent.found {
		return refuseSubject("script-missing", "scripts", "task", absent.id).result()
	}
	return Result{Status: "ok", Version: d.version, Digest: d.digest, json: obj("status", "ok", "version", d.version, "digest", d.digest)}
}
