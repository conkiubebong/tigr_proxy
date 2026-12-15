# tigr_proxy

Proxy handshakes for Tigr as sans-IO state machines: SOCKS5 (RFC 1928) with username/password (RFC 1929), client and server, and HTTP CONNECT, client and server. You feed it the bytes you received and send the bytes it produces; it opens no sockets and starts no threads. Verified on Windows x64.

## Install

```sh
daomai install tigr_proxy
```

It depends on `tigr_url` (address parsing) and `tigr_http` (HTTP head parsing).

## Quick start

A SOCKS5 client talking to a SOCKS5 server in the same process. With a real proxy, the bytes go over your sockets instead.

```tigr
from proxy import APPROVAL, DONE, Socks5Client, Socks5Server

def main() -> None:
    client: Socks5Client = Socks5Client("example.com", 443, "alice", "s3cret")
    server: Socks5Server = Socks5Server({"alice": "s3cret"})
    server.receive(client.take_output())    # greeting
    client.receive(server.take_output())    # chosen method
    server.receive(client.take_output())    # username and password
    client.receive(server.take_output())    # authentication result
    server.receive(client.take_output())    # CONNECT request
    if server.state == APPROVAL:
        print(server.host, server.port)     # example.com 443
        server.accept("192.0.2.1", 4000)
    client.receive(server.take_output())    # reply
    print(client.state == DONE)             # True

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `proxy` | `Socks5Client`, `Socks5Server` and SOCKS5 constants | [SOCKS5](proxy/docs/socks5.md) |
| `proxy` | `HttpConnectClient`, CONNECT request parsing and responses | [HTTP CONNECT](proxy/docs/http-connect.md) |

Full index: [proxy/docs/README.md](proxy/docs/README.md). Licence: [MIT](proxy/LICENSE-MIT) or [Apache-2.0](proxy/LICENSE-APACHE).
