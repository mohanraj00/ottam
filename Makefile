# Run the checks that AGENTS.md names.
PYTHON ?= python3
GO ?= go

.PHONY: check check-conformance
# The requirement map, the vector set and the tests of the runner, then the tests of the core and of the host, and the vectors of the core.
check-conformance:
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail each vector. If the set has a fault, the runner writes no JSON, and the check fails.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" 2>/dev/null | $(PYTHON) -B -c \
		'import json, sys; r = json.load(sys.stdin); print("null implementation: %d of %d vectors failed" % (len(r["failed"]), r["total"])); sys.exit(0 if r["failed"] and not r["passed"] else 1)'
	cd core && $(GO) test ./...
	@# The core must pass each vector: the runner must give the exit code 0. One build is much faster than go run for each vector.
	$(GO) build -C core -o ../.build/ottam-conform ./cmd/ottam-conform
	$(PYTHON) -B conformance/run.py --command .build/ottam-conform --out /dev/null
	cd host && $(GO) test ./...

check: check-conformance
	$(PYTHON) -B tools/check_project.py
	@# The module of the core has one requirement, the vazhi core (constitution, principle 14).
	cd core && test "$$($(GO) list -m all)" = "$$(printf 'github.com/mohanraj00/ottam/core\ngithub.com/mohanraj00/vazhi/core v0.2.0')"
	@# The format check and the vet of the core and of its commands. check-conformance runs the tests.
	cd core && test -z "$$(gofmt -l .)" && $(GO) vet ./...
	@# The module of the host has two requirements: the core of this checkout and the vazhi core.
	cd host && test "$$($(GO) list -m all)" = "$$(printf 'github.com/mohanraj00/ottam/host\ngithub.com/mohanraj00/ottam/core v0.3.0 => ../core\ngithub.com/mohanraj00/vazhi/core v0.2.0')"
	@# The format check and the vet of the host. check-conformance runs the tests.
	cd host && test -z "$$(gofmt -l .)" && $(GO) vet ./...
	@# The example uses the host and the core of this checkout, and the vazhi core.
	cd examples/library-desk && test "$$($(GO) list -m all)" = "$$(printf 'github.com/mohanraj00/ottam/examples/library-desk\ngithub.com/mohanraj00/ottam/core v0.3.0 => ../../core\ngithub.com/mohanraj00/ottam/host v0.3.0 => ../../host\ngithub.com/mohanraj00/vazhi/core v0.2.0')"
	cd examples/library-desk && test -z "$$(gofmt -l .)" && $(GO) vet ./...
	@# The data files of the example are the fixtures of the vectors. The output of the example is the stored file.
	cmp examples/library-desk/declaration.json conformance/fixtures/desk.declaration.json
	cmp examples/library-desk/graph.json conformance/fixtures/desk.graph.json
	cmp examples/library-desk/table.json conformance/fixtures/desk.table.json
	cmp examples/library-desk/activation.json conformance/fixtures/desk.activation.json
	$(GO) run -C examples/library-desk . | cmp - examples/library-desk/expected.txt
	cmp examples/library-desk/reply/declaration.json conformance/fixtures/desk-3-replies.declaration.json
	$(GO) run -C examples/library-desk ./reply | cmp - examples/library-desk/reply/expected.txt
