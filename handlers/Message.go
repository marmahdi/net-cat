package handlers

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)
func handleMessages(conn net.Conn, name string) {
	reader := bufio.NewReader(conn)

		// Initial prompt when chat starts
	conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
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
			conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
			continue
		}

		// Format message with timestamp
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		formatted := fmt.Sprintf("[%s][%s]: %s\n", timestamp, name, msg)

		
		announce(formatted, conn)

		// Echo message to sender
		conn.Write([]byte(formatted))

		// Reprint input prompt for sender
		conn.Write([]byte(fmt.Sprintf("[%s]: ", name)))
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
