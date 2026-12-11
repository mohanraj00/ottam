# Run the checks that AGENTS.md names.
PYTHON ?= python3

.PHONY: check
check:
	$(PYTHON) -B tools/check_project.py
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail each vector. If the set has a fault, the runner writes no JSON, and the check fails.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" 2>/dev/null | $(PYTHON) -B -c \
		'import json, sys; r = json.load(sys.stdin); print("null implementation: %d of %d vectors failed" % (len(r["failed"]), r["total"])); sys.exit(0 if r["failed"] and not r["passed"] else 1)'
