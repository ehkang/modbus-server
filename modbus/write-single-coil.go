package modbus

import (
	"encoding/binary"
)

type writeSingleCoilRequest struct {
	modbusTcpRequestComm
	Data []byte // 要写入的数据
}

func (request *modbusTcpRequestComm) parseWriteSingleCoilRequest() writeSingleCoilRequest {
	req := writeSingleCoilRequest{modbusTcpRequestComm: *request}
	return req
}

func handleWriteSingleCoil(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseWriteSingleCoilRequest()
	value := binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	if value == 65280 {
		req.Data = []byte{1}
	} else if value == 0 {
		req.Data = []byte{0}
	}
	server.storeCoils[int(req.StartingAddress)] = req.Data[0]
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
