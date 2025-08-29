package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/GrayHat12/gottp/internal/headers"
)

type parserState string

const (
	StateInit parserState = "init"
	StateFLin parserState = "filn"
	StateBody parserState = "body"
	StateDone parserState = "done"
	StateErrr parserState = "errr"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	state       parserState
}

func newRequest() *Request {
	return &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
		Body:    []byte{},
	}
}

var (
	ErrMalformedRequestLine   = errors.New("malformed request line")
	ErrUnsupportedHTTPVersion = errors.New("unsupported http version")
	ErrIncompleteStartLine    = errors.New("incomplete start line")
	ErrRequestInErrorState    = errors.New("request in error state")
)

var SEPARATOR = []byte("\r\n")

func (r *Request) parse(data []byte) (n int, err error) {
	read := 0
outer:
	for {
		currentData := data[read:]
		// slog.Info("inner loop", "body", string(r.Body), "current", string(currentData))

		switch r.state {
		case StateErrr:
			return 0, ErrRequestInErrorState
		case StateInit:
			rl, n, err := parseRequestLine(currentData)
			if err != nil {
				r.state = StateErrr
				return 0, err
			}
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n

			r.state = StateFLin

		case StateFLin:
			n, done, err := r.Headers.Parse(currentData)

			if err != nil {
				r.state = StateErrr
				return 0, err
			}

			if n == 0 {
				break outer
			}

			read += n

			if done {
				r.state = StateBody
			}

		case StateBody:

			length := r.Headers.GetInt("content-length", 0)
			if length == 0 {
				r.state = StateDone
				break
			}

			remaining := min(length-len(r.Body), len(currentData))
			r.Body = append(r.Body, currentData[:remaining]...)
			read += remaining

			if len(r.Body) == length {
				r.state = StateDone
			}

			break outer

		case StateDone:
			break outer
		default:
			panic("we fucked up")
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone
}

func (r *Request) error() bool {
	return r.state == StateErrr
}

func (r *Request) ToString() string {
	headersString := "Headers: "
	for k, v := range r.Headers.Iterate() {
		headersString += fmt.Sprintf("\n- '%s': '%s'", k, v)
	}
	return fmt.Sprintf("Request: \n# %s\n# %s\n# %s\n============================", r.RequestLine.ToString(), headersString, fmt.Sprintf("Body: \n- %s", string(r.Body)))
}

func (l *RequestLine) ToString() string {
	return fmt.Sprintf("Method: \"%s\" Target: \"%s\" Version: \"%s\"", l.Method, l.RequestTarget, l.HttpVersion)
}

func RequestFromReader(reader io.Reader) (*Request, []byte, error) {
	request := newRequest()

	buf := make([]byte, 1024)
	bufLen := 0
	for !request.done() && !request.error() {
		// slog.Info("iteration", "state", request.state)
		n, err := reader.Read(buf[bufLen:])
		//TODO: what here ?
		if err != nil {
			// log.Fatalf("getting error here %v", err)
			return nil, buf[:bufLen], err
		}

		// log.Default().Printf("Read %s", buf[bufLen:n])

		bufLen += n

		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, buf[:bufLen], err
		}

		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, buf[:bufLen], nil
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	index := bytes.Index(b, SEPARATOR)
	if index == -1 {
		return nil, 0, nil
	}

	read := index + len(SEPARATOR)

	startLine := b[:index]

	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, read, ErrMalformedRequestLine
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || !bytes.Equal(httpParts[0], []byte("HTTP")) || !bytes.Equal(httpParts[1], []byte("1.1")) {
		return nil, read, ErrUnsupportedHTTPVersion
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil
}
