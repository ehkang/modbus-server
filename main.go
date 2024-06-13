package main

import (
	"fmt"
	"modbus-server/sockets"
	"net"
)

func main() {
	server := &sockets.Server{}
	server.RegisterMessageHandler(MessageHandler)
	err := server.Start(":502")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

func MessageHandler(conn net.Conn, msg []byte) []byte {
	fmt.Printf("Received message from client: %s\n", msg)
	return []byte("收到啦")
}
