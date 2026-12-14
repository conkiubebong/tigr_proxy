# Troubleshooting

## SOCKS5 client

| `error` | Cause |
|---|---|
| `username or password longer than 255 bytes` | too long in UTF-8 |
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
| `invalid proxy response: ...` | the response head could not be parsed or exceeds the limits |
| `proxy authentication required` | 407; see `proxy_authenticate` |
| `proxy refused CONNECT: ...` | any other status outside 2xx |

`parse_connect_request` reports `invalid request: ...`, `method is not CONNECT`, `CONNECT target must be host:port` or `invalid port`.

## The machine stays in `WAITING`

It needs more bytes. Send `take_output()` after every `receive()`, and apply your own timeout: the module has none.

## Known limitations

- `Socks5Server.receive()` discards bytes passed in while `state` is `APPROVAL`. Stop reading from the client until you have called `accept()`.
- Ports are not range-checked when sent. Pass 1 to 65535 to `Socks5Client`, `encode_address`, `HttpConnectClient` and `build_connect_request`.
- The CONNECT builders do not reject CR or LF. Validate any untrusted `host`, `user_agent`, header, `reason` or `challenge` first, or it can inject header lines.
