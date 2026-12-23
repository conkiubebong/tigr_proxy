# Module map

## Capabilities

Distribution `tigr_proxy` installs with `daomai install tigr_proxy` and exposes `import proxy`.

| Capability | Public API | Source |
| --- | --- | --- |
| SOCKS5 client and server handshake | `Socks5Client`, `Socks5Server`, `encode_address`, `REP_*`, `CMD_*` | `proxy/_socks5.tg` |
| HTTP CONNECT client and server side | `HttpConnectClient`, `ConnectRequest`, `build_connect_request`, `parse_connect_request`, `connect_response` | `proxy/_connect.tg` |
| CONNECT helpers | `authority`, `basic_authorization`, `base64_encode`, `base64_decode` | `proxy/_connect.tg` |
| TCP route snapshots | `Route`, `RouteSnapshot` | `proxy/_route.tg` |
| Bounded TCP relay | `TcpRelay` | `proxy/_relay.tg` |
| TCP proxy core facade | `ProxyCore`, `ProxyListener` | `proxy/_core.tg`, `proxy/_listener.tg` |

Verified targets: windows-x64 (interpreter and native).

## Dependencies

- `tigr_url` v0.2.0 (import `url`): `proxy/_socks5.tg` (`parse_ipv4`, `parse_ipv6`, `serialize_ipv6`).
- `tigr_http` v0.2.0 (import `tigr_http`): `proxy/_connect.tg` (`tigr_http.parser`, `tigr_http.message.Limits`).
- `tigr_net` (import `tigr_net`): `proxy/_listener.tg` (`Listener`, `SockOpts`, `listen_opts`) and `proxy/_relay.tg` (`Conn`, readiness events).

## Documentation, tests and benchmarks

- `proxy/__init__.tg`: public re-exports.
- `proxy/docs/`: user documentation; [index](docs/README.md).
- `tests/`: run `tests/run_tests.ps1`; goldens in `tests/data/`, their Go generators in `tests/tools/`, benchmark in `tests/benchmarks/`, sing-box comparison (run by hand) in `tests/singbox/`.
