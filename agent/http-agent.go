package agent

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

// LogFileWriter 是一个自定义的日志写入器，用于将日志写入文件
type LogFileWriter struct {
	*os.File
	prefix string
}

// Write 实现 io.Writer 接口，添加时间戳和前缀
func (l *LogFileWriter) Write(p []byte) (n int, err error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	prefix := fmt.Sprintf("[%s] %s ", now, l.prefix)
	return l.File.Write([]byte(prefix + string(p)))
}

func RunHttp() {
	// 设置日志文件
	logFile, err := os.OpenFile("proxy.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Error opening log file: %v", err)
	}
	defer logFile.Close()

	// 创建一个LogFileWriter实例
	logWriter := &LogFileWriter{File: logFile, prefix: "Proxy: "}

	// 设置后端服务器地址
	backendURL, err := url.Parse("http://192.168.1.249")
	if err != nil {
		log.Fatalf("Error parsing backend URL: %v", err)
	}

	// 创建一个反向代理
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	// 创建一个HTTP服务器
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 记录请求日志
		logRequest(logWriter, r)

		// 修改响应writer以捕获响应
		modResp := &modifyResponseWriter{ResponseWriter: w, logWriter: logWriter}
		proxy.ServeHTTP(modResp, r)

		// 注意：响应日志已经在modifyResponseWriter的Write方法中记录
	})

	// 监听端口
	log.Printf("Starting proxy server on port 80...")
	if err := http.ListenAndServe(":80", nil); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

// modifyResponseWriter 自定义ResponseWriter来捕获响应体
type modifyResponseWriter struct {
	http.ResponseWriter
	body      strings.Builder
	logWriter *LogFileWriter
}

func (w *modifyResponseWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.body.Write(b)

	// 记录响应体（可选，可能很大，考虑只记录部分或摘要）
	if err == nil {
		// 这里简单地将整个响应体写入日志，实际使用时可能需要截断或只记录前几行
		_, err = w.logWriter.Write([]byte(w.body.String()))
		if err != nil {
			log.Printf("Error writing response to log: %v", err)
		}
		// 清空body，避免重复记录
		w.body.Reset()
	}
	return n, err
}

// logRequest 记录请求日志到文件
func logRequest(logWriter *LogFileWriter, r *http.Request) {
	// 简化日志，仅记录URL和请求方法
	log.SetOutput(logWriter) // 临时设置日志输出到文件
	log.Printf("Request: %s %s", r.Method, r.URL.String())
	log.SetOutput(os.Stderr) // 恢复默认日志输出

	//若需要记录更多信息，如头部等，可以添加如下代码
	for name, values := range r.Header {
		for _, value := range values {
			log.SetOutput(logWriter)
			log.Printf("Header %q: %q", name, value)
			log.SetOutput(os.Stderr)
		}
	}
	if r.Method == "POST" {
		body, _ := io.ReadAll(r.Body)
		log.Printf("Body : %q", string(body))
	}
}
