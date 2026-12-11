// gen_connect prints the CONNECT request bytes Go net/http writes for a few targets.
// Usage: go run gen_connect.go out.tsv
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func main() {
	out, _ := os.Create(os.Args[1])
	defer out.Close()
	cases := [][]string{
		{"plain", "example.com:443", "", ""},
		{"auth", "example.com:443", "alice", "s3cret"},
		{"ipv6", "[2001:db8::1]:8443", "", ""},
		{"ipv4-auth", "10.0.0.7:22", "bob", "p@ss:word"},
	}
	for _, c := range cases {
		hdr := make(http.Header)
		hdr.Set("User-Agent", "tigr")
		if c[2] != "" {
			hdr.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(c[2]+":"+c[3])))
		}
		req := &http.Request{Method: "CONNECT", URL: &url.URL{Opaque: c[1]}, Host: c[1], Header: hdr}
		var b bytes.Buffer
		req.Write(&b)
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\n", c[0], c[1], c[2], c[3], hex.EncodeToString(b.Bytes()))
	}
}
