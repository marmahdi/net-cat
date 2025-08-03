package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/jroimartin/gocui"
)

var conn net.Conn // Global TCP connection variable

// layout sets up the terminal UI layout: chat view and input view
func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size() // Get terminal size

	// Create the chat view (top part of the screen)
	if v, err := g.SetView("chat", 0, 0, maxX-1, maxY-4); err != nil {
		v.Title = "TCPChat"      // View title
		v.Autoscroll = true      // Automatically scrolls as messages are added
		v.Wrap = true            // Wrap text at edge of view
	}

	// Create the input view (bottom part of the screen)
	if v, err := g.SetView("input", 0, maxY-3, maxX-1, maxY-1); err != nil {
		v.Title = "Input"        // View title
		v.Editable = true        // Allows user to type
		g.SetCurrentView("input")// Set focus on input
	}
	return nil
}

// sendMessage is triggered when the user presses Enter
// It sends the typed message to the TCP server
func sendMessage(g *gocui.Gui, v *gocui.View) error {
	message := strings.TrimSpace(v.Buffer()) // Get and trim user input
	v.Clear()                                // Clear input field
	v.SetCursor(0, 0)                         // Reset cursor position

	if message != "" {
		conn.Write([]byte(message + "\n"))   // Send message to server
	}
	return nil
}

// quit is triggered when the user presses Ctrl+C
// It quits the TUI application
func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit // Tells the GUI to exit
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
	reader := bufio.NewReader(conn) // Reader for TCP messages
	for {
		msg, err := reader.ReadString('\n') // Read until newline
		if err != nil {
			break // Exit if server closes connection
		}
		updateChat(g, strings.TrimSpace(msg)) // Show the message in chat view
	}
}

func main() {
	var err error

	// Default port is 8989 unless user provides a different one
	port := "8989"
	if len(os.Args) > 1 {
		port = os.Args[1] // Use custom port from command-line
	}

	// Connect to the TCP server
	conn, err = net.Dial("tcp", "localhost:"+port)
	if err != nil {
		panic(err) // Exit on connection failure
	}

	reader := bufio.NewReader(conn)

	// Read initial welcome message from the server (until ':')
	welcome, _ := reader.ReadString(':')
	fmt.Print(welcome) // Print welcome and name prompt

	// Get user name from stdin and send it to the server
	var name string
	fmt.Scanln(&name)
	conn.Write([]byte(name + "\n"))

	// Setup terminal UI
	defer conn.Close() // Ensure connection closes on exit
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		panic(err)
	}
	defer g.Close() // Ensure GUI is cleaned up on exit

	// Set layout and keybindings
	g.SetManagerFunc(layout)
	g.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, sendMessage) // Enter sends message
	g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit)             // Ctrl+C quits

	// Start listening for messages from server
	go listenToServer(g)

	// Start GUI event loop
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		panic(err)
	}
}
