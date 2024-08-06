package agent

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

const (
	listenPort = 1701              // 代理服务器监听的本地地址和端口
	remoteAddr = "10.10.1.83:1700" // 远程服务器的地址和端口
	timeout    = 10 * time.Second  // 会话超时时间
)

// Session 结构体用于存储每个客户端会话的信息
type Session struct {
	ClientConn *net.UDPConn // 客户端的UDP连接
	ServerConn *net.UDPConn // 到远程服务器的UDP连接
	Timer      *time.Timer  // 超时计时器
}

// Sessions 映射用于存储所有活动的会话
var Sessions = struct {
	sync.Mutex
	m map[string]*Session
}{m: make(map[string]*Session)}

func NewUDPProxyServer() {
	// 解析远程地址
	//remoteUDPAddr, err := net.ResolveUDPAddr("udp4", remoteAddr)
	//if err != nil {
	//	log.Fatal(err)
	//}

	//// 创建远程连接
	//remoteConn, err := net.DialUDP("udp4", nil, remoteUDPAddr)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//defer remoteConn.Close()

	// 创建代理服务器监听器
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{Port: listenPort, IP: net.ParseIP("0.0.0.0")})
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	defer listener.Close()

	fmt.Println("UDP Proxy listening on", listenPort)

	// 接收客户端请求
	for {
		buf := make([]byte, 4096) // 一个合理的UDP数据包大小
		n, clientAddr, err := listener.ReadFromUDP(buf)
		fmt.Println(clientAddr)
		if err != nil {
			log.Println(err)
			continue
		}

		go handleClientRequest(buf[:n], clientAddr)
	}
}

func handleClientRequest(buf []byte, clientAddr *net.UDPAddr) {
	// 为每个客户端创建一个新的UDPConn
	clientConn, err := net.DialUDP("udp4", &net.UDPAddr{IP: net.ParseIP("10.20.1.1"), Port: listenPort}, clientAddr)
	if err != nil {
		log.Println(err)
		panic(err)
	}

	serverAddr, err := net.ResolveUDPAddr("udp4", remoteAddr)
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	// 为每个客户端创建一个新的UDPConn
	serverConn, err := net.DialUDP("udp4", &net.UDPAddr{IP: net.ParseIP("10.20.1.1"), Port: 1256}, serverAddr)
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println("New client connected to", clientConn.RemoteAddr(), serverConn.RemoteAddr())
	// 创建会话
	session := &Session{
		ClientConn: clientConn,
		ServerConn: serverConn,
		Timer:      time.NewTimer(time.Second * 10),
	}

	// 设置超时计时器
	session.Timer = time.AfterFunc(timeout, func() {
		Sessions.Lock()
		delete(Sessions.m, clientAddr.String())
		Sessions.Unlock()
		clientConn.Close()
		fmt.Println("Session timed out and closed for client:", clientAddr)
	})

	// 将会话添加到映射中
	Sessions.Lock()
	Sessions.m[clientAddr.String()] = session
	Sessions.Unlock()

	// 转发请求到远程服务器
	n, err := session.ServerConn.Write(buf)
	if err != nil {
		log.Println(err)
		panic(err)
	}
	fmt.Println("转发到服务器,", n)

	// 接收来自远程服务器的响应
	for {
		readBuf := make([]byte, 4096)
		n, _, err := session.ServerConn.ReadFromUDP(readBuf)
		fmt.Println("接受到服务器,", n)
		if err != nil {
			log.Println(err)
			break
		}

		// 检查响应是否属于当前会话
		Sessions.Lock()
		session, exists := Sessions.m[clientAddr.String()]
		Sessions.Unlock()

		if !exists {
			break
		}

		// 转发响应回客户端
		_, err = session.ClientConn.WriteToUDP(readBuf[:n], clientAddr)
		if err != nil {
			log.Println(err)
			break
		}

		// 重置超时计时器
		session.Timer.Reset(timeout)
	}

	// 清理会话
	session.Timer.Stop()
	Sessions.Lock()
	delete(Sessions.m, clientAddr.String())
	Sessions.Unlock()
}

func init() {
	go cleanupSessions()
}

func cleanupSessions() {
	for {
		time.Sleep(1 * time.Second) // 每秒检查一次
		Sessions.Lock()
		for id, session := range Sessions.m {
			if time.Since(<-session.Timer.C) > timeout {
				delete(Sessions.m, id)
				session.ClientConn.Close()
				fmt.Println("Session cleaned up due to timeout:", id)
			}
		}
		Sessions.Unlock()
	}
}
