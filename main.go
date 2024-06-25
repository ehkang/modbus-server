package main

import "modbus-server/modbus"

func main() {
	server := modbus.NewModbusServer(502, 10000, 1000)
	//server.Debug()
	server.RunModbusServer()

}
