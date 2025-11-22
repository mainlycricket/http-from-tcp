package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	add, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatalf("error while resolving upd address: %v", err)
	}
	conn, err := net.DialUDP("udp", nil, add)
	if err != nil {
		log.Fatalf("error while creating upd connection: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(">")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("error while reading input: %v", err)
		}
		_, err = conn.Write([]byte(input))
		if err != nil {
			log.Fatalf("error while writing to connection: %v", err)
		}
	}
}
