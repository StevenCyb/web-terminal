package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handleWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	// Use $SHELL or default to zsh (since user is on Mac)
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "zsh"
	}

	cmd := exec.Command(shell, "-l")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	// Set working directory to user's home directory
	if homeDir, err := os.UserHomeDir(); err == nil {
		cmd.Dir = homeDir
	}

	// Start the command with a pty
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Println("pty start error:", err)
		return
	}
	
	// Make sure to close the pty at the end. Best effort
	defer func() { _ = ptmx.Close() }()

	// Read from pty to websocket
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := ptmx.Read(buf)
			if err != nil {
				conn.Close()
				return
			}
			if err := conn.WriteMessage(websocket.BinaryMessage, buf[:n]); err != nil {
				return
			}
		}
	}()

	// Read from websocket to pty
	go func() {
		for {
			_, p, err := conn.ReadMessage()
			if err != nil {
				ptmx.Close()
				return
			}
			_, _ = ptmx.Write(p)
		}
	}()

	// Wait for the command to finish
	_ = cmd.Wait()
}

func main() {
	// Listen only on loopback for local system access by default
	addr := "127.0.0.1:8080"

	// If a user provides an argument, use that as the address
	if len(os.Args) >= 2 {
		addr = os.Args[1]
	}

	// Serve static files from the "public" directory
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)
	
	// Handle websockets
	http.HandleFunc("/ws", handleWebsocket)

	fmt.Printf("Web Terminal starting at http://%s/\n", addr)
	fmt.Printf("Serves static files from ./public\n")
	
	err := http.ListenAndServe(addr, nil)
	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
