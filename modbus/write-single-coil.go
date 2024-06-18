package modbus

import (
	"encoding/binary"
)

type WriteSingleCoilRequest struct {
	ModbusTcpRequestComm
	Data []byte // 要写入的数据
}

func (req WriteSingleCoilRequest) handleWriteSingleCoil() ModbusTcpResponse {
	//只要一位
	value := binary.BigEndian.Uint16(req.raw[req.cursor : req.cursor+2])
	req.cursor += 2
	if value == 65280 {
		req.Data = []byte{1}
	} else if value == 0 {
		req.Data = []byte{0}
	}
	cache[int(req.StartingAddress)] = req.Data[0]
	res := ModbusTcpResponse{
		MBAPHeader:    req.MBAPHeader,
		DeviceAddress: req.DeviceAddress,
		FunctionCode:  req.FunctionCode,
	}
	return res
}
