package sockets

import (
	"net"
	"sync"
)

// UdpServer 表示UDP服务端
type UdpServer struct {
	listener   net.PacketConn
	mu         sync.Mutex     // 用于保护发送队列的互斥锁
	messageHnd MessageHandler // 消息处理回调函数
}

// Start 启动服务端监听
func (s *UdpServer) Start(addr string) error {
	listener, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	s.listener = listener
	go s.readFromClient()
	return nil
}

// RegisterMessageHandler 注册消息处理回调函数
func (s *UdpServer) RegisterMessageHandler(hnd MessageHandler) {
	s.messageHnd = hnd
}

// readFromClient 从客户端读取数据到队列
func (s *UdpServer) readFromClient() {

	buffer := make([]byte, 4096)
	for {
		n, addr, err := s.listener.ReadFrom(buffer)
		if err != nil {
			break
		}
		msg := buffer[:n]
		// 调用注册的消息处理回调函数
		if s.messageHnd != nil {
			go func() {
				replay := s.messageHnd(addr.String(), msg)
				s.SendMessageToClient(addr, replay)
			}()
		}
	}
}

// writeToClient 从队列中读取数据并写入客户端
func (s *UdpServer) writeToClient(client *Client) {
	for {
		select {
		case msg := <-client.writeChan:
			_, err := client.conn.Write(msg)
			if err != nil {
				return
			}
		case <-client.quitChan:
			return
		}
	}
}

// SendMessageToClient 向指定客户端发送消息
func (s *UdpServer) SendMessageToClient(addr net.Addr, msg []byte) {
	_, _ = s.listener.WriteTo(msg, addr)
}
