package modbus

import (
	"encoding/binary"
	"fmt"
)

type writeSingleRegisterRequest struct {
	modbusTcpRequestComm
	Data []uint16 // 要写入的数据
}

func (req writeSingleRegisterRequest) handleWriteSingleRegisterRequest() modbusTcpResponse {

	for {
		req.Data = append(req.Data, binary.BigEndian.Uint16(req.raw[req.cursor:req.cursor+2]))
		req.cursor += 2
		if req.cursor >= len(req.raw)-2 {
			break
		}
	}
	for i, uint16Value := range req.Data {
		cacheRegisters[int(req.StartingAddress)+i] = uint16Value
	}
	fmt.Println("cacheRegisters", cacheRegisters[int(req.StartingAddress):int(req.StartingAddress)+20])
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
