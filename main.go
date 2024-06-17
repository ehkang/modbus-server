package main

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"modbus-server/sockets"
	"strconv"
)

var cache = make([]byte, 10000)

type ModbusTcpRequest struct {
	MBAPHeader
	DeviceAddress   uint8  //设备地址
	FunctionCode    uint8  //功能码
	StartingAddress uint16 //起始地址
	Data            []byte // 要写入的数据
	Quantity        uint16 //要读取的数量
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

	request := parseModbusTCPMessage(requestBytes)
	fmt.Printf("request: %v \n", requestBytes)
	response := ModbusTcpResponse{
		MBAPHeader:    request.MBAPHeader,
		DeviceAddress: request.DeviceAddress,
		FunctionCode:  request.FunctionCode,
	}
	fmt.Printf("request: %+v \n", request)

	toUint8, err := binaryBytesToUint8([]byte{1, 1, 1, 1, 0, 0, 0, 0})
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(toUint8)
	//data := make([]byte, requestMessage.Quantity+1)
	if request.Quantity == 0 {
		for i, byte1 := range request.Data {
			cache[int(request.StartingAddress)+i] = byte1
		}
	} else {

		response.Data = cache[request.StartingAddress : request.StartingAddress+request.Quantity]
		if request.FunctionCode == 1 {
			response.Data = append(response.Data, 0)
		}
	}
	//dd := cache[request.StartingAddress : request.StartingAddress+10]
	//fmt.Println("cache", dd)
	fmt.Printf("response: %+v \n", response)
	// 根据解析结果构建响应
	responseBytes := buildModbusTCPResponse(response)
	return responseBytes
}

// 解析Modbus消息
func parseModbusTCPMessage(message []byte) ModbusTcpRequest {
	// 解析MBAP Header请求
	transactionID := binary.BigEndian.Uint16(message[0:2])
	protocolID := binary.BigEndian.Uint16(message[2:4])
	length := binary.BigEndian.Uint16(message[4:6])
	//unitID := message[6]
	// 解析 Modbus Message
	deviceAddress := message[6]
	functionCode := message[7]
	startingAddress := binary.BigEndian.Uint16(message[8:10])
	request := ModbusTcpRequest{
		MBAPHeader:      MBAPHeader{transactionID, protocolID, length},
		DeviceAddress:   deviceAddress,
		FunctionCode:    functionCode,
		StartingAddress: startingAddress}
	switch request.FunctionCode {
	case 1: //读取线圈状态（Read Coils）
		request.Quantity = binary.BigEndian.Uint16(message[10:12])
		break
	case 2: //读取输入状态（Read Discrete Inputs）
		request.Quantity = binary.BigEndian.Uint16(message[10:12])
		break
	case 3: //读取保持寄存器（Read Holding Registers）
		request.Quantity = binary.BigEndian.Uint16(message[10:12])
		break
	case 4: //读取输入寄存器（Read Input Registers）
		request.Quantity = binary.BigEndian.Uint16(message[10:12])
		break
	case 5: //写入单个线圈（Write Single Coil）
		//只要一位
		value := binary.BigEndian.Uint16(message[10:12])
		if value == 65280 {
			request.Data = []byte{1}
		} else if value == 0 {
			request.Data = []byte{0}
		}
		break
	case 6: //写入单个寄存器（Write Single Register）
		request.Data = message[12:]
		break
	case 15: //写入多个线圈（Write Multiple Coils）
		//array := message[13:]+
		byteCount := message[12]                                   //使用字节数量
		request.Quantity = binary.BigEndian.Uint16(message[10:12]) //线圈值的数量
		bit2 := Coils2Binary(message[13 : 13+byteCount])           //取出来有效值 （若不符合协议规范，额外多出来的直接抛弃）
		request.Data = bit2[:request.Quantity]
		break
	case 16: //写入多个寄存器（Write Multiple Registers）
		request.Data = message[12:]
		break
	}
	return request
}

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

// binaryBytesToUint8 将不定长度的字节数组转换为uint8
func binaryBytesToUint8(binaryBytes []byte) (uint8, error) {
	// 使用大整数来存储合并后的字节
	var value big.Int
	value.SetBytes(binaryBytes)

	// 将大整数转换为int64
	intValue := value.Int64()

	// 取最低8位
	uint8Value := uint8(intValue & 0xFF)

	return uint8Value, nil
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
