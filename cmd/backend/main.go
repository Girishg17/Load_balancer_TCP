package main

import (
	"flag"
	"log"
	"net"
)

func main() {
	address := flag.String("listen", "127.0.0.1:9001", "Listen address")
	name := flag.String("name", "backend-1", "Backend name")
	flag.Parse()

	listener, err := net.Listen("tcp", *address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println(*name, "listening on", *address)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}

		go func(conn net.Conn) {
			defer conn.Close()

			log.Println("Client connected:", *name)

			_, err := conn.Write([]byte("Hello from " + *name + "\n"))
			if err != nil {
				log.Println("Write error:", err)
			}
		}(conn)
	}
}
