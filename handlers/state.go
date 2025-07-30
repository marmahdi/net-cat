package handlers

import (
	"net"
	"sync"
	
)

var chatHistory []string

type Client struct {
	Name string
	Conn net.Conn
}

var clients = map[net.Conn]*Client{}
var mutex = &sync.Mutex{}