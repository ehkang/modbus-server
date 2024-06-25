package modbus

import (
	"encoding/binary"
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

func NewModbusServer(port, colisLength, registersLength int) ModbusServer {
	server := ModbusServer{
		tcpServer:      &sockets.Server{},
		port:           port,
		storeCoils:     make([]byte, colisLength),
		storeRegisters: make([]uint16, registersLength),
	}
	return server
}

func (server ModbusServer) RunModbusServer() {
	server.tcpServer.RegisterMessageHandler(server.messageHandler)
	err := server.tcpServer.Start(":" + strconv.Itoa(server.port))
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

func (server *ModbusServer) Debug() {
	server.isDebug = true
}

//var cacheCoils = make([]byte, 10000)
//
//var cacheRegisters = make([]uint16, 10000)

type modbusTcpResponse struct {
	mBAPHeader
	DeviceAddress uint8  //设备地址
	FunctionCode  uint8  //功能码
	Data          []byte //数据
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
	request.parseMBAPHeader()        //解析头部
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
	responseBytes := buildModbusTCPResponse(response)
	return responseBytes
}

// 构建Modbus TCP响应
func buildModbusTCPResponse(response modbusTcpResponse) []byte {
	// 这里只是一个示例，实际响应应根据实际读取的数据构建
	// 假设我们读取到的数据是两个线圈状态，都是ON (0xFF)
	// 每个线圈状态占用1个字节，所以两个线圈状态占用2个字节
	//response := []byte{0xFF, 0xFF}

	// 构建MBAP Header
	// 注意：这里简化处理，不包括事务ID和协议ID，因为它们通常在TCP连接中保持一致
	mbapHeader := []byte{0, 0, 0, 0, 0, 0}
	//处理头部
	binary.BigEndian.PutUint16(mbapHeader[0:2], response.TransactionID)
	binary.BigEndian.PutUint16(mbapHeader[2:4], response.ProtocolID)

	modbusData := []byte{response.DeviceAddress, response.FunctionCode}
	modbusData = append(modbusData, response.Data...)

	binary.BigEndian.PutUint16(mbapHeader[4:6], uint16(len(modbusData)))
	// 拼接MBAP Header和响应数据
	//mbapHeader = append(mbapHeader, []byte{0, 0}...)
	fullResponse := append(mbapHeader, modbusData...)
	return fullResponse
}
