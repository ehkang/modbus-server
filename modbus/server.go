package modbus

import (
	"fmt"
	"modbus-server/sockets"
	"strconv"
)

// ModbusServer modbus服务器
type ModbusServer struct {
	tcpServer      *sockets.Server
	port           int
	storeCoils     []byte
	storeRegisters []uint16
	isDebug        bool //是否调试
}

func NewModbusServer(port, coilsLength, registersLength int) ModbusServer {
	server := ModbusServer{
		tcpServer:      &sockets.Server{},
		port:           port,
		storeCoils:     make([]byte, coilsLength),
		storeRegisters: make([]uint16, registersLength),
	}
	return server
}

func (server *ModbusServer) RunModbusServer() {
	server.tcpServer.RegisterMessageHandler(server.messageHandler)
	err := server.tcpServer.Start(":" + strconv.Itoa(server.port))
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

// Debug 打印调试信息
func (server *ModbusServer) Debug() {
	server.isDebug = true
}

// SetCoils 设置线圈
func (server *ModbusServer) SetCoils(StartingAddress int, coils []byte) {
	for i, byte1 := range coils {
		server.storeCoils[StartingAddress+i] = byte1
	}
}

// GetCoils 获取线圈
func (server *ModbusServer) GetCoils(StartingAddress, Quantity int) []byte {
	return server.storeCoils[StartingAddress : StartingAddress+Quantity]
}

// SetRegisters 设置寄存器
func (server *ModbusServer) SetRegisters(StartingAddress int, coils []uint16) {
	for i, uint16 := range coils {
		server.storeRegisters[StartingAddress+i] = uint16
	}
}

// GetRegisters 获取线圈
func (server *ModbusServer) GetRegisters(StartingAddress, Quantity int) []uint16 {
	return server.storeRegisters[StartingAddress : StartingAddress+Quantity]
}

func (server *ModbusServer) messageHandler(requestBytes []byte) []byte {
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
	cursor := 0
	request := &modbusTcpRequestComm{raw: requestBytes, cursor: cursor}
	request.parseModbusRequestComm() //解析公共部分
	if server.isDebug {
		fmt.Printf("request: %+v \n", *request)
	}
	response := modbusTcpResponse{}
	switch request.FunctionCode {
	case 1: //读取线圈状态（Read Coils）
		req := readCoilsRequest{modbusTcpRequestComm: *request}
		response = handleReadCoils(server, req)
		break
	case 3, 4: //读寄存器
		req := readAnyRegistersRequest{modbusTcpRequestComm: *request}
		response = handleAnyRegisters(server, req)
		break

	case 5: //写入单个线圈（Write Single Coil）
		req := writeSingleCoilRequest{modbusTcpRequestComm: *request}
		response = handleWriteSingleCoil(server, req)
		break
	case 6: //写入单个寄存器（Write Single Register）
		req := writeSingleRegisterRequest{modbusTcpRequestComm: *request}
		response = handleWriteSingleRegisterRequest(server, req)
		break
	case 15: //写入多个线圈（Write Multiple Coils）
		req := writeMultipleCoilsRequest{modbusTcpRequestComm: *request}
		response = handleWriteMultipleCoils(server, req)
		break
	case 16: //写入多个寄存器（Write Multiple Registers）
		req := writeMultipleRegisterRequest{modbusTcpRequestComm: *request}
		response = handleWriteMultipleRegisterRequest(server, req)
		break
		//default:
		//	response = modbusTcpResponse{
		//		mBAPHeader:    request.mBAPHeader,
		//		DeviceAddress: request.DeviceAddress,
		//		FunctionCode:  request.FunctionCode,
		//		Data:          []byte{0, 1},
		//	}
	}
	if server.isDebug {
		fmt.Printf("response: %+v \n", response)
	}
	// 根据解析结果构建响应
	responseBytes := response.ToBytes()
	return responseBytes
}
