# SOCKS5

SOCKS5 as in RFC 1928, with username/password authentication as in RFC 1929.

## Client

`Socks5Client(host, port, username="", password="", command=1)`

It offers "no authentication", and also username/password when `username` is not empty. The proxy picks one.

| Member | Meaning |
|---|---|
| `take_output()` | bytes to send to the proxy |
| `receive(data)` | feed bytes from the proxy |
| `state` | `WAITING`, `DONE` or `FAILED` |
| `error` | reason when `FAILED` ([list](troubleshooting.md#socks5-client)) |
| `reply_code` | reply code from the proxy, -1 before the reply |
| `bound_host`, `bound_port` | bound address from a successful reply |
| `leftover` | bytes that followed the reply (tunnel data) |

The constructor fails at once (`state` is `FAILED`, no output) when the username or password is longer than 255 bytes in UTF-8, the host cannot be encoded, or the port is outside 0 to 65535 (port 0 is also refused for CONNECT).

## Server

`Socks5Server(users)`

A non-empty `users` map (name to password) requires username/password. An empty map (`{}`) accepts only the "no authentication" method.

When `state` becomes `APPROVAL`, look at `command`, `host`, `port` and `username`, then call one of:

- `accept(bound_host="0.0.0.0", bound_port=0)`: replies "succeeded" and sets `state` to `DONE`.
- `reject(code)`: replies with a `REP_*` code and sets `state` to `FAILED`.

Then send `take_output()`. Send it after a failure too: it holds the refusal for the client.

The server does not judge the command. `BIND` and `UDP ASSOCIATE` also reach `APPROVAL`, so check `command` and reject what you do not serve.

`leftover` holds bytes the client sent early: those that arrived with the request, and those you feed during `APPROVAL` or after `DONE`, in order.

## Example: refusing a request

```tigr
from proxy import APPROVAL, CMD_CONNECT, FAILED, REP_COMMAND_NOT_SUPPORTED, REP_NOT_ALLOWED, Socks5Client, Socks5Server

def main() -> None:
    client: Socks5Client = Socks5Client("10.0.0.1", 80)
    server: Socks5Server = Socks5Server({})
    server.receive(client.take_output())
    client.receive(server.take_output())
    server.receive(client.take_output())
    if server.state == APPROVAL:
        if server.command != CMD_CONNECT:
            server.reject(REP_COMMAND_NOT_SUPPORTED)
        else:
            server.reject(REP_NOT_ALLOWED)
    client.receive(server.take_output())
    print(client.state == FAILED, client.reply_code)    # True 2
    print(client.error)    # SOCKS5 request failed: connection not allowed by ruleset

main()
```

## Constants

| Group | Names (value) |
|---|---|
| States | `WAITING` (0), `DONE` (1), `FAILED` (2), `APPROVAL` (3) |
| Commands | `CMD_CONNECT` (1), `CMD_BIND` (2), `CMD_UDP_ASSOCIATE` (3) |
| Methods | `METHOD_NONE` (0), `METHOD_PASSWORD` (2), `METHOD_UNACCEPTABLE` (255) |
| Replies | `REP_SUCCEEDED` (0), `REP_GENERAL_FAILURE` (1), `REP_NOT_ALLOWED` (2), `REP_NETWORK_UNREACHABLE` (3), `REP_HOST_UNREACHABLE` (4), `REP_CONNECTION_REFUSED` (5), `REP_TTL_EXPIRED` (6), `REP_COMMAND_NOT_SUPPORTED` (7), `REP_ADDRESS_TYPE_NOT_SUPPORTED` (8) |

`reply_message(code)` gives the text for a reply code.

## Addresses

`encode_address(host, port)` returns the address type, address and port bytes:

- four dotted IPv4 numbers use ATYP 1;
- an IPv6 literal, with or without brackets, uses ATYP 4;
- any other name uses ATYP 3 and is sent in UTF-8 (1 to 255 bytes).

It returns `[]` for a host it cannot encode or a port outside 0 to 65535.

```tigr
from proxy import encode_address

def main() -> None:
    print(encode_address("127.0.0.1", 80))    # [1, 127, 0, 0, 1, 0, 80]
    print(encode_address("a.io", 443))        # [3, 4, 97, 46, 105, 111, 1, 187]

main()
```
