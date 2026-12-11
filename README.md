# tigr-proxy

Proxy handshakes for Tigr as sans-IO state machines: SOCKS5 (RFC 1928) with username/password (RFC 1929), client and server, and HTTP CONNECT, client and server request parsing. You feed received bytes and send the bytes the machine produces; no sockets, no threads, no async.

## Install

```sh
daomai install tigr-proxy
```

It depends on `tigr-url` (address parsing) and `tigr-http` (the HTTP head parser is not duplicated here).

```tigr
from proxy import Socks5Client, DONE, FAILED

client = Socks5Client("example.com", 443, "alice", "s3cret")
send(client.take_output())           # greeting: 05 02 00 02
client.receive(read_some())          # method selection, then authentication, then the reply
send(client.take_output())
# ... loop until client.state is DONE or FAILED
if client.state == DONE:
    tunnel_data = client.leftover    # bytes that arrived after the reply
```

`send` and `read_some` stand for your socket calls (for example the `net` module or `tigr-net`).

## API

| API | Behavior |
| --- | --- |
| `Socks5Client(host, port, username="", password="", command=1)` | Offers no-auth, plus username/password when credentials are given. `take_output()`, `receive(bytes)`, `state` (`WAITING`, `DONE`, `FAILED`), `error`, `reply_code`, `bound_host`, `bound_port`, `leftover`. IPv4 and IPv6 literals use ATYP 1 and 4, other names ATYP 3 (at most 255 bytes). |
| `Socks5Server(users)` | A non-empty `users` map requires username/password. `state` becomes `APPROVAL` with `command`, `host`, `port`, `username`; call `accept(bound_host, bound_port)` or `reject(REP_*)`. `leftover` keeps bytes the client sent early. |
| `HttpConnectClient(host, port, username="", password="", user_agent="")` | Builds the CONNECT request (Basic Proxy-Authorization), reads the response head with tigr-http, `status`, `reason`, `proxy_authenticate`, `leftover`. 2xx opens the tunnel, 407 and others fail. |
| `build_connect_request`, `parse_connect_request(buf) -> ConnectRequest`, `connect_response(status, reason, challenge)` | Server side of CONNECT: incremental request parsing (`complete`, `ok`, `host`, `port`, credentials, `consumed`) and response bytes. |
| `encode_address`, `reply_message`, `basic_authorization`, `base64_encode`, `base64_decode`, `authority` | Helpers. |

## Design

- The machine is the protocol: `receive()` accepts any chunking (tested with 1, 3 and 64 byte chunks), keeps partial messages and never reads past the end of the reply, so tunnel bytes that arrive in the same packet are returned in `leftover`.
- Bytes are `list[int]`, so the module does not depend on a buffer type and works the same over `net`, `tigr-net` or a test script.
- HTTP parsing stays in tigr-http: only the CONNECT-specific rules live here.
- Not included: SOCKS4 and 4a, GSSAPI authentication, UDP relay framing (the UDP ASSOCIATE command is negotiated but datagram headers are not handled), and proxy chaining.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai path\to\daomai.exe -UrlPath path\to\tigr-url -HttpPath path\to\tigr-http
```

DaoMai 0.2.4, interpreter, Windows x64:

- Go `golang.org/x/net/proxy` v0.65.0 SOCKS5 client against a scripted server: 12 scenarios (no auth, domain, IPv4, IPv6, 141 byte domain, authentication success and failure, refused/unreachable/not allowed replies, no acceptable method) with identical bytes in every phase and identical outcome (`tests/tools/gen_socks5.go`).
- Go `net/http` CONNECT request bytes: 4 cases byte for byte (`tests/tools/gen_connect.go`).
- Client against server loopback with chunked delivery, authentication failures, IPv6, early data, malformed input.
- Rust `fast-socks5` 1.0.0 was meant to be the second oracle but its `socket2` dependency does not compile with the Rust toolchain available here, so there is no Rust golden; the RFC 1928 and RFC 1929 message layouts are covered by the tests above.
- The library sources pass `--strict`; the test run uses non-strict mode because tigr-http 0.2.0 does not pass `--strict`.

## Performance

`tests/bench_proxy.tg`, native build: 5000 complete authenticated SOCKS5 handshakes (client and server both in-process) in 0.64 s including start-up, roughly 8000 handshakes per second.

## Origin

Implemented from RFC 1928, RFC 1929 and RFC 9110 section 9.3.6. Behavior compared with Go `golang.org/x/net/proxy` (BSD-3-Clause) and, by design review, Rust `fast-socks5` 1.0.0 (MIT, `LICENSE-UPSTREAM`); no code is copied.

Licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE).

See [MODULE_MAP.md](MODULE_MAP.md).
