package handlers

import (
	"fmt"
	"net"
	"strings"
)

// handleClient manages a new client connection
func HandleClient(conn net.Conn) {
	defer disconnectClient(conn)

	showWelcomeMessage(conn)

	name, ok := promptForName(conn)
	if !ok {
		return
	}

	registerClient(conn, name)

	mutex.Lock()
	for _, line := range chatHistory {
		conn.Write([]byte(line))
	}
	mutex.Unlock()

	joinMsg := fmt.Sprintf("%s has joined our chat...\n", name)
	announce(joinMsg, conn)
	conn.Write([]byte(joinMsg))

	handleMessages(conn, name)
}

func registerClient(conn net.Conn, name string) {
	mutex.Lock()
	clients[conn] = Client{
		Name:       name,
		Conn:       conn,
		IsTerminal: isTerminal(conn),
	}
	mutex.Unlock()

	fmt.Printf(" %s joined from %s\n", name, conn.RemoteAddr())
}

func disconnectClient(conn net.Conn) {
	mutex.Lock()
	if client, ok := clients[conn]; ok {

		leaveMsg := fmt.Sprintf("%s has left our chat...\n", client.Name)

		delete(clients, conn)
		mutex.Unlock() // unlock early so announce can lock again
		announce(leaveMsg, conn)
	} else {
		mutex.Unlock()
	}
	conn.Close()
}

func isTerminal(conn net.Conn) bool {
	addr := conn.RemoteAddr().String()
	// Assume any local address is TUI (for dev use only)
	if strings.HasPrefix(addr, "127.0.0.1") || strings.HasPrefix(addr, "[::1]") {
		return false // TUI client
	}
	return true // raw terminal
}
