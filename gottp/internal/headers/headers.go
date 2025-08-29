package headers

import (
	"bytes"
	"errors"
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// type Headers map[string]string

type Headers struct {
	headers map[string]string
}

var CRNR = []byte("\r\n")

var (
	ErrMalformedFieldLine = errors.New("malformed field line")
	ErrMalformedFieldName = errors.New("malformed field name")
	ErrMalformedFieldTokn = errors.New("malformed field tokn")
)

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) Get(name string) string {
	return h.headers[strings.ToLower(name)]
}

func (h *Headers) Has(name string) bool {
	_, ok := h.headers[strings.ToLower(name)]
	return ok
}

func (h *Headers) Set(name, value string) {
	oldVal, ok := h.headers[strings.ToLower(name)]
	if ok {
		value = fmt.Sprintf("%s,%s", oldVal, value)
	}
	h.headers[strings.ToLower(name)] = value
}

func (h *Headers) Delete(name string) {
	delete(h.headers, strings.ToLower(name))
}

func (h *Headers) Replace(name, value string) {
	h.Delete(name)
	h.Set(name, value)
}

func (h *Headers) Iterate() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for key, value := range h.headers {
			if !yield(key, value) {
				return
			}
		}
	}
}

func (h *Headers) GetInt(name string, defaultValue int) int {
	if !h.Has(name) {
		return defaultValue
	}

	value, err := strconv.Atoi(h.Get(name))
	if err != nil {
		return defaultValue
	}
	return value
}

func (h Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		end := bytes.Index(data[read:], CRNR)
		if end == -1 {
			break
		}

		// EMPTY HEADER
		if end == 0 {
			done = true
			read += len(CRNR)
			break
		}

		key, value, err := parseHeader(data[read : read+end])
		if err != nil {
			return read, false, err
		}
		read += end + len(CRNR)
		h.Set(key, value)
	}
	return read, done, nil
}

func isToken(str []byte) bool {
	for _, ch := range str {
		found := false
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			found = true
		}
		switch ch {
		case '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}
		if !found {
			return false
		}
	}
	return true
}

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", ErrMalformedFieldLine
	}
	key := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(key, []byte(" ")) {
		return "", "", ErrMalformedFieldName
	}

	if !isToken(key) {
		return "", "", ErrMalformedFieldTokn
	}

	return string(key), string(value), nil
}
