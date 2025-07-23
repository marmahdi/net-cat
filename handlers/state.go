package handlers

import (
	"net"
	"sync"
	
)

type Client struct {
	Name string
	Conn net.Conn
}

var clients = make(map[net.Conn]Client)
var mutex = &sync.Mutex{}
