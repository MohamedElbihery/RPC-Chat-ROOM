package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type BroadcastMsg struct {
	Sender  string
	Content string
	Users   []string // current users
}

var (
	clients   = make(map[string]net.Conn)
	clientsMu sync.Mutex
	broadcast = make(chan BroadcastMsg)
)

func handleClient(conn net.Conn) {
	reader := bufio.NewReader(conn)

	// Read client ID
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	clientsMu.Lock()
	clients[id] = conn

	var currentUsers []string
	for uid := range clients {
		currentUsers = append(currentUsers, uid)
	}

	// Send current users to the new client
	if len(currentUsers) > 1 {
		fmt.Fprintf(conn, "** Current users in chat: %s **\n", strings.Join(currentUsers, ", "))
	} else {
		fmt.Fprintf(conn, "** Current users in chat: none **\n")
	}
	clientsMu.Unlock()

	fmt.Printf("[SERVER] User '%s' joined the chat\n", id)

	broadcast <- BroadcastMsg{
		Sender:  id,
		Content: fmt.Sprintf("** User [%s] joined the chat **", id),
		Users:   currentUsers,
	}

	// Message loop
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		msg = strings.TrimSpace(msg)
		if msg == "exit" {
			break
		}

		if msg != "" {
			broadcast <- BroadcastMsg{
				Sender:  id,
				Content: fmt.Sprintf("[%s]: %s", id, msg),
				Users:   currentUsers,
			}
		}
	}

	// Remove user
	clientsMu.Lock()
	delete(clients, id)
	currentUsers = nil
	for uid := range clients {
		currentUsers = append(currentUsers, uid)
	}
	clientsMu.Unlock()

	fmt.Printf("[SERVER] User '%s' left the chat\n", id)

	broadcast <- BroadcastMsg{
		Sender:  id,
		Content: fmt.Sprintf("** User [%s] left the chat **", id),
		Users:   currentUsers,
	}

	conn.Close()
}

func broadcaster() {
	for {
		msg := <-broadcast
		clientsMu.Lock()
		for uid, conn := range clients {
			if uid == msg.Sender {
				continue
			}
			if _, err := fmt.Fprintln(conn, msg.Content); err != nil {
				fmt.Printf("[SERVER] Error sending to %s: %v\n", uid, err)
				conn.Close()
				delete(clients, uid)
			} else {
				fmt.Fprintf(conn, "** Current users in chat: %s **\n", strings.Join(msg.Users, ", "))
			}
		}
		clientsMu.Unlock()
	}
}

func main() {
	port := "1234"

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Server running on port %s...\n", port)
	go broadcaster()

	for {
		conn, err := ln.Accept()
		if err == nil {
			go handleClient(conn)
		}
	}
}
