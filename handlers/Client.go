package handlers

import (
	"fmt"
	"net"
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

	joinMsg := fmt.Sprintf("\033[32m%s has joined our chat...\033[0m\n", name) // GREEN

	announce(joinMsg, conn)
	conn.Write([]byte(joinMsg))

	handleMessages(conn, name)

	History(chatHistory)
}

func registerClient(conn net.Conn, name string) {
	mutex.Lock()
	clients[conn] = &Client{Name: name, Conn: conn}
	mutex.Unlock()

	fmt.Printf(" %s joined from %s\n", name, conn.RemoteAddr()) //?!
	//conn.Write([]byte("Welcome, " + name + "!\n"))

}


func disconnectClient(conn net.Conn) {
	mutex.Lock()
	if client, ok := clients[conn]; ok {

		leaveMsg := fmt.Sprintf("\033[31m%s has left our chat...\033[0m\n", client.Name) // RED

		delete(clients, conn)
		mutex.Unlock() // unlock early so announce can lock again
		announce(leaveMsg, conn)
	} else {
		mutex.Unlock()
	}
	conn.Close()
}
