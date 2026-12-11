# Status

2026-12-11. The project starts. The repository has the governance files and the project standard. It has no specification, no source code and no release.

## Next

The owner starts the specification work from an issue.

## Not yet done

- The Claude review workflow needs its environment and its secret. The owner adds them.
- The ruleset `main` requires the 4 gate checks only after the owner sets it. The owner also adds the Actions event policy for `.github/workflows/gates.yml`. Without it, the 3 gate checks do not run.
- The gates pin is 05c2fba, the pin of vazhi. Release v2026.12.0 of the shared gates is on `main` of `mohanraj00/.github`. Repin with the other projects.
- CI gives only `*.yml` files to `actionlint`. Do not add a workflow file with the extension `.yaml`.
