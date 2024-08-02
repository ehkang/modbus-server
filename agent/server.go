package agent

import (
	"fmt"
	"modbus-server/sockets"
	"net"
	"strconv"
)

// ModbusAgent modbus代理
type ModbusAgent struct {
	tcpServer  *sockets.Server
	port       int
	serverAddr *net.TCPAddr
	isDebug    bool //是否调试
}

func NewModbusAgent(port int, serverAddr string) ModbusAgent {
	server := ModbusAgent{
		tcpServer: &sockets.Server{},
		port:      port,
	}
	return server
}

func (server *ModbusAgent) RunModbusAgent() {
	server.tcpServer.RegisterMessageHandler(server.messageHandler)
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

func (server *ModbusAgent) messageHandler(requestBytes []byte) []byte {

	if server.isDebug {
		fmt.Printf("response: %+v \n", requestBytes)
	}
	// 根据解析结果构建响应
	responseBytes := requestBytes
	return responseBytes
}
