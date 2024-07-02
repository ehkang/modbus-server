package modbus

import (
	"encoding/binary"
	"fmt"
)

type readCoilsRequest struct {
	modbusTcpRequestComm
	Quantity uint16 //要读取的数量
}

func (request *modbusTcpRequestComm) parseReadCoilsRequest() readCoilsRequest {
	req := readCoilsRequest{modbusTcpRequestComm: *request}
	return req
}

func handleReadCoils(server *ModbusServer, reqComm modbusTcpRequestComm) modbusTcpResponse {
	req := reqComm.parseReadCoilsRequest()
	req.Quantity = binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	data := server.storeCoils[req.StartingAddress : req.StartingAddress+req.Quantity]

	toUint8, err := binaryBytesToUint8(data)
	if err != nil {
		fmt.Println(err)
	}
	responseData := []byte{byte(len(toUint8))} //要拼接长度
	responseData = append(responseData, toUint8...)
	res.Data = responseData

	return res
}
