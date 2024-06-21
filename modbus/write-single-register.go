package modbus

import "encoding/binary"

type writeSingleRegisterRequest struct {
	modbusTcpRequestComm
	Data []uint16 // 要写入的数据
}

func (req writeSingleRegisterRequest) handleWriteSingleRegisterRequest() modbusTcpResponse {

	for {
		req.Data = append(req.Data, binary.BigEndian.Uint16(req.raw[req.cursor:req.cursor+2]))
		req.cursor += 2
		if req.cursor == len(req.raw)-1 {

		}
		break
	}
	for i, uint16Value := range req.Data {
		cacheRegisters[int(req.StartingAddress)+i] = uint16Value
	}
	res := modbusTcpResponse{
		mBAPHeader:    req.mBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
