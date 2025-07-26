package handlers

import (
	"bufio"
	"net"
	"strings"
)

func promptForName(conn net.Conn) (string, bool) {
	reader := bufio.NewReader(conn)

	for {
		conn.Write([]byte("[ENTER YOUR NAME]: "))
		nameInput, err := reader.ReadString('\n')
		if err != nil {
			conn.Write([]byte("Error reading name. Disconnecting...\n"))
			return "", false
		}
		name := strings.TrimSpace(nameInput)

		
		invalidChar := false
		for _, c := range name {
			if (c != '\n' && (c < 32 || c > 126)) || c == '?' {
				invalidChar = true
				break
			}
		}

		if invalidChar {
			conn.Write([]byte("Error: name contains non-ASCII characters!\n"))
			continue
		}

		if name == "" {
			conn.Write([]byte("Name cannot be empty. Try again.\n"))
			continue
		}

		if isNameTaken(name) {
			conn.Write([]byte("This name is already taken. Please choose another one.\n"))
			continue
		}

		return name, true
	}
}

func isNameTaken(name string) bool {
	mutex.Lock()
	defer mutex.Unlock()

	//client.Name == name
	for _, client := range clients {
		if strings.EqualFold(client.Name, name) {
			return true
		}
	}
	return false
}
