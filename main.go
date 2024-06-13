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

	// 这里可以添加额外的逻辑，比如处理接收到的消息，或者定期发送消息到客户端等

	// 模拟向某个客户端发送消息
	// 注意：这个示例中没有实现客户端的标识和查找逻辑，实际中你可能需要维护一个映射来找到正确的客户端连接
	// 假设我们有一个客户端连接变量clientConn，并且它已经与某个客户端建立了连接
	// server.SendMessageToClient(clientConn, []byte("Hello, Client!"))

	// 阻塞主goroutine，防止程序退出
	select {}
}

func MessageHandler(conn net.Conn, msg []byte) []byte {
	fmt.Printf("Received message from client: %s\n", msg)
	return []byte("收到啦")
}
