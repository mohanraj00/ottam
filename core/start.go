package core

// Start does the operation start (H-2, H-3, H-5). A nil activation is a start with no activation
// record. scripts has the names of the scripts that the application registered.
func Start(activation, declaration, graph, table []byte, scripts []string) Result {
	return StartRegistered(activation, declaration, graph, table, scripts, nil)
}

// Registration is a calculation that the application registered (H-6).
type Registration struct {
	ID     string
	Digest string // The digest of the implementation (M-1).
}

// StartRegistered does the operation start with the calculations that the application registered (H-6).
func StartRegistered(activation, declaration, graph, table []byte, scripts []string, calculations []Registration) Result {
	return start(activation, declaration, graph, table, func() ([]string, bool) { return scripts, true },
		func() ([]Registration, bool) { return calculations, true })
}

// StartJSON does the operation start in its JSON form: scripts is a JSON text, the array of the names (H-5).
func StartJSON(activation, declaration, graph, table, scripts []byte) Result {
	return StartRegisteredJSON(activation, declaration, graph, table, scripts, []byte("[]"))
}

// StartRegisteredJSON does the operation start in its JSON form with the input calculations: a JSON text, the
// array of the registered calculations (H-6).
func StartRegisteredJSON(activation, declaration, graph, table, scripts, calculations []byte) Result {
	return start(activation, declaration, graph, table, func() ([]string, bool) {
		names, err := readJSON(scripts)
		if err != nil || !allStrings(names) {
			return nil, false
		}
		return texts(names), true
	}, func() ([]Registration, bool) {
		list, err := readJSON(calculations)
		if err != nil || list.kind != kindArray {
			return nil, false
		}
		out := []Registration{}
		for _, item := range list.items {
			if !isObject(item, "id", "digest") || !isString(item, "id") || !isString(item, "digest") {
				return nil, false
			}
			out = append(out, Registration{ID: item.text("id"), Digest: item.text("digest")})
		}
		return out, true
	})
}

// start reads the names of the scripts with open after the checks of H-3, and then the calculations with
// registrations (H-6).
func start(activation, declaration, graph, table []byte, open func() ([]string, bool), registrations func() ([]Registration, bool)) Result {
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
	scripts, ok := open()
	if !ok {
		return refuse("invalid-scripts", "scripts").result()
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
	list, ok := registrations()
	digests := map[string]string{}
	for _, r := range list {
		_, twice := digests[r.ID]
		ok = ok && !twice && isID(r.ID) && isDigest(r.Digest)
		digests[r.ID] = r.Digest
	}
	if !ok {
		return refuse("invalid-calculations", "calculations").result()
	}
	var mismatch smallest
	for _, c := range d.calcs {
		if found, has := digests[c.id]; !has {
			absent.add(c.id)
		} else if found != c.digest {
			mismatch.add(c.id)
		}
	}
	if absent.found {
		return refuseSubject("calculation-missing", "calculations", "calculation", absent.id).result()
	}
	if mismatch.found {
		return refuseSubject("calculation-mismatch", "calculations", "calculation", mismatch.id).result()
	}
	return Result{Status: "ok", Version: d.version, Digest: d.digest, json: obj("status", "ok", "version", d.version, "digest", d.digest)}
}
