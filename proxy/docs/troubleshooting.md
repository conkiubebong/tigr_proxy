# Troubleshooting

## SOCKS5 client

| `error` | Cause |
|---|---|
| `username or password longer than 255 bytes` | too long in UTF-8 |
| `invalid target port` | outside 0 to 65535, or 0 with the CONNECT command |
| `invalid target host` | empty, a name over 255 bytes, or a bad IPv6 literal |
| `bad SOCKS version in method selection`, `bad SOCKS version in reply` | the peer is not speaking SOCKS5 (check host and port of the proxy) |
| `proxy requires username and password` | the proxy chose password authentication and no username was given |
| `no acceptable authentication method` | the proxy refused every offered method |
| `unsupported authentication method N` | the proxy chose a method this module lacks |
| `username/password authentication failed` | wrong credentials |
| `unknown address type in reply` | malformed reply |
| `SOCKS5 request failed: ...` | the proxy refused; see `reply_code` |

## SOCKS5 server

| `error` | Cause |
|---|---|
| `bad SOCKS version`, `bad SOCKS version in request` | the client is not speaking SOCKS5 |
| `no acceptable authentication method` | the client did not offer the method this server needs |
| `bad authentication version`, `authentication failed` | bad or wrong credentials |
| `unknown address type` | the server answers with reply code 8 |
| `request rejected: ...` | you called `reject()` |

## HTTP CONNECT client

| `error` | Cause |
|---|---|
| `invalid target port` | outside 1 to 65535; nothing is sent |
| `control character in target host`, `control character in user_agent` | rejected to prevent header injection; nothing is sent |
| `invalid proxy response: ...` | the response head could not be parsed or exceeds the limits |
| `proxy authentication required` | 407; see `proxy_authenticate` |
| `proxy refused CONNECT: ...` | any other status outside 2xx |

## A builder returns `[]`

- `build_connect_request`: the port is outside 1 to 65535, or `host`, `user_agent`, or an extra header name or value holds a control character (CR, LF, NUL, tab, DEL and the like).
- `connect_response`: `reason`, or the `challenge` of a 407, holds a control character.
- `encode_address`: the host cannot be encoded, or the port is outside 0 to 65535.

## HTTP CONNECT server

`parse_connect_request` reports `invalid request: ...`, `method is not CONNECT`, `CONNECT target must be host:port` or `invalid port`.

## The machine stays in `WAITING`

It needs more bytes. Send `take_output()` after every `receive()`, and apply your own timeout: the module has none.

## Known limitations

- Version 0.1.0 does not reject CR or LF in the CONNECT builders, does not range-check ports, and drops bytes passed to `Socks5Server.receive()` during `APPROVAL`. With that version, validate untrusted input yourself and do not read from the client before `accept()`.
- Bytes fed during `APPROVAL` are kept in memory without a limit. Stop reading from the client if the decision takes long.
