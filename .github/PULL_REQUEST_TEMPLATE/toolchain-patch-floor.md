# Raise Go toolchain floor to 1.27.5 and golang.org/x/net to v0.64.0

## Problem

`go.mod` declared `go 1.27` with no `toolchain` line, so the shipped binary was built with go1.27.0. A binary scan of that build reported 20 vulnerabilities: 19 Go standard-library advisories fixed in go1.27.5 (GO-2026-6599 through GO-2026-7052, covering `mime/multipart`, `net/http`, `encoding/json`, `html/template` and others on the request path), plus GO-2026-7051 / CVE-2026-97044 in `golang.org/x/net v0.62.0`, fixed in v0.64.0.

## Evidence

Audit report: `audit/walsyrea-cve/REPORT.md`, raw output in `audit/walsyrea-cve/raw/`.

Before the change, the floor proof failed on the untouched branch base 31fc80c:

```
--- FAIL: TestShippedDependencyFloors (0.00s)
    version_floor_test.go:51: toolchain go1.27.0 ships 19 stdlib CVEs; fixed in go1.27.5 (GO-2026-6599..7052)
    version_floor_test.go:65: golang.org/x/net v0.62.0 ships GO-2026-7051/CVE-2026-97044; fixed in v0.64.0
FAIL
FAIL	app/audit/walsyrea-cve/proofs	0.275s
FAIL
```

## Change

Two module files only:

- `go.mod`: `go 1.27` to `go 1.27.5`. With `GOTOOLCHAIN=auto`, the build now selects go1.27.5 or newer.
- `go.mod`: `golang.org/x/net v0.62.0` to `v0.64.0`.
- `go.mod`: `golang.org/x/crypto v0.59.0` to `v0.60.0`. Not optional churn: `golang.org/x/net v0.64.0` declares `golang.org/x/crypto v0.60.0` as its minimum, so MVS selects it.
- `go.sum`: hashes for the new versions. Old entries stay, as `go mod tidy` leaves them.

No source code changed. Diff size: 3 lines changed in `go.mod`, 4 lines added in `go.sum`.

## Verification

Run in the worktree at commit a4fbfd3 with go1.27.5:

```
$ go build ./...
$ echo $?
0

$ go vet ./...
$ echo $?
0

$ go test ./audit/walsyrea-cve/proofs -run TestShippedDependencyFloors
ok  	app/audit/walsyrea-cve/proofs	0.270s

$ go build -o /tmp/c1-app ./ && go version -m /tmp/c1-app
/tmp/c1-app: go1.27.5
	dep	golang.org/x/crypto	v0.60.0	h1:ZZMKc4TJTB73XU6H3cfAlI5bOWTnn47DUwAop52Vv/I=
	dep	golang.org/x/net	v0.64.0	h1:53ifrhEzp+ONK30skBCpjs0ucZyn/eIpWUhqQQjrFNM=

$ ~/go/bin/govulncheck -mode=binary /tmp/c1-app
No vulnerabilities found.
```

The last line is the summary. The same scan reported 20 findings on the pre-change build.

## Risk and rollback

Risk is build environment, not runtime behavior. The raised `go` directive forces a toolchain download on any machine or CI runner with an older Go when `GOTOOLCHAIN=auto` is set. Pin `GOTOOLCHAIN=local` and install go1.27.5 in CI if downloads are not allowed. Developers with `GOTOOLCHAIN=local` and an older toolchain will get a version error instead of a silent build.

`golang.org/x/crypto v0.60.0` is a transitive minimum from `x/net v0.64.0`; it is not used directly by this module's API surface.

Rollback: revert this commit on the branch, or reset to 31fc80c and rebuild. Reverting restores the 20 findings, so do not redeploy the reverted build.

## Checklist

- [x] Failing proof captured before the fix
- [x] `go build ./...` passes
- [x] `go vet ./...` passes
- [x] Floor proof passes: go1.27.5 and `golang.org/x/net v0.64.0` in build info
- [x] `govulncheck -mode=binary` reports no vulnerabilities
- [x] Only `go.mod` and `go.sum` committed, audit evidence left untracked
- [ ] CI runner has go1.27.5 available or toolchain download allowed
