# 🧵 TCP Chat Application

A simple terminal-based TCP chat system built in Go, supporting both `netcat` clients and a custom TUI (Terminal User Interface) client.

---

## 🚀 Getting Started

### 🖥️ Run the Server

#### ▶ Default Port (8989)
```bash
go run server.go
```
Starts the server on `localhost:8989`.

#### ▶ Custom Port
```bash
go run server.go 1234
```
Replaces `8989` with your chosen port, e.g., `1234`.

---

### 💬 Connect as a Client

#### Option 1: `nc` (Netcat) Client

```bash
nc -C localhost 8989
```
- `-C` enables line editing and CR handling (important for usability).
- You'll see the ASCII welcome and be prompted for your name.

#### Option 2: TUI Client (Graphical Terminal UI)

```bash
go run client.go
```

- Connects to `localhost:8989` by default.
- Renders a UI using [gocui](https://github.com/jroimartin/gocui).
- Input area at the bottom, scrollable chat area on top.
- Press `Enter` to send a message, `Ctrl+C` to quit.

---

## 🧑‍💻 Rename Your Name In-Chat

To change your display name at any time, type:

```
--rename NEWNAME
```

Example:
```
--rename mariam
```

- Names must contain only valid ASCII characters.
- Duplicate names are not allowed.

---

## 🎨 Features

- ✅ ASCII Art welcome screen
- ✅ Support for multiple clients
- ✅ Unique username validation
- ✅ Timestamps and name tags for messages
- ✅ Support for both CLI (`nc`) and TUI (`gocui`) clients
- ✅ Colored name change and join/leave notifications (for terminals that support ANSI)

---

## 🖼️ Screenshots

> 📁 Make sure to create a `screenshots/` folder and place these images inside.

### TUI Client

![TUI](screenshots/tui-client.png)

### Netcat Client

![Netcat](screenshots/nc-client.png)

---

## ⚙️ Configuration Notes

- To change default host or port in the TUI client, edit this line in `client.go`:

```go
conn, err = net.Dial("tcp", "localhost:8989")
```

Replace `"localhost:8989"` with your desired server address.

---

## 📦 Requirements

- Go 1.18+
- (Optional) Netcat (`nc`) installed on your system
- Terminal with ANSI color support for best experience

---

## 🛠 Built With

- [Go](https://golang.org/)
- [gocui](https://github.com/jroimartin/gocui) - Terminal UI library

---

## 📄 License

This project is licensed under the MIT License. See `LICENSE` for details.

---

## 🤝 Contributing

Pull requests and issues are welcome! Let’s make this project even better together.