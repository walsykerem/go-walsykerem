# Authorize private channels against the channel owner

## Problem

`routes/channels.go` registered one private channel, `example-channel`, with a callback that ignored both the request and the signed-in user and returned `true, nil`. The framework mounts that registry at `POST /broadcasting/auth`, so every authenticated visitor was granted a signed authorization key for the channel, no matter who they were. Channel authorization is an access-control boundary, so a blanket grant means any account can subscribe to another account's private broadcast stream.

Impact for a consumer of this app: signing in is enough to read private channel traffic. Impact for the next engineer: the channel had no owner concept, so there was no rule to extend. It had to be introduced.

## Evidence

A failing proof against the real application first. Two users are created, the second has no relation to the channel, and the second request is expected to be refused.

```
$ cd audit/wt/c3-channel && go test ./audit/walsyrea-critical -run TestPrivateChannelGrantsAnyUser -v
=== RUN   TestPrivateChannelGrantsAnyUser
    proof_test.go:148: private channel granted user 2 with no ownership relation: status 200, body {"auth":"audit-key:a25ccb6e7121177f811491b525c192ff45655a6cc4d69556a2e00bdb22ff4d64"}
--- FAIL: TestPrivateChannelGrantsAnyUser (0.10s)
FAIL
FAIL	app/audit/walsyrea-critical	0.647s
```

The response is HTTP 200 with a signed auth key. 403 is the required outcome.

## Change

`routes/channels.go` now names the owner in the channel pattern and compares the captured segment with the signed-in user's ID:

```go
channel.Private("users.{user}.example-channel", func(r *web.Request, user *models.User) (bool, error) {
	return r.PathValue("user") == strconv.FormatInt(user.ID, 10), nil
})
```

The framework matches each `{parameter}` against one dot-separated segment and exposes it through `r.PathValue`, and it refuses an unmatched channel name with 403. A user therefore reaches only the channel whose `{user}` segment equals their own ID. The comparison is string equality on the decimal ID, so a non-numeric segment never matches.

**Channel name change.** The wire name moves from `private-example-channel` to `private-users.<user id>.example-channel`. The old name is gone, and no client in this repository referenced it: `grep -rn "example-channel\|broadcasting/auth\|Private(\|private-" --exclude-dir=node_modules --exclude-dir=.git .` returns only `routes/channels.go` itself. Any client outside this repository that subscribed to `private-example-channel` must subscribe to `private-users.<its own user id>.example-channel` instead. Nothing in the repo does, so no frontend change ships with this commit.

## Verification

The proof was updated to the real channel shape and keeps three assertions: the first user gets 200 on their own channel, the second user gets 403 on that same channel, and the second user gets 200 on their own.

```
$ go test ./audit/walsyrea-critical -run TestPrivateChannelRequiresOwner -count=1 -v
--- PASS: TestPrivateChannelRequiresOwner (0.06s)
PASS
ok  	app/audit/walsyrea-critical	0.430s
```

The test is falsifiable. Putting the new pattern back with the old unconditional callback makes it fail on the ownership assertion:

```
    proof_test.go:154: private channel granted user 2 user 1's channel: status 200, body {"auth":"audit-key:0c6a871c0a0ee5a2c01176cf09461c420c924281744c17b0f0cd478edba490e2"}
--- FAIL: TestPrivateChannelRequiresOwner (0.21s)
```

Build and vet pass:

```
$ go build ./...
BUILD_OK
$ go vet ./...
VET_OK
```

## Risk and rollback

Risk is a client that still subscribes to `private-example-channel`. Such a subscription is now refused with 403 rather than authorized. No such client exists in this repository, and an external one must move to the per-user name. There is no data migration and no schema change, so rollback is a revert of this one commit, which restores the open channel.

## Checklist

- [x] Failing proof captured before the fix
- [x] Ownership rule enforced in `routes/channels.go`
- [x] Proof updated to the per-user channel name and still fails against an unconditional callback
- [x] `go build ./...` passes
- [x] `go vet ./...` passes
- [x] Only `routes/channels.go` committed; the audit harness stays untracked
