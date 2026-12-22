package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestDialHTTPConnectClosesGatewayConnOnFailure(t *testing.T) {
	for name, response := range map[string]string{
		"refused":          "HTTP/1.1 400 Bad Request\r\n\r\n",
		"non-2xx":          "HTTP/1.1 502 Bad Gateway\r\n\r\n",
		"invalid response": "not http\r\n\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			gateway, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer gateway.Close()

			closed := make(chan error, 1)
			go func() {
				conn, err := gateway.Accept()
				if err != nil {
					closed <- err
					return
				}
				defer conn.Close()

				reader := bufio.NewReader(conn)
				if _, err := http.ReadRequest(reader); err != nil {
					closed <- err
					return
				}
				if _, err := io.WriteString(conn, response); err != nil {
					closed <- err
					return
				}

				// The gateway sees EOF once the client closes its side.
				_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
				_, err = reader.ReadByte()
				closed <- err
			}()

			_, _, err = dialHTTPConnect(t.Context(), "tcp", "192.0.2.1:80", "192.0.2.2:1234", gateway.Addr(), "", "")
			if err == nil {
				t.Fatal("expected an error")
			}

			if err := <-closed; err != io.EOF {
				t.Errorf("gateway connection was not closed: %v", err)
			}
		})
	}
}
