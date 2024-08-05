package main

import "modbus-server/agent"

func main() {
	agentServer := agent.NewUdpAgent(1701, "10.20.1.83:1701")
	//agentServer.Debug()
	go agentServer.RunUdpAgent()

	agentServer1 := agent.NewUdpAgent(1700, "10.20.1.86:1700")
	//agentServer1.Debug()
	go agentServer1.RunUdpAgent()
	agentTcpServer := agent.NewTcpAgent(502, "127.0.0.1:8502")
	agentTcpServer.RunTcpAgent()
}
