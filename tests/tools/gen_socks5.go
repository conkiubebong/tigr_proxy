// gen_socks5 runs golang.org/x/net/proxy SOCKS5 client against a scripted server and prints
// the bytes the client sent in each phase.
// Usage: go run gen_socks5.go scenarios.tsv out.tsv  (needs: go mod init + go get golang.org/x/net/proxy)
// Scenario columns: name host port user pass method_reply auth_status reply_code
package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/proxy"
)

type fwd struct{ c net.Conn }

func (f fwd) Dial(network, addr string) (net.Conn, error) { return f.c, nil }

func main() {
	raw, _ := os.ReadFile(os.Args[1])
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r", ""), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		host, port, user, pass := f[1], f[2], f[3], f[4]
		method, _ := strconv.Atoi(f[5])
		authStatus, _ := strconv.Atoi(f[6])
		rep, _ := strconv.Atoi(f[7])
		cli, srv := net.Pipe()
		var greet, auth, req []byte
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer srv.Close()
			head := make([]byte, 2)
			if _, err := io.ReadFull(srv, head); err != nil {
				return
			}
			ms := make([]byte, head[1])
			io.ReadFull(srv, ms)
			greet = append(head, ms...)
			srv.Write([]byte{5, byte(method)})
			if method == 255 {
				return
			}
			if method == 2 {
				h := make([]byte, 2)
				io.ReadFull(srv, h)
				u := make([]byte, h[1]+1)
				io.ReadFull(srv, u)
				p := make([]byte, u[len(u)-1])
				io.ReadFull(srv, p)
				auth = append(append(h, u...), p...)
				srv.Write([]byte{1, byte(authStatus)})
				if authStatus != 0 {
					return
				}
			}
			h4 := make([]byte, 4)
			if _, err := io.ReadFull(srv, h4); err != nil {
				return
			}
			var rest []byte
			switch h4[3] {
			case 1:
				rest = make([]byte, 6)
			case 4:
				rest = make([]byte, 18)
			case 3:
				l := make([]byte, 1)
				io.ReadFull(srv, l)
				rest = make([]byte, int(l[0])+2)
				defer func() {}()
				h4 = append(h4, l...)
			}
			io.ReadFull(srv, rest)
			req = append(h4, rest...)
			srv.Write([]byte{5, byte(rep), 0, 1, 127, 0, 0, 1, 0x1f, 0x90})
		}()
		var a *proxy.Auth
		if user != "" {
			a = &proxy.Auth{User: user, Password: pass}
		}
		d, _ := proxy.SOCKS5("tcp", "proxy:1080", a, fwd{cli})
		_, err := d.Dial("tcp", net.JoinHostPort(host, port))
		cli.Close()
		<-done
		res := "OK"
		if err != nil {
			res = "ERR"
		}
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\n", f[0], hex.EncodeToString(greet), hex.EncodeToString(auth), hex.EncodeToString(req), res)
	}
}
