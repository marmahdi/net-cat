package handlers

import (
	"net"
	"os"
)

func loadWelcomeArt() string {
	data, err := os.ReadFile("welcome.txt")
	if err != nil {
		return "Welcome to TCP-Chat!\n[ENTER YOUR NAME]: "
	}
	return string(data)
}

func showWelcomeMessage(conn net.Conn) {
	asciiArt := loadWelcomeArt()
	conn.Write([]byte(asciiArt))
}
