package modbus

import (
	"encoding/binary"
	"fmt"
)

type ReadCoilsRequest struct {
	ModbusTcpRequestComm
	Quantity uint16 //要读取的数量
}

func (req *ReadCoilsRequest) handleReadCoils() ModbusTcpResponse {
	req.Quantity = binary.BigEndian.Uint16(req.raw[10:12])
	res := ModbusTcpResponse{
		MBAPHeader:    req.MBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	data := cache[req.StartingAddress : req.StartingAddress+req.Quantity]

	toUint8, err := binaryBytesToUint8(data)
	if err != nil {
		fmt.Println(err)
	}
	responseData := []byte{byte(len(toUint8))} //要拼接长度
	responseData = append(responseData, toUint8...)
	res.Data = responseData

	return res
}
