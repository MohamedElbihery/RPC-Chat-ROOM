package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Message struct {
	Sender  string
	Content string
	Time    string
	System  bool
}

func main() {
	conn, err := net.Dial("tcp", "localhost:1234")
	if err != nil {
		panic(err)
	}

	reader := bufio.NewReader(os.Stdin)

	// Enter ID
	fmt.Print("Enter your ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)
	fmt.Fprintln(conn, id)

	serverReader := bufio.NewReader(conn)

	// Map of messages per user
	userMessages := make(map[string][]Message)

	// Receive loop
	go func() {
		for {
			msg, err := serverReader.ReadString('\n')
			if err != nil {
				fmt.Println("\nDisconnected from server")
				os.Exit(0)
			}
			msg = strings.TrimSpace(msg)

			now := time.Now().Format("15:04:05")

			if strings.HasPrefix(msg, "** User [") || strings.HasPrefix(msg, "** Current users") {
				// System message
				userMessages["SYSTEM"] = append(userMessages["SYSTEM"], Message{
					Sender:  "SYSTEM",
					Content: msg,
					Time:    now,
					System:  true,
				})
			} else if strings.HasPrefix(msg, "["+id+"]") {
				// Your message
				content := strings.Replace(msg, "["+id+"]", "[you]", 1)
				userMessages["YOU"] = append(userMessages["YOU"], Message{
					Sender:  "YOU",
					Content: content,
					Time:    now,
				})
			} else {
				// Other users
				// Extract sender name
				endIdx := strings.Index(msg, "]")
				sender := "OTHER"
				if endIdx != -1 && strings.HasPrefix(msg, "[") {
					sender = msg[1:endIdx]
				}
				userMessages[sender] = append(userMessages[sender], Message{
					Sender:  sender,
					Content: msg,
					Time:    now,
				})
			}

			// Clear screen
			fmt.Print("\033[H\033[2J")
			fmt.Println("====== Live Chat ======")

			// Print all messages in columns
			for user, msgs := range userMessages {
				fmt.Printf("----- %s -----\n", user)
				for _, m := range msgs {
					if m.System {
						fmt.Printf("\033[1;34m[%s] %s\033[0m\n", m.Time, m.Content)
					} else if user == "YOU" {
						fmt.Printf("\033[1;32m[%s] %s\033[0m\n", m.Time, m.Content)
					} else {
						fmt.Printf("\033[1;33m[%s] %s\033[0m\n", m.Time, m.Content)
					}
				}
				fmt.Println()
			}

			fmt.Printf("[you] > ")
		}
	}()

	// Send loop
	for {
		fmt.Printf("[you] > ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Fprintln(conn, "exit")
			conn.Close()
			fmt.Println("You left the chat.")
			os.Exit(0)
		}

		if text != "" {
			fmt.Fprintln(conn, text)
		}
	}
}
