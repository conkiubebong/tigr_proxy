# HTTP CONNECT

The CONNECT method (RFC 9110 section 9.3.6) with Basic proxy authorization. The HTTP head is parsed by `tigr-http`, limited to 16384 bytes and 64 headers.

## Client

`HttpConnectClient(host, port, username="", password="", user_agent="")`

| Member | Meaning |
|---|---|
| `take_output()` | the CONNECT request |
| `receive(data)` | feed bytes from the proxy |
| `state` | `WAITING`, `DONE` or `FAILED` |
| `status`, `reason` | status line of the response |
| `proxy_authenticate` | the `Proxy-Authenticate` header (the challenge of a 407) |
| `error` | reason when `FAILED` ([list](troubleshooting.md#http-connect-client)) |
| `leftover` | bytes that followed the response head (tunnel data) |

A 2xx status opens the tunnel. 407 and every other status fail. A port outside 1 to 65535, or a control character in `host` or `user_agent`, fails at once: `state` is `FAILED` and `take_output()` is empty.

```tigr
from proxy import DONE, HttpConnectClient, connect_response, parse_connect_request

def main() -> None:
    client: HttpConnectClient = HttpConnectClient("example.com", 443, "alice", "s3cret", "demo")
    request: list[int] = client.take_output()
    parsed = parse_connect_request(request)
    print(parsed.host, parsed.port, parsed.username)    # example.com 443 alice
    client.receive(connect_response(200))
    print(client.state == DONE, client.status)          # True 200

main()
```

## Server side

`parse_connect_request(buf)` returns a `ConnectRequest`. Keep the received bytes and call it again with the whole buffer until `complete` is true.

| Field | Meaning |
|---|---|
| `complete` | the head has arrived, or is already known to be invalid |
| `ok`, `error` | whether it is a valid CONNECT request, and why not |
| `host`, `port` | target; IPv6 brackets are removed, the port is 1 to 65535 |
| `has_credentials`, `username`, `password` | from a Basic `Proxy-Authorization` header |
| `consumed` | bytes used by the head; the rest of `buf` is tunnel data |

It does not check credentials: compare them yourself.

`connect_response(status, reason="", challenge="")` builds the answer. An empty `reason` gets a default text. `challenge` becomes `Proxy-Authenticate` on a 407. Every status except 200 adds `Content-Length: 0`.

```tigr
from proxy import FAILED, HttpConnectClient, connect_response, parse_connect_request

def main() -> None:
    client: HttpConnectClient = HttpConnectClient("example.com", 443)
    parsed = parse_connect_request(client.take_output())
    if parsed.ok and not parsed.has_credentials:
        client.receive(connect_response(407, "", "Basic realm=\"proxy\""))
    print(client.state == FAILED, client.status)    # True 407
    print(client.proxy_authenticate)                # Basic realm="proxy"

main()
```

## Helpers

| Function | Result |
|---|---|
| `build_connect_request(host, port, username="", password="", user_agent="", extra_headers={})` | request bytes; use it for headers the client class does not take |
| `authority(host, port)` | `host:port`, with brackets around IPv6 literals |
| `basic_authorization(username, password)` | the `Basic ...` header value |
| `base64_encode(data)` | standard Base64 with padding |
| `base64_decode(text)` | bytes, or `[]` for invalid text |

Any header name and value can be passed in `extra_headers`, but none of `host`, `user_agent`, a header name or value, `reason` or `challenge` may hold a control character (CR, LF, NUL, tab, DEL and the like), so one value cannot add header lines. `build_connect_request` and `connect_response` then return `[]`; check for that before sending ([details](troubleshooting.md#a-builder-returns-)).

```tigr
from proxy import authority, base64_decode, base64_encode, basic_authorization, build_connect_request

def main() -> None:
    print(authority("2001:db8::1", 443))        # [2001:db8::1]:443
    print(basic_authorization("bob", "pw"))     # Basic Ym9iOnB3
    print(base64_encode([102, 111, 111]))       # Zm9v
    print(base64_decode("Zm9v"))                # [102, 111, 111]
    request: list[int] = build_connect_request("example.com", 443, "", "", "demo", {"X-Trace": "1"})
    print(len(request) > 0)                     # True

main()
```
