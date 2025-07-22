package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// loadWelcomeArt reads the ASCII welcome message from file
func loadWelcomeArt() string {
	data, err := os.ReadFile("welcome.txt")
	if err != nil {
		return "Welcome to TCP-Chat!\n[ENTER YOUR NAME]: "
	}
	return string(data)
}

// handleClient manages a new client connection
func handleClient(conn net.Conn) {
	defer func() {
		mutex.Lock()
		delete(clients, conn)
		mutex.Unlock()
		conn.Close()
	}()

	asciiArt := loadWelcomeArt()
	conn.Write([]byte(asciiArt))

	reader := bufio.NewReader(conn)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if name == "" {
		conn.Write([]byte("Name cannot be empty. Disconnecting...\n"))
		return
	}

	// Store client
	mutex.Lock()
	clients[conn] = Client{Name: name, Conn: conn}
	mutex.Unlock()

	fmt.Printf(" %s joined from %s\n", name, conn.RemoteAddr())
	conn.Write([]byte("Welcome, " + name + "!\n"))


	//continue sending and receiving msg
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

		timestamped := fmt.Sprintf("[%s]: %s\n", name, msg)

		mutex.Lock()
		for c := range clients {
			if c != conn {
				c.Write([]byte(timestamped))
			}
		}
		mutex.Unlock()
	}
}
