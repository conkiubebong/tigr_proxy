# tigr_proxy documentation

- [SOCKS5](socks5.md): client, server, constants and address encoding.
- [HTTP CONNECT](http-connect.md): client, server side and helpers.
- [TCP core](tcp-core.md): sticky routes, listener facade and bounded relay.
- [Design and development](design.md): how the state machines behave, what is not included, tests, benchmark, origin.
- [Troubleshooting](troubleshooting.md): error messages and known limitations. Read the limitations before writing a server or passing untrusted input.

## Basics

Everything is imported from `proxy`. Bytes are a `list[int]` with values 0 to 255.

Each machine (`Socks5Client`, `Socks5Server`, `HttpConnectClient`) is driven the same way:

1. Send whatever `take_output()` returns. It clears the buffer.
2. Pass what you received to `receive()`, in chunks of any size.
3. Repeat until `state` leaves `WAITING`. A server then waits in `APPROVAL` for your decision.

The sockets are yours (for example the `net` module or `tigr_net`), and so are timeouts.

## Platforms

Windows x64, interpreter and native build. Other targets have not been verified.

## Where the code is

The [module map](../MODULE_MAP.md) lists each file and its public names.
