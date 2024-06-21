package modbus

import "encoding/binary"

type writeMultipleCoilsRequest struct {
	modbusTcpRequestComm
	Quantity  uint16 //要读取的数量
	ByteCount uint8
	Data      []byte // 要写入的数据
}

func (req writeMultipleCoilsRequest) handleWriteMultipleCoils() modbusTcpResponse {
	req.Quantity = binary.BigEndian.Uint16(req.raw[10:12])     //要写的线圈值的数量
	req.ByteCount = req.raw[12]                                //使用字节数量
	bit2 := uint8ArrayToBinary(req.raw[13 : 13+req.ByteCount]) //取出来有效值 （若不符合协议规范，额外多出来的直接抛弃）
	data := bit2[:req.Quantity]
	for i, byte1 := range data {
		cacheCoils[int(req.StartingAddress)+i] = byte1
	}
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
