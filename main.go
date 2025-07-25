package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"net-cat/handlers"
)

const maxConnections = 10

func main() {
	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	port := "8989"
	if len(os.Args) == 2 {
		port = os.Args[1]
	}

	address := ":" + port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Error starting server on port %s: %v", port, err)
	}
	defer listener.Close()

	fmt.Printf("Listening on port %s...\n", port)

	activeConnections := 0
	var mutex sync.Mutex

	for {
		mutex.Lock()
		if activeConnections >= maxConnections {
			mutex.Unlock()
			// Optionally, reject the connection with a message
			conn, err := listener.Accept()
			if err != nil {
				log.Println("Failed to accept connection:", err)
				continue
			}
			conn.Write([]byte("Server is full. Try again later.\n"))
			conn.Close()
			continue
		}
		mutex.Unlock()

		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}

		// Increment active connections
		mutex.Lock()
		activeConnections++
		mutex.Unlock()

		go func() {
			defer func() {
				conn.Close()
				// Decrement active connections when done
				mutex.Lock()
				activeConnections--
				mutex.Unlock()
			}()

			handlers.HandleClient(conn) // Your handler for each client
		}()
	}
}

