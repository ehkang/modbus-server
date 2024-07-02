package modbus

import (
	"encoding/binary"
)

type writeSingleRegisterRequest struct {
	modbusTcpRequestComm
	Data []uint16 // 要写入的数据
}

func (request *modbusTcpRequestComm) parseWriteSingleRegisterRequest() writeSingleRegisterRequest {
	req := writeSingleRegisterRequest{modbusTcpRequestComm: *request}
	return req
}

func handleWriteSingleRegisterRequest(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseWriteSingleRegisterRequest()
	for {
		req.Data = append(req.Data, binary.BigEndian.Uint16(req.raw[req.cursor:req.cursor+2]))
		req.cursor += 2
		if req.cursor >= len(req.raw)-2 {
			break
		}
	}
	for i, uint16Value := range req.Data {
		server.storeRegisters[int(req.StartingAddress)+i] = uint16Value
	}
	//responseData := make([]byte, 2)
	//binary.BigEndian.PutUint16(responseData, req.Quantity)
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
