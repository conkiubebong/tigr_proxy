# Design and development

## Behaviour

- The machine is the protocol: `receive()` accepts any chunking (tested with 1, 3 and 64 byte chunks), keeps partial messages and does not consume past the end of a message, so tunnel bytes that arrive in the same packet as the reply are returned in `leftover`.
- Bytes are `list[int]`, so the module does not depend on a buffer type and works the same over `net`, `tigr-net` or a test script.
- HTTP parsing stays in `tigr-http`; only the CONNECT-specific rules live here.

## Not included

SOCKS4 and 4a, GSSAPI authentication, UDP relay framing (the UDP ASSOCIATE command is negotiated but datagram headers are not handled), and proxy chaining.

## Tests

From the repository root:

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai path\to\daomai.exe -UrlPath path\to\tigr-url -HttpPath path\to\tigr-http
```

The tests cover:

- Go `golang.org/x/net/proxy` v0.65.0 SOCKS5 client against a scripted server: 12 scenarios (no auth, domain, IPv4, IPv6, 141 byte domain, authentication success and failure, refused/unreachable/not allowed replies, no acceptable method) with identical bytes in every phase and identical outcome (`tests/tools/gen_socks5.go`).
- Go `net/http` CONNECT request bytes: 4 cases byte for byte (`tests/tools/gen_connect.go`).
- Client against server loopback with chunked delivery, authentication failures, IPv6, early data, malformed input.
- Control characters in every text input of the CONNECT builders, port limits, and bytes fed to the server during `APPROVAL`.

Rust `fast-socks5` 1.0.0 was meant to be the second reference, but its `socket2` dependency did not compile with the Rust toolchain available when the module was written, so there is no Rust golden file. The RFC 1928 and RFC 1929 message layouts are covered by the tests above.

The test run does not use `--strict`, because `tigr-http` 0.2.0 (the version this release depends on) does not pass it. The same test passes `--strict` with `tigr-http` 0.3.0.

## Benchmark

`tests/benchmarks/bench_proxy.tg` runs 5000 complete authenticated SOCKS5 handshakes, client and server in one process. The native build took 0.64 s including start-up with DaoMai 0.2.4 (roughly 8000 handshakes per second), on Windows x64.

## Origin

Implemented from RFC 1928, RFC 1929 and RFC 9110 section 9.3.6. Behaviour compared with Go `golang.org/x/net/proxy` (BSD-3-Clause) and, by design review, Rust `fast-socks5` 1.0.0 (MIT, [LICENSE-UPSTREAM](../LICENSE-UPSTREAM)); no code is copied.
