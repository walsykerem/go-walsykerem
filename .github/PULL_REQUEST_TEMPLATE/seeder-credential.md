# Stop seeding a known default password

## Problem

`database/seeders/seeders.go` created a demo user with `Email: test@example.com`
and never set `Password`. The factory default in `database/factories/user.go`
(`Password: fake.Password()`) hashes the literal string `password` once and
returns that same hash on every call:
`go.laravel.com@v0.3.0/factory/faker.go` lines 565 to 570. `bootstrap/app.go`
registers `Seeders: seeders.All`, so any seeded database carries a published
credential that authenticates as that account.

## Evidence

The proof harness `audit/walsyrea-critical/proof_test.go` seeds the real
application against Postgres and reads the stored hash. Before the fix, both
cases fail:

```
=== RUN   TestSeederNeverUsesAKnownDefaultPassword
    proof_test.go:178: seeded user does not verify against SEED_PASSWORD
--- FAIL: TestSeederNeverUsesAKnownDefaultPassword (0.13s)
=== RUN   TestSeederCreatesNoAccountWithoutPassword
    proof_test.go:205: no SEED_PASSWORD was set but test@example.com authenticates with the known password "password"
--- FAIL: TestSeederCreatesNoAccountWithoutPassword (0.00s)
FAIL
```

The second line is the finding: with no configuration at all, the seeded
account authenticates with the literal password `password`.

## Change

`database/seeders/seeders.go` now requires an explicit password:

- reads `SEED_PASSWORD` from the environment;
- when it is set, hashes it with `go.laravel.com/hash` (`hash.Make(ctx, ...)`,
  so the application's `BCRYPT_ROUNDS` applies) and assigns that hash to the
  demo user;
- when it is unset, skips creating the demo user entirely instead of falling
  back to the factory default.

The `seeders.All` signature and the factory are unchanged, and no credential
literal is added to the repository or to logs.

## Verification

Proof after the fix:

```
=== RUN   TestSeederNeverUsesAKnownDefaultPassword
--- PASS: TestSeederNeverUsesAKnownDefaultPassword (0.09s)
=== RUN   TestSeederCreatesNoAccountWithoutPassword
--- PASS: TestSeederCreatesNoAccountWithoutPassword (0.00s)
PASS
ok  	app/audit/walsyrea-critical	0.610s
```

Build, vet and the existing suite, all on branch `fix/seeder-credential` at
commit `4bdc017`:

```
$ go build ./...
$ go vet ./...
BUILD_VET_OK

$ DATABASE_URL=postgres://postgres@127.0.0.1:55432/audit_c4_gate go test ./tests/...
?   	app/tests	[no test files]
ok  	app/tests/feature	0.597s
```

The proof also fails on old code and does not pass trivially: the `SEED_PASSWORD`
case fails if the seeded user is missing, if the stored hash does not verify
against the generated per-run value, or if it still verifies against
`password`. The unset case fails if any account with a usable default
credential is left behind. The random value is generated fresh from
`crypto/rand` on every run.

## Migration note for anyone who already seeded

This change stops future seeding of the known credential. It does not touch
existing rows. Any database already seeded with the old code still contains
`test@example.com` with the published password. That account must be deleted or
its password rotated before deploying this change:

```sql
delete from users where email = 'test@example.com';
```

or, if the account is wanted, set a new password hash through the application
and confirm the old password no longer authenticates.

## Risk and rollback

Risk is low. The seeder no longer runs by default unless `SEED_PASSWORD` is
set, so environments that relied on the demo account will seed nothing. That is
the intended behavior. Rollback is a single revert of this commit; it restores
the previous seeder, including the vulnerable default, so rotate the account
again if you revert.

## Checklist

- [x] Seeder no longer writes the factory default password
- [x] Password comes from `SEED_PASSWORD`, hashed with the application hasher
- [x] Unset `SEED_PASSWORD` creates no demo account
- [x] `seeders.All` signature unchanged, application compiles
- [x] Proof fails before the fix and passes after it
- [x] `go build ./...`, `go vet ./...`, `go test ./tests/...` pass
- [x] No credential literal in the repository or logs
- [x] Migration note covers databases seeded before this change
