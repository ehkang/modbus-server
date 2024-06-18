package modbus

import "encoding/binary"

type ModbusTcpRequestComm struct {
	MBAPHeader
	DeviceAddress   uint8  //设备地址
	FunctionCode    uint8  //功能码
	StartingAddress uint16 //起始地址
	cursor          int    //原始数据游标
	raw             []byte // 传输的原始数据
}

// parseMBAPHeader 解析MBAP头部
func (req *ModbusTcpRequestComm) parseMBAPHeader() {
	// 直接跳过6个字节的MBAP Header，因为这里不解析Unit Identifier
	req.TransactionID = binary.BigEndian.Uint16(req.raw[0:2])
	req.ProtocolID = binary.BigEndian.Uint16(req.raw[2:4])
	req.Length = binary.BigEndian.Uint16(req.raw[4:6])
	req.cursor += 6
}

// 解析Modbus消息公共部分
func (req *ModbusTcpRequestComm) parseModbusRequestComm() {
	req.DeviceAddress = req.raw[req.cursor]
	req.cursor++
	req.FunctionCode = req.raw[req.cursor]
	req.cursor++
	req.StartingAddress = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
}
