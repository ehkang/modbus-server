package agent

import (
	"fmt"
	"modbus-server/sockets"
	"net"
	"strconv"
	"sync"
)

// ModbusAgent modbus代理
type ModbusAgent struct {
	tcpServer    *sockets.Server
	port         int
	serverAddr   string
	isDebug      bool     //是否调试
	clientTunnel sync.Map // 客户端连接隧道
}

func NewModbusAgent(port int, serverAddr string) ModbusAgent {
	server := ModbusAgent{
		tcpServer:  &sockets.Server{},
		port:       port,
		serverAddr: serverAddr,
	}
	return server
}

func (server *ModbusAgent) RunModbusAgent() {
	server.tcpServer.RegisterMessageHandler(server.messageHandler)
	server.tcpServer.RegisterClientDisconnectHandler(server.clientDisconnectHandler)
	err := server.tcpServer.Start(":" + strconv.Itoa(server.port))
	if err != nil {
		fmt.Println("Error starting agent:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

// Debug 打印调试信息
func (server *ModbusAgent) Debug() {
	server.isDebug = true
}

// 客户端断开
func (server *ModbusAgent) clientDisconnectHandler(clientAddr string) {
	if client, ok := server.clientTunnel.Load(clientAddr); ok {
		client.(net.Conn).Close()
	}
	server.clientTunnel.Delete(clientAddr)
}

// 消息处理
func (server *ModbusAgent) messageHandler(clientAddr string, requestBytes []byte) []byte {
	var serverConn net.Conn
	if client, ok := server.clientTunnel.Load(clientAddr); ok {
		serverConn = client.(net.Conn)
	} else {
		conn, err := net.Dial("tcp", server.serverAddr)
		if err != nil {
			fmt.Println("Dial error:", err)
			return nil
		}
		server.clientTunnel.Store(clientAddr, conn)
		serverConn = conn
	}

	// 发送数据
	_, err := serverConn.Write(requestBytes)
	if err != nil {
		fmt.Println("Write error:", err)
		return nil
	}

	// 读取服务器响应
	response := make([]byte, 4096)
	n, err := serverConn.Read(response)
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
