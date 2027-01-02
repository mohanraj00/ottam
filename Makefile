# Run the checks that AGENTS.md names.
PYTHON ?= python3
GO ?= go
NODE ?= node
# The folder with wasm_exec.js of the Go tool chain.
WASM = $(shell $(GO) env GOROOT)/lib/wasm
# The flags remove the file paths, the version control data and the symbol table from a WebAssembly build.
WASM_BUILD = GOOS=js GOARCH=wasm $(GO) build -trimpath -buildvcs=false -ldflags=-s

.PHONY: check check-conformance check-browser browser-record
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

check: check-conformance check-browser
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
	cmp examples/library-desk/confirm/declaration.json conformance/fixtures/desk-3-repeated.declaration.json
	$(GO) run -C examples/library-desk ./confirm | cmp - examples/library-desk/confirm/expected.txt
	cmp examples/library-desk/context/declaration.json conformance/fixtures/desk-3-chat.declaration.json
	$(GO) run -C examples/library-desk ./context | cmp - examples/library-desk/context/expected.txt
	cmp examples/library-desk/disclosure/declaration.json conformance/fixtures/desk-3-disclosure.declaration.json
	$(GO) run -C examples/library-desk ./disclosure | cmp - examples/library-desk/disclosure/expected.txt

# The browser form of the host (host/browser/README.md). The check needs Node.js and Chrome or Chromium.
check-browser:
	cd host && GOOS=js GOARCH=wasm $(GO) vet ./browser
	@# Two builds of the same source have the same bytes.
	cd host && $(WASM_BUILD) -o ../.build/ottam.wasm ./browser
	cd host && $(WASM_BUILD) -o ../.build/ottam-2.wasm ./browser
	cmp .build/ottam.wasm .build/ottam-2.wasm
	@# The core must also pass each vector as WebAssembly. Go puts the environment in the memory of the program, which has a limit for it.
	cd core && $(WASM_BUILD) -o ../.build/ottam-conform.wasm ./cmd/ottam-conform
	@# Each vector starts one process. --liftoff-only stops the optimizer of V8, which takes most of the time of a short process.
	@# The two browser tests below use the WebAssembly module with the optimizer.
	$(PYTHON) -B conformance/run.py --jobs 4 --out /dev/null \
		--command "env -i $(shell command -v $(NODE)) --liftoff-only $(WASM)/wasm_exec_node.js .build/ottam-conform.wasm"
	OTTAM_WASM=.build/ottam.wasm OTTAM_WASM_EXEC=$(WASM)/wasm_exec.js $(NODE) --test --test-force-exit host/browser/host.test.mjs
	$(PYTHON) -B host/browser/make_page.py .build/ottam.wasm $(WASM)/wasm_exec.js .build/page.html
	OTTAM_PAGE=.build/page.html $(NODE) --test host/browser/page.test.mjs

# The record of the size and of the start time. Set BROWSER to the path of Chrome or Chromium.
browser-record:
	cd host && $(WASM_BUILD) -o ../.build/ottam.wasm ./browser
	$(PYTHON) -B host/browser/make_page.py .build/ottam.wasm $(WASM)/wasm_exec.js .build/measure.html --measure
	$(NODE) host/browser/measure.mjs .build/measure.html .build/ottam.wasm "$(BROWSER)"
