# Run the checks that AGENTS.md names.
PYTHON ?= python3
GO ?= go

.PHONY: check
check:
	$(PYTHON) -B tools/check_project.py
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail each vector. If the set has a fault, the runner writes no JSON, and the check fails.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" 2>/dev/null | $(PYTHON) -B -c \
		'import json, sys; r = json.load(sys.stdin); print("null implementation: %d of %d vectors failed" % (len(r["failed"]), r["total"])); sys.exit(0 if r["failed"] and not r["passed"] else 1)'
	@# The module of the core has one requirement, the vazhi core (constitution, principle 14).
	cd core && test "$$($(GO) list -m all)" = "$$(printf 'github.com/mohanraj00/ottam/core\ngithub.com/mohanraj00/vazhi/core v0.1.0')"
	@# The format check, the vet and the tests of the core and of its commands.
	cd core && test -z "$$(gofmt -l .)" && $(GO) vet ./... && $(GO) test ./...
	@# The core must pass each vector: the runner must give the exit code 0. The build cache of Go keeps the command.
	cd core && $(GO) build ./...
	$(PYTHON) -B conformance/run.py --command "$(GO) run -C core ./cmd/ottam-conform" --out /dev/null
	@# The module of the host has two requirements: the core of this checkout and the vazhi core.
	cd host && test "$$($(GO) list -m all)" = "$$(printf 'github.com/mohanraj00/ottam/host\ngithub.com/mohanraj00/ottam/core v0.0.0 => ../core\ngithub.com/mohanraj00/vazhi/core v0.1.0')"
	@# The format check, the vet and the tests of the host.
	cd host && test -z "$$(gofmt -l .)" && $(GO) vet ./... && $(GO) test ./...
