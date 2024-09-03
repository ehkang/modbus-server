package main

import "modbus-server/agent"

func main() {
	//agent.NewUDPProxyServer()
	//agentServer.Debug()
	//agentServer.Start()
	agent.RunHttp()
	return
	agentTcpServer := agent.NewTcpAgent(80, "192.168.1.249:80")
	agentTcpServer.Debug()
	agentTcpServer.RunTcpAgent()
	select {}
}
