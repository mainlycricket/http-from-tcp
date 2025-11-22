package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mainlycricket/http-from-tcp/internal/server"
)

const port = 42069

func main() {
	handlers := map[server.PathKey]server.Handler{
		{Method: "GET", Path: "/yourproblem"}: yourProblemHandler,
		{Method: "GET", Path: "/myproblem"}:   myProblemHandler,
		{Method: "GET", Path: "/ok"}:          okHandler,
		{Method: "GET", Path: "/httpbin/x"}:   httpBinHandler,
		{Method: "GET", Path: "/video"}:       videoHandler,
	}

	server, err := server.Serve(port, handlers)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	// TODO: understand this
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
