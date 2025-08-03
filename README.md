#  TCP Chat Application

A simple terminal-based TCP chat system built in Go, supporting both `netcat` clients and a custom TUI (Terminal User Interface) client.

---

## 🚀 Getting Started

### 🖥️ Run the Server

#### ▶ Default Port (8989)
```bash
go run .
```
Starts the server on `localhost:8989`.

#### ▶ Custom Port
```bash
go run . 1234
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
go run GUI/ui_client.go
```

- Connects to `localhost:8989` by default.
- Renders a UI using [gocui](https://github.com/jroimartin/gocui).
- Input area at the bottom, scrollable chat area on top.
- Press `Enter` to send a message, `Ctrl+C` to quit.

---

#### Option 3: TUI Client (Graphical Terminal UI) Custome port 

```bash
go run GUI/ui_client.go <port>
```

- Connects to `localhost:port` 
- Renders a UI using [gocui](https://github.com/jroimartin/gocui).
- Input area at the bottom, scrollable chat area on top.
- Press `Enter` to send a message, `Ctrl+C` to quit.

---
## 🧑‍💻 Connect from difrrent computer 
- make sure both computers are connected to the same lan 
- run the server 
 ```bash
go run .
```
- connect as a client as mentiond before 
```bash
nc -C localhost 8989
```
- get yout ip address from the terminal 
 ```bash
ipconfig
```
- in the other computer open the terminal and place this comand 
- nc -c [ipAddress] 8989
for exmple 
 ```bash
nc -c 196.100.1.10 8989
```
- Enjoy chatting

## Rename Your Name In-Chat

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

.


## 🛠 Built With

- [Go](https://golang.org/)
- [gocui](https://github.com/jroimartin/gocui) - Terminal UI library

---


## 🤝 Contributing
Abrar Naser -- Salma Alzbat -- Maryam Mahdi