package main

import "modbus-server/agent"

func main() {
	agent.NewUDPProxyServer()
	//agentServer.Debug()
	//agentServer.Start()
	select {}
	//agentTcpServer := agent.NewTcpAgent(502, "127.0.0.1:8502")
	//agentTcpServer.RunTcpAgent()
}
