package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/mainlycricket/http-from-tcp/internal/request"
	"github.com/mainlycricket/http-from-tcp/internal/response"
)

type Server struct {
	listener net.Listener
	handlers map[PathKey]Handler
	isClosed atomic.Bool
}

type PathKey struct {
	Method string
	Path   string
}

type Handler func(w *response.Writer, req *request.Request)

// creates a TCP listener and launches a go-routine to accept connection HTTP requests
func Serve(port int, handlers map[PathKey]Handler) (*Server, error) {
	s := &Server{handlers: handlers}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("error while listening: %v", err)
	}

	s.listener = listener
	go s.listen()
	return s, nil
}

func (s *Server) Close() error {
	s.isClosed.Store(true)
	return s.listener.Close()
}

// starts an infinte loop to accept connection requests on the TCP listener
func (s *Server) listen() {
	for !s.isClosed.Load() {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Fatalf(`error while accepting connection: %v`, err)
		}
		go s.handle(conn) // each request is handled in a separate go-routine
	}
}

// handles the incoming HTTP request & writes the response to the connection
func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	parsedRequest, err := request.RequestFromReader(conn)
	if err != nil {
		log.Println("request parse error: ", err)
		respWriter := response.NewWriter(conn)
		message := []byte(err.Error())
		headers := response.GetDefaultHeaders(len(message), "text/plain")

		if err := respWriter.WriteResponse(response.StatusBadRequest, headers, message); err != nil {
			log.Println(err)
		}
		return
	}

	handler, ok := s.handlers[PathKey{
		Method: parsedRequest.RequestLine.Method,
		Path:   parsedRequest.RequestLine.RequestTarget,
	}]

	if !ok {
		respWriter := response.NewWriter(conn)
		message := []byte("Not Found")
		headers := response.GetDefaultHeaders(len(message), "text/plain")
		if err := respWriter.WriteResponse(response.StatusNotFound, headers, message); err != nil {
			log.Println(err)
		}
		return
	}

	handler(response.NewWriter(conn), parsedRequest)
}
