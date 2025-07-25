package handlers

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func handleMessages(conn net.Conn, name string) {
	reader := bufio.NewReader(conn)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}

		//timestap we need to add it here with ascii
		timestamped := fmt.Sprintf("[%s]: %s\n", name, msg)
		announce(timestamped, conn)
	}
}

func announce(message string, excludeConn net.Conn) {
	mutex.Lock()
	defer mutex.Unlock()
	for c := range clients {
		if c != excludeConn {
			c.Write([]byte(message))
		}
	}
}
