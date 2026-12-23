# tigr_proxy against sing-box

Is `tigr_proxy` enough to replace sing-box in daomai-router? This harness
runs both against each other and lists what is missing.

**Answer (2026-12-24, tigr_proxy v0.3.2, sing-box 1.11.0): no.** It works as a
SOCKS5 / HTTP CONNECT handshake and TCP relay library. It does not cover the
transparent proxy, DNS or routing rules the router depends on.

## Run

From the repository root, with `tigr_url`, `tigr_http` and `tigr_net` checked
out beside it (or passed with `-UrlPath`, `-HttpPath`, `-NetPath`):

```powershell
./tests/singbox/build.ps1
wsl -e sh ./tests/singbox/run.sh /path/to/sing-box
```

`run.sh` uses loopback ports 19000-19007. sing-box is not included; take it
from its official releases. mihomo was not tried: `engine.json` is a sing-box
configuration.

`tests/run_tests.ps1` runs only `features_probe.tg`, which needs no network and
no sing-box; the comparison is run by hand.

## Files

| File | Content |
|---|---|
| `check.tg` | `echo`, `serve [auth]`, `probe ENGINE` |
| `proxycheck/io.tg` | blocking socket helpers |
| `proxycheck/serve.tg` | echo target and a SOCKS5 + CONNECT server built from `tigr_proxy` |
| `proxycheck/probes.tg` | interoperability and speed probes |
| `proxycheck/features.tg` | what the router needs against what `tigr_proxy` offers |
| `features_probe.tg` | the feature list is well formed |
| `engine.json` | sing-box configuration used by the probes |
| `build.ps1`, `run.sh` | build for linux-x64, run against an engine |

## Interoperability (measured)

All passed, both directions: `tigr_proxy` SOCKS5 and CONNECT clients against
sing-box servers, sing-box SOCKS5 and HTTP outbounds against a server built
from `tigr_proxy`, wrong passwords refused on both sides, domain name targets.
UDP ASSOCIATE was checked for the handshake only; no datagram was sent.

## Missing (from reading the API, listed in `proxycheck/features.tg`)

4 covered, 3 partial, 8 missing. The blocking ones for the router:

- transparent TCP/UDP inbound (tproxy)
- TLS SNI / HTTP Host sniffing
- DNS inbound, hijack-dns, DNS over HTTPS
- rules by inbound, source IP, domain suffix, network, and reject
- UDP datagrams through SOCKS5

## Speed

WSL2 loopback, one connection, 1 GiB downloaded with curl through each SOCKS5
server, `python3 -m http.server` as the source, two runs:

| Path | Throughput |
|---|---|
| sing-box relay | 1.37 - 1.41 GB/s |
| server built from `tigr_proxy` | 96 - 98 MB/s |

New tunnels per second, one client, three runs of `run.sh`: sing-box 590-780,
`tigr_proxy` 540-620. The throughput lines `run.sh` prints are much lower than
the table because its Tigr client is the limit; use them only to compare.

The table is the starting point (`tigr_net` v0.3.13, `tigr_proxy` v0.3.2). The
same measurement for the server built from `tigr_proxy` after each fix:

| Change | Throughput |
|---|---|
| `tigr_net` v0.3.14: received bytes copied 8 at a time | 123 - 125 MB/s |
| `tigr_proxy` main: `TcpRelay` buffer grows from 4 KiB to 64 KiB | 185 - 215 MB/s |
| `tigr_net` v0.3.15, `tigr_proxy` v0.3.4: raw calls on `mem.alloc` blocks | 0.7 - 1.25 GB/s (sing-box in the same runs 0.8 - 1.4) |

The server here is a single-threaded test server, so these figures are for
this server, not the best `tigr_proxy` could reach. With v0.3.4 the relay no
longer copies bytes in Tigr. A `splice` variant was tried on top of the earlier
relay: it matched sing-box, about 10% above the v0.3.4 ratio, at the cost of a
pipe per busy direction, and was not merged.

## Library defects found (both fixed and released)

- `Epoller` kept a fd that was closed while registered, as `TcpRelay.pump` does,
  so the next socket with that number was never served. Fixed in `tigr_net`
  v0.3.14; `run.sh` shows `KNOWN` with an older one.
- `TcpRelay` stayed at its 4 KiB buffer. Fixed in `tigr_proxy` v0.3.3.
