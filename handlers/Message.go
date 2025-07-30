package handlers

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func handleMessages(conn net.Conn, name string) {
	reader := bufio.NewReader(conn)

	// Initial prompt when chat starts
	// conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		msg = strings.TrimSpace(msg)
		if msg == "" {
			// Empty message; just show prompt again
			conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
			continue
		}

		// ASCII validation
		invalidChar := false
		for _, c := range msg {
			if (c != '\n' && (c < 32 || c > 126)) || c == '?' {
				invalidChar = true
				break
			}
		}

		if invalidChar {
			conn.Write([]byte("Error: message contains non-ASCII characters!\n"))
			continue
		}

		if strings.HasPrefix(msg, "--rename ") {
			newName := strings.TrimSpace(strings.TrimPrefix(msg, "--rename "))

		
			if isNameTaken(newName) {
				conn.Write([]byte("This name is already taken.\n"))
				continue
			}

			mutex.Lock()
			oldName := clients[conn].Name
			clients[conn].Name = newName
			mutex.Unlock()

			announce(fmt.Sprintf("\033[33m%s has changed their name to %s\033[0m\n", oldName, newName), conn)

			name = newName // update local `name` variable to reflect the change
			conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
			continue
		} else if  !strings.HasPrefix(msg, "--rename ") {
			conn.Write([]byte("Usage: --rename <newname>\n"))
			continue
		}

		// Format message with timestamp
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		formatted := fmt.Sprintf("[%s][%s]: %s\n", timestamp, name, msg)

		announce(formatted, conn)

		// // Echo message to sender
		// conn.Write([]byte(formatted))

		// // Reprint input prompt for sender
		// conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
	}
}

func announce(message string, excludeConn net.Conn) {
	mutex.Lock()

	chatHistory = append(chatHistory, message)
	defer mutex.Unlock()
	for c := range clients {
		if c != excludeConn {
			c.Write([]byte(message))
		}
	}
}

func History(chatHistory []string) {

	file, err := os.OpenFile("logs/logs.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Cannot open log file:", err)
		return
	}
	defer file.Close()

	for _, chat := range chatHistory {
		_, err := file.WriteString(chat)
		if err != nil {
			fmt.Println("Cannot write to log file:", err)
			return
		}
	}

}
