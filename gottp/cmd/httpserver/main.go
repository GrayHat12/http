package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/GrayHat12/gottp/internal/request"
	"github.com/GrayHat12/gottp/internal/server"
)

const port = 42069

func main() {
	s, err := server.Serve(port, func(w io.Writer, req *request.Request) *server.HandlerError {
		if req.RequestLine.RequestTarget == "/meow" {
			w.Write([]byte("Meow Too"))
		} else if req.RequestLine.RequestTarget == "/meowtoo" {
			w.Write([]byte("Moooooooo"))
		} else if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/stream/") {
			// res, err := http.Get(fmt.Sprintf("http://httpbin.org/stream/%d", req.RequestLine.RequestTarget[len("/httpbin/stream/"):]))
			// if err != nil {
			// 	return &server.HandlerError{
			// 		StatusCode: response.StatusInternalServerError,
			// 		Message:    "Fuck off",
			// 	}
			// }
			// for {

			// }
		}
		return nil
	})

	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer s.Close()

	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
