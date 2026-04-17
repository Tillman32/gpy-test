# gpy-test

Sandbox repository for dogfooding `gpy` against a real Go application without touching `go-package-yourself`.

Generated files under `packaging/` and `.github/workflows/` are intentionally committed here so rerunning `gpy` produces reviewable consumer-repo diffs.

## Commands

Use the included `Makefile` for the common sandbox flows:

```bash
make test
make build
make gpy-build
make gpy-package
make gpy-workflow
make gpy-all
```

## Local workflow

Build `gpy` from the sibling repo:

```bash
make gpy-build
```

Run it against this repo:

```bash
make gpy-package
make gpy-workflow
```

Useful checks:

```bash
make test
make build
```

Generated files land under `packaging/` and `.github/workflows/` so you can inspect exactly what `gpy` produced in a consumer repo.

## Dogfooding notes

- `.github/workflows/gpy-release.yaml` currently assumes the consumer repo can run `go run ./cmd/gpy`, which fails in `gpy-test` because `gpy` only exists in the sibling `../go-package-yourself` repo. Keep this as a recorded `go-package-yourself` follow-up rather than fixing it in this sandbox repo.
- `gpy workflow --write` is not repeatable after the workflow exists. The sandbox uses `make gpy-workflow`, which runs `gpy workflow --sync`, so regeneration works cleanly across repeated dogfooding sessions.
