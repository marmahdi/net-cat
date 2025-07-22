package main

import (
	"fmt"
	"log"
	"net"
	"os"
)


func main() {
	port:="8989"

	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: go run .  OR go run port")
	}
	if len(os.Args) == 2 {
		port=os.Args[1]
	}
	
	address := ":" + port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Error starting server on port %s: %v", port, err)
	}
	defer listener.Close()

	fmt.Printf(" Listening on port %s...\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}

		fmt.Println("New client connected:", conn.RemoteAddr())
		conn.Close()
	}
}
