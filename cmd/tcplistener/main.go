package main

import (
	"fmt"
	"log"
	"net"

	"github.com/mainlycricket/http-from-tcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatalf("error while listening: %v", err)
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("error while accepting connection: %v", err)
		}
		parsedRequest, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf(`error while parsing request: %v`, err)
		}
		fmt.Printf("Request Line:\n%s", parsedRequest.RequestLine)
		fmt.Printf("Headers:\n%s", parsedRequest.Headers)
		fmt.Printf("Body:\n%s\n", parsedRequest.Body)
	}
}
