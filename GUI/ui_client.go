package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/jroimartin/gocui"
)

var conn net.Conn

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	if v, err := g.SetView("chat", 0, 0, maxX-1, maxY-4); err != nil {
		v.Title = "TCPChat"
		v.Autoscroll = true
		v.Wrap = true
	}

	if v, err := g.SetView("input", 0, maxY-3, maxX-1, maxY-1); err != nil {
		v.Title = "Input"
		v.Editable = true
		g.SetCurrentView("input")
	}
	return nil
}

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

func updateChat(g *gocui.Gui, msg string) {
	g.Update(func(gui *gocui.Gui) error {
		v, _ := gui.View("chat")
		fmt.Fprintln(v, msg)
		return nil
	})
}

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
		port = os.Args[1] // Use custom port if provided
	}
	conn, err = net.Dial("tcp", "localhost:"+port)
	if err != nil {
		panic(err)
	}

	reader := bufio.NewReader(conn)
	// Read welcome art & name prompt
	welcome, _ := reader.ReadString(':')
	fmt.Print(welcome)

	// Ask user to enter name
	var name string
	fmt.Scanln(&name)
	conn.Write([]byte(name + "\n"))

	// Now proceed with TUI
	defer conn.Close()
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		panic(err)
	}
	defer g.Close()

	g.SetManagerFunc(layout)
	g.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, sendMessage)
	g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit)

	go listenToServer(g)

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		panic(err)
	}
}
