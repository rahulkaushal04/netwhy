<p align="center">
  <img src="assets/banner.svg" width="310" alt="netwhy: which layer broke?">
</p>

<p align="center">
  <b>One command answers "why can't I reach it?"</b><br>
  It checks every layer from your network card to the HTTP response, names the one that broke, and shows the proof.
</p>

<p align="center">
  <a href="https://github.com/rahulkaushal04/netwhy/actions/workflows/ci.yml"><img src="https://github.com/rahulkaushal04/netwhy/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/rahulkaushal04/netwhy/releases"><img src="https://img.shields.io/github/v/release/rahulkaushal04/netwhy" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/rahulkaushal04/netwhy"><img src="https://pkg.go.dev/badge/github.com/rahulkaushal04/netwhy.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows-informational" alt="Platforms">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License"></a>
</p>

---

```
$ netwhy https://no-such-host-xyz.invalid

  ✓ system   interface up, route out via 192.168.1.8:51032
  ✓ gateway  gateway ARP check is only available on Linux, skipped
  ✗ dns      no-such-host-xyz.invalid does not exist (NXDOMAIN from every resolver)
  - portal   skipped because dns did not work
  - tcp      skipped because portal did not work
  - pmtu     skipped because tcp did not work
  - tls      skipped because tcp did not work
  - http     skipped because tls did not work

Verdict: the dns layer failed
  no-such-host-xyz.invalid does not exist (NXDOMAIN from every resolver)

Evidence:
  sent:     A and AAAA for no-such-host-xyz.invalid to [fe80::1%en0]:53, 192.168.1.1:53
  received: [fe80::1%en0]:53: NXDOMAIN, 0 address(es), 25ms
            192.168.1.1:53: NXDOMAIN, 0 address(es), 25ms
  took:     32ms
```

`ping`, `dig`, `curl` and `traceroute` each test one thing. netwhy tests all of them in order and tells you which one is the problem.

## What it tells you

```
$ netwhy 127.0.0.1:1
  ✗ tcp   IPv4 connection refused (RST): the host is reachable but nothing accepts connections on port 1…

$ netwhy https://wrong.host.badssl.com
  ✗ tls   certificate is not valid for wrong.host.badssl.com (it covers: *.badssl.com, badssl.com)

$ netwhy https://untrusted-root.badssl.com
  ✗ tls   certificate chain is not trusted: unknown issuer "BadSSL Untrusted Root Certificate Authority"

$ netwhy https://expired.badssl.com
  ✗ tls   certificate expired on 2015-04-12

$ netwhy example.com          # on a link where the router's MTU is 1480
  ! pmtu  packets above about 1477 bytes get no reply, below the interface MTU of 1500: a tunnel, PPPoE, or a black hole…
```

It also catches captive portals, resolvers that hijack NXDOMAIN or block names with `0.0.0.0`, IPv6 broken while IPv4 works, and certificates that are about to expire. A refused connection and a silently dropped one are told apart.

## Install

```sh
go install github.com/rahulkaushal04/netwhy/cmd/netwhy@latest
```

Or download a binary for Linux, macOS or Windows from [Releases](https://github.com/rahulkaushal04/netwhy/releases). Each release has a `checksums.txt`.

## Use

```sh
netwhy example.com                          # https on port 443
netwhy example.com:22                       # any TCP port
netwhy --markdown example.com               # paste into a ticket
netwhy --json example.com | jq -r '.layer // "ok"'    # for CI and scripts
netwhy watch --interval 30s example.com     # prints a line only when the result changes
```

Exit codes: `0` nothing failed, `1` a layer failed, `2` bad input. Warnings (`!`) never change the exit code.

## How it works

```
system → gateway → dns → portal → tcp → pmtu → tls → http
```

Each layer depends on the one before it. When one fails, the rest are skipped, so you get one verdict instead of a wall of errors.

| Layer   | Checks |
|---------|--------|
| system  | an interface with a usable IP, and a route out |
| gateway | your router answers ARP (Linux only) |
| dns     | every resolver, asked directly for A and AAAA; hijacking and filtering are flagged |
| portal  | a captive portal or filtering proxy answering plain HTTP |
| tcp     | IPv4 and IPv6 in parallel; refused versus dropped |
| pmtu    | path MTU against the interface MTU |
| tls     | certificate chain, hostname and expiry |
| http    | one GET with a timing breakdown |

## Privacy

netwhy sends traffic only to your target, your DNS resolvers and your router. The one exception is a captive-portal check against `connectivitycheck.gstatic.com`; turn it off with `--no-portal`. No telemetry, nothing written to disk. Details in [SECURITY.md](SECURITY.md).

<details>
<summary>Good to know</summary>

- The gateway check needs the Linux neighbour table. macOS hides it from unsigned programs and it is not implemented on Windows, so it passes there and says it was skipped.
- The pmtu check needs a target that answers ping, and on Linux unprivileged ICMP sockets (`net.ipv4.ping_group_range`). Otherwise it passes and says it was not measured.
- DNS queries skip search domains, `/etc/hosts` and mDNS. If only the system resolver finds the name, netwhy warns.
- Proxy environment variables are not used. A configured proxy is reported as a warning.
- On Windows the DNS servers come from the active network adapters.

</details>

## Contributing

netwhy is feature complete and gets bug and security fixes. See [CONTRIBUTING.md](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).
