package server

import (
	"bytes"
	"fmt"
	"io"
	"net"

	"github.com/GrayHat12/gottp/internal/request"
	"github.com/GrayHat12/gottp/internal/response"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type Server struct {
	closed  bool
	handler Handler
}

func runConnection(s *Server, conn io.ReadWriteCloser) {
	defer conn.Close()
	// out := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\nHello World!")
	headers := response.GetDefaultHeaders(0)

	writer := bytes.NewBuffer([]byte{})
	req, _, err := request.RequestFromReader(conn)

	if err != nil {
		response.WriteStatusLine(conn, response.StatusBadRequest)
		response.WriteHeaders(conn, &headers)
		return
	}

	handlerErr := s.handler(writer, req)

	if handlerErr != nil {
		response.WriteStatusLine(conn, handlerErr.StatusCode)
		headers.Replace("Content-Length", fmt.Sprintf("%d", len(handlerErr.Message)))
		response.WriteHeaders(conn, &headers)
		conn.Write([]byte(handlerErr.Message))
		return
	}

	body := writer.Bytes()
	headers.Replace("Content-Length", fmt.Sprintf("%d", len(body)))

	response.WriteStatusLine(conn, response.StatusOk)
	response.WriteHeaders(conn, &headers)

	conn.Write(body)

	// _, err = response.WriteStatusLine(conn, response.StatusOk)
	// if err != nil {
	// 	log.Println("errored out while writing status line", err)
	// 	return
	// }
	// _, err = response.WriteHeaders(conn, &headers)
	// if err != nil {
	// 	log.Println("errored out while writing headers line", err)
	// 	return
	// }
}

func runServer(s *Server, listener net.Listener) {
	for !s.closed {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go runConnection(s, conn)
	}
}

func Serve(port uint16, handler Handler) (*Server, error) {

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{closed: false, handler: handler}

	go runServer(server, listener)

	return server, err
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}
