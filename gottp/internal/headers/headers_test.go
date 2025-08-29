package headers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHeaderParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\nFooFoo:  moo moo  \r\nFoofoo:moo mee\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	require.Equal(t, "localhost:42069", headers.Get("host"))
	require.Equal(t, "moo moo,moo mee", headers.Get("Foofoo"))
	require.Equal(t, "", headers.Get("NonExistentKey"))
	require.Equal(t, 59, n)
	require.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("      Host : localhost:42069    \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	require.Equal(t, 0, n)
	require.False(t, done)
}
