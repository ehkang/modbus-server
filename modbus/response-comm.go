package modbus

import "encoding/binary"

type modbusTcpResponse struct {
	mBAPHeader
	DeviceAddress uint8  //设备地址
	FunctionCode  uint8  //功能码
	Data          []byte //数据
}

// ToBytes 构建ModbusTCP响应
func (response modbusTcpResponse) ToBytes() []byte {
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
