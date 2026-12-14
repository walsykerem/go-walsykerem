# Ship APP_DEBUG=false in the environment template

## Problem

`.env.example` line 4 ships `APP_DEBUG=true`. Every project that copies the template starts with framework debug error pages enabled. The framework reads the value at `go.laravel.com@v0.3.0/config/config.go:290` and `web/error.go:476` renders a verbose error page for any status `>= 500` when debug is on. That page includes the panic value, the handler package, the middleware file and line, and the request id. An anonymous visitor who triggers a 5xx sees all of it.

The framework default is already safe (`env.Bool("APP_DEBUG", false)`). The template overrides it.

## Evidence

Failing test before the fix, run in the worktree:

```
=== RUN   TestShippedExampleEnablesDebugPage
    proof_test.go:55: .env.example ships APP_DEBUG="true", want "false"
    proof_test.go:80: APP_DEBUG=true from .env.example: the 500 page exposes the panic value (316831-byte page)
--- FAIL: TestShippedExampleEnablesDebugPage (0.12s)
=== RUN   TestDebugOffHidesPanicDetails
--- PASS: TestDebugOffHidesPanicDetails (0.00s)
```

The proof harness parses the shipped `.env.example`, boots the application with it against a local Postgres, adds a route that panics, and requests it. With the template unchanged the 500 response contains the panic string and a 316,831-byte body on this run. The control test that forces `APP_DEBUG=false` on the same route does not expose either the panic value or a Go stack.

## Change

One line in `.env.example`:

```diff
 APP_NAME=Laravel
 APP_ENV=local
 APP_KEY=
-APP_DEBUG=true
+APP_DEBUG=false
 APP_URL=http://localhost:8000
```

`APP_KEY` stays empty. Nothing in the repository reads or documents a setup-generated key, so no note was added for it. No other value changes.

Developers who want debug pages locally can still set `APP_DEBUG=true` in their own `.env`, which is not committed.

## Verification

Same two tests after the fix:

```
=== RUN   TestShippedExampleEnablesDebugPage
--- PASS: TestShippedExampleEnablesDebugPage (0.02s)
=== RUN   TestDebugOffHidesPanicDetails
--- PASS: TestDebugOffHidesPanicDetails (0.00s)
PASS
ok  	app/audit/walsyrea-critical	0.389s
```

Build and vet, both with stderr captured and empty:

```
$ go build ./...
build=0
$ go vet ./...
vet=0
```

The proof harness under `audit/` is local only and is not part of this commit.

## Risk and rollback

Risk is low. The change only affects newly copied environment files. Existing deployments keep their own `.env`, so their runtime behavior does not change. A developer who relied on the template for debug pages now gets generic error pages until they set `APP_DEBUG=true` themselves, which is the intended default.

Rollback is a one-line revert of this commit. Anyone who wants the old behavior for a specific environment can set `APP_DEBUG=true` in that environment's `.env`.

## Checklist

- [x] `.env.example` ships `APP_DEBUG=false`
- [x] Proof test fails before the fix and passes after
- [x] Control test with debug off still passes
- [x] `go build ./...` passes
- [x] `go vet ./...` passes
- [x] Commit contains only `.env.example`
- [x] No unrelated values changed
