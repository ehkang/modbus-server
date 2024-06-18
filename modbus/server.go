package modbus

import (
	"encoding/binary"
	"fmt"
	"modbus-server/sockets"
	"strconv"
)

var cache = make([]byte, 10000)

type modbusTcpResponse struct {
	mBAPHeader
	DeviceAddress uint8  //设备地址
	FunctionCode  uint8  //功能码
	Data          []byte //数据
}

func RunModbusServer(port int) {
	server := &sockets.Server{}
	server.RegisterMessageHandler(messageHandler)
	err := server.Start(":" + strconv.Itoa(port))
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	// 阻塞主goroutine，防止程序退出
	select {}
}

func messageHandler(requestBytes []byte) []byte {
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
	fmt.Printf("request: %+v \n", *request)
	response := modbusTcpResponse{}
	switch request.FunctionCode {
	case 1: //读取线圈状态（Read Coils）
		req := readCoilsRequest{modbusTcpRequestComm: *request}
		response = req.handleReadCoils()
		break
	case 5: //写入单个线圈（Write Single Coil）
		req := writeSingleCoilRequest{modbusTcpRequestComm: *request}
		response = req.handleWriteSingleCoil()
		break
	case 15: //写入多个线圈（Write Multiple Coils）
		req := writeMultipleCoilsRequest{modbusTcpRequestComm: *request}
		response = req.handleWriteMultipleCoils()
		break
		//default:
		//	response.Data = cache[request.StartingAddress : request.StartingAddress+binary.BigEndian.Uint16(request.Data[10:12])]
	}
	fmt.Printf("response: %+v \n", response)
	// 根据解析结果构建响应
	responseBytes := buildModbusTCPResponse(response)
	return responseBytes
}

//switch request.FunctionCode {
//case 1: //读取线圈状态（Read Coils）
//	request.Quantity = binary.BigEndian.Uint16(message[10:12])
//	break
//case 2: //读取输入状态（Read Discrete Inputs）
//	request.Quantity = binary.BigEndian.Uint16(message[10:12])
//	break
//case 3: //读取保持寄存器（Read Holding Registers）
//	request.Quantity = binary.BigEndian.Uint16(message[10:12])
//	break
//case 4: //读取输入寄存器（Read Input Registers）
//	request.Quantity = binary.BigEndian.Uint16(message[10:12])
//	break
//case 5: //写入单个线圈（Write Single Coil）
//	//只要一位
//	value := binary.BigEndian.Uint16(message[10:12])
//	if value == 65280 {
//		request.Data = []byte{1}
//	} else if value == 0 {
//		request.Data = []byte{0}
//	}
//	break
//case 6: //写入单个寄存器（Write Single Register）
//	request.Data = message[12:]
//	break
//case 15: //写入多个线圈（Write Multiple Coils）
//	//array := message[13:]+
//	byteCount := message[12]                                   //使用字节数量
//	request.Quantity = binary.BigEndian.Uint16(message[10:12]) //线圈值的数量
//	bit2 := Coils2Binary(message[13 : 13+byteCount])           //取出来有效值 （若不符合协议规范，额外多出来的直接抛弃）
//	request.Data = bit2[:request.Quantity]
//	break
//case 16: //写入多个寄存器（Write Multiple Registers）
//	request.Data = message[12:]
//	break
//}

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
