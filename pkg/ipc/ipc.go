package ipc

import (
	"bufio"
	"io"
	"log"
	"net"
	"strings"
	"time"
)

func Hyprctl(cmd string) (response []byte, err error) {
	conn, err := net.Dial("unix", getUnixSockAdress())
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	_, err = conn.Write([]byte(cmd))
	if err != nil {
		return nil, err
	}

	// Hyprland closes the socket after writing the full reply; read until EOF
	// so large replies (e.g. many clients) are not truncated.
	return io.ReadAll(conn)
}

func InitHyprEvents() {
	for {
		readHyprEvents()
		log.Printf("Hyprland event socket closed. Reconnecting in 1 second...")
		time.Sleep(time.Second)
	}
}

func readHyprEvents() {
	conn, err := net.DialUnix("unix", nil, getUnixSock2Adress())
	if err != nil {
		log.Printf("Failed to connect to Unix socket: %v", err)
		time.Sleep(4 * time.Second)
		return
	}
	defer conn.Close()

	// Events are newline-terminated; scan line by line so an event split
	// across two reads is not cut in half.
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		event := strings.TrimSpace(scanner.Text())
		if event != "" {
			go DispatchEvent(event)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from Unix socket: %v", err)
	}
}
