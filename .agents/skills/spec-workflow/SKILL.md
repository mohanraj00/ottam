---
name: spec-workflow
description: Change the ottam specification, its conformance vectors or the core, spec first.
---

# Spec workflow

Use this workflow for each change of behavior.

1. Read the issue. It must have a workflow and completion criteria.
2. Change the clause in `SPEC.md` or in `docs/contracts/`. Give each new clause an ID.
3. Write the vector in `conformance/`. Get the expected outcome from the specification or from a calculation by hand. Cite the clause ID.
4. If the vector is a refusal, add its positive pair.
5. Change the core. Do not change the vector to agree with the core.
6. Run `make check`.
7. In the PR, list the clause IDs and the vectors.

Use a neutral, synthetic domain in each vector and each example, for example a library desk or a toy shop.
