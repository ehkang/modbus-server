package modbus

import (
	"encoding/binary"
)

type writeMultipleRegisterRequest struct {
	modbusTcpRequestComm
	Quantity  uint16   //要写入的数量
	ByteCount uint8    //字节数量
	Data      []uint16 // 要写入的数据
}

func (request *modbusTcpRequestComm) parseWriteMultipleRegisterRequest() writeMultipleRegisterRequest {
	req := writeMultipleRegisterRequest{modbusTcpRequestComm: *request}
	return req
}

func handleWriteMultipleRegisterRequest(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseWriteMultipleRegisterRequest()
	req.Quantity = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2]) //short为1 int为4
	req.cursor += 2
	req.ByteCount = req.raw[req.cursor] //使用字节数量
	req.cursor++
	for {
		req.Data = append(req.Data, binary.BigEndian.Uint16(req.raw[req.cursor:req.cursor+2]))
		req.cursor += 2
		if req.cursor >= len(req.raw) {
			break
		}
	}
	for i, uint16Value := range req.Data {
		server.storeRegisters[int(req.StartingAddress)+i] = uint16Value
	}
	responseData := make([]byte, 2)
	binary.BigEndian.PutUint16(responseData, req.Quantity)
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
		Data:          responseData,
	}
	return res
}
