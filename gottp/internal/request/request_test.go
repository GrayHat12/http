package request

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := min(cr.pos+cr.numBytesPerRead, len(cr.data))
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n
	if n > cr.numBytesPerRead {
		n = cr.numBytesPerRead
		cr.pos -= n - cr.numBytesPerRead
	}
	return n, nil
}

func TestRequestLineParser(t *testing.T) {
	// Test: Good GET Request line
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nUser-Agent: PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, _, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	// require.Len(t, unparsedReadBuf, 0)
	require.Equal(t, "GET", r.RequestLine.Method)
	require.Equal(t, "/", r.RequestLine.RequestTarget)
	require.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Good GET Request line with path
	reader = &chunkReader{
		data:            "GET /meow HTTP/1.1\r\nUser-Agent: PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\n\r\n",
		numBytesPerRead: 1,
	}
	r, _, err = RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	// require.Len(t, unparsedReadBuf, 0)
	require.Equal(t, "GET", r.RequestLine.Method)
	require.Equal(t, "/meow", r.RequestLine.RequestTarget)
	require.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Invalid Request Line
	reader = &chunkReader{
		data:            "/meow HTTP/1.1\r\nUser-Agent: PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\n\r\n",
		numBytesPerRead: 50,
	}
	r, _, err = RequestFromReader(reader)
	require.Error(t, err)
	require.Nil(t, r)
}

func TestFieldLineParser(t *testing.T) {
	// Test: Standard Headers
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nUser-Agent: PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, _, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	require.Equal(t, "PostmanRuntime/7.45.0", r.Headers.Get("user-agent"))
	require.Equal(t, "*/*", r.Headers.Get("accept"))
	require.Equal(t, "localhost:42069", r.Headers.Get("Host"))

	// Test: Malformed Header
	reader = &chunkReader{
		data:            "/meow HTTP/1.1\r\nUser-Agent PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\n\r\n",
		numBytesPerRead: 50,
	}
	r, _, err = RequestFromReader(reader)
	require.Error(t, err)
	require.Nil(t, r)
}

func TestParseBody(t *testing.T) {
	// Test: Standard Body
	reader := &chunkReader{
		data:            "POST / HTTP/1.1\r\nUser-Agent: PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\nContent-Length: 13\r\n\r\nmeoow world!\n",
		numBytesPerRead: 3,
	}
	r, _, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	require.Equal(t, "PostmanRuntime/7.45.0", r.Headers.Get("user-agent"))
	require.Equal(t, "meoow world!\n", string(r.Body))

	// Test: Body shorter than reported content length
	reader = &chunkReader{
		data:            "/meow HTTP/1.1\r\nUser-Agent PostmanRuntime/7.45.0\r\nAccept: */*\r\nCache-Control: no-cache\r\nPostman-Token: 579e7fbf-60fc-45d2-9834-cfff89fd0178\r\nHost: localhost:42069\r\nAccept-Encoding: gzip, deflate, br\r\nConnection: keep-alive\r\nContent-Length: 13\r\n\r\nmeow world!\n",
		numBytesPerRead: 50,
	}
	_, _, err = RequestFromReader(reader)
	require.Error(t, err)
}
