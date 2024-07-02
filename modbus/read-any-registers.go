package modbus

import "encoding/binary"

type readAnyRegistersRequest struct {
	modbusTcpRequestComm
	Quantity uint16 //要读取的数量
}

func (request *modbusTcpRequestComm) parseReadAnyRegistersRequest() readAnyRegistersRequest {
	req := readAnyRegistersRequest{modbusTcpRequestComm: *request}
	return req
}

func handleAnyRegisters(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseReadAnyRegistersRequest()
	req.Quantity = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	readData := server.storeRegisters[req.StartingAddress : req.StartingAddress+req.Quantity]
	readBytes := make([]byte, len(readData)*2+1) //初始化数组,第一位字节是后面字节的数量值，
	readBytes[0] = byte(len(readData))
	//binary.BigEndian.PutUint16(readBytes[0:], uint16(len(readData)))
	for i, uint16Value := range readData {
		binary.BigEndian.PutUint16(readBytes[1+i*2:], uint16Value) //跳过第一个字节
	}
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
		Data:          readBytes,
	}
	return res
}
