# Changelog

## v1.13.0 (unreleased)

### Changed Behaviour

- **`delete` now deletes in reverse order by default.** Resource sets, the files in each set, and
  the YAML documents in each file are passed to kubectl in the reverse of the order used by
  `apply` and `create`, so resources are removed in the opposite order to their creation (custom
  resources before their operator, a Namespace last). Pass `--no-reverse` for the previous
  template order. Between resource sets the order is strict, because each set is a separate
  `kubectl delete` that kontemplate waits for; within one set, kubectl requests all the deletes
  in order and then waits for them all, so the order there is the order of the requests, not of
  their completion. See "Delete order" in `README.md`.

### New Features

- **Dry run for `delete`** — `kontemplate delete --dry-run` shows what would be deleted without
  deleting anything. Add `--server` to have the cluster evaluate the dry run instead of the
  client. These are the same flags that `apply` already has.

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
