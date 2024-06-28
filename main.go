package main

import (
	"modbus-server/modbus"
	"time"
)

func main() {
	server := modbus.NewModbusServer(8502, 10000, 10000)
	//server.Debug()
	go server.RunModbusServer()

	for {
		time.Sleep(time.Second / 10)
		value := server.GetCoils(118, 1)
		if value[0] == 0 {
			value[0] = 1
		} else {
			value[0] = 0
		}
		server.SetCoils(117, value)
		server.SetCoils(120, value)
	}
}
