package main

import "modbus-server/agent"

func main() {
	agentServer := agent.NewModbusAgent(9502, "127.0.0.1:8502")
	agentServer.RunModbusAgent()
}
