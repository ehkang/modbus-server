package modbus

import (
	"encoding/binary"
	"errors"
	"fmt"
	"modbus-server/sockets"
	"strconv"
)

var cache = make([]byte, 10000)

type ModbusTcpCommRequest struct {
	MBAPHeader
	DeviceAddress   uint8  //设备地址
	FunctionCode    uint8  //功能码
	StartingAddress uint16 //起始地址
	cursor          int    //原始数据游标
	raw             []byte // 传输的原始数据
}

type ReadCoilsRequest struct {
	ModbusTcpCommRequest
	Quantity uint16 //要读取的数量
}

type WriteSingleCoilRequest struct {
	ModbusTcpCommRequest
	Quantity  uint16 //要读取的数量
	ByteCount uint8
	Data      []byte // 要写入的数据
}

type ModbusTcpResponse struct {
	MBAPHeader
	DeviceAddress uint8  //设备地址
	FunctionCode  uint8  //功能码
	Data          []byte //数据
}

type MBAPHeader struct {
	TransactionID uint16 //事务ID高低位
	ProtocolID    uint16 //协议标识符
	Length        uint16 //数据长度，不包括MBAP Header的长度
	//UnitID        uint8  //单元标识符 设备地址
}

func RunModbusServer() {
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

func MessageHandler(requestBytes []byte) []byte {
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
	request := &ModbusTcpCommRequest{raw: requestBytes, cursor: cursor}
	request.parseMBAPHeader()        //解析头部
	request.parseModbusRequestComm() //解析公共部分
	fmt.Printf("request: %+v \n", request)
	response := ModbusTcpResponse{}
	switch request.FunctionCode {
	case 1: //读取线圈状态（Read Coils）
		req := ReadCoilsRequest{ModbusTcpCommRequest: *request}
		response = req.handleReadCoils()
		break
	case 15: //写入多个线圈（Write Multiple Coils）
		req := WriteSingleCoilRequest{ModbusTcpCommRequest: *request}
		response = req.handleWriteMultipleCoils()
		break
		//default:
		//	response.Data = cache[request.StartingAddress : request.StartingAddress+binary.BigEndian.Uint16(request.Data[10:12])]
	}
	fmt.Printf("response: %+v \n", response)
	// 根据解析结果构建响应
	responseBytes := buildModbusTCPResponse(response)
	fmt.Printf("responseBytes: %+v \n", responseBytes)
	return responseBytes
}

func (req *ReadCoilsRequest) handleReadCoils() ModbusTcpResponse {
	req.Quantity = binary.BigEndian.Uint16(req.raw[10:12])
	res := ModbusTcpResponse{
		MBAPHeader:    req.MBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	data := cache[req.StartingAddress : req.StartingAddress+req.Quantity]
	if req.Quantity > 1 {
		fmt.Println("data", data)

		toUint8, err := binaryBytesToUint8(data)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("toUint8", toUint8)
		responseData := []byte{byte(len(toUint8))}
		responseData = append(responseData, toUint8...)
		fmt.Println("responseData", responseData)
		res.Data = responseData
	} else {
		////if data[0] == 1
		//{
		data[0] = 1
		//}
		res.Data = append(data, 1)
	}
	return res
}

func (req WriteSingleCoilRequest) handleWriteMultipleCoils() ModbusTcpResponse {
	req.Quantity = binary.BigEndian.Uint16(req.raw[10:12]) //要写的线圈值的数量
	req.ByteCount = req.raw[12]                            //使用字节数量
	bit2 := Coils2Binary(req.raw[13 : 13+req.ByteCount])   //取出来有效值 （若不符合协议规范，额外多出来的直接抛弃）
	data := bit2[:req.Quantity]
	for i, byte1 := range data {
		cache[int(req.StartingAddress)+i] = byte1
	}
	res := ModbusTcpResponse{
		MBAPHeader:    req.MBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}

// parseMBAPHeader 解析MBAP头部
func (req *ModbusTcpCommRequest) parseMBAPHeader() {
	req.cursor += 6 // 直接跳过6个字节的MBAP Header，因为这里不解析Unit Identifier
	req.TransactionID = binary.BigEndian.Uint16(req.raw[0:2])
	req.ProtocolID = binary.BigEndian.Uint16(req.raw[2:4])
	req.Length = binary.BigEndian.Uint16(req.raw[4:6])
}

// 解析Modbus消息公共部分
func (req *ModbusTcpCommRequest) parseModbusRequestComm() {
	req.DeviceAddress = req.raw[req.cursor]
	req.cursor++
	req.FunctionCode = req.raw[req.cursor]
	req.cursor++
	req.StartingAddress = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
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

// Coils2Binary 线圈转换为二进制
func Coils2Binary(data []byte) []byte {
	bytes := make([]byte, 0)
	for i := 0; i < len(data); i++ {
		bytes = append(bytes, uint8ToBinaryBytes(data[i])...)
	}
	return bytes
}

// uint8ToBinaryBytes 将一个uint8值转换为表示其二进制形式的[]byte切片
func uint8ToBinaryBytes(u uint8) []byte {
	binary := make([]byte, 8) // 创建一个长度为8的切片来存储二进制字符
	// 遍历uint8的每一位，并转换为'0'或'1'
	for i := 0; i <= 7; i++ {
		bit := (u >> uint(i)) & 1                  // 获取当前位的值（0或1）
		binary[i] = strconv.Itoa(int(bit))[0] - 48 // 将0或1转换为byte并存储在切片中
	}
	return binary
}

// binaryBytesToUint8 将不定长度的字节数组转换为uint8数组
func binaryBytesToUint8(binaryBytes []byte) ([]byte, error) {
	if len(binaryBytes)%8 > 0 {
		//不足整8，补足8
		binaryBytes = append(binaryBytes, make([]byte, 8-len(binaryBytes)%8)...)
	}
	singleByte2Byte := func(byte8 []byte) (uint8, error) {
		var result uint8
		for i := len(byte8) - 1; i >= 0; i-- {
			bit := byte8[i]
			if bit != 0 && bit != 1 {
				return 0, fmt.Errorf("invalid binary value at index %d: %d", i, bit)
			}
			result = (result << 1) | bit // 左移并添加新的位
		}
		return result, nil
	}
	var result []uint8
	for i := 0; i < len(binaryBytes); i += 8 {
		bit8 := binaryBytes[i : i+8]
		byte, err := singleByte2Byte(bit8)
		if err != nil {
			return nil, errors.New("二进制转uint8错误," + err.Error())
		}
		result = append(result, byte)
	}
	return result, nil
}

// 构建Modbus TCP响应
func buildModbusTCPResponse(response ModbusTcpResponse) []byte {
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
