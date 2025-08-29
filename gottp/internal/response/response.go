package response

import (
	"fmt"
	"io"

	"github.com/GrayHat12/gottp/internal/headers"
)

type Response struct{}

type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) (int, error) {
	switch statusCode {
	case StatusOk:
		return w.Write([]byte("HTTP/1.1 200 OK\r\n"))
	case StatusBadRequest:
		return w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
	case StatusInternalServerError:
		return w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
	default:
		return fmt.Fprintf(w, "HTTP/1.1 %d \r\n", statusCode)
	}
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return *h
}

func WriteHeaders(w io.Writer, h *headers.Headers) (int, error) {
	total := 0
	for key, value := range h.Iterate() {
		n, err := fmt.Fprintf(w, "%s: %s\r\n", key, value)
		total += n
		if err != nil {
			return total, err
		}
	}
	n, err := w.Write([]byte("\r\n"))
	total += n
	return total, err
}
