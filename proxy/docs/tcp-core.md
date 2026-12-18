# TCP core

`ProxyCore` combines a non-blocking listener with an immutable `RouteSnapshot`.
Call `next_route()` once when accepting a tunnel and retain that `Route` until
the tunnel closes. Replacing routes affects new tunnels only; it never moves a
healthy WebSocket to another PPPoE/group-port path.

The module supplies protocol state machines and socket boundaries. A router
integration owns the relay pump, target dial, DNS policy, deadlines and metrics.
UDP/BIND, TUN, TLS-obfuscation and policy-rule engines are deliberately outside
this stable TCP API.

`TcpRelay` is the reusable relay pump for two already-connected `tigr_net.Conn`
values. The caller supplies readiness events; it uses bounded 64 KiB buffers,
backpressure, and half-close propagation, and never creates hidden threads or
listeners.
