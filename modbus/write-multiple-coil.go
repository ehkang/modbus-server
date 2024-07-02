package modbus

import "encoding/binary"

type writeMultipleCoilsRequest struct {
	modbusTcpRequestComm
	Quantity  uint16 //要写入的数量
	ByteCount uint8
	Data      []byte // 要写入的数据
}

func (request *modbusTcpRequestComm) parseWriteMultipleCoilsRequest() writeMultipleCoilsRequest {
	req := writeMultipleCoilsRequest{modbusTcpRequestComm: *request}
	return req
}

func handleWriteMultipleCoils(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseWriteMultipleCoilsRequest()
	req.Quantity = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2]) //要写的线圈值的数量
	req.cursor += 2
	req.ByteCount = req.raw[req.cursor] //使用字节数量
	req.cursor++
	bit2 := uint8ArrayToBinary(req.raw[req.cursor : req.cursor+int(req.ByteCount)]) //取出来有效值 （若不符合协议规范，额外多出来的直接抛弃）
	data := bit2[:req.Quantity]
	for i, byte1 := range data {
		server.storeCoils[int(req.StartingAddress)+i] = byte1
	}
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
