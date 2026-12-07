# Contributing

netwhy is feature complete. Bug fixes, security fixes and test improvements are
welcome. New features are unlikely to be accepted.

## Build and test

```sh
go test -race ./...
gofmt -l .        # must print nothing
go vet ./...
```

The namespace scenarios break one thing each and check which layer netwhy
names. They need Linux, root, dnsmasq, nftables, openssl and jq:

```sh
go build -o netwhy ./cmd/netwhy && go build -o certgen ./test/netns/certgen
sudo test/netns/run.sh "$PWD/netwhy"
```

CI runs all of this on every pull request.

## Changing a probe

A probe lives in `internal/probe/`, implements `Probe` (`Name`, `Deps`, `Run`)
and is wired into `plan.Build`. Probes pass results forward through the shared
`Path`. Test a probe against a local server, as `dns_test.go` and `tls_test.go`
do, so the test needs no network.

If a change alters a verdict, update the golden files with
`go test ./internal/render -update` and check the diff.

## Pull requests

Keep a pull request to one change, with a test that fails without it.
