package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/jroimartin/gocui"
)

 // Global TCP connection variable
 var conn net.Conn

// layout sets up the terminal UI layout: chat view and input view
func layout(g *gocui.Gui) error {

	maxX, maxY := g.Size() 

	// Create the chat view (top part of the screen)
	if v, err := g.SetView("chat", 0, 0, maxX-1, maxY-4); err != nil {
		v.Title = "TCPChat"     
		v.Autoscroll = true      
		v.Wrap = true            
	}

	// Create the input view (bottom part of the screen)
	if v, err := g.SetView("input", 0, maxY-3, maxX-1, maxY-1); err != nil {
		v.Title = "Input"     
		v.Editable = true       
		g.SetCurrentView("input")
	}
	return nil
}

// sendMessage is triggered when the user presses Enter
// It sends the typed message to the TCP server
func sendMessage(g *gocui.Gui, v *gocui.View) error {
	message := strings.TrimSpace(v.Buffer()) 
	v.Clear()                                
	v.SetCursor(0, 0)                        
	if message != "" {
		conn.Write([]byte(message + "\n"))   
	}
	return nil
}


func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit 
}

// updateChat appends new messages to the chat view
func updateChat(g *gocui.Gui, msg string) {
	g.Update(func(gui *gocui.Gui) error {
		v, _ := gui.View("chat")     // Get chat view
		fmt.Fprintln(v, msg)         // Print message to chat window
		return nil
	})
}

// listenToServer continuously reads messages from the TCP connection
// and sends them to the chat view
func listenToServer(g *gocui.Gui) {
	reader := bufio.NewReader(conn) 
	for {
		msg, err := reader.ReadString('\n') 
		if err != nil {
			break 
		}
		updateChat(g, strings.TrimSpace(msg)) 
	}
}

func main() {
	var err error


	port := "8989"
	if len(os.Args) > 1 {
		port = os.Args[1] 
	}

	
	conn, err = net.Dial("tcp", "localhost:"+port)
	if err != nil {
		panic(err) // Exit on connection failure
	}

	reader := bufio.NewReader(conn)

	// Read initial welcome message from the server (
	welcome, _ := reader.ReadString(':')
	fmt.Print(welcome) 

	// Get user name from stdin and send it to the server
	var name string
	fmt.Scanln(&name)
	conn.Write([]byte(name + "\n"))

	// Setup terminal UI
	defer conn.Close() 
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		panic(err)
	}
	defer g.Close() 

	// Set layout and keybindings
	g.SetManagerFunc(layout)
	g.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, sendMessage) 
	g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit)            

	// Start listening for messages from server
	go listenToServer(g)

	// Start GUI event loop
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		panic(err)
	}
}
