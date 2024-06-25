package modbus

import "encoding/binary"

type modbusTcpRequestComm struct {
	mBAPHeader
	DeviceAddress   uint8  //设备地址
	FunctionCode    uint8  //功能码
	StartingAddress uint16 //起始地址
	cursor          int    //原始数据游标
	raw             []byte // 传输的原始数据
}

type mBAPHeader struct {
	TransactionID uint16 //事务ID高低位
	ProtocolID    uint16 //协议标识符
	Length        uint16 //数据长度，不包括MBAP Header的长度
	//UnitID        uint8  //单元标识符 设备地址
}

// parseMBAPHeader 解析MBAP头部
func (req *modbusTcpRequestComm) parseMBAPHeader() {
	req.cursor = 0
	// 直接跳过6个字节的MBAP Header，因为这里不解析Unit Identifier
	req.TransactionID = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	req.ProtocolID = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	req.Length = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
}

// 解析Modbus消息公共部分
func (req *modbusTcpRequestComm) parseModbusRequestComm() {
	req.parseMBAPHeader() //解析头部
	req.DeviceAddress = req.raw[req.cursor]
	req.cursor++
	req.FunctionCode = req.raw[req.cursor]
	req.cursor++
	req.StartingAddress = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
}
