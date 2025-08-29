package main

import (
	"bytes"
	"io"
	"log"
	"net"

	"github.com/GrayHat12/gottp/internal/request"
)

func getLinesChannel(pending []byte, f io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	go func() {
		// defer f.Close()
		defer close(out)
		str := ""
		for {
			data := make([]byte, 8+len(pending))
			data = append(data, pending...)
			pending := make([]byte, 0)
			n, err := f.Read(data[len(pending):])
			if err != nil {
				break
			}
			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i > -1 {
				str += string(data[:i])
				data = data[i+1:]
				out <- str
				str = ""
			}
			str += string(data)
		}
		if len(str) > 0 {
			out <- str
		}
	}()
	return out
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error", err)
		}
		go func() {
			defer conn.Close()
			r, rem, err := request.RequestFromReader(conn)
			if err != nil {
				// log.Default().Printf("error %s %s %v:", conn.RemoteAddr().String(), rem, err)
				for line := range getLinesChannel(rem, conn) {
					log.Default().Printf("TCP  Read %s: %s\n", conn.RemoteAddr().String(), line)
				}
			} else {
				log.Default().Printf("HTTP Read %s: %s\n", conn.RemoteAddr().String(), r.ToString())
			}
			_, err = conn.Write([]byte("meow meow mf"))
			if err != nil {
				log.Default().Printf("error failed responding %v", err)
			}
		}()
	}
}
