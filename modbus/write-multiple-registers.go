package modbus

import (
	"encoding/binary"
	"fmt"
)

type writeMultipleRegisterRequest struct {
	modbusTcpRequestComm
	Quantity  uint16   //要写入的数量
	ByteCount uint8    //字节数量
	Data      []uint16 // 要写入的数据
}

func (req writeMultipleRegisterRequest) handleWriteMultipleRegisterRequest() modbusTcpResponse {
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
	fmt.Println("read", req.Data)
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
