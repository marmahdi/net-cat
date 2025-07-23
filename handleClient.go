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
		if client, ok := clients[conn]; ok {
			leaveMsg := fmt.Sprintf("%s has left the chat...\n", client.Name)
			delete(clients, conn)
			for c := range clients {
				c.Write([]byte(leaveMsg))
			}
		}
		mutex.Unlock()
		conn.Close()
	}()

	asciiArt := loadWelcomeArt()
	conn.Write([]byte(asciiArt))

	reader := bufio.NewReader(conn)

	var name string
	for {
		conn.Write([]byte("[ENTER YOUR NAME]: "))
		nameInput, err := reader.ReadString('\n')
		if err != nil {
			conn.Write([]byte("Error reading name. Disconnecting...\n"))
			return
		}
		name = strings.TrimSpace(nameInput)

		if name == "" {
			conn.Write([]byte("Name cannot be empty. Try again.\n"))
			continue
		}

		// Check for duplicate name
		mutex.Lock()
		duplicate := false
		for _, client := range clients {
			if strings.EqualFold(client.Name, name) { // case-insensitive match
				duplicate = true
				break
			}
		}
		mutex.Unlock()

		if duplicate {
			conn.Write([]byte("This name is already taken. Please choose another one.\n"))
			continue
		}
		break
	}

	// Store client
	mutex.Lock()
	clients[conn] = Client{Name: name, Conn: conn}
	mutex.Unlock()

	fmt.Printf(" %s joined from %s\n", name, conn.RemoteAddr())
	conn.Write([]byte("Welcome, " + name + "!\n"))

	// Announce to other clients
	joinMsg := fmt.Sprintf("%s has joined the chat...\n", name)
	mutex.Lock()
	for c := range clients {
		if c != conn {
			c.Write([]byte(joinMsg))
		}
	}
	mutex.Unlock()

	// Message handling loop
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

