# bump-core

## Role

`bump-core` owns the shared Go library, newline-delimited JSON sidecar, and stdio MCP server for the Bump dependency-update tool. Go consumers import `github.com/MilosRandelovic/bump-core/v2`; non-Go clients run `cmd/bump-core`; coding agents run `cmd/bump-mcp`.

## Package boundaries

```text
cmd/bump-core/       Sidecar entry point
cmd/bump-mcp/        MCP server entry point
internal/dependency/ Shared sidecar and MCP dependency selection
internal/mcp/        MCP tools and server
internal/protocol/   Sidecar protocol
parser/              Dependency-file detection and parser delegation
updater/             Registry checks and update orchestration
npm/                 package.json, .npmrc, and npm registry support
pub/                 pubspec.yaml, Pub configuration, and Pub registry support
shared/              Cross-ecosystem contracts and utilities
```

Dependencies point from entry points to internal frontends, then to `parser` and `updater`, then to ecosystem packages and `shared`. Keep `npm` and `pub` independent, keep frontend behavior under `internal`, and move a helper to `shared` only when more than one package genuinely owns the need.

Registry HTTP access belongs in the ecosystem registry clients. Dependency discovery reads belong in parsers, configuration reads belong in ecosystem configuration loaders, and dependency-file prepare/apply reads and writes and cache persistence belong in `shared`.

Library packages never print. Optional diagnostics use `shared.LogFunc`; the sidecar and MCP transports reserve stdout for protocol messages and may send fatal transport errors to stderr.

## Go conventions

- Functions that accept dependency behavior take `shared.Options`; frontend-only behavior such as CLI output and sidecar verbosity stays in the frontend.
- Preserve existing comments during cleanup because they carry the author's context; update them when the associated behavior changes, and remove them only with the code they describe.
- Constraint mismatches belong in `SemverSkipped`, not `Errors`.

## Safety invariants

- `CheckOutdated` runs at most six registry checks per file, preserves dependency order in results and diagnostics, reports per-file and overall progress, and stops scheduling work after cancellation.
- Registry clients cap response bodies before decoding and never contact a live registry from tests.
- The persistent cache is versioned strict JSON at `~/.bump-cache`. Cache keys are structured JSON, never delimiter-composed strings, and include package name, ecosystem, registry, current-version dimension, constraint, and minimum-age policy when enabled. Registry clients leave the current-version dimension empty because their lookup results do not depend on the installed version. Minimum-age results expire when the next release becomes eligible if that occurs before the normal expiry.
- Cache construction requires an explicit `CacheConfig` path and clock. The updater supplies the user's cache location and production clock; persistence tests use the same constructor with a temporary path and fixed clock so they cannot inherit real time or the user's cache.
- Each check loads a cache for that request, including in long-running sidecar and MCP sessions. Saves prune expired lookups. The ten-minute expiry limits retention time across processes, while peak entries depend on the distinct lookups in that window. We accept that workload-dependent size to retain reusable results. An idle cache file is pruned on the next save.
- Cache saves take process-local and operating-system locks, observe request cancellation while waiting for the operating-system lock, reload and merge the current file, remove expired entries, and atomically replace it with mode `0600`. Unsupported cache versions fail without being overwritten; other invalid cache data may be replaced by fresh results.
- `updater.UpdateDependencies` locks canonical target paths across goroutines and processes for the complete prepare/apply transaction and acquires multi-file locks in deterministic order.
- Prepare and validate every target before writing the first file. Validate the source location, original and replacement versions, and resulting constraint; changed input fails safely.
- Each file replacement is atomic and preserves symlink targets, permissions, and unrelated content. Hard-linked files are rejected because atomic replacement cannot preserve their topology.
- Multi-file updates are deliberately not transactional: if a later apply fails, earlier files remain updated.
- `Options.EnforceMinimumReleaseAge` permits only npm and Pub releases published more than 24 hours ago, never downgrades the current version, and is not configurable.

## Sidecar contract

The canonical wire contract is [docs/sidecar-protocol.md](docs/sidecar-protocol.md). Update it with any protocol change and keep the consuming frontend's wire types aligned. `internal/protocol/server_test.go` holds request decoding, correlation, capacity, and cancellation regressions; transport implementation changes must preserve those tests' lifecycle and serialization guarantees.

## MCP contract

`check_updates` accepts a project directory, dependency options, and optional targets, then returns structured updates, skipped dependencies, errors, diagnostics, and a single-use opaque `checkId`. It supports absolute latest, semver-compatible latest, fixed minimum-age latest, and the combined policy.

`update_dependencies` accepts only a `checkId` and applies the exact checked update set. Never accept model-supplied replacement versions. Changed files fail through the same stale-input validation used by the library.

Keep MCP version policy and target selection identical to the sidecar. Forward the tool context through checks and updates, and forward progress when the client supplies a progress token.

## Release

No file declares the version. The release workflow works it out from the semver labels of the pull requests merged since the last tag: `semver:major`, `semver:minor` or `semver:patch` for a change that ships, and `semver:none` for one no user or importer would notice, such as tests or documentation. A pull request with no semver label counts as minor and ships, and a merge labelled `semver:none` releases nothing by itself. `shared.Version` reads the version Go recorded for this module in the running binary, so never write one into the source. A `semver:major` change must also change the module path and every import to the new major version, by Go's import-path rules; the workflow stops before tagging when the two disagree. The same pull request changes the path in `README.md`, in this file's Role section and in `release.yml`, there in its `go get` line and in the body of the `homebrew-bump` update. The release cannot raise `homebrew-bump` to a new major version, because that repository's imports name the old path: the step leaves the old version pinned there, so the pull request that raises it is made by hand. Once the GitHub release exists a re-run stops, so a failed `homebrew-bump` update is finished by hand.

A pull request that ships adds its lines to `CHANGELOG.md` under the day it was opened, in New Zealand time; the lines added since the last tag are the release's notes.

Required, up-to-date PR CI owns formatting, vet, and tests. The version and release steps are actions of [ci-actions](https://github.com/MilosRandelovic/ci-actions). Third-party workflow actions use their latest supported major tags; the ci-actions ones are used at `@main`.

Follow the [release order](README.md#release) when changing public APIs used by the CLI.

Validate workflow edits locally with `make workflow-lint`; Actionlint is intentionally not part of CI because CI should validate the product rather than validate its own workflow syntax.

## Validation

Run the same commands as CI:

```sh
go mod download
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
go test -race ./...
make build
./bump-core --version
```
