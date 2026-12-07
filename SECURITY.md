# Security

## What netwhy sends

netwhy sends traffic only to the target you give it, to the DNS resolvers in
your resolver configuration, and to your default gateway, with one exception
you can turn off. Nothing goes to the author, to an analytics service or to an
update server, and netwhy writes nothing to disk. It runs without root or administrator rights.

| Probe | Traffic | Goes to |
|---|---|---|
| system | none. A UDP "dial" to 8.8.8.8 only asks the kernel for a route | local |
| gateway | one byte over UDP port 9, Linux only | your default gateway |
| dns | A and AAAA queries for the target, and one A query for a random name under `.com` to detect NXDOMAIN hijacking | your configured resolvers |
| portal | one HTTP GET to `http://connectivitycheck.gstatic.com/generate_204` | Google. **Skip it with `--no-portal`** |
| tcp, pmtu, tls, http | TCP connections, ICMP echoes, a TLS handshake and one HTTP GET with `User-Agent: netwhy` | the target |

If no configured resolver can find the target, the DNS probe also asks the
system resolver, which sends the query to the same resolvers.

## Reporting a vulnerability

netwhy parses data from the network it is testing: DNS replies, certificates
and HTTP responses. A crash or memory problem triggered by a hostile reply is
a security bug.

Report it privately through the repository's **Security** tab, using "Report a
vulnerability". Please do not open a public issue with the details.

Only the latest release is supported.
