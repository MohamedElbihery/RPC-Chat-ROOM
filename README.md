# 💬 Go Real-Time Chat System

A modern, **real-time TCP chat application** written in Go, designed for multiple clients with instant messaging, color-coded interface, and full concurrency.

This system leverages Go's **goroutines**, **channels**, and **mutex** for safe and efficient real-time communication.

---

## 🚀 Key Features

- **Real-Time Messaging:** Messages are broadcast to all connected clients instantly.
- **Multiple Clients:** Supports multiple simultaneous users.
- **Join/Leave Notifications:** All users are notified when someone enters or leaves the chat.
- **No Self-Echo:** Messages are not sent back to the sender.
- **Color-Coded Terminal:** Distinguish system messages, other users, and your own messages.
- **Thread-Safe:** Shared client list protected with a mutex.

---

## 🏗 Project Structure

```
GoChatSystem/
│
├── server.go      # Server-side program
├── client.go      # Client-side program
└── README.md      # Project documentation
```

---

## ⚙️ How It Works

### Server
- Listens on **port 1234**.
- Accepts client connections and reads their **ID**.
- Maintains a **thread-safe client list**.
- Uses a **broadcast channel** to send messages to all other clients.

### Client
- Connects to the server on the specified port.
- Sends its **ID** to identify itself.
- Receives:
  - Current active users
  - Join/leave notifications
  - Incoming messages from other clients
- Sends typed messages to the server for broadcasting.

---

## ▶️ Running the Application

### Start the Server

```bash
go run server.go
```

### Run the Client

```bash
go run client.go
```
- Enter a unique username.
- Type messages and press Enter to send.
- Type `exit` to leave the chat.

---

## 🖼 Example Output

**Server:**
```
Server running on port 1234...
[SERVER] User 'Mohamed' joined the chat
[SERVER] User 'Bo' joined the chat
[SERVER] User 'Mohamed' left the chat
```

**Client:**
```
Enter your ID: Mohamed
** Current users in chat: Bo **

[you] > Hello Bo!
[Bo]: Hi Mohamed!
```

---

## 🧩 Technologies

- Go (Golang)
- Goroutines & Channels
- Mutex for thread safety
- ANSI color-coded terminal output

---

## 👤 Author

**Mohamed Elbihery**

⭐ Feel free to fork, improve, and star this repository.

