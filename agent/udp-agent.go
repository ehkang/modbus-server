package agent

import (
	"fmt"
	"modbus-server/sockets"
	"net"
	"strconv"
)

// UdpAgent Udp代理
type UdpAgent struct {
	updServer  *sockets.UdpServer
	port       int
	serverAddr string
	isDebug    bool //是否调试
}

func NewUdpAgent(port int, serverAddr string) UdpAgent {
	server := UdpAgent{
		updServer:  &sockets.UdpServer{},
		port:       port,
		serverAddr: serverAddr,
	}
	return server
}

func (server *UdpAgent) RunUdpAgent() {
	server.updServer.RegisterMessageHandler(server.messageHandler)
	err := server.updServer.Start("10.20.1.1:" + strconv.Itoa(server.port))
	if err != nil {
		fmt.Println("Error starting agent:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

// Debug 打印调试信息
func (server *UdpAgent) Debug() {
	server.isDebug = true
}

// 消息处理
func (server *UdpAgent) messageHandler(clientAddr string, requestBytes []byte) []byte {

	if server.isDebug {
		fmt.Printf("request: %s %+v \n", clientAddr, requestBytes)
	}
	conn, err := net.Dial("udp", server.serverAddr)
	if err != nil {
		fmt.Println("Dial error:", err)
		return nil
	}

	// 发送数据
	_, err = conn.Write(requestBytes)
	if err != nil {
		fmt.Println("Write error:", err)
		return nil
	}

	// 读取服务器响应
	response := make([]byte, 4096)
	n, err := conn.Read(response)
	if err != nil {
		fmt.Println("Read error:", err)
		return nil
	}

	if server.isDebug {
		fmt.Printf("response: %+v \n", requestBytes)
	}

	// 根据解析结果构建响应
	responseBytes := response[:n]
	return responseBytes
}
