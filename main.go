package main

import (
	"encoding/binary"
	"fmt"
	"modbus-server/sockets"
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

func MessageHandler(modbusTCPRequest []byte) []byte {
	// 模拟Modbus TCP请求数据
	// 这里只模拟了Modbus部分，实际请求还包括MBAP Header
	//modbusTCPRequest = []byte{
	//	0x00, 0x00, // 事务ID高低位
	//	0x00, 0x00, // 协议标识符，固定为0
	//	0x00, 0x06, // 数据长度，不包括MBAP Header的长度
	//	0x00,       // 单元标识符
	//	0x01,       // 设备地址
	//	0x03,       // 功能码，读取寄存器
	//	0x00, 0x06, // 起始寄存器地址
	//	0x00, 0x03, // 寄存器数量
	//}

	// 解析Modbus TCP请求
	transactionID := binary.BigEndian.Uint16(modbusTCPRequest[0:2])
	protocolID := binary.BigEndian.Uint16(modbusTCPRequest[2:4])
	length := int(binary.BigEndian.Uint16(modbusTCPRequest[4:6]))

	unitID := modbusTCPRequest[6]
	deviceAddress, functionCode, startingAddress, quantity := parseModbusMessage(modbusTCPRequest[7:])

	// 根据请求获取数据（这里只是一个示例，实际应用中需要根据实际数据源获取）
	registerValues := getRegisterValues(startingAddress, quantity)

	// 构建Modbus TCP响应
	modbusTCPResponse := buildModbusTCPResponse(transactionID, protocolID, unitID, deviceAddress, functionCode, registerValues)

	// 输出响应数据
	fmt.Printf("length: %v\n", length)
	return modbusTCPResponse
}

// 解析Modbus消息
func parseModbusMessage(message []byte) (deviceAddress, functionCode, startingAddress, quantity int) {
	deviceAddress = int(message[0])
	functionCode = int(message[1])
	startingAddress = int(binary.BigEndian.Uint16(message[2:4]))
	quantity = int(binary.BigEndian.Uint16(message[4:6]))
	return deviceAddress, functionCode, startingAddress, quantity
}

// 根据请求获取寄存器值（示例函数，实际使用时需要根据实际情况实现）
func getRegisterValues(startingAddress, quantity int) []byte {
	// 这里只是模拟返回一些数据
	values := make([]byte, quantity*2) // 假设每个寄存器占用2个字节
	for i := range values {
		values[i] = 0xFF // 示例数据
	}
	return values
}

// 构建Modbus TCP响应
func buildModbusTCPResponse(transactionID, protocolID uint16, unitID byte, deviceAddress, functionCode int, registerValues []byte) []byte {
	responseLength := 7 + len(registerValues)
	fmt.Println(responseLength)
	response := make([]byte, 12+responseLength)

	// MBAP Header
	binary.BigEndian.PutUint16(response[0:2], transactionID)
	binary.BigEndian.PutUint16(response[2:4], protocolID)
	binary.BigEndian.PutUint16(response[4:6], uint16(responseLength))
	response[6] = unitID

	// Modbus Response
	response[7] = byte(deviceAddress)
	response[8] = byte(functionCode)
	binary.BigEndian.PutUint16(response[9:11], uint16(len(registerValues)))
	copy(response[11:11+len(registerValues)], registerValues)

	return response
}
