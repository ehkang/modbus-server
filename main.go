package main

import (
	"modbus-server/modbus"
	"time"
)

func main() {
	server := modbus.NewModbusServer(8502, 10000, 1000)
	//server.Debug()
	go server.RunModbusServer()

	for {
		time.Sleep(2 * time.Second)
		value := server.GetCoils(117, 1)
		if value[0] == 0 {
			value[0] = 1
		} else {
			value[0] = 0
		}
		server.SetCoils(117, value)
	}
}
