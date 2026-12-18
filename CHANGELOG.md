# Changelog

## v1.13.0 (2026-12-17)

### Changed Behaviour

- **`delete` now runs in reverse order.** Whatever `apply` creates last, `delete` removes first,
  so a Namespace goes last and custom resources go before their operator.

  The reversal applies at every level:

  1. resource sets, in the reverse of their order in the cluster file;
  2. the files in each resource set;
  3. the YAML documents in each file.

  One limit: within a single resource set, kubectl sends all the delete requests in that order
  but does not wait for one to finish before sending the next. Between resource sets the order
  is strict, because kontemplate waits for each set to finish. See "Delete order" in
  `README.md`.

### New `delete` Flags

| Flag | Purpose |
|---|---|
| `--no-reverse` | Delete in the old order (the same order as `apply`), as kontemplate did up to v1.12.0. |
| `--dry-run` | Show what would be deleted, and in which order, without deleting anything. |
| `--dry-run --server` | The same, but the cluster evaluates the dry run instead of the client. |

`--dry-run` and `--server` work the same way as they do for `apply`.

---

## v1.12.0 (2026-12-17)

### New Features

- **`fetchJSON` template function** — `fetchJSON URL` performs an HTTP(S) `GET` and returns the
  parsed JSON body, with the same value types as imported YAML/JSON data (maps, `float64`
  numbers). Only `200` responses are accepted; redirects are not followed; the body must be
  non-empty, non-`null` JSON of at most 10 MiB. The timeout is 10 s per request, overridable with
  `KONTEMPLATE_FETCH_TIMEOUT`. Successful responses are memoised per run by URL, and each call
  returns a fresh copy. See `docs/templates.md`.

### Bug Fixes

- **`template -o DIR` no longer mangles `%`** — rendered resources were written with
  `fmt.Fprintf` as the format string, so any `%` in the output was expanded as a verb. They are
  now written verbatim. (This also fixes `go vet` / `go test` failing on Go 1.24+.)

---

## v1.11.1 (2026-06-12)

### Bug Fixes

- **Unlimited `include:` nesting depth** — resource set collections previously silently ignored
  any `include:` entries beyond a single level of nesting. The path flattening logic is now
  recursive, so deeply nested collections (3+ levels) resolve correctly with proper name
  hierarchy, absolute paths, and inherited variable merging at each level.

### Build

- `build-release.sh init` now pins `github.com/imdario/mergo` to `v0.3.16` and adds a `replace`
  directive for the `gopkg.in/alecthomas/kingpin.v2` → `github.com/alecthomas/kingpin/v2` module
  rename, so `init` produces a working `go.mod` without manual intervention.

---

## v1.10.1 (2022-03-01)

### New Features

- **Server-Side Apply (`--ssa`)** — `kontemplate apply` now accepts an `--ssa` flag that passes
  `--server-side` to `kubectl apply`. Useful for resources whose manifests exceed the
  `kubectl.kubernetes.io/last-applied-configuration` annotation size limit.

### Bug Fixes

- Deduplicated the `--dry-run` argument-building logic in `applyCommand` (previously the
  `kubectlArgs` slice was being assembled twice, with the second assignment silently discarding
  the first).
- Fixed inconsistent indentation in `deleteCommand`.

---

## v1.10.0 / v1.9.0

- Added `--server` flag to `apply` for server-side dry-runs (`--dry-run=server`).
- Added `--ignore` flag to `delete` to pass `--ignore-not-found=true` to kubectl.
- Added macOS Fat Binary (universal arm64+amd64), Linux ARM64, and Linux ARM builds to the
  release matrix.
