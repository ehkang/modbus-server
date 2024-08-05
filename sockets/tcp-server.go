package sockets

import (
	"fmt"
	"net"
	"sync"
	"time"
)

// MessageHandler 消息回调
type MessageHandler func(clientAddr string, msg []byte) []byte

// ClientDisconnectHandler 客户端断开回调
type ClientDisconnectHandler func(string)

// Client 表示一个客户端连接
type Client struct {
	conn      net.Conn
	readChan  chan []byte
	writeChan chan []byte
	quitChan  chan struct{}
}

// Server 表示TCP服务端
type Server struct {
	listener              net.Listener
	clients               sync.Map                // 客户端连接映射
	mu                    sync.Mutex              // 用于保护发送队列的互斥锁
	messageHnd            MessageHandler          // 消息处理回调函数
	clientDisconnectedHnd ClientDisconnectHandler // 客户端断开回调函数
}

// Start 启动服务端监听
func (s *Server) Start(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = listener
	go s.acceptClients()
	return nil
}

// RegisterMessageHandler 注册消息处理回调函数
func (s *Server) RegisterMessageHandler(hnd MessageHandler) {
	s.messageHnd = hnd
}

// RegisterClientDisconnectHandler 注册客户端回调函数
func (s *Server) RegisterClientDisconnectHandler(hnd ClientDisconnectHandler) {
	s.clientDisconnectedHnd = hnd
}

// acceptClients 接收客户端连接
func (s *Server) acceptClients() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			continue
		}
		go s.handleClient(conn)
	}
}

// handleClient 处理客户端连接
func (s *Server) handleClient(conn net.Conn) {
	client := &Client{
		conn:      conn,
		readChan:  make(chan []byte, 10),
		writeChan: make(chan []byte, 10),
		quitChan:  make(chan struct{}),
	}

	s.clients.Store(conn, client)
	fmt.Println(time.Now().Format("2006-01-02 15:04:05"), client.conn.RemoteAddr(), "上线")
	go s.readFromClient(client)

	go func() {
		for {
			select {
			case msg := <-client.readChan:
				// 注意：这通常不是一个好的做法，因为它只是将数据回写给客户端
				client.writeChan <- msg
			case <-client.quitChan:
				return
			}
		}
	}()
	s.writeToClient(client)

	// 模拟客户端保持连接的逻辑，实际中可能需要心跳检测
	time.AfterFunc(10*time.Second, func() {
		_ = conn.Close()
	})

	if s.clientDisconnectedHnd != nil {
		s.clientDisconnectedHnd(client.conn.RemoteAddr().String())
	}
	fmt.Println(time.Now().Format("2006-01-02 15:04:05"), client.conn.RemoteAddr(), "断开")
}

// readFromClient 从客户端读取数据到队列
func (s *Server) readFromClient(client *Client) {
	defer func() {
		close(client.readChan)
		close(client.quitChan)
		s.clients.Delete(client.conn)
		client.conn.Close()
	}()

	buffer := make([]byte, 1024)
	for {
		n, err := client.conn.Read(buffer)
		if err != nil {
			break
		}
		msg := buffer[:n]
		// 调用注册的消息处理回调函数
		if s.messageHnd != nil {
			go func() {
				replay := s.messageHnd(client.conn.RemoteAddr().String(), msg)
				s.SendMessageToClient(client.conn, replay)
			}()
		} else {
			client.readChan <- msg
		}
	}
}

// writeToClient 从队列中读取数据并写入客户端
func (s *Server) writeToClient(client *Client) {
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
func (s *Server) SendMessageToClient(conn net.Conn, msg []byte) {
	if client, ok := s.clients.Load(conn); ok {
		client.(*Client).writeChan <- msg
	}
}
