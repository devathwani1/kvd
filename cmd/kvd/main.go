// Command kvd is a small key-value server. For now it only echoes lines back.
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

const addr = "127.0.0.1:6380"

func main() {
	ln, err := net.Listen("tcp", addr) // socket + bind + listen in one call
	if err != nil {
		log.Fatalf("SERVER: cannot listen: %v", err)
	}
	defer ln.Close()
	log.Printf("SERVER: listening on %s", addr)

	for {
		conn, err := ln.Accept() // blocks until a client connects
		if err != nil {
			log.Printf("SERVER: accept error: %v", err)
			continue // one bad client must not kill the server
		}
		log.Printf("SERVER: client connected %s", conn.RemoteAddr())
		go handle(conn) // one goroutine per client
	}
}

// handle echoes each line the client sends until the client leaves.
func handle(conn net.Conn) {
	defer conn.Close()
	who := conn.RemoteAddr()

	sc := bufio.NewScanner(conn) // one message = one line ending in \n
	for sc.Scan() {
		line := sc.Text()
		log.Printf("SERVER: got %q from %s", line, who)
		if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
			log.Printf("SERVER: write error to %s: %v", who, err)
			return
		}
	}
	if err := sc.Err(); err != nil {
		log.Printf("SERVER: read error from %s: %v", who, err)
	}
	log.Printf("SERVER: client left %s", who)
}
