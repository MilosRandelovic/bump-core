# Changelog

Grouped by the day each pull request was opened, in New Zealand time, newest first; 2.2.2 and earlier are grouped by version. Each later release on GitHub lists the entries it shipped.

## [2.2.2]

- Stop `GetPatternProvider` writing to its Updater: it returns a fresh provider on each call
- Stop cleaning expired cache entries before a save that already drops them
- Trim the test suite: link tests fail instead of skipping, duplicate tests are gone, and tests no longer read the user's npm or Pub configuration

## [2.2.1]

- Reject unknown and malformed sidecar and cache fields and require request IDs explicitly
- Require a non-empty original version for every sidecar update entry
- Bound npm and Pub registry response bodies
- Serialize cache persistence across processes and make cache expiry tests deterministic
- Keep CLI-only behavior out of the shared library options
- Align public contracts, naming, documentation, and CI with the workspace standards

## [2.2.0]

- Add a stdio MCP server for scoped absolute, semver-compatible, and minimum-age npm and Pub dependency checks and updates
- Return typed structured tool results and bind updates to a single-use checked result
- Propagate MCP cancellation and dependency-check progress through bump-core
- Add the same package, dependency-type, and file targeting to the sidecar protocol

## [2.1.0]

- Add a fixed 24-hour minimum release age for npm and Pub version suggestions
- Keep age-filtered registry results separate in the cache and expire them when the next release becomes eligible
- Expose minimum-age checks through the sidecar protocol without allowing version downgrades
- Preserve dependency input order, stop scheduling work after cancellation, and report per-file and overall progress through library and sidecar APIs
- Make dependency updates context-aware, serialize them across processes, and reject duplicate active IDs for cancel requests
- Reject invalid dependency types and update patterns without panicking or modifying files
- Use idiomatic Go API names and keep registry configuration details internal to their ecosystem packages

## [2.0.0]

- Fix compound and disjunctive semver constraint evaluation and updates
- Preserve absolute latest versions when no release satisfies a constraint
- Replace the delimiter-based cache with versioned, atomic JSON persistence
- Validate all dependency edits before writing and reject stale source locations
- Resolve npm and Dart registry configuration relative to platform/project paths
- Add bounded parallel registry checks with global progress reporting
- Harden npm and pub parsing for compact JSON and inline YAML comments
- Add direct protocol and production updater integration coverage
- Preserve quoted pub constraints and support arbitrary consistent YAML indentation
- Support path-scoped npm authentication and cache registry configuration per check
- Reject empty pub registry versions and surface malformed token configuration
- Keep verbose registry checks concurrent while emitting dependency logs in stable order
- Add request-scoped protocol progress, concurrent requests, and cancellation
- Preserve dependency-file symlinks and reject unsafe hard-linked replacements
- Validate client-supplied versions before applying dependency constraints
- Fail releases with stale or undocumented versions
- Serialize overlapping update transactions so concurrent requests cannot lose edits
- Merge concurrent cache saves and bound active sidecar requests with machine-readable capacity errors without blocking cancellation
- Preserve request ID zero and update duplicate dependencies in minified npm manifests
- Remove unused single-file update and cache compatibility helpers
- Publish the Go module under the required `/v2` import path
- Initial release as a standalone library and sidecar binary
- Extracted all core logic from [homebrew-bump](https://github.com/MilosRandelovic/homebrew-bump)
- All packages exported for use as a Go module
- JSON protocol server for sidecar communication (stdin/stdout)
- npm: package.json parsing, .npmrc config, registry client, monorepo workspace support
- pub: pubspec.yaml parsing, pub-tokens.json config, registry client, hosted package support
- Semver constraint handling (^, ~, >=, compound constraints)
- Version caching with automatic expiry
- LineNumber and OriginalVersion fields for IDE integration
